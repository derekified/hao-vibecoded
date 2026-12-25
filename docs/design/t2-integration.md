# T2 Mac integration (BridgePatcher → hao)

Status: initial integration for **MacBookPro15,4** and all BridgePatcher `T2Macs` models.

## Architecture map

| BridgePatcher area | hao module | Notes |
|---|---|---|
| `datasets/model_array.T2Macs` | `core/t2/models.go`, `release/host-tools/t2/models.py` | Single model list |
| `support/t2_preflight.py` | `core/t2/preflight.go`, `release/host-tools/t2/preflight.py` | Go: install path; Python: release tests |
| `efi_builder/security.py` (T2 branch) | `release/stages/t2_efi.py` | After OCLP `build-efi.py`; csr 0x803, SecureBootModel Disabled |
| T2 kext payloads | `third_party/t2-kexts/*.zip` | Vendored from BridgePatcher with README attribution |
| `support/install.py` (shared ESP) | `plan/target/t2.go` preflight | External-boot gate; full Linux-on-ESP checks planned |
| Disk resize / APFS errors | `core/diskpreflight` | GUID, snapshots, space checks before partition |
| Root patch / SSV on T2 | hao unchanged | hao still patches System; needs `CSR_ALLOW_UNAUTHENTICATED_ROOT` (0x803) |

## Capability gating

- **Auto:** `plan/detect/compose.go` sets `facts.firmware` to `t2` when `core/t2.IsModel(model)`.
- **Override:** `hao install --t2 --model MacBookPro15,4` for cross-machine USB prep.
- **Dry-run:** `hao install --dry-run` prints T2 preflight summary and planned commands; no disk or EFI writes.

## Risk matrix

| Risk | Mitigation |
|---|---|
| Erasing wrong disk | Existing `disk/probe` identity + confirmation; T2 preflight blocks missing external-boot |
| MBR / non-GUID internal disk | `core/diskpreflight` rejects non-GUID maps |
| APFS snapshot / resize `-69519` | Preflight flags `tmutil listlocalsnapshots /`; docs require deletion first |
| bridgeOS \< 22P breaks Tahoe auth | Warn in preflight; manual update / DFU Revive documented |
| Shared EFI with Linux on T2 | Blocker pattern from BridgePatcher documented; ESP partition workflow in `docs/t2-macs.md` |
| Regression on non-T2 (mbp92) | `facts.firmware` stays `none` for 9,2; T2 EFI hook no-ops when `!IsModel` |
| License / attribution | `third_party/t2-kexts/README.md`; concepts credited to BridgePatcher |

## Manual prerequisites (not automatable)

1. Startup Security Utility: **No Security** (or Medium) and **Allow booting from external media**.
2. bridgeOS **22P+** before Tahoe (Software Update or DFU Revive).
3. MacBookPro15,4: **Stage T2 Wi-Fi firmware** before relying on Wi-Fi in the installer.

## MacBookPro15,4 verification checklist

1. **Preflight:** On the Mac, `hao install --dry-run /dev/diskN --model MacBookPro15,4` — expect T2 warn/pass, no blocks if external boot allowed.
2. **USB installer:** Build image for composed `macbookpro15-4` target; `create-installer` to USB; boot Option → EFI.
3. **Recovery doctor:** `hao doctor --target` — CPU OK, graphics native (Coffee Lake), firmware Apple.
4. **Install:** Confirm ERASE; watch partitioning → copy → posts; csr 0x803 after install (`nvram csr-active-config`).
5. **Internal OpenCore:** Install EFI to separate FAT32 "OPENCORE" partition if internal disk must stay macOS-only (BridgePatcher pattern).
6. **Post-install:** Wi-Fi after firmware stage; `hao status` / boot macOS Golden Gate.
7. **Rollback:** Reboot to Apple macOS Recovery; erase OpenCore partition or reset NVRAM; Time Machine restore if needed.

## References

- [BridgePatcher](https://github.com/bridgepatcher/BridgePatcher) — T2 OpenCore, preflight, and kext logic (adapted, not copied verbatim).
- [hao layout](../layout.md) — composed targets for Tahoe-native Intel Macs.