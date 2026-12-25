#!/usr/bin/env python3.14
"""Exercise T2 kext extraction and a minimal HTTP serve/fetch path (image-server style)."""
import hashlib
import http.server
import os
import plistlib
import runpy
import shutil
import tempfile
import threading
import unittest
import urllib.request
import zipfile
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
T2_KEXTS = ROOT / 'third_party' / 't2-kexts'
T2_EFI = ROOT / 'release' / 'stages' / 't2_efi.py'


def load_t2_efi():
    return runpy.run_path(str(T2_EFI))


class TestT2EFIApply(unittest.TestCase):
    def test_macbookpro154_installs_wifi_stack(self):
        mod = load_t2_efi()
        tree = Path(tempfile.mkdtemp()) / 'esp'
        cfg = {'Kernel': {'Add': []}, 'Misc': {'Security': {}}, 'NVRAM': {'Add': {}}}
        changes = mod['apply_t2_efi']('MacBookPro15,4', tree, cfg)
        self.assertGreaterEqual(len(changes), 5)
        names = {p.name for p in (tree / 'EFI/OC/Kexts').iterdir()}
        self.assertIn('T2TahoeFixup.kext', names)
        self.assertIn('T2WLANInjector.kext', names)
        self.assertIn('T2WLANHashstore.kext', names)
        bundles = {e['BundlePath']: e for e in cfg['Kernel']['Add'] if e.get('Enabled')}
        self.assertNotIn('ExecutablePath', bundles['T2WLANInjector.kext'])
        tahoe = tree / 'EFI/OC/Kexts/T2TahoeFixup.kext/Contents/MacOS/T2TahoeFixup'
        self.assertTrue(tahoe.is_file())
        self.assertGreater(tahoe.stat().st_size, 1000)

    def test_mbp92_noop(self):
        mod = load_t2_efi()
        tree = Path(tempfile.mkdtemp()) / 'esp'
        cfg = {'Kernel': {'Add': []}, 'Misc': {'Security': {}}, 'NVRAM': {'Add': {}}}
        self.assertEqual(mod['apply_t2_efi']('MacBookPro9,2', tree, cfg), [])

    def test_kext_versions_match_bridgepatcher_pins(self):
        mod = load_t2_efi()
        tree = Path(tempfile.mkdtemp()) / 'esp'
        cfg = {'Kernel': {'Add': []}, 'Misc': {'Security': {}}, 'NVRAM': {'Add': {}}}
        mod['apply_t2_efi']('MacBookPro15,4', tree, cfg)
        want = {'T2TahoeFixup.kext': '1.2.0', 'T2WLANInjector.kext': '1.2.0', 'T2WLANHashstore.kext': '1.2.0'}
        for bundle, ver in want.items():
            plist_path = tree / 'EFI/OC/Kexts' / bundle / 'Contents/Info.plist'
            with plist_path.open('rb') as f:
                info = plistlib.load(f)
            self.assertEqual(info.get('CFBundleShortVersionString'), ver, bundle)


class TestT2KextHTTPServer(unittest.TestCase):
    """Fetch T2 kext zips from a local HTTP server (same pattern as release/acquire tests)."""

    def test_download_and_verify_zip(self):
        if not (T2_KEXTS / 'T2TahoeFixup-1.2.0-Release.zip').is_file():
            self.skipTest('run third_party/t2-kexts/fetch.sh first')
        serve_root = tempfile.mkdtemp()
        for name in ('T2TahoeFixup-1.2.0-Release.zip',):
            shutil.copy(T2_KEXTS / name, Path(serve_root) / name)
        expected = hashlib.sha256((Path(serve_root) / 'T2TahoeFixup-1.2.0-Release.zip').read_bytes()).hexdigest()

        handler = http.server.SimpleHTTPRequestHandler
        server = http.server.ThreadingHTTPServer(('127.0.0.1', 0), handler)
        server.daemon_threads = True
        os.chdir(serve_root)
        try:
            thread = threading.Thread(target=server.serve_forever, daemon=True)
            thread.start()
            port = server.server_address[1]
            url = f'http://127.0.0.1:{port}/T2TahoeFixup-1.2.0-Release.zip'
            with urllib.request.urlopen(url, timeout=10) as resp:
                data = resp.read()
            self.assertEqual(hashlib.sha256(data).hexdigest(), expected)
            tmp_zip = Path(tempfile.mkdtemp()) / 'dl.zip'
            tmp_zip.write_bytes(data)
            with zipfile.ZipFile(tmp_zip) as z:
                self.assertTrue(any(n.startswith('T2TahoeFixup.kext/') for n in z.namelist()))
        finally:
            server.shutdown()
            server.server_close()
            os.chdir(str(ROOT))


if __name__ == '__main__':
    unittest.main()