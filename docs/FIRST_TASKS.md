# First tasks

Each task is small and can be done without any API key.

1. **Test the real providers with a fake server.** `openai:` and `anthropic:` are written but have never been run against the real APIs. Make the base URL configurable, then add tests using `net/http/httptest` that check the request shape, headers, a normal reply, an error status, and a timeout. A provider error must map to REVIEW.
2. **GitHub Action.** Add `action.yml` (composite) so a repo can run `airr test` with `baseline`, `max-drop` and `min-pass-rate` inputs and fail the job on FAIL. Add a usage example to the README.
3. **OpenAI-compatible provider.** Let `compat:<model>` use a custom base URL (`AIRR_BASE_URL`) so local servers such as Ollama work with no cost.
4. **New rule: `json_schema`.** Validate a model reply against a small JSON schema (types, required fields). Tests for pass, fail and invalid JSON.
5. **JSONL cases.** Load a `.jsonl` file as a suite, one case per line, with a clear error that names the line number.
6. **LLM judge rule (design first).** Write a short design note in `docs/JUDGE.md`: judge prompt, structured output, how a judge failure maps to REVIEW, and how we record the judge model and prompt version. Do not build it until the note is agreed.

Open a pull request per task. Keep it small.
