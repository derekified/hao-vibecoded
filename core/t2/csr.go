package t2

// Apple NVRAM GUID for boot-related variables.
const AppleNVRAMGUID = "7C436110-AB2A-4BBB-A880-FE41995C9F82"

// CSR bit: allow modifying the authenticated root volume (required for hao / Tahoe installs on T2).
const CSRAllowUnauthenticatedRoot = 0x800

// CSRActiveConfig returns little-endian csr-active-config bytes for T2 Tahoe targets.
// Default 0x803: untrusted kexts, unrestricted filesystem, unauthenticated root (BridgePatcher t2_csr_active_config).
func CSRActiveConfig() []byte {
	v := uint32(0x803)
	return []byte{byte(v), byte(v >> 8), byte(v >> 16), byte(v >> 24)}
}

// MergeCSR ORs extra bits into existing csr-active-config bytes without dropping required T2 bits.
func MergeCSR(existing []byte, extra uint32) []byte {
	var cur uint32
	if len(existing) >= 4 {
		cur = uint32(existing[0]) | uint32(existing[1])<<8 | uint32(existing[2])<<16 | uint32(existing[3])<<24
	}
	cur |= extra
	if cur&CSRAllowUnauthenticatedRoot == 0 {
		cur |= CSRAllowUnauthenticatedRoot
	}
	return []byte{byte(cur), byte(cur >> 8), byte(cur >> 16), byte(cur >> 24)}
}