// Command airr checks AI agents before they ship. First command: airr test.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/abhi12337/airr/internal/assure"
	"github.com/abhi12337/airr/internal/evals"
)

const version = "0.1.0-dev"

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "version", "--version":
		fmt.Println("airr", version)
	case "test":
		os.Exit(runTest(os.Args[2:]))
	default:
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `airr: check your AI agent before you ship it

  airr test <cases.json> --models mock:echo,openai:<model>,anthropic:<model>
            [--runs 3] [--workers 4] [--json out.json] [--html out.html] [--fail-on review|fail]
            [--save-baseline base.json] [--baseline base.json --max-drop 0] [--min-pass-rate 0.9]

Keys are read from OPENAI_API_KEY and ANTHROPIC_API_KEY. mock:echo|upper|empty needs no key.
Exit code: 0 PASS, 1 REVIEW or FAIL (per --fail-on, default fail), 2 bad input.`)
}

func runTest(args []string) int {
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	models := fs.String("models", "", "comma-separated provider:model list")
	runs := fs.Int("runs", 3, "runs per case per model")
	workers := fs.Int("workers", 4, "parallel calls")
	jsonOut := fs.String("json", "", "write the verdict + report as JSON")
	htmlOut := fs.String("html", "", "write a shareable HTML report")
	failOn := fs.String("fail-on", "fail", "exit 1 on: review or fail")
	saveBase := fs.String("save-baseline", "", "save this run as the known-good baseline")
	baseFile := fs.String("baseline", "", "compare with a saved baseline; a drop is a regression (FAIL)")
	maxDrop := fs.Float64("max-drop", 0, "allowed fall in a case's pass rate vs the baseline, 0..1")
	minPass := fs.Float64("min-pass-rate", 0, "FAIL if a model's overall pass rate is below this, 0..1")
	// allow the cases file before or after the flags
	var path string
	rest := args
	if len(rest) > 0 && !strings.HasPrefix(rest[0], "-") {
		path, rest = rest[0], rest[1:]
	}
	if err := fs.Parse(rest); err != nil {
		return 2
	}
	if path == "" && fs.NArg() > 0 {
		path = fs.Arg(0)
	}
	if path == "" || *models == "" {
		usage()
		return 2
	}
	suite, err := evals.LoadSuite(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 2
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	rep, err := evals.Run(ctx, suite, strings.Split(*models, ","), *runs, *workers)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 2
	}
	rep.Table(os.Stdout)
	v := rep.Verdict(version)
	if *baseFile != "" {
		base, err := evals.LoadReport(*baseFile)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			return 2
		}
		for _, f := range evals.Gate(base, rep, *maxDrop, 0) {
			lvl := assure.Fail
			if f.Severity == "review" {
				lvl = assure.Review
			}
			v.Add(f, lvl)
		}
	}
	if *minPass > 0 {
		for _, f := range evals.Gate(evals.Report{}, rep, 0, *minPass) {
			v.Add(f, assure.Fail)
		}
	}
	if *saveBase != "" {
		if err := evals.SaveReport(*saveBase, rep); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			return 2
		}
		fmt.Println("Baseline saved:", *saveBase)
	}
	fmt.Printf("\nVerdict: %s (%d finding(s))\n", v.Verdict, len(v.Findings))
	if *jsonOut != "" {
		b, _ := json.MarshalIndent(map[string]any{"verdict": v, "report": rep}, "", "  ")
		if err := os.WriteFile(*jsonOut, b, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			return 2
		}
	}
	if *htmlOut != "" {
		f, err := os.Create(*htmlOut)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			return 2
		}
		defer f.Close()
		if err := rep.HTML(f); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			return 2
		}
	}
	if v.Verdict == "FAIL" || (*failOn == "review" && v.Verdict == "REVIEW") {
		return 1
	}
	return 0
}
