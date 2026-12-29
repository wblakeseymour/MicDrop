# Keep Get phone app in sync while the host updates pairing

Apply the [patch](store-guidance.patch) once the [Get phone app tab](https://github.com/maskarauder/MicDrop/pull/308)
and [pairing confirmations](https://github.com/maskarauder/MicDrop/pull/321) are present together.
The store tab comes from the first proposal. The pending decision and removal state come from the second.

## What to check

1. With a pairing request pending, choose Approve or Reject and open Get phone app before the host replies.
   The tab should show that the decision is pending.
2. Remove a saved phone. The tab should show that removal is pending. Closing a code can happen
   before the phone list changes. During that interval, Pair a phone is still disabled.
3. Let the host confirm its updated list. Check that the pairing instructions return,
   the tab keeps focus and the hint contains no phone name, key, request ID or link.

The patch uses the same two wait messages as Phones. It changes only the store hint and adds a regression test.

## Apply and verify

Save the raw patch outside the checkout. From a clean branch containing both changes,
review the diff against the current files. The example assumes the patch is in the parent directory.

```sh
git apply --check --whitespace=error ../store-guidance.patch
git apply --whitespace=error ../store-guidance.patch
git diff --check
go test -count=3 -run '^Test(StoreStep|PhoneStoreCodes)' ./internal/desktop
```

Tested with #308 at `ee3f8270` and #321 at `0a8138c7`. Before the change the shared
test caught three stale instructions. Four more appeared in the Windows test window.
After the change all 16 Windows cases, 15 focused checks and three Windows interaction sequences passed
using a simulated host. With the patch applied the combined Linux build also passed Go vet,
race checks in 16 packages and 147 desktop tests on a virtual display. Check the actual wait text on Linux and macOS.

The patch SHA-256 is `8ebe94220eec2ecc0d7c22435ba83ee9a2d86741a9b6714664382db2ad1206ed`.
