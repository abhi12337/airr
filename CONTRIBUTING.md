# Contributing to airr

airr checks AI agents before they ship. It is open source (MIT) and written in Go.
The tools are built for AI agents as users as well as people: structured verdicts, no prompts, no interactive steps.

## Set up
- Go 1.27 or newer.
- `go vet ./... && go test ./...` must pass. CI runs `gofmt`, vet, tests, and a demo run with the offline mock model.
- No API key is needed for development. Use `mock:echo`, `mock:upper` or `mock:empty`.

## Layout
- `cmd/airr/`: thin entry point. All logic lives in `internal/`.
- `internal/cli/`: one file per command (`test.go` today; `check`, `migrate`, `secure` later).
- `internal/product/`: one folder per product. `evals/` is the Test product (cases, rules, runner, quality gate). New products get their own folder when they have real code.
- `internal/provider/`: mock, OpenAI and Anthropic connections.
- `internal/report/`: terminal and HTML reports.
- `pkg/verdict/`: the shared PASS / REVIEW / FAIL format. It is public so other tools and agents can import it. Every AIRR product returns it.
- `schemas/`: JSON Schema for the verdict (to be added).
- `examples/`, `docs/`: demo cases and project docs.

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
