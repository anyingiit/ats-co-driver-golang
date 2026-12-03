#!/usr/bin/env python3
"""P6 G5 architecture audit: business packages must use internal/sys ports."""
import sys
from pathlib import Path

allowlist_path, strict = sys.argv[1], sys.argv[2] == "1"
allowed = set()
p = Path(allowlist_path)
if p.exists():
    for line in p.read_text().splitlines():
        line = line.strip()
        if line and not line.startswith("#"):
            allowed.add(line)
business = ("ats-co-driver/internal/libs/", "ats-co-driver/internal/mapdata", "ats-co-driver/internal/nav",
            "ats-co-driver/internal/parser", "ats-co-driver/internal/generator",
            "ats-co-driver/internal/server/", "ats-co-driver/internal/app/server",
            "ats-co-driver/internal/platform", "ats-co-driver/internal/launcher")
forbidden = ("os/exec", "syscall", "os/signal", "net", "golang.org/x/sys/windows/registry")
violations = []
packages = 0
for line in sys.stdin:
    line = line.strip()
    if "|" not in line:
        continue
    pkg, imports = line.split("|", 1)
    if not pkg.startswith(business):
        continue
    packages += 1
    for imp in imports.split(","):
        if imp in forbidden and (pkg + ":" + imp) not in allowed:
            violations.append((pkg.replace("ats-co-driver/", ""), imp))
for pkg, imp in violations:
    print("ARCH-VIOLATION: %s imports %s (use internal/sys port)" % (pkg, imp))
print("arch-audit: packages=%d violations=%d allowlist=%d strict=%s" % (packages, len(violations), len(allowed), strict))
sys.exit(1 if (strict and violations) else 0)
