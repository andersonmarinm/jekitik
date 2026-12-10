#!/usr/bin/env python3
"""Emit official Stable/Beta release metadata only after independently verifying GHCR.
Never mutates the registry or repository. Publish output to main/deploy/updates/<channel>.json
after reviewing the CI and explicitly approving promotion.
"""
import argparse, datetime, hashlib, json, re, urllib.request
p=argparse.ArgumentParser()
p.add_argument("--channel", choices=["stable","beta"], required=True)
p.add_argument("--display-version",default="V1.0 Beta3")
p.add_argument("--revision",type=int,required=True)
p.add_argument("--commit",required=True)
p.add_argument("--published",required=True)
p.add_argument("--note",action="append",default=[])
p.add_argument("--immutable-only",action="store_true",help="Verify both R24 immutable tags before moving beta; emit digest only")
p.add_argument("--expected-previous-beta",help="Require the pre-promotion channel digest when verifying immutable tags")
a=p.parse_args()
if a.revision!=24 or a.channel!="beta" or a.display_version!="V1.0 Beta3" or not re.fullmatch("[a-f0-9]{40}",a.commit):
    p.error("invalid revision or commit")
datetime.datetime.fromisoformat(a.published.replace("Z","+00:00"))
if len(a.note)>20 or any(len(n.encode())>500 for n in a.note):
    p.error("notes exceed limits")
repo="andersonmarinm/jekitik"
tag=f"1.0.0-beta.2-v4.6-r{a.revision}"
with urllib.request.urlopen("https://ghcr.io/token?service=ghcr.io&scope=repository:"+repo+":pull",timeout=10) as r:
    token=json.load(r)["token"]
def fetch(path):
    q=urllib.request.Request("https://ghcr.io/v2/"+repo+"/"+path,headers={"Authorization":"Bearer "+token,"Accept":"application/vnd.oci.image.index.v1+json,application/vnd.oci.image.manifest.v1+json,application/vnd.docker.distribution.manifest.list.v2+json"})
    with urllib.request.urlopen(q,timeout=10) as r:
        raw=r.read(1048577)
    if len(raw)>1048576:raise ValueError("OCI response too large")
    return "sha256:"+hashlib.sha256(raw).hexdigest(),json.loads(raw)
digest,index=fetch("manifests/"+tag)
canonical=f"1.0.0-beta.3-v4.6-r{a.revision}"
if fetch("manifests/"+canonical)[0]!=digest:raise ValueError("Beta3 canonical and compatibility alias diverge")
if a.expected_previous_beta and (not a.immutable_only or not re.fullmatch(r"sha256:[a-f0-9]{64}",a.expected_previous_beta) or fetch("manifests/beta")[0]!=a.expected_previous_beta):
    raise ValueError("previous Beta channel diverged")
if not a.immutable_only and fetch("manifests/"+a.channel)[0]!=digest:raise ValueError("channel and immutable tag diverge")
arch=set()
for m in index["manifests"]:
    platform=m.get("platform",{})
    if platform.get("os")!="linux":continue
    actual,manifest=fetch("manifests/"+m["digest"])
    if actual!=m["digest"]:raise ValueError("platform digest mismatch")
    actual,cfg=fetch("blobs/"+manifest["config"]["digest"])
    if actual!=manifest["config"]["digest"]:raise ValueError("config digest mismatch")
    c=cfg["config"]
    if c["Labels"]["org.opencontainers.image.revision"]!=a.commit or c["Labels"]["org.opencontainers.image.version"]!=a.display_version or c["User"]!="65532:65532" or set(c["ExposedPorts"])!={"443/tcp","53/tcp","53/udp","80/tcp"}:
        raise ValueError("OCI invariants mismatch")
    arch.add(platform["architecture"])
if arch!={"arm64","amd64"}:raise ValueError("platform mismatch")
if a.immutable_only:
    print(digest)
    raise SystemExit(0)
print(json.dumps(dict(Version="V1.0 Beta2",Revision=a.revision,Series="4.6",Channel=a.channel,Tag=tag,Digest=digest,Commit=a.commit,Published=a.published,Notes=a.note),ensure_ascii=False,indent=2))
