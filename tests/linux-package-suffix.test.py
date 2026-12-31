"""Offline package suffix/receipt QA: creates fake tiny build files, never a real release."""
import hashlib
import json
import os
from pathlib import Path
import subprocess
import sys
import tarfile
import tempfile
import unittest

ROOT=Path(__file__).resolve().parents[1]
PACKAGE=ROOT/"packaging"/"linux"/"package.py"
BASE=(ROOT/"VERSION").read_text().strip()

class PackageSuffixTests(unittest.TestCase):
 def setUp(self):
  self.tmp=tempfile.TemporaryDirectory(prefix="sintet-package-receipt-qa-")
  self.addCleanup(self.tmp.cleanup)
  self.out=Path(self.tmp.name)
  for name in ("sintet","libsintet-glfw.so","sintet-overlay-preview"):
   (self.out/name).write_bytes(("fixture-"+name).encode("ascii"))
 def pack(self,suffix=None,ok=True):
  env=os.environ.copy()
  env.pop("SINTET_LINUX_RELEASE_SUFFIX",None)
  if suffix is not None: env["SINTET_LINUX_RELEASE_SUFFIX"]=suffix
  p=subprocess.run([sys.executable,str(PACKAGE),str(self.out)],env=env,capture_output=True,text=True)
  self.assertEqual(p.returncode==0,ok,p.stdout+p.stderr)
  if ok:
   version=BASE+(suffix or "-alpha10")
   archive=self.out/("Sintet-"+version+"-linux-x86_64.tar.gz")
   with tarfile.open(archive,"r:gz") as t:
    self.assertEqual(set(t.getnames()),{"sintet","libsintet-glfw.so","sintet-overlay-preview","linux.md","Sintet.png","manage.py","PACKAGE_VERSION","SHA256SUMS"})
    self.assertEqual(t.extractfile("PACKAGE_VERSION").read().decode("ascii").strip(),version)
 def receipt(self,suffix,sha=None):
  if sha is None: sha=hashlib.sha256((self.out/"sintet").read_bytes()).hexdigest()
  (self.out/".sintet-linux-build-receipt.json").write_text(json.dumps({"suffix":suffix,"sha256":sha}),encoding="ascii")
 def test_default_backward_compatible(self):
  self.pack()
 def test_strict_suffix(self):
  for suffix in ("","test1","-test0","-test01","-alpha09","-test1 bad","-beta1","-test1000000000","-test1\n-alpha10"):
   with self.subTest(suffix=suffix): self.pack(suffix,ok=False)
 def test_test_receipt_and_hash(self):
  self.pack("-test1",ok=False)
  self.receipt("-alpha10")
  self.pack("-test1",ok=False)
  self.receipt("-test1","0"*64)
  self.pack("-test1",ok=False)
  self.receipt("-test1")
  self.pack("-test1")
  (self.out/"sintet").write_bytes(b"changed after receipt")
  self.pack("-test1",ok=False)
 def test_nondefault_alpha_requires_receipt(self):
  self.pack("-alpha11",ok=False)
  self.receipt("-alpha11")
  self.pack("-alpha11")
  self.pack(ok=False)

if __name__=="__main__": unittest.main()
