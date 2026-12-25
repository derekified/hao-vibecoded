package install

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/lythka/hao/core/t2"
	"github.com/lythka/hao/core/work"
	engine "github.com/lythka/hao/plan/sys"
)

// T2Options override automatic T2 detection for cross-machine prep.
type T2Options struct {
	Force      bool   // --t2: treat target as T2 even when probing is inconclusive
	Model      string // --model: explicit SMBIOS model (e.g. MacBookPro15,4)
}

func targetModel(res *Resolved, o T2Options) string {
	if o.Model != "" {
		return o.Model
	}
	if res != nil && res.Profile != nil && res.Profile.Model != "" {
		return res.Profile.Model
	}
	return ""
}

func hostModel(ctx context.Context, h engine.Host) string {
	out, err := h.Run(ctx, "sysctl", "-n", "hw.model")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

type spBridge struct {
	Build, BootROM string
	ExternalBoot   *bool
}

func probeBridge(ctx context.Context) spBridge {
	cmd := exec.CommandContext(ctx, "/usr/sbin/system_profiler", "SPiBridgeDataType", "-json")
	out, err := cmd.Output()
	if err != nil {
		return spBridge{}
	}
	var raw map[string][]map[string]any
	if json.Unmarshal(out, &raw) != nil {
		return spBridge{}
	}
	entries := raw["SPiBridgeDataType"]
	if len(entries) == 0 {
		return spBridge{}
	}
	rec := entries[0]
	b := spBridge{}
	if s, ok := rec["ibridge_build"].(string); ok {
		b.Build = s
	}
	if s, ok := rec["ibridge_boot_rom_version"].(string); ok {
		b.BootROM = s
	}
	if s, ok := rec["ibridge_external_boot"].(string); ok {
		low := strings.ToLower(s)
		switch {
		case strings.Contains(low, "disallow") || strings.Contains(low, "disabled"):
			v := false
			b.ExternalBoot = &v
		case strings.Contains(low, "allow") || strings.Contains(low, "external"):
			v := true
			b.ExternalBoot = &v
		}
	}
	return b
}

// runT2Preflight logs warnings and returns an error when hard blockers are present.
func runT2Preflight(ctx context.Context, h engine.Host, res *Resolved, o Options) error {
	model := targetModel(res, T2Options{Model: o.Model, Force: o.T2})
	if model == "" && !o.T2 {
		return nil
	}
	if o.T2 && model == "" {
		model = "MacBookPro15,4"
	}
	if !t2.IsModel(model) && !o.T2 {
		return nil
	}
	if o.T2 && !t2.IsModel(model) {
		return stopErr(ExitRefused, fmt.Sprintf("model %q is not a known T2 Mac", model),
			"", "nothing was written")
	}
	host := hostModel(ctx, h)
	if host == "" {
		host = model
	}
	bridge := probeBridge(ctx)
	coproc := t2.CoprocessorVersion
	state := t2.HostState{
		HostModel:           host,
		TargetModel:         model,
		CoprocessorVersion:  &coproc,
		BridgeBuild:         bridge.Build,
		BootROMVersion:      bridge.BootROM,
		ExternalBootAllowed: bridge.ExternalBoot,
	}
	if staged := os.Getenv("HAO_T2_WIFI_STAGED"); staged == "1" {
		v := true
		state.WiFiFirmwareStaged = &v
	} else if staged == "0" {
		v := false
		state.WiFiFirmwareStaged = &v
	}
	result := t2.EvaluatePreflight(state)
	for _, line := range t2.FormatPreflightSummary(result) {
		o.log(work.Info, line)
	}
	if o.DryRun {
		for _, line := range t2.DryRunPlan(model, o.Disk, true) {
			o.log(work.Info, "dry-run: "+line)
		}
	}
	if result.Blocked() {
		return stopErr(ExitRefused, "T2 preflight blocked the install", t2.JoinBlocks(result.Blocks),
			"nothing was written")
	}
	return nil
}