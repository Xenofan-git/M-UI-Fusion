#!/usr/bin/env python3
"""Exercise the actual release-payload and updater-manager checks offline."""
import hashlib
import pathlib
import subprocess
import tarfile
import tempfile
import unittest

ROOT = pathlib.Path(__file__).resolve().parents[1]
def section(filename, start, end):
    source = (ROOT / filename).read_text()
    i = source.index(start)
    return source[i:source.index(end, i + len(start))]

DOWNLOAD = section("install.sh", "download_mui() {", "\ndownload_mihomo() {")
UPDATE = section("scripts/m-ui.sh", "update() {", "\ninstall_cmd() {")
ARCHES = ("386", "amd64", "arm64", "armv5", "armv6", "armv7", "s390x")

def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()

class Assets(unittest.TestCase):
    def setUp(self):
        d = tempfile.TemporaryDirectory()
        self.addCleanup(d.cleanup)
        self.root = pathlib.Path(d.name)
        self.files = self.root / "files"
        self.files.mkdir()
        self.work = self.root / "work"
        self.work.mkdir()
        self.payload = self.root / "m-ui-linux-arm64"
        self.payload.write_bytes(b"#!/bin/bash\nset -eu\n[[ \"$1\" == version ]]\nprintf 'v1.0.0\\n'\n")
        self.payload.chmod(0o755)
        self.archive = self.files / (self.payload.name + ".tar.gz")
        with tarfile.open(self.archive, "w:gz") as t:
            t.add(self.payload, arcname=self.payload.name)
        self.installer = self.files / "install.sh"
        self.installer.write_text("#!/bin/bash\n# MUI_EXPECTED_BINARY_SHA256\nprintf 'VERIFIED_INSTALLER\\n'\n")
        self.manifest()

    def manifest(self):
        names = (self.archive, self.installer)
        (self.files / "SHA256SUMS").write_text("".join(f"{digest(p)}  {p.name}\n" for p in names))

    def call(self, body, expected):
        helper = r"""
set -Eeuo pipefail
export MUI_EXPECTED_BINARY_SHA256="$1"
FIXTURE="$2"; export TMPDIR="$3"; TEMP_DIR="$3"
REPO=Xenofan-git/M-UI-Fusion; VERSION=v1.0.0; ARCH=arm64
INSTALL_URL=https://example.invalid/not-allowed
require_root(){ :; }
info(){ :; }
warn(){ :; }
die(){ echo "$*" >&2; exit 97; }
t(){ printf '%s' "$1"; }
fetch_release_json(){ return 1; }
release_tag_without_api(){ printf '%s' v1.0.0; }
github_url(){ printf '%s' "$1"; }
curl(){
    local url="" output=""
    while (($#)); do
        case "$1" in
            -o) output="$2"; shift ;;
            https://github.com/Xenofan-git/M-UI-Fusion/releases/download/v1.0.0/*) url="$1" ;;
        esac
        shift
    done
    [[ -n "$url" && -n "$output" ]] || return 88
    cp -- "$FIXTURE/${url##*/}" "$output"
}
"""
        return subprocess.run(["bash", "-c", helper+body, "fixture", expected, str(self.files),str(self.work)],
                              capture_output=True,text=True,timeout=10)

    def test_exact_release_binary(self):
        r=self.call(DOWNLOAD+'\ndownload_mui "$TEMP_DIR/bin"\n',digest(self.payload))
        self.assertEqual(r.returncode,0,r.stderr)
        self.assertEqual(digest(self.work/"bin"),digest(self.payload))

    def test_different_verified_archive_cannot_install_after_confirmation(self):
        r=self.call(DOWNLOAD+'\ndownload_mui "$TEMP_DIR/bin"\n',"e"*64)
        self.assertEqual(r.returncode,97,r.stderr)
        self.assertIn("published build changed after confirmation",r.stderr)
        self.assertFalse((self.work/"bin").exists())

    def test_legacy_with_verified_archive(self):
        r=self.call(DOWNLOAD+'\ndownload_mui "$TEMP_DIR/bin"\n',"legacy")
        self.assertEqual(r.returncode,0,r.stderr)

    def test_manager_uses_verified_release_asset(self):
        r=self.call(UPDATE+'\nupdate --version v1.0.0\n',digest(self.payload))
        self.assertEqual(r.returncode,0,r.stderr)
        self.assertEqual(r.stdout.strip(),"VERIFIED_INSTALLER")

    def test_manager_rejects_changed_installer(self):
        self.installer.write_text('echo UNVERIFIED_INSTALLER\n')
        r=self.call(UPDATE+'\nupdate --version v1.0.0\n',digest(self.payload))
        self.assertEqual(r.returncode,97,r.stderr)
        self.assertNotIn("UNVERIFIED_INSTALLER",r.stdout)

    def test_manifest_hashes_the_extracted_architecture_files(self):
        for arch in ARCHES:
            name="m-ui-linux-"+arch
            binary=self.root/name
            binary.write_text(arch)
            with tarfile.open(self.files/(name+".tar.gz"),"w:gz") as t:
                t.add(binary,arcname=name)
        r=subprocess.run(["bash",str(ROOT/"scripts/release-binary-checksums.sh"),str(self.files)],
                         capture_output=True,text=True,timeout=10)
        self.assertEqual(r.returncode,0,r.stderr)
        rows=dict(line.split()[::-1] for line in r.stdout.splitlines())
        self.assertEqual(set(rows),{"m-ui-linux-"+arch for arch in ARCHES})
        for name,sha in rows.items():
            self.assertEqual(sha,digest(self.root/name))

if __name__=="__main__":
    unittest.main(verbosity=2)
