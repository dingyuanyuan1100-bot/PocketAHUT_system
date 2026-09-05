from __future__ import annotations

from pathlib import Path
import re

problems: list[str] = []

# The Dorm OAuth client Authorization value is deployment material, never source.
constants = Path("pkg/constants/constants.go").read_text(encoding="utf-8")
if "DormBasicAuth" in constants:
    problems.append("pkg/constants/constants.go: DormBasicAuth must not be compiled into source")

dorm_client = Path("internal/client/dorm_client.go").read_text(encoding="utf-8")
if '"Authorization": c.basicAuth' not in dorm_client:
    problems.append("internal/client/dorm_client.go: Authorization must come from configured DormClient.basicAuth")

config = Path("config/common.go").read_text(encoding="utf-8")
if 'BasicAuth string `toml:"basic_auth"`' not in config or '"dorm.basic_auth"' not in config:
    problems.append("config: dorm.basic_auth must exist and be required fail-closed")

# Generic backstop for long Basic credential literals in production Go files.
# Tests may use explicit synthetic fixtures and are intentionally excluded.
basic_literal = re.compile(r'Basic\s+[A-Za-z0-9+/=_-]{24,}')
for path in Path(".").rglob("*.go"):
    if path.name.endswith("_test.go") or ".git" in path.parts:
        continue
    text = path.read_text(encoding="utf-8", errors="ignore")
    if basic_literal.search(text):
        problems.append(f"{path}: production source contains a long Basic credential literal")

if problems:
    raise SystemExit("Provider credential boundary failed:\n" + "\n".join(f"- {p}" for p in problems))

print("provider credential source/deployment boundary PASS")
