#!/usr/bin/env python3
"""Download the official alpha.6d release assets and verify published SHA256 values."""
from __future__ import annotations

import hashlib
import sys
import urllib.request
from pathlib import Path

BASE = "https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.6d"
EXPECTED = {
    "BINARY-SHA256.txt": "f1789354e03a236a24c0df8b13a65b7da47f0ad97cfb62a1c9e90b38077f5fac",
    "CHANGELOG-6d.md": "3af6497a4a9adfdd0e2204b7162dd3a9504ca6f625de11eaefc69c7a57871530",
    "CHECK-PAIR.html": "fefb64e26a8b8b4f22458d9b1f5afbd2b572a8ac0f2475a81ac3d630500b76f2",
    "GRGPU-alpha6d-Documentation.zip": "205a8fba9e17e6a350113181d2ed6abb26d60e041f5a0f1445212a725c1b25ab",
    "GRGPU-alpha6d-Field-Verification.md": "40db98f3d2a50655e988cee958de2e737588a76fdc8b137ccce8755846e753ea",
    "GRGPU-alpha6d-Lab.md": "290b3cf6aec99722622e140b8247e3c501f5b02aded82795628f1d5cb34deacd",
    "GRGPU-alpha6d-Linux-AMD64.tar.gz": "bc1a7c9280226e74556ae08b48dd94ea9567c173e47d4bbefb1427d6eb927167",
    "GRGPU-alpha6d-Pseudonymized-Evidence.zip": "2aa641ea216f3e2010fe35b2424c381d6680a124f3897e94088a44c0c8642a14",
    "GRGPU-alpha6d-Source.zip": "0548336089a84230c0361a919479edb71d7aaad16aaffa9ffd6f26bf5154ada7",
    "GRGPU-alpha6d-Windows-AMD64.zip": "20e46ec2c4ef4ffe9e59656fa75bc42467a50b3f9bab9ac7d6df2aae0c730970",
    "Release-Notes.md": "c204e0d31b4bec4d90bb175c18c4b2ef0ec80856cd81bc9925ce6e8c63aa4c88",
    "SHA256SUMS": "b10f8db36ff814387945ccc5817fa1cb841d481885a9e87d1fc62fe7d83548b9",
}
INNER = {
    "linux-grgpu": "cd91164302f8a282361ef28b2658ef23fb2fab3c8ef21e43d221b0afff023619",
    "linux-station": "8b1d2a239b2bd6f847735280316912a776d66d64fdde997a417a56027044c18f",
    "windows-station": "7f6296c8e48eb21db0de8b288096102fbe00d8bb7980a12f1ecc833561d4bdab",
    "windows-core": "2e7babd1a3522bcef82c578b16453a42a1f0cafd903834952a5db2a864ad269b",
}


def digest(path: Path) -> str:
    hasher = hashlib.sha256()
    with path.open("rb") as handle:
        for chunk in iter(lambda: handle.read(1024 * 1024), b""):
            hasher.update(chunk)
    return hasher.hexdigest()


def download(name: str, dest: Path) -> None:
    request = urllib.request.Request(
        f"{BASE}/{name}",
        headers={"User-Agent": "GRGPU-release-integrity/1.0"},
    )
    with urllib.request.urlopen(request, timeout=120) as response:
        dest.write_bytes(response.read())


def main() -> None:
    out = Path("release-assets")
    out.mkdir(exist_ok=True)
    for name, expected in EXPECTED.items():
        path = out / name
        download(name, path)
        got = digest(path)
        if got != expected:
            raise SystemExit(f"{name} SHA256 mismatch: {got}")
        print(f"{name}: OK")
    print(f"verified {len(EXPECTED)} official alpha.6d assets")
    print("inner binary hashes remain those published in BINARY-SHA256.txt")
    for label, value in INNER.items():
        print(label, value)


if __name__ == "__main__":
    sys.exit(main())
