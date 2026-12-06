#!/usr/bin/env python3
"""Validate foundation/application identity without skipping security or migration checks."""
import importlib.util
import json
from pathlib import Path
import sys
ROOT=Path(__file__).resolve().parents[1]
spec=importlib.util.spec_from_file_location('starter_app',ROOT/'scripts/starter-app.py')
app=importlib.util.module_from_spec(spec);spec.loader.exec_module(app)
def context(repo=ROOT):
    head=app.text(repo,'rev-parse','HEAD')
    inventory=app.tree(repo,head) # rejects every sequence collision in either mode
    if not (repo/app.LOCK).exists():
        app.compatibility(repo,head)
        return {'mode':'foundation','foundationCommit':head,'migrationCount':len(inventory)}
    metadata=app.read_lock(repo)
    for path,digest in metadata['coreMigrations'].items():
        if inventory.get(path)!=digest: raise app.Invalid('application modified foundation migration: '+path)
    return {'mode':'application','foundationCommit':metadata['baseCommit'],'applicationCommit':head,'migrationCount':len(inventory)}
if __name__=='__main__':
    try: print(json.dumps(context()))
    except app.Invalid as error: print(str(error),file=sys.stderr);sys.exit(1)
