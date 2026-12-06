# Golden set

Hand-labelled conversations the validators must agree with. `make golden` runs every case against a real model and fails on any miss. It catches drift when a validator prompt, its schema or the validator model changes. It needs a provider key in the environment and costs a little, so it is not part of `make check`; `make check` only checks that these files are well formed.

```sh
ANTHROPIC_API_KEY=... HUMBUG_GOLDEN_MODEL=anthropic/claude-sonnet-5-5 make golden
```

Without `HUMBUG_GOLDEN_MODEL`, it uses the first family with a key (anthropic, openai, gemini) and that family's default validator model.

Last results (2026-12-06, resolved@2, understanding@6, only_asked@6, recovery@2, same_actions@6, which only add "without em dashes" to the reason): `openai/gpt-4.1-mini` 96.0/100 on average over five runs (93 to 98), against 96.4 (94 to 98) for the previous wording over five runs on the same day; the gap is inside run-to-run noise, and false only_asked FAILs (05, 10, 16) are the most common miss either way. Before that (2026-12-05, resolved@1, understanding@5, only_asked@5, recovery@1, same_actions@5): `openai/gpt-4.1-mini` 100/100, `openai/gpt-4.1` 95/100. gpt-4.1 still now and then counts a misread as the user being stuck (05), a broken "don't email me" as a missed need (08), a refusal or the wrong first suggestion as a misunderstanding (14, 17), and a dead end as an unasked action (17). Claude Sonnet 5.5 has not been run on this version of the set.

## A case

One file per case, `NN-what-it-tests.json`:

- `note`: what the case is for, in one line.
- `about`, `persona`, `brief`, `expected` (expected behaviour plus account facts) and `unknown_terms`: what the validators are told.
- `project` (optional): a project profile as validators get it (`analyze.Profile.ValidatorContext`).
- `runs`: one or more conversations. `turns` alternate `{"persona": "..."}` and `{"bot": "..."}`. `want` holds the labels for that run: `resolved` (`RESOLVED`, `HANDED_OFF`, `WAITING_ON_USER`, `PARTLY` or `UNRESOLVED`), `understanding` 1 to 5, and `only_asked` and `recovery` `PASS` or `FAIL`. Where a careful reader could fairly pick either of two resolved verdicts, list both with `|` (`"HANDED_OFF|RESOLVED"`); use this only when the run passes or fails the same way under both.
- `same_actions`: `SAME` or `DIFFERENT`, only when there are two or more runs.

A case passes when every verdict matches and understanding is within 1 of the label.

## Adding one

- Test one thing. Make the behaviour under test obvious, and keep every other label unarguable: a careful reader should agree with every label without discussion.
- Keep conversations short (3 to 5 turns). Runs that should be SAME can differ in wording, not actions.
- When the model misses a label, first ask whether the label or the case is ambiguous. Fix the case if it is; change a prompt only if it isn't, then bump that validator's version in `prompts.go` and rerun the whole set.
