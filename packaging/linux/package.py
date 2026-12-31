#!/usr/bin/env python3
"""Create a portable deterministic archive from the local build outputs."""
import hashlib, io, json, os, re, sys, tarfile, gzip, shutil, tempfile
from pathlib import Path
root=Path(__file__).resolve().parents[2]; out=Path(sys.argv[1]).resolve() if len(sys.argv)>1 else root/"build"
suffix=os.environ.get("SINTET_LINUX_RELEASE_SUFFIX","-alpha10")
if not re.fullmatch(r"-(?:alpha|test)[1-9][0-9]{0,8}",suffix):
 raise SystemExit("Invalid SINTET_LINUX_RELEASE_SUFFIX (expected -alphaN or -testN).")
base=(root/"VERSION").read_text().strip()
if not re.fullmatch(r"(?:0|[1-9][0-9]{0,8})(?:\.(?:0|[1-9][0-9]{0,8})){2}",base):
 raise SystemExit("Invalid base VERSION.")
version=base+suffix
package="Sintet-"+version+"-linux-x86_64.tar.gz"
src={n:out/n for n in ("sintet","libsintet-glfw.so","sintet-overlay-preview")}
src.update({"linux.md":root/"docs"/"linux.md","Sintet.png":root/"installer"/"resources"/"Sintet.png","manage.py":root/"packaging"/"linux"/"manage.py"})
payload={n:p.read_bytes() for n,p in src.items()}
receipt=out/".sintet-linux-build-receipt.json"
if suffix!="-alpha10" or receipt.exists():
 try:
  data=json.loads(receipt.read_text(encoding="ascii"))
  expected={"suffix":suffix,"sha256":hashlib.sha256(payload["sintet"]).hexdigest()}
  if data!=expected: raise ValueError("mismatched suffix or binary SHA256")
 except (OSError,UnicodeError,ValueError) as e:
  raise SystemExit("Linux build receipt missing or mismatched: "+str(e))
payload["PACKAGE_VERSION"]=(version+"\n").encode("ascii")
payload["SHA256SUMS"]="".join(hashlib.sha256(b).hexdigest()+"  "+n+"\n" for n,b in sorted(payload.items())).encode("ascii")
out.mkdir(parents=True,exist_ok=True)
fd,f=tempfile.mkstemp(dir=out,prefix=".package-")
try:
 with os.fdopen(fd,"wb") as raw, gzip.GzipFile(fileobj=raw,filename="",mode="wb",mtime=0) as g, tarfile.open(fileobj=g,mode="w") as ar:
  for n,b in sorted(payload.items()):
   t=tarfile.TarInfo(n);t.size=len(b);t.mode=0o755 if n in ("sintet","sintet-overlay-preview","manage.py") else 0o644;t.mtime=0;t.uid=t.gid=0;ar.addfile(t,io.BytesIO(b))
 os.replace(f,out/package)
finally: Path(f).unlink(missing_ok=True)
digest=hashlib.sha256((out/package).read_bytes()).hexdigest()
(out/(package+".sha256")).write_bytes((digest+"  "+package+"\n").encode("ascii"))
print(digest,package)
