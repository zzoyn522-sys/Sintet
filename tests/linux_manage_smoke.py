#!/usr/bin/env python3
"""Local-only install/rollback/tamper/legacy-marker smoke for Linux Alpha 10."""
import hashlib
import os
from pathlib import Path
import shutil
import stat
import subprocess
import sys
import tempfile

MANAGER = Path(__file__).resolve().parents[1] / "packaging/linux/manage.py"
FILES = ("sintet", "libsintet-glfw.so", "sintet-overlay-preview", "Sintet.png", "linux.md", "manage.py", "PACKAGE_VERSION")
MARK = b"Sintet user release store v1\n"

def fixture(root, version):
    target = root / version
    target.mkdir()
    for name in FILES:
        path = target / name
        if name == "manage.py":
            shutil.copyfile(MANAGER, path)
        elif name == "PACKAGE_VERSION":
            path.write_text(version + "\n", encoding="ascii")
        else:
            path.write_bytes(("fixture " + version + " " + name).encode("ascii"))
    (target / "SHA256SUMS").write_text("".join(
        hashlib.sha256((target / name).read_bytes()).hexdigest() + "  " + name + "\n"
        for name in sorted(FILES)), encoding="ascii")
    return target

def mode(path):
    return stat.S_IMODE(path.stat().st_mode)

with tempfile.TemporaryDirectory(prefix="sintet-manage-qa-") as temp:
    root = Path(temp)
    home = root / "home"
    home.mkdir()
    env = dict(os.environ, HOME=str(home), XDG_DATA_HOME=str(root / "data"))
    store = root / "data/sintet-launcher-alpha"

    def run(package, action, ok=True, override=None):
        p = subprocess.run([sys.executable, str(package / "manage.py"), action], env=override or env,
                           capture_output=True, text=True, timeout=20, umask=0o002)
        if (p.returncode == 0) != ok:
            raise AssertionError(f"{action} unexpected exit {p.returncode}: {p.stdout} {p.stderr}")
        return p

    old = fixture(root, "1.1.28-alpha9")
    new = fixture(root, "1.1.28-alpha10")
    run(old, "verify")
    run(old, "install")
    previous = os.readlink(store / "current")
    assert previous.startswith("releases/1.1.28-alpha9-")
    owner = store / "owner"
    assert mode(owner) == 0o600 and owner.read_bytes() == MARK
    assert mode(store) == 0o700 and mode(store / "releases") == 0o700
    assert mode(store / previous) == 0o700
    # Reproduce old install on Ubuntu (open(..., 0666) under umask 0002).
    owner.chmod(0o664)
    run(new, "verify")
    assert mode(owner) == 0o664, "verify must not modify managed installation"
    run(new, "install")
    assert mode(owner) == 0o600, "existing verified legacy marker not repaired"
    current = os.readlink(store / "current")
    assert current.startswith("releases/1.1.28-alpha10-")
    assert os.readlink(store / "previous") == previous
    assert (store / "current/PACKAGE_VERSION").read_text().strip() == "1.1.28-alpha10"
    for name in FILES + ("SHA256SUMS",):
        assert mode(store / current / name) & 0o022 == 0
    shortcut = root / "data/applications/sintet-alpha.desktop"
    assert str(store / "current/sintet") in shortcut.read_text()
    run(new, "rollback")
    assert os.readlink(store / "current") == previous
    assert os.readlink(store / "previous") == current
    run(new, "rollback")
    assert os.readlink(store / "current") == current
    (new / "sintet").write_bytes(b"tampered after packaging")
    run(new, "verify", ok=False)
    run(new, "install", ok=False)
    assert os.readlink(store / "current") == current
    assert (store / "current/PACKAGE_VERSION").read_text().strip() == "1.1.28-alpha10"

    # Legacy official binaries cannot interpret TEST previous pointers.
    alpha11 = fixture(root, "1.1.28-alpha11")
    test1 = fixture(root, "1.1.28-test1")
    test2 = fixture(root, "1.1.28-test2")
    run(test1, "verify")
    run(test1, "install", ok=False)
    assert os.readlink(store / "current") == current
    run(alpha11, "install")
    alpha11_ptr = os.readlink(store / "current")
    run(test1, "install")
    test1_ptr = os.readlink(store / "current")
    assert test1_ptr.startswith("releases/1.1.28-test1-")
    run(test1, "rollback", ok=False)
    assert os.readlink(store / "current") == test1_ptr
    run(test2, "install")
    run(test2, "rollback")
    assert os.readlink(store / "current") == test1_ptr
    run(old, "install", ok=False)
    assert os.readlink(store / "current") == test1_ptr
    run(alpha11, "install")
    assert os.readlink(store / "current") == alpha11_ptr
    run(alpha11, "rollback", ok=False)
    assert os.readlink(store / "current") == alpha11_ptr
    # Symlinks, hardlinks and malformed marker contents must never be chmod'ed.
    external = root / "marker-outside"
    external.write_bytes(MARK)
    external.chmod(0o664)
    for case in ("symlink", "hardlink", "wrong"):
        data = root / ("bad-" + case)
        bad_root = data / "sintet-launcher-alpha"
        bad_root.mkdir(parents=True, mode=0o700)
        (bad_root / "releases").mkdir(mode=0o700)
        marker = bad_root / "owner"
        if case == "symlink":
            marker.symlink_to(external)
        elif case == "hardlink":
            os.link(external, marker)
        else:
            marker.write_bytes(b"not a Sintet owner marker\n")
            marker.chmod(0o664)
        bad_env = dict(env, XDG_DATA_HOME=str(data))
        run(old, "install", ok=False, override=bad_env)
        assert not (bad_root / "current").exists()
        if case == "symlink":
            assert marker.is_symlink()
        elif case == "wrong":
            assert marker.read_bytes() != MARK and mode(marker) == 0o664
        assert external.read_bytes() == MARK and mode(external) == 0o664
        if case == "hardlink":
            marker.unlink()

    print("PASS: umask 0002 fresh marker, legacy 0664 repair, Alpha9 to Alpha10 install/rollback, tamper and malicious marker rejection")
