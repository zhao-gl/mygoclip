"""Build the release packages: one zip per platform, in dist/.

    python3 tools/make-release.py 1.0.0

Windows gets a single .exe (GUI subsystem, no console). macOS gets a .app
bundle per architecture, since a bare binary has no icon and no way to be
double-clicked by someone who is not a terminal person.

Nothing here signs anything: the macOS bundles are unsigned, so Gatekeeper
needs a right-click -> Open the first time.
"""

import os
import shutil
import stat
import subprocess
import sys
import zipfile
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
DIST = ROOT / "dist"
BUNDLE_ID = "dev.mygoclip.app"

PLIST = """<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>CFBundleName</key>
	<string>mygoclip</string>
	<key>CFBundleDisplayName</key>
	<string>mygoclip</string>
	<key>CFBundleIdentifier</key>
	<string>{bundle_id}</string>
	<key>CFBundleExecutable</key>
	<string>mygoclip</string>
	<key>CFBundleIconFile</key>
	<string>mygoclip</string>
	<key>CFBundlePackageType</key>
	<string>APPL</string>
	<key>CFBundleShortVersionString</key>
	<string>{version}</string>
	<key>CFBundleVersion</key>
	<string>{version}</string>
	<key>LSMinimumSystemVersion</key>
	<string>11.0</string>
	<key>NSHighResolutionCapable</key>
	<true/>
	<key>NSHumanReadableCopyright</key>
	<string>mygoclip</string>
</dict>
</plist>
"""


def build(goos, goarch, out, ldflags):
    env = dict(os.environ, GOOS=goos, GOARCH=goarch, CGO_ENABLED="0")
    cmd = ["go", "build", "-trimpath", "-ldflags", ldflags, "-o", str(out), "."]
    print(" ".join(cmd), f"[{goos}/{goarch}]")
    subprocess.run(cmd, cwd=ROOT, env=env, check=True)


def add(zf, arcname, data, mode=0o644):
    info = zipfile.ZipInfo(arcname)
    info.date_time = (2026, 11, 9, 0, 0, 0)
    info.external_attr = (mode << 16) | 0o100000  # regular file + mode
    info.compress_type = zipfile.ZIP_DEFLATED
    zf.writestr(info, data)


def add_file(zf, path, arcname, mode=0o644):
    add(zf, arcname, path.read_bytes(), mode)


def main():
    version = sys.argv[1] if len(sys.argv) > 1 else "1.0.0"
    ld = f"-s -w -X mygoclip/internal/views.Version={version}"

    if DIST.exists():
        shutil.rmtree(DIST)
    DIST.mkdir()

    # Windows: the .syso beside the sources already carries the exe icon, so
    # this is the same build the project's build.bat produces.
    win = DIST / "mygoclip.exe"
    build("windows", "amd64", win, ld + " -H windowsgui")
    with zipfile.ZipFile(DIST / f"mygoclip-{version}-windows-amd64.zip", "w") as zf:
        add_file(zf, win, "mygoclip.exe")
        add_file(zf, ROOT / "README.md", "README.md")
    win.unlink()

    for arch in ("arm64", "amd64"):
        app = DIST / "mygoclip.app"
        if app.exists():
            shutil.rmtree(app)
        macos = app / "Contents" / "MacOS"
        res = app / "Contents" / "Resources"
        macos.mkdir(parents=True)
        res.mkdir(parents=True)

        binary = macos / "mygoclip"
        build("darwin", arch, binary, ld)
        binary.chmod(0o755)
        (app / "Contents" / "Info.plist").write_text(
            PLIST.format(version=version, bundle_id=BUNDLE_ID), encoding="utf-8")
        shutil.copy(ROOT / "assets" / "icon.icns", res / "mygoclip.icns")

        name = f"mygoclip-{version}-macos-{arch}.zip"
        with zipfile.ZipFile(DIST / name, "w") as zf:
            add(zf, "mygoclip.app/Contents/Info.plist",
                (app / "Contents" / "Info.plist").read_bytes())
            add(zf, "mygoclip.app/Contents/Resources/mygoclip.icns",
                (res / "mygoclip.icns").read_bytes())
            # The executable keeps its bit: macOS will not start it otherwise.
            add(zf, "mygoclip.app/Contents/MacOS/mygoclip",
                binary.read_bytes(), mode=0o755)
            add_file(zf, ROOT / "README.md", "README.md")
        shutil.rmtree(app)

    for f in sorted(DIST.iterdir()):
        print(f"{f.name:42s} {f.stat().st_size / 1024 / 1024:5.1f} MB")


if __name__ == "__main__":
    main()
