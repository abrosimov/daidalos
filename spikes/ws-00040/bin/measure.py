"""measure.py LABEL OUT CMD...: runs CMD with its standard output in OUT and
prints LABEL, the wall time and the largest resident set of any process it
waited for (getrusage RUSAGE_CHILDREN), because the container has no
/usr/bin/time."""
import resource, subprocess, sys, time

label, out, cmd = sys.argv[1], sys.argv[2], sys.argv[3:]
t0 = time.monotonic()
with open(out, "w") as f:
    rc = subprocess.call(cmd, stdout=f)
wall = time.monotonic() - t0
rss = resource.getrusage(resource.RUSAGE_CHILDREN).ru_maxrss
print(f"{label}: {wall:.2f} s wall, {rss // 1024} MB peak, exit {rc}", end="")
