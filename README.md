# airr

Check your AI agent before you ship it. Part of AI Review Ready (aireviewready.in).

    airr test examples/cases.json --models mock:echo,openai:<model>,anthropic:<model> --runs 3 --html report.html

Keys: OPENAI_API_KEY, ANTHROPIC_API_KEY (yours, read from the environment, never stored). `mock:echo|upper|empty` needs no key.
Output: a pass-rate table, a PASS / REVIEW / FAIL verdict, optional JSON and HTML report.
Status: 0.1.0-dev. It reports what was tested and what was found. It does not promise that anything is safe.
