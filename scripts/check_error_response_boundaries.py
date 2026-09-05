from __future__ import annotations

from pathlib import Path

FAIL_UPSTREAM_CALL = "response.FailUpstream("
APP_ERROR_CALLS = ("apperror.NewAppError(", "apperror.WrapAppError(")
SERVER_FAULT_CODES = (
    "apperror.ErrCodeDBError",
    "apperror.ErrCodeInternal",
    "apperror.ErrCodeUpstreamError",
    "apperror.ErrCodeUpstreamTimeout",
    "apperror.ErrCodeUpstreamEffectUnknown",
    "apperror.ErrCodeUpstreamPartialResult",
)
problems: list[str] = []


def extract_call(text: str, start: int, prefix: str) -> str:
    """Return one balanced Go call beginning at *start*.

    Track strings and escapes so multiline calls and parentheses inside literals
    cannot evade the admission check.
    """
    i = start + len(prefix)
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


def production_go_files():
    for path in Path(".").rglob("*.go"):
        if ".git" in path.parts or path.name.endswith("_test.go"):
            continue
        yield path


for path in production_go_files():
    text = path.read_text(encoding="utf-8", errors="ignore")

    offset = 0
    while True:
        idx = text.find(FAIL_UPSTREAM_CALL, offset)
        if idx < 0:
            break
        call = extract_call(text, idx, FAIL_UPSTREAM_CALL)
        if ".Error()" in call:
            line = text.count("\n", 0, idx) + 1
            problems.append(
                f"{path}:{line}: FailUpstream fallback must not include raw err.Error(); "
                "the full cause is retained in request error context"
            )
        offset = idx + len(FAIL_UPSTREAM_CALL)

    for prefix in APP_ERROR_CALLS:
        offset = 0
        while True:
            idx = text.find(prefix, offset)
            if idx < 0:
                break
            call = extract_call(text, idx, prefix)
            if any(code in call for code in SERVER_FAULT_CODES) and ".Error()" in call:
                line = text.count("\n", 0, idx) + 1
                problems.append(
                    f"{path}:{line}: server-fault AppError message must not derive from raw .Error(); "
                    "keep the cause separate and return a stable client message"
                )
            offset = idx + len(prefix)

if problems:
    raise SystemExit(
        "error-response boundary admission failed:\n" + "\n".join(f"- {p}" for p in problems)
    )

print("error-response boundary invariant PASS")
