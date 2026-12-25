package t2

import (
	"fmt"
	"strings"
)

// HostState is a snapshot of read-only T2 hardware, firmware, and policy state.
type HostState struct {
	HostModel            string
	TargetModel          string
	CoprocessorVersion   *int
	SecureBootPolicy     *int // Apple Secure Boot policy from NVRAM (0 = No Security)
	ExternalBootAllowed  *bool
	BridgeBuild          string
	BootROMVersion       string
	WiFiFirmwareStaged   *bool
	HostIsHackintosh     bool
	SuppressBridgeUnread bool
}

// PreflightStatus is the outcome class for T2 checks.
type PreflightStatus string

const (
	PreflightNA    PreflightStatus = "not_applicable"
	PreflightPass  PreflightStatus = "pass"
	PreflightWarn  PreflightStatus = "warn"
	PreflightBlock PreflightStatus = "block"
)

// PreflightResult is evaluated T2 pre-flight status with hard blockers and warnings.
type PreflightResult struct {
	Status       PreflightStatus
	Blocks       []string
	Warnings     []string
	BridgeTrain  *int
	AppStoreLink string
}

// Blocked reports whether installation or destructive disk work must not proceed.
func (r PreflightResult) Blocked() bool {
	return r.Status == PreflightBlock || len(r.Blocks) > 0
}

// EvaluatePreflight runs T2 pre-flight checks for installing or building for targetModel.
func EvaluatePreflight(state HostState) PreflightResult {
	target := state.TargetModel
	if target == "" {
		target = state.HostModel
	}
	if state.HostIsHackintosh || !IsModel(target) {
		return PreflightResult{Status: PreflightNA}
	}
	if state.HostModel != "" && target != state.HostModel {
		return PreflightResult{Status: PreflightNA}
	}
	if state.CoprocessorVersion != nil && *state.CoprocessorVersion != CoprocessorVersion {
		return PreflightResult{
			Status: PreflightBlock,
			Blocks: []string{fmt.Sprintf("expected T2 coprocessor 0x%x, saw 0x%x", CoprocessorVersion, *state.CoprocessorVersion)},
		}
	}

	res := PreflightResult{Status: PreflightPass}
	train := ParseBridgeTrain(state.BridgeBuild, state.BootROMVersion)
	res.BridgeTrain = train

	if train == nil && !state.SuppressBridgeUnread {
		res.Warnings = append(res.Warnings,
			"could not read bridgeOS version from system_profiler; confirm bridgeOS is 22P or newer before installing macOS Tahoe")
	} else if train != nil && *train < MinSupportedBridgeTrain {
		res.Warnings = append(res.Warnings,
			fmt.Sprintf("bridgeOS train %d is below %d: Tahoe LocalAuthentication may fail until bridgeOS is updated", *train, MinSupportedBridgeTrain))
	}

	if state.SecureBootPolicy != nil && *state.SecureBootPolicy != 0 {
		res.Blocks = append(res.Blocks,
			"Startup Security Utility must use Security: No Security (or Medium Security with reduced enforcement) for external OpenCore boot")
	}
	if state.ExternalBootAllowed != nil && !*state.ExternalBootAllowed {
		res.Blocks = append(res.Blocks,
			"Startup Security Utility: allow booting from external media (required for USB installer and external OpenCore)")
	}

	if needsWiFiFirmwareStage(target) {
		if state.WiFiFirmwareStaged != nil && !*state.WiFiFirmwareStaged {
			res.Warnings = append(res.Warnings,
				fmt.Sprintf("%s: stage T2 Wi-Fi firmware (BridgePatcher Wi-Fi Firmware utility) before relying on Wi-Fi in the installer", target))
		}
	}

	if len(res.Blocks) > 0 {
		res.Status = PreflightBlock
	} else if len(res.Warnings) > 0 {
		res.Status = PreflightWarn
	}
	return res
}

// needsWiFiFirmwareStage lists models whose stock Wi-Fi needs staged firmware on Tahoe (BridgePatcher t2_wifi_data).
func needsWiFiFirmwareStage(model string) bool {
	switch model {
	case "MacBookAir9,1", "MacBookPro15,4", "MacBookPro16,3":
		return true
	default:
		return false
	}
}

// FormatPreflightSummary returns human-readable lines for logs and --dry-run output.
func FormatPreflightSummary(r PreflightResult) []string {
	if r.Status == PreflightNA {
		return nil
	}
	var out []string
	out = append(out, fmt.Sprintf("T2 preflight: %s", r.Status))
	for _, b := range r.Blocks {
		out = append(out, "  block: "+b)
	}
	for _, w := range r.Warnings {
		out = append(out, "  warn: "+w)
	}
	if r.BridgeTrain != nil {
		out = append(out, fmt.Sprintf("  bridgeOS train: %d", *r.BridgeTrain))
	}
	return out
}

// ManualPrerequisites returns steps that cannot be automated in software.
func ManualPrerequisites() []string {
	return []string{
		"In macOS Recovery: Startup Security Utility → Security: No Security or Medium Security, and External Boot: Allow.",
		"Keep a Time Machine or full-disk backup; internal-disk installs erase the APFS container.",
		"For MacBookPro15,4 Wi-Fi in the installer: stage T2 Wi-Fi firmware when prompted (BCM4377b).",
	}
}

// DryRunPlan prints the command classes that would run for a T2 install (no mutation).
func DryRunPlan(model, disk string, internal bool) []string {
	lines := []string{
		fmt.Sprintf("target model: %s (T2)", model),
		fmt.Sprintf("disk: %s (%s)", disk, map[bool]string{true: "internal", false: "external"}[internal]),
		"disk preflight: partition scheme GUID, free space, adjacent container space, local snapshots",
		"EFI: OCLP OpenCore base + hao opencore-t2 (T2TahoeFixup, Wi-Fi injectors, csr-active-config 0x803)",
	}
	lines = append(lines, ManualPrerequisites()...)
	return lines
}

// JoinBlocks joins blocker messages for errors.
func JoinBlocks(blocks []string) string {
	return strings.Join(blocks, "; ")
}