#!/usr/bin/env python3
"""Exercise the actual Linux OpenGL preview worker (requires graphical session or Xvfb).
Run: python3 tests/linux_preview_smoke.py build/sintet-overlay-preview [preview.png] [--width 1920]
No profile login, game launch or real voice/media service is used.
"""
import argparse
import os
import struct
import subprocess
import sys
import zlib

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("worker")
parser.add_argument("png",nargs="?")
parser.add_argument("--width", type=int, choices=(704,960,1280,1600,1920),default=704)
args = parser.parse_args()
W,H = args.width,args.width*9//16
base = "top,solid,#161619,#eeeeee,#dd935a,100,0,18,100,360,10,76,0,1"
alt = "right,solid,#164c31,#fff3ce,#d12f55,100,0,36,100,440,14,76,0,1"

def command(style, count):
    return ("S " + style + "\n" + "F\n" * count).encode("ascii")

env = {k: os.environ[k] for k in ("HOME","PATH","DISPLAY","XAUTHORITY","WAYLAND_DISPLAY",
       "XDG_RUNTIME_DIR","XDG_SESSION_TYPE","LC_ALL","LANG","LIBGL_ALWAYS_SOFTWARE") if k in os.environ}
env["SINTET_OVERLAY_APPEARANCE"] = base
env["SINTET_OVERLAY_LANGUAGE"] = "en"
env["SINTET_PREVIEW_WIDTH"] = str(W)
r = subprocess.run([args.worker], input=command(base,3)+f"E 0 {W*299//704} {H*154//396} 0\n".encode("ascii")+command(alt,3)+b"Q\n",
                   env=env, stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=30)
if r.returncode or not r.stdout.startswith(b"READY\n"):
    sys.exit(f"native helper start/read failed: {r.returncode} " + r.stderr[-1024:].decode(errors="replace"))
data = r.stdout[6:]
size = 4*W*H
if len(data) != 6*size: sys.exit(f"unexpected frame payload: {len(data)}")
a, b = data[size*2:size*3], data[-size:]
unique = len(set(zip(b[0::4], b[1::4], b[2::4])))
changed = sum(a[i:i+3] != b[i:i+3] for i in range(0,size,4))
if unique < 128 or changed < 1000: sys.exit(f"unusable frame: colors={unique} changed={changed}")
print(f"PASS: {W}x{H}, 6 RGBA frames; colors={unique}, changedPixels={changed}")
if args.png:
    def chunk(k,d):
        return struct.pack(">I",len(d))+k+d+struct.pack(">I",zlib.crc32(k+d)&0xffffffff)
    rows = b"".join(b"\0"+b[y*W*4:(y+1)*W*4] for y in range(H-1,-1,-1))
    with open(args.png,"wb") as out:
        out.write(b"\x89PNG\r\n\x1a\n"+chunk(b"IHDR",struct.pack(">IIBBBBB",W,H,8,6,0,0,0))+chunk(b"IDAT",zlib.compress(rows))+chunk(b"IEND",b""))

