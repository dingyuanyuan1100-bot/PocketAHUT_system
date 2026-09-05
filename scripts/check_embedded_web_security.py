from __future__ import annotations

import json
from pathlib import Path
import re

EXPECTED_PM = "pnpm@11.17.0"
PACKAGES = [Path("web/admin"), Path("web/status")]
VULNERABLE_RESOLUTIONS = {
    "brace-expansion": ["1.1.15", "2.1.1", "5.0.6"],
    "js-yaml": ["4.2.0"],
    "nanoid": ["3.3.15", "3.3.16"],
    "postcss": ["8.5.15", "8.5.22"],
}

problems: list[str] = []

if Path("web/admin/package-lock.json").exists():
    problems.append("web/admin/package-lock.json must not exist: pnpm is the sole lock owner")

for root in PACKAGES:
    package_json = root / "package.json"
    data = json.loads(package_json.read_text(encoding="utf-8"))
    if data.get("packageManager") != EXPECTED_PM:
        problems.append(f"{package_json}: packageManager must be exactly {EXPECTED_PM}")

    workspace = root / "pnpm-workspace.yaml"
    workspace_text = workspace.read_text(encoding="utf-8")
    if re.search(r"(?m)^minimumReleaseAgeExclude\s*:", workspace_text):
        problems.append(f"{workspace}: minimumReleaseAgeExclude bypass is forbidden")

    lock = root / "pnpm-lock.yaml"
    lock_text = lock.read_text(encoding="utf-8")
    for package, versions in VULNERABLE_RESOLUTIONS.items():
        for version in versions:
            pattern = rf"(?m)^\s{{2}}{re.escape(package)}@{re.escape(version)}:\s*$"
            if re.search(pattern, lock_text):
                problems.append(f"{lock}: vulnerable resolved package remains: {package}@{version}")

if problems:
    raise SystemExit("Embedded web security admission failed:\n" + "\n".join(f"- {p}" for p in problems))

print("embedded web dependency ownership / known-vulnerability regression admission PASS")
