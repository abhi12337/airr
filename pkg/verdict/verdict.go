// Package verdict holds the verdict format shared by every AIRR product (Check, Test, Secure, Migrate).
package verdict

import "time"

const (
	Pass   = "PASS"
	Review = "REVIEW"
	Fail   = "FAIL"
)

// Finding is one thing the tool noticed, with the evidence and a suggested fix.
type Finding struct {
	ID       string `json:"id"`
	Severity string `json:"severity"`
	Evidence string `json:"evidence"`
	Fix      string `json:"fix,omitempty"`
}

// Verdict is the machine-readable result an agent or a CI job can act on.
type Verdict struct {
	Tool     string    `json:"tool"`
	Verdict  string    `json:"verdict"`
	Findings []Finding `json:"findings"`
	Ran      string    `json:"ran"`
	Version  string    `json:"version"`
}

// New returns an empty PASS verdict stamped with the time and version.
func New(tool, version string) Verdict {
	return Verdict{Tool: tool, Verdict: Pass, Findings: []Finding{}, Ran: time.Now().UTC().Format(time.RFC3339), Version: version}
}

// Add records a finding and raises the verdict (PASS < REVIEW < FAIL).
func (v *Verdict) Add(f Finding, level string) {
	v.Findings = append(v.Findings, f)
	if rank(level) > rank(v.Verdict) {
		v.Verdict = level
	}
}

func rank(s string) int {
	switch s {
	case Fail:
		return 2
	case Review:
		return 1
	}
	return 0
}
