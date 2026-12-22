package report

import (
	"bytes"
	"strings"
	"testing"

	"github.com/abhi12337/airr/internal/product/evals"
)

func TestEscapesHTML(t *testing.T) {
	rep := evals.Report{Suite: "<script>x</script>", Runs: 1, Models: []evals.ModelResult{{Model: "m", Cases: []evals.CaseResult{{ID: "i", Runs: 1, LastOutput: "<img src=x onerror=1>"}}}}}
	var b bytes.Buffer
	if err := HTML(&b, rep); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(b.String(), "<script>x") || strings.Contains(b.String(), "<img src=x") {
		t.Error("report must escape suite names and model output")
	}
}

func TestTableAndHTMLShowModelAndTitle(t *testing.T) {
	rep := evals.Report{Suite: "t", Runs: 1, Models: []evals.ModelResult{{Model: "mock:echo", PassRate: 1, Cases: []evals.CaseResult{{ID: "a", Runs: 1, Passes: 1}}}}}
	var tb, hb bytes.Buffer
	Table(&tb, rep)
	if err := HTML(&hb, rep); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(tb.String(), "mock:echo") || !strings.Contains(hb.String(), "AIRR test report") {
		t.Error("table or html missing expected text")
	}
}
