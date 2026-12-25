// Package diskpreflight validates disk layout before destructive GPT/APFS operations.
package diskpreflight

import (
	"fmt"
	"regexp"
	"strings"
)

// Request describes a planned disk operation for preflight and dry-run.
type Request struct {
	DiskID      string
	Internal    bool
	NeedBytes   int64
	Partition   bool // true when partitionDisk or resizeContainer will run
	DryRun      bool
}

// Issue is one failed check with remediation text.
type Issue struct {
	Code        string
	Message     string
	Remediation string
	Command     string
	ExitHint    int
}

// Result aggregates preflight outcome.
type Result struct {
	OK      bool
	Issues  []Issue
	Planned []string
}

var wholeDisk = regexp.MustCompile(`^disk[0-9]+$`)

// Check runs layout validations from diskutil/tmutil snapshots parsed by the caller.
type Facts struct {
	WholeDisk       bool
	Virtual         bool
	PartitionMap    string // GUID Partition Map, FDisk, MBR, etc.
	FreeBytes       int64
	HasSnapshots    bool
	SnapshotCommand string
	MountedPaths    []string
}

// Evaluate returns whether the operation may proceed.
func Evaluate(req Request, facts Facts) Result {
	var planned []string
	if req.DryRun {
		planned = append(planned, fmt.Sprintf("dry-run: no changes to %s", req.DiskID))
	}
	if req.Partition {
		planned = append(planned,
			fmt.Sprintf("diskutil partitionDisk /dev/%s GPT ...", req.DiskID),
		)
	}

	var issues []Issue
	if !wholeDisk.MatchString(req.DiskID) {
		issues = append(issues, Issue{
			Code: "disk.id", Message: "target is not a whole disk (diskN)",
			Remediation: "pass a whole-disk identifier such as disk2 from diskutil list",
		})
	}
	if !facts.WholeDisk {
		issues = append(issues, Issue{
			Code: "disk.whole", Message: "diskutil reports this is not a whole disk",
		})
	}
	if facts.Virtual {
		issues = append(issues, Issue{
			Code: "disk.virtual", Message: "refusing virtual disk (image or RAM disk)",
		})
	}
	pm := strings.ToUpper(facts.PartitionMap)
	if pm != "" && !strings.Contains(pm, "GUID") {
		issues = append(issues, Issue{
			Code:        "disk.scheme",
			Message:     fmt.Sprintf("partition map is %q, not GUID", facts.PartitionMap),
			Remediation: "back up and erase the disk with a GUID partition map (Disk Utility → View → Show All Devices → Erase → GUID)",
		})
	}
	if req.NeedBytes > 0 && facts.FreeBytes > 0 && facts.FreeBytes < req.NeedBytes {
		issues = append(issues, Issue{
			Code:    "disk.space",
			Message: fmt.Sprintf("need %.1f GB free, have %.1f GB", float64(req.NeedBytes)/1e9, float64(facts.FreeBytes)/1e9),
		})
	}
	if facts.HasSnapshots {
		issues = append(issues, Issue{
			Code:        "apfs.snapshots",
			Message:     "local APFS snapshots are present",
			Remediation: "delete local snapshots, then retry",
			Command:     facts.SnapshotCommand,
		})
	}
	for _, m := range facts.MountedPaths {
		if m != "" {
			issues = append(issues, Issue{
				Code:        "volume.mounted",
				Message:     fmt.Sprintf("volume %q is still mounted", m),
				Remediation: fmt.Sprintf("diskutil unmount %q", m),
			})
		}
	}

	return Result{
		OK:      len(issues) == 0,
		Issues:  issues,
		Planned: planned,
	}
}

// FormatIssues renders issues for CLI output.
func FormatIssues(issues []Issue) string {
	var b strings.Builder
	for _, i := range issues {
		fmt.Fprintf(&b, "%s: %s\n", i.Code, i.Message)
		if i.Remediation != "" {
			fmt.Fprintf(&b, "  fix: %s\n", i.Remediation)
		}
		if i.Command != "" {
			fmt.Fprintf(&b, "  run: %s\n", i.Command)
		}
	}
	return b.String()
}