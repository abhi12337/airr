// Package report renders a test report for the terminal and as a shareable HTML page.
package report

import (
	"fmt"
	"html/template"
	"io"
	"strings"

	"github.com/abhi12337/airr/internal/product/evals"
)

// Table prints a side-by-side pass-rate comparison for the terminal.
func Table(w io.Writer, r evals.Report) {
	fmt.Fprintf(w, "Suite: %s   (%d run(s) per case)\n\n", r.Suite, r.Runs)
	fmt.Fprintf(w, "%-40s %s\n", "MODEL", "PASS RATE")
	for _, m := range r.Models {
		fmt.Fprintf(w, "%-40s %5.1f%%\n", m.Model, m.PassRate*100)
	}
	fmt.Fprintln(w)
	for _, m := range r.Models {
		bad := 0
		for _, c := range m.Cases {
			if c.Passes < c.Runs {
				if bad == 0 {
					fmt.Fprintf(w, "%s: cases that did not pass every run\n", m.Model)
				}
				bad++
				note := ""
				switch {
				case c.Errors > 0:
					note = "error: " + c.LastError
				case c.Flaky:
					note = "flaky"
				default:
					note = "answer: " + strings.ReplaceAll(c.LastOutput, "\n", " ")
				}
				fmt.Fprintf(w, "  %-20s %d/%d  %s\n", c.ID, c.Passes, c.Runs, note)
			}
		}
		if bad == 0 {
			fmt.Fprintf(w, "%s: every case passed every run\n", m.Model)
		}
	}
}

var page *template.Template

func init() {
	page = template.Must(template.New("r").Funcs(template.FuncMap{"pct": func(f float64) float64 { return f * 100 }}).Parse(pageSrc()))
}

func pageSrc() string {
	return `<!doctype html><html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1"><title>AIRR test report: {{.Suite}}</title>
<style>body{font:16px/1.5 system-ui,sans-serif;max-width:860px;margin:32px auto;padding:0 16px;color:#1b2430}
table{border-collapse:collapse;width:100%;margin:12px 0 28px}th,td{border:1px solid #d9d2c3;padding:8px 10px;text-align:left}
th{background:#f8f1e4}.ok{color:#0f7a4a}.bad{color:#b42318}.mid{color:#a15c07}small{color:#6a7280}</style></head><body>
<h1>AIRR test report</h1><p><b>{{.Suite}}</b> · {{.Runs}} run(s) per case</p>
{{range .Models}}<h2>{{.Model}}: {{printf "%.1f" (pct .PassRate)}}% passed</h2>
<table><tr><th>Case</th><th>Passed</th><th>Notes</th></tr>
{{range .Cases}}<tr><td>{{.ID}}</td><td class="{{if eq .Passes .Runs}}ok{{else if .Passes}}mid{{else}}bad{{end}}">{{.Passes}}/{{.Runs}}</td>
<td>{{if .LastError}}error: {{.LastError}}{{else if .Flaky}}flaky{{else if .LastOutput}}answer: {{.LastOutput}}{{end}}</td></tr>{{end}}</table>{{end}}
<p><small>Made with AIRR (AI Review Ready). A report of what was tested and what was found. It does not promise that anything is safe.</small></p>
</body></html>`
}

// HTML writes a standalone, shareable report. All values are escaped by html/template.
func HTML(w io.Writer, r evals.Report) error { return page.Execute(w, r) }
