#!/usr/bin/env python3
"""Offline tests of the Beta3 registry verifier; no registry requests or writes."""
import contextlib
import hashlib
import io
import json
from pathlib import Path
import runpy
import sys
import unittest
from unittest.mock import patch

SCRIPT = str(Path(__file__).with_name("verify-beta3-channel.py"))
COMMIT = "b" * 40
def encoded(value):
    return json.dumps(value, separators=(",", ":")).encode()
def digest(value):
    return "sha256:" + hashlib.sha256(value).hexdigest()

class Beta3ManifestTest(unittest.TestCase):
    def registry(self, *, wrong_label=False, wrong_alias=False, wrong_channel=False, missing_arm=False):
        blobs = {}
        platforms = []
        for arch in (["amd64"] if missing_arm else ["amd64", "arm64"]):
            config = encoded({"architecture": arch, "config": {"Labels": {
                "org.opencontainers.image.revision": COMMIT,
                "org.opencontainers.image.version": "V1.0 Beta2.1" if wrong_label else "V1.0 Beta3"},
                "User":"65532:65532","ExposedPorts": {p:{} for p in ("443/tcp","53/tcp","53/udp","80/tcp")}}})
            config_hash=digest(config)
            manifest=encoded({"config":{"digest":config_hash}})
            manifest_hash=digest(manifest)
            blobs["blobs/"+config_hash]=config
            blobs["manifests/"+manifest_hash]=manifest
            platforms.append({"platform":{"os":"linux","architecture":arch},"digest":manifest_hash})
        index=encoded({"manifests":platforms})
        blobs["manifests/1.0.0-beta.2-v4.6-r24"]=index
        blobs["manifests/1.0.0-beta.3-v4.6-r24"]=encoded({}) if wrong_alias else index
        blobs["manifests/beta"]=encoded({}) if wrong_channel else index
        return blobs, digest(index)

    def execute(self, blobs, extra=()):
        def fetch(req, timeout):
            url=req if isinstance(req,str) else req.full_url
            if url.startswith("https://ghcr.io/token?"):
                return io.BytesIO(encoded({"token":"public-fixture"}))
            prefix="https://ghcr.io/v2/andersonmarinm/jekitik/"
            self.assertTrue(url.startswith(prefix))
            return io.BytesIO(blobs[url.removeprefix(prefix)])
        out=io.StringIO()
        args=[SCRIPT,"--channel","beta","--revision","24","--commit",COMMIT,
              "--published","2026-12-10T00:00:00Z","--note","Beta3 R24",*extra]
        with patch.object(sys,"argv",args), patch("urllib.request.urlopen",fetch), contextlib.redirect_stdout(out):
            try:
                runpy.run_path(SCRIPT,run_name="__main__")
            except SystemExit as e:
                if e.code!=0:raise
        if "--immutable-only" in extra:return out.getvalue().strip()
        return json.loads(out.getvalue())

    def test_legacy_wire_schema(self):
        blobs,expected=self.registry()
        result=self.execute(blobs)
        self.assertEqual(set(result),{"Version","Revision","Series","Channel","Tag","Digest","Commit","Published","Notes"})
        self.assertEqual(result["Version"],"V1.0 Beta2")
        self.assertEqual(result["Revision"],24)
        self.assertEqual(result["Tag"],"1.0.0-beta.2-v4.6-r24")
        self.assertEqual(result["Digest"],expected)

    def test_pre_promotion(self):
        blobs,expected=self.registry(wrong_channel=True)
        previous=digest(blobs["manifests/beta"])
        self.assertEqual(self.execute(blobs,("--immutable-only","--expected-previous-beta",previous)),expected)
        with self.assertRaises(ValueError):self.execute(blobs,("--immutable-only","--expected-previous-beta",expected))

    def test_fail_closed(self):
        for fault in ("wrong_label","wrong_alias","wrong_channel","missing_arm"):
            with self.subTest(fault=fault):
                blobs,_=self.registry(**{fault:True})
                with self.assertRaises(ValueError):self.execute(blobs)

if __name__=="__main__":unittest.main()
