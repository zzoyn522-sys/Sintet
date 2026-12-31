#!/usr/bin/env python3
"""Check that saved mini-player mode applies when the Linux preview starts."""
import argparse
import os
import select
import subprocess
import time

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("worker")
args = parser.parse_args()
W, H = 960, 540
SIZE = W * H * 4
BASE = "top,solid,#161619,#eeeeee,#dd935a,100,0,0,100,360,16,76,0,"

def read_exact(pipe, size, deadline=15):
    result = bytearray()
    end = time.monotonic() + deadline
    while len(result) < size:
        remaining = end - time.monotonic()
        if remaining <= 0 or not select.select([pipe], [], [], remaining)[0]:
            raise RuntimeError("native preview timed out")
        part = os.read(pipe.fileno(), min(size - len(result), 65536))
        if not part:
            raise RuntimeError("native preview returned a truncated frame")
        result += part
    return bytes(result)

def render(initial, transition=None):
    env = {k: os.environ[k] for k in ("HOME", "PATH", "DISPLAY", "XAUTHORITY", "WAYLAND_DISPLAY",
            "XDG_RUNTIME_DIR", "XDG_SESSION_TYPE", "LC_ALL", "LANG", "LIBGL_ALWAYS_SOFTWARE") if k in os.environ}
    env.update(SINTET_OVERLAY_APPEARANCE=BASE + str(initial),
               SINTET_OVERLAY_LANGUAGE="en", SINTET_PREVIEW_WIDTH=str(W))
    p = subprocess.Popen([args.worker], env=env, stdin=subprocess.PIPE,
                         stdout=subprocess.PIPE, stderr=subprocess.PIPE, bufsize=0)
    def send(line):
        p.stdin.write((line + "\n").encode("ascii"))
    def settled():
        frame = b""
        for _ in range(30):
            send("F")
            frame = read_exact(p.stdout, SIZE)
            time.sleep(.015)
        return frame
    try:
        if read_exact(p.stdout, 6) != b"READY\n":
            raise RuntimeError("native preview not ready")
        # The Go bridge sends the same appearance on startup.
        send("S " + BASE + str(initial))
        before = settled()
        if transition is not None:
            send("S " + BASE + str(transition))
            after = settled()
        else:
            after = before
        send("Q")
        if p.wait(timeout=10):
            raise RuntimeError("native preview exited with failure")
        return before, after
    finally:
        if p.poll() is None:
            p.kill()
            p.wait(timeout=10)

def changed(a, b):
    # Raw OpenGL coordinates, lower-right media card, away from dock.
    score = 0
    for y in range(12, 100):
        for x in range(W - 235, W - 12):
            k = 4 * (y * W + x)
            score += max(abs(a[k+i] - b[k+i]) for i in range(3)) > 24
    return score

visible, transitioned = render(1, 3)
initial_hidden, _ = render(3)
visible_delta = changed(visible, transitioned)
initial_delta = changed(initial_hidden, transitioned)
if visible_delta < 1000 or initial_delta > max(80, visible_delta // 15):
    raise SystemExit(f"FAIL: media hide transition={visible_delta}, fresh hidden mismatch={initial_delta}")
print(f"PASS: saved hidden mode matches runtime transition; changed={visible_delta}, mismatch={initial_delta}")
