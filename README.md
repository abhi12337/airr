# airr

Check your AI agent before you ship it. Part of AI Review Ready (aireviewready.in).

    airr test examples/cases.json --models mock:echo,openai:<model>,anthropic:<model> --runs 3 --html report.html

Keys: OPENAI_API_KEY, ANTHROPIC_API_KEY (yours, read from the environment, never stored). `mock:echo|upper|empty` needs no key.
Output: a pass-rate table, a PASS / REVIEW / FAIL verdict, optional JSON and HTML report.
Status: 0.1.0-dev. It reports what was tested and what was found. It does not promise that anything is safe.

## Quality gate

Save a known-good run, then fail CI when quality drops:

```
airr test cases.json --models openai:<model> --runs 5 --save-baseline baseline.json
airr test cases.json --models openai:<model> --runs 5 --baseline baseline.json --max-drop 0.2
airr test cases.json --models openai:<model> --min-pass-rate 0.9
```

- `--baseline`: each case's pass rate is compared with the baseline. A fall bigger than `--max-drop` is a regression and the verdict is FAIL (exit code 1).
- `--min-pass-rate`: FAIL if a model's overall pass rate is below the floor.
- A case or model missing from the current run is REVIEW, never silently ignored.
- With few `--runs`, a drop can be chance. The finding shows the counts so you can judge.
