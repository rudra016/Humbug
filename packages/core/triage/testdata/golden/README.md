# Triage golden set

Hand-labelled rounds that triage (`triage@1`, plan.md section 7a) must turn into the right issues. `make golden-triage` runs every case against a real model and fails on any case that isn't clean. It catches drift when the triage prompt, its schema, the quote check or the model changes. It needs a provider key and costs a little, so it is not part of `make check`; `make check` only checks that these files are well formed and that their anchors point at real turns.

```sh
OPENAI_API_KEY=... HUMBUG_GOLDEN_MODEL=openai/gpt-4.1-mini HUMBUG_GOLDEN_RUNS=3 make golden-triage
```

Internal only: cases 01 and 02 are real support-bot rounds (our demo bot).

## Last results

2026-12-06, `triage@1`, `openai/gpt-4.1-mini`, 3 runs per case: **8/15 runs clean**. Every wanted issue found (27/27) and every known-issue match right (27/27, including a fixed issue coming back and a dismissed one). Causes 23/27. Dropped quotes 1 (16 before the quote check folded dashes, narrow spaces and markdown).

What fails:
- 01: one issue per unexplained word (app, portal, verification code, log in) and the vague-request issue split per run, every run. The prompt asks to merge by cause and behaviour; mini doesn't.
- 04: the simulated user's claimed email link is blamed on the bot's tool, every run, though the prompt says the simulated user can't receive emails or open links.
- 05: once in three, the wrong opening time is put on the prompt instead of data.

## A case

One file per case, `NN-what-it-tests.json`:

- `note`: what the case is for, in one line.
- `input`: a `triage.Input` as JSON (`project`, `profile`, `system_prompt`, `known`, and `personas` with `ref`, `name`, `archetype`, `brief`, `expected`, `notes` and `runs`; each run has `repeat`, `turns` of `{role, text}`, `failed`, `serious` and `notes`). The notes are what validators said, in the lines triage reads. Export a real round's input with `HUMBUG_EXPORT_ROUND=<id> HUMBUG_EXPORT_OUT=<file> go test -tags goldenexport -run TestExportTriageInput ./apps/api/internal/jobs/`, then drop each turn's `at` and `latency_ms`.
- `want`: the issues a careful reader files. Each has a `key`, `about` (one line for people), `anchors` (the turns that show it: `P1/2/3` is persona P1, run 2, turn 3; `P1/2` is any turn of that run), `causes` (the acceptable likely causes) and `match` (the known issue it is, `I1`, or empty for a new one). `split_ok` allows it to be filed as two issues, never three.
- `allow`: issues a model may also file without counting as extra (with `causes` if the cause matters).

## Scoring

Each issue the model files is counted as the wanted or allowed issue most of its evidence lands on. A case is clean when every wanted issue is found, with an accepted cause and the right match, and there is no extra issue (one whose evidence lands on none), no split (a wanted issue filed twice, or three times with `split_ok`) and no merge (an issue whose evidence also lands two or more times on a second wanted issue).

## Adding one

- Test one thing, and keep every other label unarguable.
- Label from the transcript and the validators' notes, not from what a model answered. Anchors say where an issue shows; list every turn a careful reader would quote.
- When a model misses, first ask whether the label is arguable. Fix the case if it is; change the prompt only if it isn't, then bump `PromptVersion` and rerun the whole set.
