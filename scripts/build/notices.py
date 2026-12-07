"""Collect bundled third-party notices from the locked dependencies in the Go module cache."""
from pathlib import Path
import os
import subprocess
root = Path(__file__).resolve().parents[2]
mods = {}
for platform, arch in (("linux","amd64"),("darwin","arm64"),("windows","386")):
    env = dict(os.environ, GOOS=platform, GOARCH=arch, CGO_ENABLED="1")
    data = subprocess.check_output(["go","list","-deps","-f",'{{with .Module}}{{.Path}}|{{.Version}}|{{.Dir}}{{end}}',"./cmd/viewer"],cwd=root,env=env,text=True)
    for line in data.splitlines():
        if line and line.split("|")[0] != "dicomviewer":
            module, version, path = line.split("|")
            mods[module+" "+version] = Path(path)
notices = []
missing = []
for mod, path in sorted(mods.items()):
    candidates = list(path.glob("LICENSE*")) + list(path.glob("COPYING*")) + list(path.glob("NOTICE*"))
    if mod.startswith("fyne.io/fyne/v2 "):
        candidates += list((path/"theme"/"font").glob("LICENSE*"))
    if "go-gl/glfw/" in mod:
        candidates += list((path/"glfw").glob("LICENSE*"))
    for file in sorted(set(candidates)):
        if file.is_file():
            notices.append(mod+" — "+str(file.relative_to(path))+"\n\n"+file.read_text(errors="replace").strip())
    if not candidates:
        missing.append(mod)
if missing:
    raise SystemExit("Missing notice files: " + ", ".join(missing))
go_root=Path(subprocess.check_output(["go","env","GOROOT"],text=True).strip())
notices.insert(0,"Go runtime\n\n"+(go_root/"LICENSE").read_text().strip())
from artifacts import atomic_text
atomic_text(root/"assets"/"THIRD_PARTY.txt", "\n\n"+"\n\n".join(notices)+"\n")
