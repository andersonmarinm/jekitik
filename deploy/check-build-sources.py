#!/usr/bin/env python3
"""Fail closed if a production Go file is missing from the OCI build context."""
from pathlib import Path
import fnmatch, shlex
root=Path(__file__).resolve().parents[1]
docker=(root/"Dockerfile").read_text()
patterns=[]
for line in docker.splitlines():
    if line.startswith("COPY ") and line.endswith(" ./") and not line.startswith("COPY --"):
        patterns += shlex.split(line)[1:-1]
required=sorted(p.name for p in root.glob("*.go") if not p.name.endswith("_test.go"))
missing=[p for p in required if not any(fnmatch.fnmatchcase(p,pat) for pat in patterns)]
if missing:
    raise SystemExit("Missing OCI Go sources: "+", ".join(missing))
if "COPY internal/accesscontrol internal/accesscontrol" not in docker or "COPY internal/ui/ui.go internal/ui/" not in docker:
    raise SystemExit("Missing internal sources")
manifest=(root/"deploy/apps/jekitik-v46-r24-test.yaml").read_text()
for item in ['descr: "Jekitik V1.0 Beta3 — inventário de rede"','[networkRouterIP]','[containerIP]','JEKITIK_CONFIG_KEY_FILE: /run/secrets/config-key','1.0.0-beta.3-v4.6-r24',"default-credentials: 'web setup'", 'expose: ["443", "53", "53/udp", "80"]', 'JEKITIK_DNS_BIND: "[containerIP]"']:
    if item not in manifest:
        raise SystemExit("Missing universal manifest invariant: "+item)
import re
if re.search(r"\b(?:\d{1,3}\.){3}\d{1,3}\b",manifest):
    raise SystemExit("Fixed IPv4 in universal manifest")
if manifest!=(root/"deploy/apps/jekitik-beta.yaml").read_text():
    raise SystemExit("Beta and immutable candidate YAML differ")
print(f"OCI: {len(required)} production Go sources included; universal YAML invariants OK")

