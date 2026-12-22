# Contributing to airr

airr checks AI agents before they ship. It is open source (MIT) and written in Go.
The tools are built for AI agents as users as well as people: structured verdicts, no prompts, no interactive steps.

## Set up
- Go 1.27 or newer.
- `go vet ./... && go test ./...` must pass. CI runs `gofmt`, vet, tests, and a demo run with the offline mock model.
- No API key is needed for development. Use `mock:echo`, `mock:upper` or `mock:empty`.

## Layout
- `cmd/airr/main.go`: the CLI (`airr test`, `airr version`).
- `internal/assure/`: the shared verdict format (PASS / REVIEW / FAIL, findings with evidence and a fix). Every future AIRR tool returns this.
- `internal/evals/`: test cases and rules (`cases.go`), providers (`provider.go`), the runner (`run.go`), the quality gate (`gate.go`), reports (`report.go`).

## Rules we keep
1. A provider error is never a PASS. It is REVIEW.
2. A case that sometimes passes is flaky (REVIEW), not PASS.
3. Say "tested for X". Never claim a result means an agent is "secure" or "safe".
4. Escape all model output in HTML reports.
5. Keys come from the user's environment only. Never log or store them.
6. No outside dependencies unless there is a strong reason.
7. Every change ships with a test. Say plainly what was and was not verified.

## Good first tasks
See [docs/FIRST_TASKS.md](docs/FIRST_TASKS.md).
