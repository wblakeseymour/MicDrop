# SPDX-License-Identifier: MPL-2.0
"""Check recorded review trees and pairwise merges. Offline unless --fetch is given."""

import argparse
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
        r"All (\d+) reviews produced identical files .*?\(tree `(" + OID + r")`\)\. "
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


def related_review(text, heads):
    section = text.partition("### Separate compatibility check\n")[2].partition("\n### ")[0]
    entries = re.findall(re.escape(REPO) + r"/pull/(\d+)\) at `([0-9a-f]{8,40})`", section)
    extra = {int(n): h for n, h in entries}
    if len(entries) != 6 or set(extra) != {372, 373, 374, 375, 379, 380} or heads.keys() & extra.keys():
        raise ValueError("Expected six separate reviews, #372 through #375 and #379 through #380")
    (stats,) = re.findall(
        r"Both full orders produced tree `(" + OID + r")`\. "
        r"All (\d+) pairs agreed, including (\d+) that touched the same files\.", section,
    )
    tree, pairs, overlap = stats
    return dict(sorted({**heads, **extra}.items())), tree, int(pairs), int(overlap)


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


def export_source(tree, target, env):
    # Archive the verified tree itself. Temporary merge authors and times vary
    # by run. Capture Git's output first so a failed export creates no file.
    prefix = f"MicDrop-{tree[:12]}/"
    # Without -C, Git archives only the current subdirectory.
    root = git("rev-parse", "--show-toplevel", env=env).decode().rstrip("\n")
    data = git("-C", root, "-c", "tar.umask=0022", "archive", "--format=tar", "--mtime=2000-01-01T00:00:00Z",
               "--prefix=" + prefix, tree, env=env)
    with target.open("xb") as archive:
        archive.write(data)
    print(f"Wrote {target} with {prefix} from tree {tree}.")


def check(text, *, fetch=False, include_related=False, source_tar=None):
    if source_tar is not None and os.path.lexists(source_tar):
        raise FileExistsError(f"Choose a new archive name. {source_tar} already exists.")
    base, primary, tree, count, shared = parse_review(text)
    plans = [(primary, tree, count, shared)]
    if include_related:
        plans.append(related_review(text, primary))
    revisions = plans[-1][0]
    objects = git("rev-parse", "--path-format=absolute", "--git-path", "objects").decode().strip()
    with tempfile.TemporaryDirectory() as scratch:
        env = os.environ.copy()
        env.update(GIT_OBJECT_DIRECTORY=scratch, GIT_ALTERNATE_OBJECT_DIRECTORIES=objects,
                   GIT_AUTHOR_NAME="Preview", GIT_COMMITTER_NAME="Preview",
                   GIT_AUTHOR_EMAIL="preview@example.invalid", GIT_COMMITTER_EMAIL="preview@example.invalid")
        if fetch:
            if git("rev-parse", "--is-shallow-repository").strip() != b"false":
                raise ValueError("Use a full clone to fetch review history")
            # Source-only refspecs. Resolve the recorded revisions below even if a PR advanced.
            git("fetch", "--quiet", "--no-tags", "--no-write-fetch-head", "--no-prune",
                "--no-auto-maintenance", "--no-write-commit-graph", "--no-recurse-submodules",
                "--refmap=", REPO + ".git", *(f"refs/pull/{n}/head" for n in revisions), env=env)
        heads, paths = {}, {}
        for n, revision in revisions.items():
            try:
                head = git("rev-parse", "--quiet", "--verify", revision + "^{commit}", env=env).decode().strip()
                git("merge-base", "--is-ancestor", base, head, env=env)
            except subprocess.CalledProcessError as error:
                hint = "Check the published revisions" if fetch else "Use --fetch or supply the commits locally"
                raise ValueError(f"Missing base or commit for #{n} at {revision}. {hint}.") from error
            if not head.startswith(revision) or head in heads.values() or head == base:
                raise ValueError(f"Unexpected or repeated commit for #{n}")
            heads[n] = head
            paths[n] = set(git("diff", "--no-ext-diff", "--no-renames", "--name-only", "-z",
                               base, head, env=env).split(b"\0")) - {b""}
        for group, expected, pairs, overlap in plans:
            selected = {n: heads[n] for n in group}
            forward = preview(base, selected.items(), env)
            reverse = preview(base, reversed(selected.items()), env)
            if forward != expected or forward != reverse:
                raise ValueError(f"Expected {expected}, got {forward} and {reverse}")
            observed = check_pairs(selected, paths, env)
            if observed != (pairs, overlap):
                raise ValueError(f"Expected {pairs} pairs and {overlap} overlaps, got {observed}")
            print(f"Reviews: {len(group)}. Pairs: {pairs}. Pairs sharing files: {overlap}. Both orders match {forward}.")
        if source_tar is not None:
            export_source(plans[-1][1], source_tar, env)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--fetch", action="store_true", help="Fetch PR history from GitHub into temporary storage")
    parser.add_argument("--include-related", action="store_true", help="Also check the preview with #372 through #375 and #379 through #380")
    parser.add_argument("--source-tar", type=Path, metavar="FILE",
                        help="Write verified sources to a new tar file. --include-related selects the larger preview.")
    args = parser.parse_args()
    try:
        check(DOC.read_text(encoding="utf-8"), fetch=args.fetch,
              include_related=args.include_related, source_tar=args.source_tar)
    except (OSError, ValueError, subprocess.CalledProcessError) as error:
        raise SystemExit(f"Review check failed. {error}") from error
