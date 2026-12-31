#!/usr/bin/env python3
"""Offline per-user release manager. No network, sudo, or Minecraft data changes."""
import argparse, fcntl, hashlib, os, re, shutil, stat, sys, tempfile
from pathlib import Path

FILES = {"sintet", "libsintet-glfw.so", "sintet-overlay-preview", "Sintet.png", "linux.md", "manage.py", "PACKAGE_VERSION"}
EXE = {"sintet", "sintet-overlay-preview", "manage.py"}
MARK = "Sintet user release store v1\n"
HEADER = "# Managed by Sintet Alpha\n"
HERE = Path(__file__).resolve().parent
def sha(p):
    h=hashlib.sha256()
    with p.open("rb") as f:
        for b in iter(lambda:f.read(1<<20),b""): h.update(b)
    return h.hexdigest()
def check(src):
    m=src/"SHA256SUMS"
    if m.is_symlink() or not m.is_file() or m.stat().st_size>8192: raise ValueError("invalid SHA256SUMS")
    items={}
    for line in m.read_text(encoding="ascii").splitlines():
        r=re.fullmatch(r"([a-f0-9]{64})  ([a-zA-Z0-9_.-]+)",line)
        if not r or r[2] in items: raise ValueError("invalid package manifest")
        items[r[2]]=r[1]
    if items.keys()!=FILES: raise ValueError("unexpected manifest contents")
    for n,digest in items.items():
        p=src/n
        if p.is_symlink() or not p.is_file() or sha(p)!=digest: raise ValueError("integrity check failed: "+n)
    v=(src/"PACKAGE_VERSION").read_text(encoding="ascii").strip()
    if not re.fullmatch(r"(?:0|[1-9][0-9]{0,8})\.(?:0|[1-9][0-9]{0,8})\.(?:0|[1-9][0-9]{0,8})-(?:alpha|test)[1-9][0-9]{0,8}",v): raise ValueError("invalid release label")
    return v+"-"+sha(m)[:12]
def private_dir(path):
    st=path.lstat()
    if not stat.S_ISDIR(st.st_mode) or st.st_uid!=os.geteuid() or st.st_mode&0o022:
        raise ValueError("unmanaged directory: "+str(path))
    return st
def create_owner(root):
    fd,path=tempfile.mkstemp(prefix=".owner-",dir=root)
    try:
        with os.fdopen(fd,"wb") as out:
            os.fchmod(out.fileno(),0o600)
            out.write(MARK.encode("ascii")); out.flush(); os.fsync(out.fileno())
        # Publish a complete private marker without replacing an existing entry.
        os.link(path,root/"owner",follow_symlinks=False)
    finally: Path(path).unlink(missing_ok=True)
def store(root,create=False):
    if root.is_symlink(): raise ValueError("unmanaged symlink: "+str(root))
    created=False
    if not root.exists():
        if not create: raise ValueError("not installed")
        root.mkdir(mode=0o700,parents=True); created=True
    root_stat=private_dir(root)
    if created: create_owner(root)
    owner=root/"owner"
    fd=os.open(owner,os.O_RDONLY|os.O_NOFOLLOW|os.O_NONBLOCK|os.O_CLOEXEC)
    try:
        fcntl.flock(fd,fcntl.LOCK_EX|fcntl.LOCK_NB)
        st=os.fstat(fd)
        expected=MARK.encode("ascii")
        if not stat.S_ISREG(st.st_mode) or st.st_uid!=os.geteuid() or st.st_nlink!=1 or st.st_size!=len(expected) or os.read(fd,len(expected)+1)!=expected:
            raise ValueError("unmanaged owner marker")
        releases=root/"releases"
        if releases.is_symlink(): raise ValueError("invalid store")
        if st.st_mode&0o022:
            # Only repair the old Ubuntu umask 0002 marker inside a verified private store.
            if stat.S_IMODE(st.st_mode)!=0o664 or stat.S_IMODE(root_stat.st_mode)!=0o700 or not releases.exists() or stat.S_IMODE(private_dir(releases).st_mode)!=0o700:
                raise ValueError("unsafe owner marker permissions")
            cur=ptr(root,"current")
            if not cur or stat.S_IMODE(private_dir(root/cur).st_mode)!=0o700 or "releases/"+check(root/cur)!=cur:
                raise ValueError("invalid legacy release store")
            os.fchmod(fd,0o600)
        releases.mkdir(mode=0o700,exist_ok=True)
        private_dir(releases)
        return fd
    except BaseException:
        os.close(fd)
        raise
def ptr(root,name):
    p=root/name
    if not p.is_symlink():
        if p.exists(): raise ValueError("invalid release pointer")
        return None
    raw=os.readlink(p)
    if not re.fullmatch(r"releases/[0-9]+\.[0-9]+\.[0-9]+-(?:alpha|test)[0-9]+-[a-f0-9]{12}",raw) or (root/raw).is_symlink() or not (root/raw).is_dir(): raise ValueError("invalid release pointer")
    return raw
def switch(root,name,target):
    t=root/("."+name+"-"+str(os.getpid())); t.symlink_to(target)
    try: os.replace(t,root/name)
    finally: t.unlink(missing_ok=True)
def desk_check(p):
    if p.is_symlink() or (p.exists() and (not p.is_file() or not p.read_text().startswith(HEADER))): raise ValueError("unmanaged desktop shortcut")
def register(root,p):
    desk_check(p); p.parent.mkdir(parents=True,exist_ok=True)
    s=str(root/"current"/"sintet")
    if any(ord(c)<32 for c in s): raise ValueError("invalid path")
    s=s.replace("\\","\\\\").replace('"','\\"').replace("$","\\$").replace(chr(96),"\\"+chr(96)).replace("%","%%").replace("\\","\\\\")
    icon=str(root/"current"/"Sintet.png").replace("\\","\\\\")
    text=HEADER+"[Desktop Entry]\nVersion=1.0\nType=Application\nName=Sintet Alpha\nComment=Minecraft launcher for Linux\nExec=\""+s+"\"\nIcon="+icon+"\nTerminal=false\nCategories=Game;\nStartupNotify=true\n"
    fd,f=tempfile.mkstemp(prefix=".sintet-",dir=p.parent)
    try:
        with os.fdopen(fd,"w",encoding="utf-8") as out: out.write(text)
        os.chmod(f,0o644); os.replace(f,p)
    finally: Path(f).unlink(missing_ok=True)
def release_parts(pointer):
    m=re.fullmatch(r"releases/([0-9]+)\.([0-9]+)\.([0-9]+)-(alpha|test)([0-9]+)-[a-f0-9]{12}",pointer)
    if not m: raise ValueError("invalid release identity")
    return m[4], tuple(int(m[i]) for i in (1,2,3,5))
def install(root,p):
    ident=check(HERE); desk_check(p)
    old=ptr(root,"current"); ptr(root,"previous"); rel="releases/"+ident; dest=root/rel
    if old:
        old_channel,old_version=release_parts(old); new_channel,new_version=release_parts(rel)
        if old_channel!=new_channel and (old_version if old_channel=="alpha" else new_version)<(1,1,28,11):
            raise ValueError("first install the channel-aware official Alpha")
    if dest.is_symlink(): raise ValueError("invalid release location")
    if dest.exists():
        if check(dest)!=ident: raise ValueError("stored release altered")
    else:
        t=Path(tempfile.mkdtemp(prefix=".stage-",dir=root/"releases"))
        try:
            for n in FILES|{"SHA256SUMS"}:
                shutil.copyfile(HERE/n,t/n); (t/n).chmod(0o755 if n in EXE else 0o644)
            if check(t)!=ident: raise ValueError("staging integrity failure")
            t.rename(dest)
        finally:
            if t.exists(): shutil.rmtree(t)
    register(root,p)
    if old and old!=rel: switch(root,"previous",old)
    switch(root,"current",rel)
    print("Installed:",ident,"\nApplications > Sintet Alpha")
def rollback(root,p):
    desk_check(p); cur,old=ptr(root,"current"),ptr(root,"previous")
    if not cur or not old or cur==old or release_parts(cur)[0]!=release_parts(old)[0]: raise ValueError("no previous same-channel installed release")
    if "releases/"+check(root/old)!=old: raise ValueError("previous release altered")
    register(root,p); switch(root,"current",old); switch(root,"previous",cur)
    print("Active:",old)
def remove(root,p):
    desk_check(p)
    for k in ("current","previous"): ptr(root,k)
    for d in (root/"releases").iterdir():
        if d.is_symlink() or not d.is_dir() or set(x.name for x in d.iterdir())!=FILES|{"SHA256SUMS"} or check(d)!=d.name: raise ValueError("modified release; remove manually: "+str(d))
    if set(x.name for x in root.iterdir())-{"owner","releases","current","previous"}: raise ValueError("unmanaged files in release store")
    if p.exists(): p.unlink()
    for k in ("current","previous"): (root/k).unlink(missing_ok=True)
    for d in (root/"releases").iterdir():
        for n in FILES|{"SHA256SUMS"}: (d/n).unlink()
        d.rmdir()
    (root/"releases").rmdir(); (root/"owner").unlink(); root.rmdir()
    print("Removed application. Games and preferences were not touched.")
def main():
    ap=argparse.ArgumentParser(description=__doc__); ap.add_argument("action",choices=["verify","install","rollback","uninstall"])
    a=ap.parse_args().action; x=os.environ.get("XDG_DATA_HOME",""); data=Path(x) if x and Path(x).is_absolute() else Path.home()/".local/share"
    if a=="verify": print("Verified:",check(HERE)); return
    root=data/"sintet-launcher-alpha"; desk=data/"applications"/"sintet-alpha.desktop"
    fd=store(root,a=="install")
    try:
        {"install":install,"rollback":rollback,"uninstall":remove}[a](root,desk)
    finally:
        os.close(fd)
if __name__=="__main__":
    try: main()
    except (OSError,ValueError,UnicodeError) as e: sys.exit("Sintet: "+str(e))
