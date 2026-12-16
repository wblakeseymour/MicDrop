# SPDX-License-Identifier: MPL-2.0
import os
from pathlib import Path
import re
import shutil
import stat
import subprocess
import tempfile
import unittest

SCRIPT_PATH = Path(__file__).resolve().parent / "ci_docker_pull.sh"
WORKFLOWS_DIR = Path(__file__).resolve().parent.parent / ".github" / "workflows"
DIGEST = "sha256:" + "c" * 64
IMAGE = f"swift:6.3.3-noble@{DIGEST}"
AMAZON = f"public.ecr.aws/docker/library/swift@{DIGEST}"
GOOGLE = f"mirror.gcr.io/library/swift@{DIGEST}"
ALWAYS = 99


@unittest.skipIf(os.name == "nt" or shutil.which("bash") is None, "POSIX bash helper test")
class CiDockerPullTests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.base = Path(self.tmp.name)
        self.log_file = self.base / "calls.log"
        bin_dir = self.base / "bin"
        bin_dir.mkdir()
        # The fake records its arguments, prints progress to stdout as docker does, and
        # refuses each registry as many times as its refuse-<registry> file says.
        tool = bin_dir / "docker"
        tool.write_text(
            f"""#!/usr/bin/env bash
printf '%s\\n' "$*" >> "{self.log_file}"
ref="${{!#}}"
echo "$ref: Pulling from library/swift"
case "$ref" in
  public.ecr.aws/*) registry=amazon ;;
  mirror.gcr.io/*) registry=google ;;
  *) registry=hub ;;
esac
left_file="{self.base}/refuse-$registry"
left=$(cat "$left_file" 2>/dev/null || echo 0)
if [ "$left" -gt 0 ]; then
  printf '%s' "$((left - 1))" > "$left_file"
  echo "Error response from daemon: toomanyrequests: too many failed login attempts for username or IP address" >&2
  exit 1
fi
exit 0
""",
            encoding="utf-8",
        )
        tool.chmod(tool.stat().st_mode | stat.S_IXUSR | stat.S_IXGRP | stat.S_IXOTH)
        self.path = f"{bin_dir}{os.pathsep}{os.environ['PATH']}"

    def _refuse(self, **times):
        for registry, count in times.items():
            (self.base / f"refuse-{registry}").write_text(str(count), encoding="utf-8")

    def _run(self, *args):
        env = dict(os.environ, PATH=self.path, MICDROP_DOCKER_PULL_RETRY_DELAY_SECONDS="0")
        return subprocess.run(["bash", str(SCRIPT_PATH), *args], env=env, capture_output=True, text=True, check=False)

    def _pulls(self):
        if not self.log_file.exists():
            return []
        calls = [line.split() for line in self.log_file.read_text(encoding="utf-8").splitlines()]
        self.assertTrue(all(call[0] == "pull" and len(call) == 2 for call in calls), calls)
        return [call[1] for call in calls]

    def test_uses_docker_hub_when_it_answers(self):
        result = self._run(IMAGE)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(result.stdout, IMAGE + "\n")
        self.assertEqual(self._pulls(), [IMAGE])

    def test_takes_the_same_digest_from_a_mirror_when_docker_hub_refuses(self):
        self._refuse(hub=ALWAYS)
        result = self._run(IMAGE)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(result.stdout, AMAZON + "\n")
        self.assertEqual(self._pulls(), [IMAGE, AMAZON])
        self.assertIn("toomanyrequests", result.stderr)

    def test_tries_the_second_mirror_too(self):
        self._refuse(hub=ALWAYS, amazon=ALWAYS)
        result = self._run(IMAGE)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(result.stdout, GOOGLE + "\n")
        self.assertEqual(self._pulls(), [IMAGE, AMAZON, GOOGLE])

    def test_goes_round_again_when_every_registry_refuses(self):
        self._refuse(hub=1, amazon=1, google=1)
        result = self._run(IMAGE)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(result.stdout, IMAGE + "\n")
        self.assertEqual(self._pulls(), [IMAGE, AMAZON, GOOGLE, IMAGE])
        self.assertIn("retrying", result.stderr)

    def test_gives_up_after_three_rounds(self):
        self._refuse(hub=ALWAYS, amazon=ALWAYS, google=ALWAYS)
        result = self._run(IMAGE)
        self.assertEqual(result.returncode, 1)
        self.assertEqual(result.stdout, "")
        self.assertEqual(self._pulls(), [IMAGE, AMAZON, GOOGLE] * 3)

    def test_refuses_references_whose_content_a_mirror_could_change(self):
        for reference in (
            "swift:6.3.3-noble",  # No digest: a mirror could serve something else under the tag.
            f"swift:6.3.3-noble@sha256:{'c' * 63}",
            f"ghcr.io/example/swift@{DIGEST}",  # Not a Docker Official Image: the mirrors do not carry it.
            f"example/swift@{DIGEST}",
            f"--quiet@{DIGEST}",  # Would reach docker as an option.
        ):
            with self.subTest(reference=reference):
                result = self._run(reference)
                self.assertEqual(result.returncode, 2, result.stderr)
                self.assertEqual(result.stdout, "")
        self.assertEqual(self._pulls(), [])

    def test_needs_exactly_one_reference(self):
        self.assertEqual(self._run().returncode, 2)
        self.assertEqual(self._run(IMAGE, IMAGE).returncode, 2)
        self.assertEqual(self._pulls(), [])


class CiDockerPullWorkflowTests(unittest.TestCase):
    def test_workflows_run_only_the_reference_the_helper_printed(self):
        """A docker run that names the pin itself pulls from Docker Hub alone."""
        commands = []
        for workflow in sorted(WORKFLOWS_DIR.glob("*.yml")):
            text = workflow.read_text(encoding="utf-8")
            commands += [(workflow.name, command) for command in re.findall(r"docker run(?:\\\n|[^\n])*", text)]
        self.assertTrue(commands, "found no docker run to check")
        for name, command in commands:
            with self.subTest(workflow=name, command=command.splitlines()[0]):
                self.assertIn('"$SWIFT_CI_PULLED_IMAGE"', command)


if __name__ == "__main__":
    unittest.main()
