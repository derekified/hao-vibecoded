#!/usr/bin/env python3.14
"""T2 pre-flight checks for hao (adapted from BridgePatcher bridgepatcher/support/t2_preflight.py).

Read-only: probes bridgeOS, Startup Security, and Wi-Fi firmware staging before install or EFI writes.
"""
from __future__ import annotations

import json
import re
import subprocess
from dataclasses import dataclass, field

def is_t2(model: str) -> bool:
    from importlib.util import spec_from_file_location, module_from_spec
    from pathlib import Path
    path = Path(__file__).resolve().parent / 'models.py'
    spec = spec_from_file_location('hao_t2_models_local', path)
    mod = module_from_spec(spec)
    spec.loader.exec_module(mod)
    return mod.is_t2(model)

T2_COPROCESSOR_VERSION = 0x20000
MIN_SUPPORTED_BRIDGE_TRAIN = 22
_BRIDGE_BUILD_RE = re.compile(r'^(\d+)[A-Z]')
_IBRIDGE_PREFIX_RE = re.compile(r'iBridge:\s*(\d+)\.\d+')
_DOTTED_VERSION_RE = re.compile(r'^(\d{2})\.\d+')


@dataclass(frozen=True)
class T2HostState:
    host_model: str
    coprocessor_version: int | None = None
    secure_boot_policy: int | None = None
    external_boot_allowed: bool | None = None
    bridge_build: str | None = None
    boot_rom_version: str | None = None
    wifi_firmware_staged: bool | None = None


@dataclass
class T2PreflightResult:
    status: str
    blocks: list[str] = field(default_factory=list)
    warnings: list[str] = field(default_factory=list)
    bridge_train: int | None = None

    @property
    def blocked(self) -> bool:
        return self.status == 'block' or bool(self.blocks)


def parse_bridge_train(bridge_build: str | None, boot_rom_version: str | None = None) -> int | None:
    for raw in (bridge_build, boot_rom_version):
        if not raw:
            continue
        text = raw.strip()
        match = _BRIDGE_BUILD_RE.match(text)
        if match:
            return int(match.group(1))
        match = _IBRIDGE_PREFIX_RE.search(text)
        if match:
            return int(match.group(1))
        match = _DOTTED_VERSION_RE.match(text)
        if match:
            train = int(match.group(1))
            if 15 <= train <= 99:
                return train
    return None


def _probe_sp_ibridge() -> tuple[str | None, str | None, bool | None]:
    try:
        proc = subprocess.run(
            ['/usr/sbin/system_profiler', 'SPiBridgeDataType', '-json'],
            capture_output=True, text=True, timeout=15, check=False,
        )
        if proc.returncode == 0 and proc.stdout.strip():
            entries = json.loads(proc.stdout).get('SPiBridgeDataType') or []
            if entries:
                rec = entries[0]
                ext = rec.get('ibridge_external_boot')
                ext_boot = None
                if isinstance(ext, str):
                    low = ext.lower()
                    if 'disallow' in low or 'disabled' in low:
                        ext_boot = False
                    elif 'allow' in low or 'external' in low:
                        ext_boot = True
                return rec.get('ibridge_build'), rec.get('ibridge_boot_rom_version'), ext_boot
    except (subprocess.SubprocessError, OSError, json.JSONDecodeError):
        pass
    return None, None, None


def evaluate_t2_preflight(state: T2HostState, target_model: str) -> T2PreflightResult:
    if not is_t2(target_model) or target_model != state.host_model:
        return T2PreflightResult(status='not_applicable')
    if state.coprocessor_version is not None and state.coprocessor_version != T2_COPROCESSOR_VERSION:
        return T2PreflightResult(status='not_applicable')

    blocks: list[str] = []
    warnings: list[str] = []
    train = parse_bridge_train(state.bridge_build, state.boot_rom_version)
    if train is not None and train < MIN_SUPPORTED_BRIDGE_TRAIN:
        warnings.append(
            'T2 bridgeOS train %d is below %d: update bridgeOS via native Software Update or DFU Revive before Tahoe'
            % (train, MIN_SUPPORTED_BRIDGE_TRAIN))
    elif train is None:
        warnings.append('Could not read bridgeOS version; verify SPiBridgeDataType shows 22P or newer')

    if state.external_boot_allowed is False:
        blocks.append("Startup Security Utility: allow booting from external or removable media")

    if state.wifi_firmware_staged is False and target_model in ('MacBookAir9,1', 'MacBookPro15,4', 'MacBookPro16,3'):
        warnings.append('%s: stage T2 Wi-Fi firmware before relying on Wi-Fi in the installer' % target_model)

    if blocks:
        status = 'block'
    elif warnings:
        status = 'warn'
    else:
        status = 'pass'
    return T2PreflightResult(status=status, blocks=blocks, warnings=warnings, bridge_train=train)


def probe_host(host_model: str) -> T2HostState:
    bridge_build, boot_rom, ext_boot = _probe_sp_ibridge()
    return T2HostState(
        host_model=host_model,
        bridge_build=bridge_build,
        boot_rom_version=boot_rom,
        external_boot_allowed=ext_boot,
        coprocessor_version=T2_COPROCESSOR_VERSION if is_t2(host_model) else None,
    )