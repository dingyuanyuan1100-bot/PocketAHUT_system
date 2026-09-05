from __future__ import annotations

from pathlib import Path

OWNER = Path("pkg/httputil/httputil.go")
FORBIDDEN = ("SetRetryCount(", "AddRetryCondition(", "AddRetryAfterErrorCondition(")
problems: list[str] = []

for path in Path(".").rglob("*.go"):
    if ".git" in path.parts or path.name.endswith("_test.go") or path == OWNER:
        continue
    text = path.read_text(encoding="utf-8", errors="ignore")
    for token in FORBIDDEN:
        if token in text:
            problems.append(f"{path}: raw Resty retry policy {token} is forbidden outside {OWNER}")

owner_text = OWNER.read_text(encoding="utf-8")
required = (
    "ConfigureSafeTransportRetries",
    "automaticTransportRetryCondition",
    "AllowExplicitTransportRetry",
)
for token in required:
    if token not in owner_text:
        problems.append(f"{OWNER}: missing retry-safety owner primitive {token}")

if problems:
    raise SystemExit("HTTP retry safety admission failed:\n" + "\n".join(f"- {p}" for p in problems))

print("HTTP retry safety ownership invariant PASS")
