"""Build the signed Glidepair release index. Only run on the release Mac."""
import base64
import hashlib
import json
import os
from pathlib import Path
import plistlib
import re
import stat
import subprocess
import sys
import tempfile
import zipfile

from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey

ROOT = Path(__file__).resolve().parent.parent
OUTPUT = ROOT / "release"
APP = OUTPUT / "Glidepair.app"
WINDOWS = APP / "Contents/Resources/Glidepair.exe"
PUBLIC = ROOT / "updater/release.pub"
KEY = Path.home() / "Library/Application Support/Glidepair Release Signing/release.key"
ZIP = "Glidepair-mac-arm64.zip"
INDEX = "Glidepair-update.json"


def require(ok, reason):
    if not ok:
        raise SystemExit(reason)


def keyfile(init=False):
    if init:
        require(not PUBLIC.exists(), "A public key already exists. Restore the matching private key.")
        KEY.parent.mkdir(mode=0o700, exist_ok=True)
    folder = KEY.parent.lstat()
    require(stat.S_ISDIR(folder.st_mode) and folder.st_uid == os.getuid()
            and not folder.st_mode & 0o077, "Use a private signing directory.")
    if init and not KEY.exists():
        key = Ed25519PrivateKey.generate()
        with os.fdopen(os.open(KEY, os.O_CREAT | os.O_WRONLY | os.O_EXCL, 0o600), "wb") as fp:
            fp.write(key.private_bytes_raw())
    info = KEY.lstat()
    require(stat.S_ISREG(info.st_mode) and info.st_nlink == 1 and info.st_uid == os.getuid()
            and not info.st_mode & 0o077, "Protect the signing key.")
    key = Ed25519PrivateKey.from_private_bytes(KEY.read_bytes())
    public = key.public_key().public_bytes_raw().hex()
    if init:
        with PUBLIC.open("x") as fp:
            fp.write(public + "\n")
    require(PUBLIC.read_text().strip() == public, "The release signing key does not match.")
    return key


def asset(path, limit):
    require(0 < path.stat().st_size <= limit << 20, "Invalid package size.")
    return dict(Name=path.name, Size=path.stat().st_size, SHA256=hashlib.sha256(path.read_bytes()).hexdigest())


def package():
    key = keyfile()
    subprocess.run(["codesign", "--verify", "--strict", "--deep", "-R",
                    '=anchor apple generic and identifier "local.glidepair.desktop"', APP], check=True)
    info = plistlib.loads((APP / "Contents/Info.plist").read_bytes())
    version = info["CFBundleShortVersionString"]
    require(re.fullmatch(r"\d+\.\d+\.\d+", version) and
            f'const Version = "{version}"' in (ROOT / "updater/schedule.go").read_text(),
            "Set the same release version in the app and updater.")
    pc = asset(WINDOWS, 64)
    require((OUTPUT / "Glidepair.exe").samefile(WINDOWS), "Build both apps together.")
    require(pc["SHA256"].encode() in (APP / "Contents/MacOS/Glidepair").read_bytes(),
            "Check the Windows digest in the Mac app.")
    public = PUBLIC.read_bytes().strip()
    for executable in [WINDOWS, APP / "Contents/MacOS/Glidepair"]:
        binary = executable.read_bytes()
        require(public in binary and version.encode() in binary, "Rebuild both apps with the release key and version.")
    with tempfile.TemporaryDirectory(dir=OUTPUT) as tmp:
        stage = Path(tmp)
        with zipfile.ZipFile(stage / ZIP, "x", zipfile.ZIP_DEFLATED, compresslevel=6) as archive:
            for file in sorted(APP.rglob("*")):
                require(not file.is_symlink(), "Unexpected symlink in app.")
                if file.is_file():
                    archive.write(file, file.relative_to(OUTPUT))
        mac = asset(stage / ZIP, 128)
        payload = json.dumps(dict(Version=version, Mac=mac, Windows=pc), separators=(",", ":")).encode()
        signature = key.sign(payload)
        key.public_key().verify(signature, payload)
        envelope = dict(Payload=base64.b64encode(payload).decode(), Signature=base64.b64encode(signature).decode())
        (stage / INDEX).write_text(json.dumps(envelope, separators=(",", ":")) + "\n")
        for item in (mac, pc):
            name = item["Name"] + ".sha256"
            receipt = item["SHA256"] + "  " + item["Name"] + "\n"
            (stage / name).write_text(receipt)
            (stage / name).replace(OUTPUT / name)
            print(receipt.strip())
        for name in (ZIP, INDEX):
            (stage / name).replace(OUTPUT / name)


if __name__ == "__main__":
    if sys.argv[1:] == ["init-key"]:
        keyfile(True)
    elif sys.argv[1:] == ["package"]:
        package()
    else:
        raise SystemExit("Use init-key once, then package after a full build.")
