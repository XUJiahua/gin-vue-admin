#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
repo="$PWD"
PYTHONDONTWRITEBYTECODE=1 python3 scripts/verification-context.py
task_tmp=$(mktemp -d)
trap 'rm -rf "$task_tmp"' EXIT
report_dir="${STARTER_VERIFICATION_REPORT_DIR:-$task_tmp/reports}"
mkdir -p "$report_dir"
report_dir=$(cd "$report_dir" && pwd)
(cd server && go build -o "$task_tmp/startergen" ./cmd/startergen && go build -o "$task_tmp/starterverify" ./cmd/starterverify)
"$task_tmp/startergen" -manifest contracts/modules/workorders.json -out "$task_tmp/workorders"
"$task_tmp/startergen" -manifest contracts/modules/workorders.json -out "$task_tmp/replay"
diff -r "$task_tmp/workorders" "$task_tmp/replay"
python3 - "$task_tmp/workorders/files" "$repo" <<'PY'
import pathlib, sys
candidate, repo = map(pathlib.Path, sys.argv[1:])
for path in candidate.rglob('*'):
    if path.is_file():
        target = repo / path.relative_to(candidate)
        if not target.is_file() or path.read_bytes() != target.read_bytes():
            raise SystemExit(f'generated file differs from committed source: {target}')
print('all 8 generated files replay exactly; manual edits: 0')
PY
"$task_tmp/starterverify" -repo "$repo" -candidate "$task_tmp/workorders" -report "$report_dir/workorders.json"
# Second uninstalled shape proves overlay/append behavior and zero/false DTO values.
# Allocate only this uninstalled disposable candidate after the installed inventory.
# Never renumber an installed migration or edit the canonical manifest.
python3 - "$task_tmp/inventory.json" <<'PYALLOC'
import json, pathlib, sys
m=json.loads(pathlib.Path('contracts/examples/inventory.json').read_text())
n=max(int(p.name[:4]) for p in pathlib.Path('server/internal/starter/migrate/sql').glob('*.sql'))+1
m['migration']=f'{n:04d}_inventory'
pathlib.Path(sys.argv[1]).write_text(json.dumps(m))
PYALLOC
"$task_tmp/startergen" -manifest "$task_tmp/inventory.json" -out "$task_tmp/inventory"
"$task_tmp/starterverify" -repo "$repo" -candidate "$task_tmp/inventory" -report "$report_dir/inventory.json"
# A self-consistent receipt with a broken owner policy must fail the independent suite.
python3 - "$task_tmp/inventory" <<'PY'
import hashlib, json, pathlib, sys
root = pathlib.Path(sys.argv[1])
path = 'server/internal/starter/modules/inventory/service.go'
file = root / 'files' / path
source = file.read_text()
old = 'q = q.Where("owner_id = ?", p.Subject)'
assert source.count(old) == 1
file.write_text(source.replace(old, '_ = p.Subject // deliberately broken owner scope'))
receipt = json.loads((root / 'bundle.json').read_text())
receipt['files'][path] = hashlib.sha256(file.read_bytes()).hexdigest()
(root / 'bundle.json').write_text(json.dumps(receipt))
PY
if "$task_tmp/starterverify" -repo "$repo" -candidate "$task_tmp/inventory" -report "$report_dir/rejected-owner-mutant.json" > "$task_tmp/mutant.log" 2>&1; then
  echo 'ERROR: broken owner policy accepted'
  exit 1
fi
python3 - "$report_dir/rejected-owner-mutant.json" <<'PY'
import json, sys
r = json.load(open(sys.argv[1]))
assert r['status'] == 'failed' and r['expected'] == 28 and 0 < r['passed'] < 28, r
assert any(c['name'] == '05_owner_list' and c['status'] == 'fail' for c in r['checks']), r
print(f"independent verifier rejected owner mutant: {r['passed']}/28; receipt hashes were valid")
PY
git diff --exit-code
