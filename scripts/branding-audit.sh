#!/usr/bin/env bash
# Scan tracked and new source files, excluding ignored build output.
set -eu
cd "$(dirname "$0")/.."
exec python3 - "$@" <<'PY'
import argparse
import re
import subprocess
from pathlib import Path

parser = argparse.ArgumentParser()
parser.add_argument('--limit', type=int, default=40)
parser.add_argument('--all', action='store_true')
parser.add_argument('--quiet', action='store_true')
args = parser.parse_args()
files = subprocess.check_output(['git', 'ls-files', '--cached', '--others', '--exclude-standard', '-z'])
notices = {'docs/parity/UPSTREAM-BASELINE.md', 'docs/parity/FEATURE-PARITY.json',
           'LICENSE', 'THIRD_PARTY_NOTICES.md', 'LICENSE-COMPLIANCE.md',
           'UPSTREAM-ATTRIBUTION.md', 'BRANDING-AUDIT.md', 'mcp-server/LICENSE',
           'scripts/branding-audit.sh'}
legacy = re.compile(r'weknora|hermonai/knowledge-one|wechatopenai/|维娜拉|Tencent/Knowledge One', re.I)
external = re.compile(r'weknora[ _-]?cloud|lyingbug/weknora', re.I)
errors = []
for name in files.decode().split('\0'):
    path = Path(name)
    if name in notices or name.startswith(('third_party/', 'licenses/')) or not path.is_file() or path.is_symlink():
        continue
    if legacy.search(external.sub('', name)):
        errors.append(name)
    data = path.read_bytes()
    if b'\0' in data:
        continue
    for number, line in enumerate(data.decode(errors='replace').splitlines(), 1):
        if not legacy.search(line):
            continue
        text = external.sub('', line)
        if name.startswith(('internal/models/', 'internal/infrastructure/docparser/weknoracloud',
                            'frontend/src/utils/weknoraCloud', 'frontend/src/components/modelEditorFlow')):
            text = text.replace('weknora.weixin.qq.com', '')
        if name == 'internal/envfile/alias.go':
            text = text.replace('WEKNORA_', '')
        if name.endswith(('ClawSkillLanding.vue', '07-claw-skill.md', '/datasource.ts')):
            text = re.sub('WEKNORA_(API_KEY|BASE_URL)', '', text)
        if name.endswith('/tenant_skill_source_test.go'):
            text = text.replace('Slug: "weknora"', '')
        if legacy.search(text):
            errors.append(f'{name}:{number}: {line[:160]}')
if not args.quiet:
    for error in errors if args.all else errors[:args.limit]:
        print(error)
    print(f'Unapproved branding references: {len(errors)}')
raise SystemExit(bool(errors))
PY
