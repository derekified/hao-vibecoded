package t2

import "testing"

func intPtr(v int) *int { return &v }
func boolPtr(v bool) *bool { return &v }

func TestEvaluatePreflight_NonT2(t *testing.T) {
	r := EvaluatePreflight(HostState{HostModel: "MacBookPro9,2", TargetModel: "MacBookPro9,2"})
	if r.Status != PreflightNA {
		t.Fatalf("want not_applicable, got %s", r.Status)
	}
}

func TestEvaluatePreflight_MacBookPro154_BlocksExternalBoot(t *testing.T) {
	r := EvaluatePreflight(HostState{
		HostModel:           "MacBookPro15,4",
		TargetModel:         "MacBookPro15,4",
		CoprocessorVersion:  intPtr(CoprocessorVersion),
		BridgeBuild:         "24P6005",
		ExternalBootAllowed: boolPtr(false),
		SecureBootPolicy:    intPtr(0),
	})
	if !r.Blocked() {
		t.Fatal("expected block when external boot disallowed")
	}
}

func TestEvaluatePreflight_WarnLowBridge(t *testing.T) {
	r := EvaluatePreflight(HostState{
		HostModel:          "MacBookPro15,4",
		TargetModel:        "MacBookPro15,4",
		CoprocessorVersion: intPtr(CoprocessorVersion),
		BridgeBuild:        "21P6074",
		SecureBootPolicy:   intPtr(0),
		ExternalBootAllowed: boolPtr(true),
	})
	if r.Status != PreflightWarn {
		t.Fatalf("want warn, got %s", r.Status)
	}
}

func TestDryRunGuarantee(t *testing.T) {
	plan := DryRunPlan("MacBookPro15,4", "disk2", true)
	if len(plan) < 3 {
		t.Fatalf("dry-run plan too short: %v", plan)
	}
}