# SPDX-License-Identifier: AGPL-3.0-only
"""Validate the alpha.6d release inputs. Run after build.sh and stations.sh."""
from pathlib import Path
import os, hashlib, json, re, subprocess

def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()

def verify():
    dest = Path("dist")
    modules = dict(re.findall(r"^# (\S+) (v\S+)", Path("vendor/modules.txt").read_text(), re.M))
    sums = set(Path("go.sum").read_text().splitlines())
    version = re.search(r'const version = "([^"]+)"', Path("main.go").read_text())[1]
    for name in ("SBOM.cdx.json", "Station.cdx.json"):
        bom = json.loads(Path(name).read_text())
        assert bom["metadata"]["component"]["version"] == version
        if name == "SBOM.cdx.json":
            parts = {p["name"]:p for p in bom["components"]}
            assert set(parts) == set(modules) | {"Go runtime", "qrcode-generator"}
            assert parts["qrcode-generator"]["hashes"][0]["content"] == digest(Path("ui/qr.js"))
            for mod, v in modules.items():
                entry = parts[mod]
                assert entry["version"] == v
                props = {p["name"]:p["value"] for p in entry.get("properties",[])}
                if props.get("go.sum","").startswith("h1:"):
                    assert f"{mod} {v} {props['go.sum']}" in sums
        else:
            assert bom["components"][0]["name"] == "Go standard library"
            names=set()
            targets=Path("stations.sh").read_text().split("for t in ")[1].split(";")[0].split()
            for target in targets:
                osname,arch=target.split("/")
                deps = subprocess.check_output(["go","list","-mod=vendor","-deps","-f","{{if .Module}}{{.Module.Path}}{{end}}","./cmd/station"],text=True,env=dict(os.environ,GOOS=osname,GOARCH=arch,CGO_ENABLED="0"))
                names.update(deps.split())
            names.remove("grgpu")
            assert names and names<=set(modules)
            bom["components"]=bom["components"][:1]+[parts[m] for m in sorted(names)]
        (dest/name).write_text(json.dumps(bom,ensure_ascii=False,indent=2)+"\n")
    bins = sorted([*dest.glob("*/grgpu"), *dest.glob("*/grgpu.exe"), *dest.glob("stations/GRGPU-Station-*")])
    assert len(bins) == 21
    if version == "0.1.0-alpha.6d":
        for line in Path("BINARY-SHA256.txt").read_text().splitlines():
            expected, path = line.split()
            binary = Path(path)
            if binary.name.startswith("grgpu-station"):
                binary = dest/"stations"/("GRGPU-Station-"+binary.parent.name+binary.suffix)
            if digest(binary) != expected:
                raise RuntimeError(f"release binary mismatch {binary}")
    if version == "0.1.0-alpha.5b":
        assert digest(dest/"windows-amd64/grgpu.exe") == "269a1a4b08e95a9a9880c33ead7fd9c9a661f9609fab2dd1e23ef896fca749fd"
    (dest/"BINARY-SHA256.txt").write_text("".join(f"{digest(p)}  {p.as_posix()}\n" for p in bins))

if __name__ == "__main__":
    verify()
