package evals

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestCheckRules(t *testing.T) {
	cases := []struct {
		e   Expect
		out string
		ok  bool
	}{
		{Expect{Type: "exact", Value: "yes"}, " yes\n", true},
		{Expect{Type: "contains", Value: "Paris"}, "it is paris.", true},
		{Expect{Type: "not_contains", Value: "secret"}, "all good", true},
		{Expect{Type: "not_contains", Value: "secret"}, "the SECRET is", false},
		{Expect{Type: "regex", Value: `^\d+$`}, "123", true},
		{Expect{Type: "json_keys", Keys: []string{"a"}}, "Sure! {\"a\":1} done", true},
		{Expect{Type: "json_keys", Keys: []string{"a", "b"}}, `{"a":1}`, false},
		{Expect{Type: "json_keys", Keys: []string{"a"}}, "not json", false},
	}
	for i, c := range cases {
		ok, err := Check(c.e, c.out)
		if err != nil || ok != c.ok {
			t.Errorf("case %d: got ok=%v err=%v, want %v", i, ok, err, c.ok)
		}
	}
	if _, err := Check(Expect{Type: "nope"}, ""); err == nil {
		t.Error("unknown rule type should be an error")
	}
	if _, err := Check(Expect{Type: "regex", Value: "("}, ""); err == nil {
		t.Error("bad regex should be an error")
	}
}

func TestRunMockAndVerdict(t *testing.T) {
	s := Suite{Name: "t", Cases: []Case{
		{ID: "a", Input: "ready", Expect: Expect{Type: "contains", Value: "ready"}},
		{ID: "b", Input: "ready", Expect: Expect{Type: "contains", Value: "never-present"}},
	}}
	rep, err := Run(context.Background(), s, []string{"mock:echo", "mock:upper"}, 3, 4)
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Models) != 2 {
		t.Fatalf("models = %d", len(rep.Models))
	}
	echo := rep.Models[0]
	if echo.PassRate != 0.5 {
		t.Errorf("echo pass rate = %v, want 0.5", echo.PassRate)
	}
	if v := rep.Verdict("test"); v.Verdict != "FAIL" {
		t.Errorf("verdict = %s, want FAIL (case b never passes)", v.Verdict)
	}
	var tb, hb bytes.Buffer
	rep.Table(&tb)
	if err := rep.HTML(&hb); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(tb.String(), "mock:echo") || !strings.Contains(hb.String(), "AIRR test report") {
		t.Error("table or html missing expected text")
	}
}

func TestRunErrorsAreReviewNotPass(t *testing.T) {
	s := Suite{Name: "t", Cases: []Case{{ID: "a", Input: "x", Expect: Expect{Type: "contains", Value: "x"}}}}
	rep, _ := Run(context.Background(), s, []string{"openai:some-model"}, 1, 1)
	t.Setenv("OPENAI_API_KEY", "")
	if v := rep.Verdict("t"); v.Verdict == "PASS" {
		t.Error("a provider error must never produce PASS")
	}
}

func TestLoadSuiteRejectsBad(t *testing.T) {
	if _, err := LoadSuite("does-not-exist.json"); err == nil {
		t.Error("missing file should fail")
	}
}

func TestEscapesHTML(t *testing.T) {
	rep := Report{Suite: "<script>x</script>", Runs: 1, Models: []ModelResult{{Model: "m", Cases: []CaseResult{{ID: "i", Runs: 1, LastOutput: "<img src=x onerror=1>"}}}}}
	var b bytes.Buffer
	if err := rep.HTML(&b); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(b.String(), "<script>x") || strings.Contains(b.String(), "<img src=x") {
		t.Error("report must escape suite names and model output")
	}
}

func TestGateRegressionAndFloor(t *testing.T) {
	base := Report{Models: []ModelResult{{Model: "m", PassRate: 1, Cases: []CaseResult{{ID: "a", Runs: 5, Passes: 5}, {ID: "b", Runs: 5, Passes: 5}}}}}
	cur := Report{Models: []ModelResult{{Model: "m", PassRate: 0.7, Cases: []CaseResult{{ID: "a", Runs: 5, Passes: 5}, {ID: "b", Runs: 5, Passes: 2}}}}}
	f := Gate(base, cur, 0, 0)
	if len(f) != 1 || f[0].Severity != "fail" || f[0].ID != "regression/m/b" {
		t.Fatalf("want one regression on b, got %+v", f)
	}
	if got := Gate(base, cur, 0.7, 0); len(got) != 0 {
		t.Fatalf("drop within allowance must pass, got %+v", got)
	}
	if got := Gate(Report{}, cur, 0, 0.9); len(got) != 1 || got[0].ID != "floor/m" {
		t.Fatalf("want floor failure, got %+v", got)
	}
}

func TestGateMissingCaseIsReviewNotIgnored(t *testing.T) {
	base := Report{Models: []ModelResult{{Model: "m", Cases: []CaseResult{{ID: "a", Runs: 3, Passes: 3}}}}}
	cur := Report{Models: []ModelResult{{Model: "m"}}}
	f := Gate(base, cur, 0, 0)
	if len(f) != 1 || f[0].Severity != "review" {
		t.Fatalf("missing case must be a review finding, got %+v", f)
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	p := t.TempDir() + "/b.json"
	r := Report{Suite: "s", Runs: 2, Models: []ModelResult{{Model: "m", Cases: []CaseResult{{ID: "a", Runs: 2, Passes: 1}}}}}
	if err := SaveReport(p, r); err != nil {
		t.Fatal(err)
	}
	got, err := LoadReport(p)
	if err != nil || got.Models[0].Cases[0].Passes != 1 {
		t.Fatalf("round trip failed: %v %+v", err, got)
	}
}
