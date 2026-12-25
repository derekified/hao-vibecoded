package t2

import (
	"regexp"
	"strconv"
)

// MinSupportedBridgeTrain is the lowest bridgeOS major train for Tahoe GUI auth on T2 (BridgePatcher: 22P+).
const MinSupportedBridgeTrain = 22

var (
	bridgeBuildRE    = regexp.MustCompile(`^(\d+)[A-Z]`)
	ibridgePrefixRE  = regexp.MustCompile(`iBridge:\s*(\d+)\.\d+`)
	dottedVersionRE  = regexp.MustCompile(`^(\d{2})\.\d+`)
)

// ParseBridgeTrain extracts the numeric bridgeOS major train from build or Boot ROM strings.
func ParseBridgeTrain(bridgeBuild, bootROM string) *int {
	for _, raw := range []string{bridgeBuild, bootROM} {
		if raw == "" {
			continue
		}
		text := raw
		if m := bridgeBuildRE.FindStringSubmatch(text); len(m) == 2 {
			n, _ := strconv.Atoi(m[1])
			return &n
		}
		if m := ibridgePrefixRE.FindStringSubmatch(text); len(m) == 2 {
			n, _ := strconv.Atoi(m[1])
			return &n
		}
		if m := dottedVersionRE.FindStringSubmatch(text); len(m) == 2 {
			n, _ := strconv.Atoi(m[1])
			if n >= 15 && n <= 99 {
				return &n
			}
		}
	}
	return nil
}