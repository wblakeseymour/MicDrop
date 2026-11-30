# Scratch only, never for a PR: summarise what the stand-in repository was asked for.
import collections
import sys

rows = []
for line in open(sys.argv[1]):
    seconds, method, path = line.split(None, 2)
    rows.append((float(seconds), method, path.strip()))
if not rows:
    print("SUMMARY no requests reached the stand-in repository")
    raise SystemExit
modules = collections.OrderedDict()
for seconds, method, path in rows:
    parts = path.strip("/").split("/")
    module = "/".join(parts[1:-1])
    modules.setdefault(module, []).append(seconds)
print(f"SUMMARY requests={len(rows)} distinct_modules={len(modules)} first={rows[0][0]:.1f}s last={rows[-1][0]:.1f}s")
per_module = collections.Counter(len(times) for times in modules.values())
print("SUMMARY requests per module:", dict(sorted(per_module.items())))
spans = sorted(times[-1] - times[0] for times in modules.values())
print(f"SUMMARY seconds between a module's first and last request: min={spans[0]:.1f} median={spans[len(spans) // 2]:.1f} max={spans[-1]:.1f}")
minutes = collections.Counter(int(seconds // 60) for seconds, _, _ in rows)
print("SUMMARY requests per minute:", " ".join(f"{minute}:{count}" for minute, count in sorted(minutes.items())))
starts = collections.Counter(int(times[0] // 60) for times in modules.values())
print("SUMMARY modules first requested per minute:", " ".join(f"{minute}:{count}" for minute, count in sorted(starts.items())))
for module, times in list(modules.items())[:8]:
    print(f"SUMMARY   {module} at " + " ".join(f"{t:.0f}" for t in times))
