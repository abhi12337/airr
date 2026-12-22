package evals

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/abhi12337/airr/pkg/verdict"
)

// SaveReport writes a report as JSON so a later run can use it as a baseline.
func SaveReport(path string, r Report) error {
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

// LoadReport reads a report saved by SaveReport (or the "report" key of --json output).
func LoadReport(path string) (Report, error) {
	var r Report
	b, err := os.ReadFile(path)
	if err != nil {
		return r, err
	}
	var wrapped struct {
		Report *Report `json:"report"`
	}
	if json.Unmarshal(b, &wrapped) == nil && wrapped.Report != nil {
		return *wrapped.Report, nil
	}
	if err := json.Unmarshal(b, &r); err != nil {
		return r, fmt.Errorf("baseline %s: %w", path, err)
	}
	if len(r.Models) == 0 {
		return r, fmt.Errorf("baseline %s has no models", path)
	}
	return r, nil
}

func rate(c CaseResult) float64 {
	if c.Runs == 0 {
		return 0
	}
	return float64(c.Passes) / float64(c.Runs)
}

// Gate compares the current report with a baseline and applies the quality rules.
// maxDrop: a case whose pass rate falls by more than this (0..1) is a regression -> FAIL.
// minPass: if > 0, any model whose overall pass rate is below it -> FAIL.
// A case or model missing from the current run is REVIEW, never silently ignored.
// New cases (not in the baseline) are not compared. Small run counts are noisy: with
// few runs, a drop can be chance, so the evidence states the run counts.
func Gate(base, cur Report, maxDrop, minPass float64) []verdict.Finding {
	var out []verdict.Finding
	add := func(f verdict.Finding) { out = append(out, f) }
	curModels := map[string]ModelResult{}
	for _, m := range cur.Models {
		curModels[m.Model] = m
	}
	for _, bm := range base.Models {
		cm, ok := curModels[bm.Model]
		if !ok {
			add(verdict.Finding{ID: "gate/" + bm.Model, Severity: "review", Evidence: "model is in the baseline but was not run now", Fix: "Run it, or save a new baseline."})
			continue
		}
		curCases := map[string]CaseResult{}
		for _, c := range cm.Cases {
			curCases[c.ID] = c
		}
		for _, bc := range bm.Cases {
			cc, ok := curCases[bc.ID]
			if !ok {
				add(verdict.Finding{ID: "gate/" + bm.Model + "/" + bc.ID, Severity: "review", Evidence: "case is in the baseline but missing now", Fix: "Restore the case, or save a new baseline."})
				continue
			}
			drop := rate(bc) - rate(cc)
			if drop > maxDrop+1e-9 {
				add(verdict.Finding{
					ID:       "regression/" + bm.Model + "/" + bc.ID,
					Severity: "fail",
					Evidence: fmt.Sprintf("pass rate fell from %d/%d to %d/%d", bc.Passes, bc.Runs, cc.Passes, cc.Runs),
					Fix:      "Check what changed in the prompt, model or code. Use more --runs if the counts are small.",
				})
			}
		}
	}
	if minPass > 0 {
		for _, m := range cur.Models {
			if m.PassRate+1e-9 < minPass {
				add(verdict.Finding{
					ID:       "floor/" + m.Model,
					Severity: "fail",
					Evidence: fmt.Sprintf("overall pass rate %.0f%% is below the required %.0f%%", m.PassRate*100, minPass*100),
					Fix:      "Fix the failing cases or lower --min-pass-rate on purpose.",
				})
			}
		}
	}
	return out
}
