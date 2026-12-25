# T2 Macs (Apple T2 Security Chip)

Primary tested model: **MacBookPro15,4** (13-inch, 2019, two Thunderbolt 3 ports, Intel Coffee Lake-U, Iris Plus 645).

## Supported macOS

hao targets **macOS 27 Golden Gate** on T2 Intel Macs that OCLP lists with **empty patch sets** (Tahoe-native hardware). BridgePatcher-derived EFI kexts (`T2TahoeFixup`, Wi-Fi injectors) gate on kernel **25.0.0+** (Tahoe).

## Before you start

1. **Backup** the internal disk (Time Machine or full-disk copy).
2. In **Startup Security Utility** (native Recovery): set **Secure Boot** to **No Security** (or Medium), and enable **allow booting from external media**.
3. Update **bridgeOS** to **22P** or newer via native macOS Software Update or DFU Revive from another Mac.
4. On **MacBookPro15,4**, run **Stage T2 Wi-Fi firmware** (hao documents the BridgePatcher workflow until a native UI lands).

## USB installer vs internal OpenCore

| Route | When to use |
|---|---|
| **USB installer** | First install; boot with Option (⌥) and choose EFI Boot. |
| **Internal OpenCore** | After macOS is installed; use a **separate** ~300 MB FAT32 partition named `OPENCORE`, not the macOS EFI partition shared with Linux. |

Do **not** install OpenCore on the same EFI partition as Linux on a T2 Mac.

## Commands

```sh
# Compose / detect on a T2 Mac (firmware class t2 in the profile)
hao detect --compose /path/to/dir

# Cross-machine prep and safety checks
hao install --dry-run /dev/disk2 --model MacBookPro15,4 --kit /Volumes/HAO/kit

# Force T2 policy on the install path
hao install --t2 --model MacBookPro15,4 /dev/disk2 --kit /Volumes/HAO/kit
```

`--dry-run` never partitions, erases, or blesses disks; it prints T2 preflight results and the planned step list.

## SIP and patches

T2 images set **csr-active-config `0x803`** (includes **allow unauthenticated root**) so hao can install modified System content. This is **less secure** than stock macOS — use only on machines that hold nothing you need to protect.

Reverting hao patches before an Apple macOS upgrade: boot Apple Recovery, remove hao OpenCore, or reset NVRAM; then upgrade; re-apply hao after install if needed (see [install.md](install.md)).

## Known limitations

- Activation Lock: use **DFU Revive**, not Restore, when updating bridgeOS from another Mac.
- Unsupported T2 models (e.g. Macmini8,1 on Tahoe) may need **x86legacyap** root-hash manifest overrides — see BridgePatcher `security.py`; MacBookPro15,4 is natively supported on Tahoe.
- Full Linux-on-ESP detection at installer flash time is not yet ported from BridgePatcher `install.py`.

## Attribution

T2 boot logic, kext payloads, and preflight rules are **adapted from** [BridgePatcher](https://github.com/bridgepatcher/BridgePatcher). See `docs/design/t2-integration.md` and `third_party/t2-kexts/README.md`.