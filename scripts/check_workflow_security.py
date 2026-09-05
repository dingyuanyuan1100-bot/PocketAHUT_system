from pathlib import Path
import re

workflow_dir = Path('.github/workflows')
mutable = []
uses_pattern = re.compile(r'^\s*-?\s*uses:\s*([^\s#]+)@([^\s#]+)')
for path in sorted(workflow_dir.glob('*.y*ml')):
    for lineno, line in enumerate(path.read_text(encoding='utf-8').splitlines(), 1):
        match = uses_pattern.match(line)
        if not match:
            continue
        action, ref = match.groups()
        if action.startswith('./'):
            continue
        if not re.fullmatch(r'[0-9a-fA-F]{40}', ref):
            mutable.append(f'{path}:{lineno}: {action}@{ref}')

if mutable:
    raise SystemExit('Mutable third-party GitHub Action refs:\n' + '\n'.join(mutable))

print('workflow action pinning invariant PASS')
