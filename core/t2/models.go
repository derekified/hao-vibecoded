// Package t2 implements Apple T2 Mac detection, pre-flight checks, and OpenCore policy
// adapted from BridgePatcher (https://github.com/bridgepatcher/BridgePatcher), MIT-style
// project license; see docs/design/t2-integration.md for attribution.
package t2

// CoprocessorVersion is IODeviceTree:/efi/platform apple-coprocessor-version for T2 Macs.
const CoprocessorVersion = 0x20000

// Models is the canonical T2 Mac list (BridgePatcher datasets/model_array.T2Macs).
var Models = []string{
	"MacBookAir8,1",
	"MacBookAir8,2",
	"MacBookAir9,1",
	"MacBookPro15,1",
	"MacBookPro15,2",
	"MacBookPro15,3",
	"MacBookPro15,4",
	"MacBookPro16,1",
	"MacBookPro16,2",
	"MacBookPro16,3",
	"MacBookPro16,4",
	"MacPro7,1",
	"Macmini8,1",
	"iMac20,1",
	"iMac20,2",
	"iMacPro1,1",
}

// IsModel reports whether model is a known Apple T2 Mac identifier.
func IsModel(model string) bool {
	for _, m := range Models {
		if m == model {
			return true
		}
	}
	return false
}

// FirmwareClass is the security-chip value stored on hao targets (requires.firmware).
func FirmwareClass(model string) string {
	if IsModel(model) {
		return "t2"
	}
	return "none"
}