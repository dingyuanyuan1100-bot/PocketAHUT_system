from __future__ import annotations

from pathlib import Path

CALL = "response.FailUpstream("
problems: list[str] = []


def extract_call(text: str, start: int) -> str:
    """Return one balanced FailUpstream call starting at CALL.

    Go handlers in this repository use ordinary string literals here. We still
    track quoted strings/escapes so parentheses inside a fallback message do not
    terminate the scan early.
    """
    i = start + len(CALL)
    depth = 1
    quote: str | None = None
    escaped = False
    while i < len(text):
        ch = text[i]
        if quote is not None:
            if quote != "`" and escaped:
                escaped = False
            elif quote != "`" and ch == "\\":
                escaped = True
            elif ch == quote:
                quote = None
        else:
            if ch in ('"', "'", "`"):
                quote = ch
            elif ch == "(":
                depth += 1
            elif ch == ")":
                depth -= 1
                if depth == 0:
                    return text[start : i + 1]
        i += 1
    return text[start:]


for path in Path("internal").rglob("*.go"):
    if path.name.endswith("_test.go"):
        continue
    text = path.read_text(encoding="utf-8", errors="ignore")
    offset = 0
    while True:
        idx = text.find(CALL, offset)
        if idx < 0:
            break
        call = extract_call(text, idx)
        if ".Error()" in call:
            line = text.count("\n", 0, idx) + 1
            problems.append(
                f"{path}:{line}: FailUpstream fallback must not include raw err.Error(); "
                "the full cause is retained in request error context"
            )
        offset = idx + len(CALL)

if problems:
    raise SystemExit(
        "error-response boundary admission failed:\n" + "\n".join(f"- {p}" for p in problems)
    )

print("error-response boundary invariant PASS")
