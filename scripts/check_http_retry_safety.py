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

# Dr.COM exposes a semantically mutating operation through an upstream GET.
# Keep mutation ownership explicit so method-based retry assumptions cannot
# silently reappear across the VPN proxy boundary.
drcom_adapter = Path("internal/vpncas/application/drcom_adapter.go").read_text(encoding="utf-8")
network_service = Path("internal/network/application/service.go").read_text(encoding="utf-8")
for token in ("DrComMutationRequest", "Mutation:  mutation"):
    if token not in drcom_adapter:
        problems.append(f"internal/vpncas/application/drcom_adapter.go: missing semantic mutation boundary {token}")
for token in ("DrComMutationRequest", '"/Self/dashboard/tooffline"'):
    if token not in network_service:
        problems.append(f"internal/network/application/service.go: force-offline must retain mutation ownership {token}")

if problems:
    raise SystemExit("HTTP retry safety admission failed:\n" + "\n".join(f"- {p}" for p in problems))

print("HTTP retry safety ownership invariant PASS")
