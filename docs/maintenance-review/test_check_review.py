# SPDX-License-Identifier: MPL-2.0
"""Exercise the optional review export without contacting GitHub."""

from contextlib import chdir
import os
from pathlib import Path
import subprocess
import tarfile
import tempfile
import unittest
from unittest.mock import patch

import check_review as review


class SourcePreviewTest(unittest.TestCase):
    def setUp(self):
        self.root = Path(self.enterContext(tempfile.TemporaryDirectory()))
        self.enterContext(chdir(self.root))
        self.enterContext(patch.dict(os.environ))
        for key in list(os.environ):
            if key.startswith("GIT_"):
                del os.environ[key]
        os.environ.update(GIT_CONFIG_GLOBAL=os.devnull, GIT_CONFIG_NOSYSTEM="1")
        self.git("init", "--quiet", "--template=", "-b", "main", "--object-format=sha1")
        self.git("config", "core.autocrlf", "false")
        self.git("config", "user.name", "Review")
        self.git("config", "user.email", "preview@example.invalid")
        self.git("config", "commit.gpgsign", "false")
        Path("base").write_bytes(b"base\n")
        Path("tools").mkdir()
        Path("tools/readme").write_bytes(b"nested\n")
        self.git("add", "base", "tools/readme")
        self.git("commit", "-qm", "base")
        base = self.git("rev-parse", "HEAD")
        Path("change").write_bytes(b"change\n")
        self.git("add", "--chmod=+x", "change")
        self.git("commit", "-qm", "change")
        head = self.git("rev-parse", "HEAD")
        self.tree = self.git("rev-parse", "HEAD^{tree}")
        self.record = (
            f"[main]({review.REPO}/commit/{base})\n"
            f"[#1]({review.REPO}/pull/1) · `{head}`\n"
            f"All 1 reviews produced identical files in both orders (tree `{self.tree}`). "
            "All 0 pairs applied both ways, including 0 that share files."
        )
        self.git("checkout", "--quiet", "--detach", base)
        Path("base").write_bytes(b"local edit\n")
        Path("scratch").write_bytes(b"untracked\n")

    @staticmethod
    def git(*args):
        return subprocess.check_output(["git", *args], text=True).strip()

    def test_export_has_only_committed_sources_and_keeps_worktree(self):
        before = self.git("show-ref")
        first, second = Path("first.tar"), Path("second.tar")
        review.check(self.record, source_tar=first)
        with chdir("tools"):
            review.check(self.record, source_tar=second)
        second = Path("tools") / second
        self.assertEqual(first.read_bytes(), second.read_bytes())
        prefix = "MicDrop-" + self.tree[:12]
        with tarfile.open(first) as archive:
            self.assertEqual(set(archive.getnames()),
                             {prefix, prefix + "/base", prefix + "/change", prefix + "/tools",
                              prefix + "/tools/readme"})
            self.assertEqual(archive.extractfile(prefix + "/base").read(), b"base\n")
            script = archive.getmember(prefix + "/change")
            self.assertEqual(script.mode, 0o755)
            self.assertEqual(script.mtime, 946684800)
            self.assertEqual(archive.extractfile(script).read(), b"change\n")
        self.assertEqual(self.git("show-ref"), before)
        self.assertFalse(Path("change").exists())
        self.assertEqual(Path("base").read_bytes(), b"local edit\n")
        self.assertEqual(Path("scratch").read_bytes(), b"untracked\n")

    def test_wrong_tree_does_not_create_an_archive(self):
        target = Path("wrong.tar")
        with self.assertRaisesRegex(ValueError, "Expected"):
            review.check(self.record.replace(self.tree, "0" * 40), source_tar=target)
        self.assertFalse(target.exists())

    def test_export_refuses_existing_file(self):
        target = Path("existing.tar")
        target.write_bytes(b"keep")
        with self.assertRaises(FileExistsError):
            review.check(self.record, source_tar=target)
        self.assertEqual(target.read_bytes(), b"keep")


if __name__ == "__main__":
    unittest.main()
