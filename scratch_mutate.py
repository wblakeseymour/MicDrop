# SCRATCH, not for upstream: breaks one part of the fix so that a test must fail.
import pathlib
import sys

UI = "internal/desktop/ui_windows.go"
GUARD = "\tif u.updateErr == nil || u.modal || u.closing || u.destroyed {\n"
WAIT = "\t\tif u.busy || u.controller.Snapshot().Phase == \"stopping\" {\n"
STALE = "\tu.updateErr = nil // An earlier install's failure is out of date now.\n"
SAME = "\t\tif shown, err := u.preferences(); shown == host.shown && (err == nil) == host.valid {\n"
MUTATIONS = {
    "stop": (UI, "\tcase idStop:\n\t\tu.resumeHost = nil\n\t\tu.controller.Stop()\n", "\tcase idStop:\n\t\tu.controller.Stop()\n",
             "TestFailedInstallPutsTheHostBackUnlessTheUserMovedOn/Stop "),
    "save": (UI, "\tu.resumeHost = nil // See failedUpdate: a Save or Start is the newer choice.\n", "",
             "TestFailedInstallPutsTheHostBackUnlessTheUserMovedOn/Save_without_a_change "),
    "save-then-crash": (UI, "\tu.resumeHost = nil // See failedUpdate: a Save or Start is the newer choice.\n", "",
                        "TestFailedInstallPutsTheHostBackUnlessTheUserMovedOn/Start,_and_that_host_fails_on_its_own "),
    "arm-while-stopping": (UI, "\tif phase == \"ready\" || phase == \"starting\" {\n", "\tif phase != \"stopped\" {\n",
                           "TestFailedInstallLeavesAStopThatWasUnderWay "),
    "ignore-edits": (UI, SAME, "\t\tif true {\n", "TestWindowsFailedInstallRecovery "),
    "ignore-validity": (UI, SAME, "\t\tif shown, _ := u.preferences(); shown == host.shown {\n", "TestWindowsFailedInstallRecovery "),
    "no-wait-dialog": (UI, GUARD, "\tif u.updateErr == nil || u.closing || u.destroyed {\n",
                       "TestFailedInstallWaitsBeforeItPutsTheHostBack/dialog "),
    "no-wait-job": (UI, WAIT, "\t\tif u.controller.Snapshot().Phase == \"stopping\" {\n",
                    "TestFailedInstallWaitsBeforeItPutsTheHostBack/job "),
    "no-wait-cleanup": (UI, WAIT, "\t\tif u.busy {\n", "TestFailedInstallWaitsBeforeItPutsTheHostBack/cleanup "),
    "keep-stale-error": (UI, STALE, "", "TestFailedInstallYieldsToTheNextInstall "),
    "reset-on-new-install": (UI, STALE, "\tu.updateErr, u.resumeHost = nil, nil\n", "TestFailedInstallYieldsToTheNextInstall "),
    "exit": (UI, GUARD, "\tif u.updateErr == nil || u.modal || u.destroyed {\n",
             "TestFailedInstallPutsTheHostBackUnlessTheUserMovedOn/Exit_while_the_failure_waits_for_the_old_host "),
}

path, old, new, expect = MUTATIONS[sys.argv[1]]
file = pathlib.Path(path)
text = file.read_text(encoding="utf-8")
if text.count(old) != 1:
    sys.exit(f"mutation {sys.argv[1]}: expected one match, found {text.count(old)}")
file.write_text(text.replace(old, new), encoding="utf-8", newline="\n")
print(expect, end="")
