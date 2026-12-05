"""Render disposable Keycloak fixtures; these credentials are never for deployment."""
import json
import pathlib
import sys

source = pathlib.Path(__file__).resolve().parents[1] / "server/internal/starter/e2e/keycloak"
realm = json.loads((source / "realm.json").read_text())
realm["clients"] = json.loads((source / "clients.json").read_text())
realm["users"] = json.loads((source / "users.json").read_text())
target = pathlib.Path(sys.argv[1])
target.mkdir(parents=True, exist_ok=True)
(target / "starter-test-realm.json").write_text(json.dumps(realm, indent=2) + "\n")
