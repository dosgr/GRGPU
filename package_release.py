# SPDX-License-Identifier: AGPL-3.0-only
"""Run from a clean Git checkout of the publication commit, after both build scripts."""
import hashlib
from pathlib import Path
import shutil
import subprocess as sp
import sys
import tarfile
import zipfile
from release_check import verify

base = '9851dfbb0ab0cf15374b1ca6525f0fe23a709549'
tested = 'a9f9391b4b232f5dc5ef58fb638c3b3fd72b4a9b'
prefix = 'GRGPU-0.1.0-alpha.5b'
out = Path(sys.argv[1]).resolve()
out.mkdir(parents=True,exist_ok=False)
def git(*args):
    return sp.check_output(['git',*args])
assert not git('status','--porcelain','--untracked-files=no')
git('merge-base','--is-ancestor',tested,'HEAD')
assert not git('diff',tested,'HEAD','--','*.go','go.mod','go.sum','ui','infra','cmd','tests','vendor','packaging')
verify()
common = 'LICENSE LICENSE-DOCS GO-LICENSE.txt THIRD-PARTY-NOTICES.txt SBOM.cdx.json Station.cdx.json BINARY-SHA256.txt PRETEST.txt PRETEST.el.txt RELEASE.md'.split()
for key in 'README INSTALL CHANGELOG MANUAL SECURITY TROUBLESHOOTING BENCHMARKS DIRECT_SHARING KNOWN_LIMITATIONS ROADMAP BUILD'.split():
    common.extend([key+'.md',key+'.el.md'])
for f in [*map(Path,common), *Path('dist/stations').glob('GRGPU-*')]:
    shutil.copy2(f,out/f.name)
files = sorted(set(map(Path,common)) | set(Path('.').glob('*.md')) | {p for k in ('examples','docs') for p in Path(k).rglob('*') if p.is_file()})
targets = dict(zip('windows-amd64 windows-arm64 linux-amd64 linux-arm64 darwin-amd64 darwin-arm64'.split(),
                   'Windows-x64-Portable Windows-ARM64-Portable Linux-x64 Linux-ARM64 macOS-Intel macOS-Apple-Silicon'.split()))
for target,name in targets.items():
    win=target.startswith('windows')
    entries={p.as_posix():p for p in files}
    for path in [Path('dist')/target,Path('packaging')/('windows' if win else 'unix')]:
        for f in path.iterdir():
            entries[f.name]=f
    if target=='windows-amd64' and len(sys.argv)>2:
        tested_exe=Path(sys.argv[2])
        assert entries['grgpu.exe'].read_bytes()==tested_exe.read_bytes()
        entries['grgpu.exe']=tested_exe
    if target.startswith('darwin'):
        entries['START.command']=entries['start.sh']
    if win:
        with zipfile.ZipFile(out/(prefix+'-'+name+'.zip'),'w',zipfile.ZIP_DEFLATED) as z:
            for n,f in entries.items():
                z.write(f,'GRGPU/'+n)
    else:
        with tarfile.open(out/(prefix+'-'+name+'.tar.gz'),'w:gz',compresslevel=5) as t:
            for n,f in entries.items():
                i=t.gettarinfo(str(f),'GRGPU/'+n)
                i.mode=0o755 if n=='grgpu' or n.endswith(('.command','.sh')) else 0o644
                i.uid=i.gid=0
                i.uname=i.gname=''
                with f.open('rb') as r:
                    t.addfile(i,r)
git('archive','--format=zip','--prefix=GRGPU/','-o',str(out/(prefix+'-Source.zip')),'HEAD')
(out/(prefix+'.patch')).write_bytes(git('diff','--binary',base,'HEAD'))
git('bundle','create',str(out/(prefix+'.bundle')),'HEAD','refs/tags/v0.1.0-alpha.5b','refs/tags/v0.1.0-alpha.4')
(out/'SHA256SUMS.txt').write_text(''.join(hashlib.sha256(f.read_bytes()).hexdigest()+'  '+f.name+'\n' for f in sorted(out.iterdir()) if f.name!='SHA256SUMS.txt'))
