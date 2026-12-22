package evals

import (
	"context"
	"sort"
	"sync"

	"github.com/abhi12337/airr/internal/provider"
	"github.com/abhi12337/airr/pkg/verdict"
)

type CaseResult struct {
	ID         string `json:"id"`
	Runs       int    `json:"runs"`
	Passes     int    `json:"passes"`
	Errors     int    `json:"errors"`
	Flaky      bool   `json:"flaky"`
	LastOutput string `json:"last_output,omitempty"`
	LastError  string `json:"last_error,omitempty"`
}

type ModelResult struct {
	Model    string       `json:"model"`
	PassRate float64      `json:"pass_rate"`
	Cases    []CaseResult `json:"cases"`
}

type Report struct {
	Suite  string        `json:"suite"`
	Runs   int           `json:"runs_per_case"`
	Models []ModelResult `json:"models"`
}

// Run executes every case `runs` times on every model, `workers` calls at a time.
func Run(ctx context.Context, s Suite, models []string, runs, workers int) (Report, error) {
	if runs < 1 {
		runs = 1
	}
	if workers < 1 {
		workers = 4
	}
	rep := Report{Suite: s.Name, Runs: runs}
	for _, spec := range models {
		p, model, err := provider.New(spec)
		if err != nil {
			return rep, err
		}
		results := make([]CaseResult, len(s.Cases))
		var mu sync.Mutex
		var wg sync.WaitGroup
		sem := make(chan struct{}, workers)
		for i, c := range s.Cases {
			results[i] = CaseResult{ID: c.ID, Runs: runs}
			for r := 0; r < runs; r++ {
				wg.Add(1)
				sem <- struct{}{}
				go func(i int, c Case) {
					defer wg.Done()
					defer func() { <-sem }()
					out, err := p.Complete(ctx, model, c.Input)
					ok := false
					if err == nil {
						ok, _ = Check(c.Expect, out)
					}
					mu.Lock()
					defer mu.Unlock()
					cr := &results[i]
					switch {
					case err != nil:
						cr.Errors++
						cr.LastError = err.Error()
					case ok:
						cr.Passes++
					default:
						cr.LastOutput = trim(out, 300)
					}
				}(i, c)
			}
		}
		wg.Wait()
		total, passed := 0, 0
		for i := range results {
			cr := &results[i]
			cr.Flaky = cr.Passes > 0 && cr.Passes+cr.Errors < cr.Runs
			total += cr.Runs
			passed += cr.Passes
		}
		sort.SliceStable(results, func(a, b int) bool { return results[a].ID < results[b].ID })
		mr := ModelResult{Model: spec, Cases: results}
		if total > 0 {
			mr.PassRate = float64(passed) / float64(total)
		}
		rep.Models = append(rep.Models, mr)
	}
	return rep, nil
}

// Verdict turns a report into the shared PASS / REVIEW / FAIL format.
// Default policy: any provider error or flaky case -> REVIEW; any case that never passes -> FAIL.
func (r Report) Verdict(version string) verdict.Verdict {
	v := verdict.New("test", version)
	for _, m := range r.Models {
		for _, c := range m.Cases {
			switch {
			case c.Errors > 0:
				v.Add(verdict.Finding{ID: m.Model + "/" + c.ID, Severity: "review", Evidence: "provider error: " + c.LastError, Fix: "Check the key, model name and network, then re-run."}, verdict.Review)
			case c.Passes == 0:
				v.Add(verdict.Finding{ID: m.Model + "/" + c.ID, Severity: "fail", Evidence: "never passed in " + itoa(c.Runs) + " runs; last answer: " + c.LastOutput, Fix: "Fix the prompt or the expected rule, then re-run."}, verdict.Fail)
			case c.Passes < c.Runs:
				v.Add(verdict.Finding{ID: m.Model + "/" + c.ID, Severity: "review", Evidence: "flaky: passed " + itoa(c.Passes) + " of " + itoa(c.Runs) + " runs", Fix: "Make the prompt more specific or lower the temperature."}, verdict.Review)
			}
		}
	}
	return v
}

func trim(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}
