#!/usr/bin/env python3.14
"""T2 OpenCore overrides after OCLP base EFI generation (BridgePatcher-derived policy).

Called from build-efi.py when the target model is a T2 Mac. Injects T2TahoeFixup and Wi-Fi kexts from
third_party/t2-kexts/ and applies security NVRAM settings required for macOS Tahoe on T2.
"""
from __future__ import annotations

import logging
import zipfile
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
KEXT_DIR = ROOT / 'third_party' / 't2-kexts'
BOOT_GUID = '7C436110-AB2A-4BBB-A880-FE41995C9F82'
CSR_T2 = bytes([0x03, 0x08, 0x00, 0x00])  # 0x803

# Models that need T2 WLAN injector/hashstore on Tahoe (BridgePatcher wireless.py).
_T2_WIFI_MODELS = {'MacBookAir9,1', 'MacBookPro15,4', 'MacBookPro16,3'}

_ZIP_MAP = {
    'T2TahoeFixup.kext': 'T2TahoeFixup-1.2.0-Release.zip',
    'T2WLANInjector.kext': 'T2WLANInjector-1.2.0.zip',
    'T2WLANHashstore.kext': 'T2WLANHashstore-1.2.0-Release.zip',
    'AppleANS2Disabler.kext': 'AppleANS2Disabler-1.0.0.zip',
}


def _is_t2_model(model: str) -> bool:
    import importlib.util
    spec = importlib.util.spec_from_file_location('hao_t2_models', ROOT / 'release/host-tools/t2/models.py')
    mod = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    return mod.is_t2(model)


def _extract_kext(tree: Path, bundle: str) -> None:
    name = _ZIP_MAP.get(bundle)
    if not name:
        raise ValueError('no bundled zip for %s' % bundle)
    archive = KEXT_DIR / name
    if not archive.is_file():
        raise FileNotFoundError('T2 kext payload missing: %s (see third_party/t2-kexts/README.md)' % archive)
    dest = tree / 'EFI' / 'OC' / 'Kexts'
    dest.mkdir(parents=True, exist_ok=True)
    with zipfile.ZipFile(archive) as z:
        prefix = bundle + '/'
        members = [m for m in z.namelist() if m.startswith(prefix)]
        if not members:
            raise ValueError('%s does not contain %s' % (archive.name, bundle))
        z.extractall(dest, members)


def _upsert_kernel_add(config: dict, bundle: str, *, enabled: bool = True, min_kernel: str = '25.0.0') -> None:
    entry = {
        'Arch': 'x86_64',
        'BundlePath': bundle,
        'Comment': 'hao T2: %s' % bundle,
        'Enabled': enabled,
        'MaxKernel': '27.99.99',
        'MinKernel': min_kernel,
        'PlistPath': 'Contents/Info.plist',
    }
    exe_name = {
        'T2TahoeFixup.kext': 'T2TahoeFixup',
        'T2WLANHashstore.kext': 'T2WLANHashstore',
        'AppleANS2Disabler.kext': 'AppleANS2Disabler',
    }.get(bundle)
    # T2WLANInjector.kext is a Lilu plugin bundle (Info.plist only; no MacOS executable).
    if exe_name:
        entry['ExecutablePath'] = 'Contents/MacOS/' + exe_name
    add = config.setdefault('Kernel', {}).setdefault('Add', [])
    for i, e in enumerate(add):
        if isinstance(e, dict) and e.get('BundlePath') == bundle:
            add[i] = entry
            return
    add.append(entry)


def apply_t2_efi(model: str, tree: Path, config: dict, *, hide_internal_ssd: bool = False) -> list[str]:
    """Mutate CONFIG and TREE for model when it is T2. Returns human-readable change lines."""
    if not _is_t2_model(model):
        return []
    changes = []
    sec = config.setdefault('Misc', {}).setdefault('Security', {})
    for key, val in (('SecureBootModel', 'Disabled'), ('DmgLoading', 'Any')):
        if sec.get(key) != val:
            changes.append('~ Misc.Security %s -> %s (T2)' % (key, val))
            sec[key] = val
    sec['ApECID'] = 0
    nv = config.setdefault('NVRAM', {}).setdefault('Add', {}).setdefault(BOOT_GUID, {})
    csr = nv.get('csr-active-config')
    cur = int.from_bytes(bytes(csr), 'little') if isinstance(csr, (bytes, bytearray)) else 0
    want = int.from_bytes(CSR_T2, 'little')
    if cur & want != want:
        new = cur | want
        nv['csr-active-config'] = new.to_bytes(4, 'little')
        changes.append('~ csr-active-config: 0x%x -> 0x%x (T2 Tahoe)' % (cur, new))
    boot = str(nv.get('boot-args', ''))
    if 'keepsyms=1' not in boot.split():
        nv['boot-args'] = (boot + ' keepsyms=1').strip()
        changes.append('+ boot-args keepsyms=1 (T2)')
    _extract_kext(tree, 'T2TahoeFixup.kext')
    _upsert_kernel_add(config, 'T2TahoeFixup.kext')
    changes.append('+ T2TahoeFixup.kext (T2 Tahoe)')
    if model in _T2_WIFI_MODELS:
        for bundle in ('T2WLANInjector.kext', 'T2WLANHashstore.kext'):
            _extract_kext(tree, bundle)
            _upsert_kernel_add(config, bundle, min_kernel='25.0.0')
            changes.append('+ %s (T2 Wi-Fi)' % bundle)
    if hide_internal_ssd:
        _extract_kext(tree, 'AppleANS2Disabler.kext')
        _upsert_kernel_add(config, 'AppleANS2Disabler.kext', min_kernel='22.0.0')
        changes.append('+ AppleANS2Disabler.kext (hide internal SSD)')
    # Disable AMFIPass when OCLP left it enabled; T2 Tahoe uses native AMFI policy (BridgePatcher security.py).
    add = config.get('Kernel', {}).get('Add', [])
    for e in add:
        if isinstance(e, dict) and e.get('BundlePath') == 'AMFIPass.kext' and e.get('Enabled'):
            e['Enabled'] = False
            changes.append('~ AMFIPass.kext disabled on T2')
    logging.info('T2 EFI overrides for %s: %d changes', model, len(changes))
    return changes