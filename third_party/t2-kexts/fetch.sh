#!/bin/sh
# Fetch T2 kext zips from a BridgePatcher checkout (MIT). Usage: fetch.sh /path/to/BridgePatcher
set -eu
SRC="${1:?BridgePatcher repo path required}"
DEST="$(cd "$(dirname "$0")" && pwd)"
for f in AppleANS2Disabler-1.0.0.zip T2TahoeFixup-1.2.0-Release.zip T2WLANHashstore-1.2.0-Release.zip T2WLANInjector-1.2.0.zip; do
  cp -f "$SRC/payloads/Kexts/T2/$f" "$DEST/$f"
  echo "installed $f"
done