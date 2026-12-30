# SPDX-License-Identifier: MPL-2.0
"""Verify the review table against local Git objects. Leave the current branch and working files alone."""

import itertools
import os
from pathlib import Path
import re
import subprocess
import tempfile

DOC = Path(__file__).resolve().with_name("README.md")
REPO = "https://github.com/maskarauder/MicDrop"
OID = r"[0-9a-f]{40}"


def parse_review(text):
    (base,) = re.findall(r"\[main\]\(" + re.escape(REPO) + r"/commit/(" + OID + r")\)", text)
    (stats,) = re.findall(
        r"All (\d+) reviews produced identical files .*?\(tree `([0-9a-f]{8,40})`\)\. "
        r"All (\d+) pairs applied both ways, including (\d+)", text,
    )
    count, tree, pairs, overlap = stats
    entries = re.findall(
        r"\[#(\d+)\]\(" + re.escape(REPO) + r"/pull/(\d+)\) · `([0-9a-f]{8,40})`", text,
    )
    heads = {int(n): h for n, link, h in entries if n == link}
    if not heads or len(heads) != len(entries) or len(heads) != int(count):
        raise ValueError("Missing, repeated or mismatched review number")
    return base, dict(sorted(heads.items())), tree, int(pairs), int(overlap)


def git(*args, env=None, data=None):
    cmd = ["git", "--no-lazy-fetch", "--no-replace-objects", *args]
    return subprocess.run(cmd, env=env, input=data, stdout=subprocess.PIPE, check=True).stdout


def preview(base, heads, env):
    current = base
    for number, head in heads:
        try:
            result = git("merge-tree", "--write-tree", current, head, env=env).decode().strip()
        except subprocess.CalledProcessError as error:
            raise ValueError(f"Could not apply #{number} to the preceding reviews") from error
        if not re.fullmatch(OID, result):
            raise ValueError(f"Unexpected merge result at #{number}")
        current = git("commit-tree", result, "-p", current, "-p", head,
                      "-m", f"Temporary preview through #{number}", env=env).decode().strip()
    git("diff", "--no-ext-diff", "--check", base, current, env=env)
    return result


def check_pairs(heads, paths, env):
    pairs = list(itertools.combinations(heads, 2))
    if not pairs:
        return 0, 0
    requests = "".join(f"{heads[x]} {heads[y]}\n" for a, b in pairs for x, y in ((a, b), (b, a)))
    out = git("merge-tree", "--write-tree", "--stdin", "--no-messages", "-z",
              data=requests.encode(), env=env)
    trees = re.findall(rb"(?:^|(?<=\0))([01])\x00([0-9a-f]{40})\x00", out)
    if len(trees) != 2 * len(pairs):
        raise ValueError("Unexpected Git merge-tree output")
    for i, (a, b) in enumerate(pairs):
        first, second = trees[2 * i : 2 * i + 2]
        if first[0] != b"1" or first != second:
            raise ValueError(f"Conflict or different trees for #{a} and #{b}")
    return len(pairs), sum(bool(paths[a] & paths[b]) for a, b in pairs)


def check(text):
    base, revisions, expected, pairs, overlap = parse_review(text)
    objects = git("rev-parse", "--path-format=absolute", "--git-path", "objects").decode().strip()
    with tempfile.TemporaryDirectory() as scratch:
        env = os.environ.copy()
        env.update(GIT_OBJECT_DIRECTORY=scratch, GIT_ALTERNATE_OBJECT_DIRECTORIES=objects,
                   GIT_AUTHOR_NAME="Preview", GIT_COMMITTER_NAME="Preview",
                   GIT_AUTHOR_EMAIL="preview@example.invalid", GIT_COMMITTER_EMAIL="preview@example.invalid")
        heads, paths = {}, {}
        for n, revision in revisions.items():
            try:
                head = git("rev-parse", "--verify", revision + "^{commit}", env=env).decode().strip()
                git("merge-base", "--is-ancestor", base, head, env=env)
            except subprocess.CalledProcessError as error:
                raise ValueError(f"Check the base and the local commit for #{n} at {revision}") from error
            if not head.startswith(revision) or head in heads.values() or head == base:
                raise ValueError(f"Unexpected or repeated commit for #{n}")
            heads[n] = head
            paths[n] = set(git("diff", "--no-ext-diff", "--no-renames", "--name-only", "-z",
                               base, head, env=env).split(b"\0")) - {b""}
        forward = preview(base, heads.items(), env)
        reverse = preview(base, reversed(heads.items()), env)
        if not forward.startswith(expected) or forward != reverse:
            raise ValueError(f"Expected {expected}, got {forward} and {reverse}")
        observed = check_pairs(heads, paths, env)
        if observed != (pairs, overlap):
            raise ValueError(f"Expected {pairs} pairs and {overlap} overlaps, got {observed}")
        print(f"Reviews: {len(heads)}. Pairs: {pairs}. Pairs sharing files: {overlap}. Both orders match {forward}.")


if __name__ == "__main__":
    try:
        check(DOC.read_text(encoding="utf-8"))
    except (OSError, ValueError, subprocess.CalledProcessError) as error:
        raise SystemExit(f"Review check failed. Confirm the revisions are available locally. {error}") from error
