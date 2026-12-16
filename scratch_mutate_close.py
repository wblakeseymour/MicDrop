# SCRATCH, not for upstream: makes closing the update manager wait for a running install.
import pathlib
import sys

path = pathlib.Path("internal/desktop/updates.go")
text = path.read_text(encoding="utf-8")
old = """	if m != nil && m.cancel != nil {
		m.cancel()
	}
}
"""
new = """	if m != nil && m.cancel != nil {
		m.cancel()
		for m.Snapshot().Installing {
			time.Sleep(10 * time.Millisecond)
		}
	}
}
"""
if text.count(old) != 1:
    sys.exit(f"expected one match, found {text.count(old)}")
path.write_text(text.replace(old, new), encoding="utf-8", newline="\n")
