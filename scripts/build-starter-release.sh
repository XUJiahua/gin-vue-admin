#!/usr/bin/env bash
# Run pnpm install --frozen-lockfile separately. Build contains no runtime credentials or environment secrets.
set -euo pipefail
cd "$(dirname "$0")/.."
revision=$(git rev-parse HEAD)
export SOURCE_DATE_EPOCH=${SOURCE_DATE_EPOCH:-$(git show -s --format=%ct HEAD)}
export GOOS=linux GOARCH=amd64 CGO_ENABLED=0
out=${STARTER_RELEASE_DIR:-$PWD/starter-release}
# Both Go builds run from server/, so anchor relative output paths first.
case "$out" in /*) ;; *) out="$PWD/$out" ;; esac
mkdir -p "$out"
(cd web && VITE_STARTER_ENTRY=1 pnpm run build)
python3 - <<'PY'
from pathlib import Path
import shutil
source=Path('web/dist');target=Path('server/internal/starter/webui/assets')
for p in target.iterdir():
    if p.name=='README.txt':continue
    if p.is_dir():shutil.rmtree(p)
    else:p.unlink()
for p in source.iterdir():
    if p.is_dir():shutil.copytree(p,target/p.name)
    else:shutil.copy2(p,target/p.name)
PY
(cd server && go build -trimpath -buildvcs=false -ldflags="-s -w -buildid= -X main.revision=$revision" -o "$out/starterd" ./cmd/starterd)
(cd server && go build -trimpath -buildvcs=false -ldflags="-s -w -buildid=" -o "$out/starterctl" ./cmd/starterctl)
cp LICENSE "$out/LICENSE"
cp /etc/ssl/certs/ca-certificates.crt "$out/ca-certificates.crt"
cp deploy/starter/Dockerfile "$out/Dockerfile"
cp deploy/starter/runtime-grants.sql "$out/runtime-grants.sql"
cp docs/starter/production-delivery.md "$out/README.md"
REVISION="$revision" OUT="$out" python3 - <<'PY'
from pathlib import Path
import hashlib,json,os
out=Path(os.environ['OUT'])
manifest={'format':'starter-release/v1','revision':os.environ['REVISION'],'sourceDateEpoch':int(os.environ['SOURCE_DATE_EPOCH']),'target':'linux/amd64','files':{},'migrations':{}}
for p in sorted(out.iterdir()):
    if p.is_file() and p.name not in ('manifest.json','SHA256SUMS'):manifest['files'][p.name]=hashlib.sha256(p.read_bytes()).hexdigest()
for p in sorted(Path('server/internal/starter/migrate/sql').rglob('*.sql')):manifest['migrations'][str(p.relative_to('server/internal/starter/migrate/sql'))]=hashlib.sha256(p.read_bytes()).hexdigest()
(out/'manifest.json').write_text(json.dumps(manifest,indent=2)+'\n')
files=[p for p in sorted(out.iterdir()) if p.is_file() and p.name!='SHA256SUMS']
(out/'SHA256SUMS').write_text(''.join(hashlib.sha256(p.read_bytes()).hexdigest()+'  '+p.name+'\n' for p in files))
PY
# Deliberately leave dist and embedded outputs for container/HTTP checks.
(cd "$out" && sha256sum -c SHA256SUMS)
