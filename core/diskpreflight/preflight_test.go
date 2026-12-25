package diskpreflight

import "testing"

func TestRejectMBR(t *testing.T) {
	r := Evaluate(Request{DiskID: "disk2", NeedBytes: 100e9, Partition: true}, Facts{
		WholeDisk: true, PartitionMap: "FDisk partition scheme", FreeBytes: 200e9,
	})
	if r.OK {
		t.Fatal("expected failure for MBR")
	}
}

func TestRejectSnapshots(t *testing.T) {
	r := Evaluate(Request{DiskID: "disk2"}, Facts{
		WholeDisk: true, PartitionMap: "GUID Partition Map",
		HasSnapshots: true, SnapshotCommand: "tmutil deletelocalsnapshots /",
	})
	if r.OK {
		t.Fatal("expected snapshot refusal")
	}
}

func TestDryRunPlanned(t *testing.T) {
	r := Evaluate(Request{DiskID: "disk2", DryRun: true, Partition: true}, Facts{
		WholeDisk: true, PartitionMap: "GUID Partition Map", FreeBytes: 200e9,
	})
	if !r.OK || len(r.Planned) == 0 {
		t.Fatalf("want ok dry-run plan, got %+v", r)
	}
}