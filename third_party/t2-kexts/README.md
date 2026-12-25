# T2 OpenCore kext payloads

Binary kext archives adapted from [BridgePatcher](https://github.com/bridgepatcher/BridgePatcher)
(`payloads/Kexts/T2/`, MIT license — see BridgePatcher repository for upstream license text).

| Archive | Role |
|---|---|
| `T2TahoeFixup-1.2.0-Release.zip` | macOS Tahoe boot and security adaptation on T2 Macs |
| `T2WLANInjector-1.2.0.zip` | Wi-Fi firmware injection (BCM4377b on MacBookPro15,4) |
| `T2WLANHashstore-1.2.0-Release.zip` | Wi-Fi hash store companion |
| `AppleANS2Disabler-1.0.0.zip` | Optional: hide internal T2 NVMe when installing to external media |

`release/stages/t2_efi.py` extracts these during `build-efi.py` for T2 target models.