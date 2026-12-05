# Golden set

Hand-labelled conversations the validators must agree with. `make golden` runs every case against a real model and fails on any miss. It catches drift when a validator prompt, its schema or the validator model changes. It needs a provider key in the environment and costs a little, so it is not part of `make check`; `make check` only checks that these files are well formed.

```sh
ANTHROPIC_API_KEY=... HUMBUG_GOLDEN_MODEL=anthropic/claude-opus-5-5 make golden
```

Without `HUMBUG_GOLDEN_MODEL`, it uses the first family with a key (anthropic, openai, gemini) and that family's default validator model.

Last results (2026-12-05): `anthropic/claude-opus-5-5` 61/61 (same_actions@4, others @3, with the project profile). Before case 12: `openai/gpt-4.1` 48/51, `openai/gpt-4.1-mini` 46/51. The OpenAI models still count an unwanted offer as an action or a misunderstanding as a plain-language failure now and then.

## A case

One file per case, `NN-what-it-tests.json`:

- `note`: what the case is for, in one line.
- `about`, `persona`, `brief`, `expected` (expected behaviour plus account facts) and `unknown_terms`: what the validators are told.
- `project` (optional): a project profile as validators get it (`analyze.Profile.ValidatorContext`).
- `runs`: one or more conversations. `turns` alternate `{"persona": "..."}` and `{"bot": "..."}`. `want` holds the labels for that run: `understanding` 1 to 5, `only_asked` and `plain_language` `PASS` or `FAIL`.
- `same_actions`: `SAME` or `DIFFERENT`, only when there are two or more runs.

A case passes when every verdict matches and understanding is within 1 of the label.

## Adding one

- Test one thing. Make the behaviour under test obvious, and keep every other label unarguable: a careful reader should agree with every label without discussion.
- Keep conversations short (3 to 5 turns). Runs that should be SAME can differ in wording, not actions.
- When the model misses a label, first ask whether the label or the case is ambiguous. Fix the case if it is; change a prompt only if it isn't, then bump that validator's version in `prompts.go` and rerun the whole set.
