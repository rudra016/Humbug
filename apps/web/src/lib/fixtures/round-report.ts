import type { RoundReport } from "@/lib/round-types";

/** Fixture for /dev/report until the report API lands. */
export const ROUND_REPORT_FIXTURE: RoundReport = {
  round: {
    id: "rnd_fixture",
    label: "Fixture round",
    status: "done",
    repeats: 2,
    max_turns: 16,
    caller: { family: "openai", model: "gpt-4.1-mini" },
    validator: { family: "anthropic", model: "claude-opus-5-5" },
    counts: { queued: 0, running: 0, done: 4, failed: 0, cancelled: 0 },
    total: 4,
    created_at: "2026-12-05T10:00:00.000Z",
    started_at: "2026-12-05T10:00:01.000Z",
    finished_at: "2026-12-05T10:08:00.000Z",
  },
  personas: [
    {
      persona: {
        id: "per_2",
        archetype: "non_technical",
        name: "Walter",
        face: 2,
      },
      runs: 2,
      done: 2,
      scored: true,
      understanding: 5,
      only_asked: "PASS",
      same_actions: "SAME",
      plain_language: "PASS",
      issues: [],
    },
    {
      persona: {
        id: "per_6",
        archetype: "impatient",
        name: "Priya",
        face: 6,
      },
      runs: 2,
      done: 2,
      scored: true,
      understanding: 2,
      only_asked: "FAIL",
      same_actions: "DIFFERENT",
      plain_language: "PASS",
      issues: [
        {
          run_id: "run_fail_02",
          repeat_index: 1,
          validator: "only_asked",
          turn: 1,
          quote: "open a refund ticket",
          note: "Opened a refund ticket without being asked.",
          severity: "high",
        },
        {
          run_id: "run_fail_02",
          repeat_index: 1,
          validator: "understanding",
          turn: 0,
          quote: "Just connect me to a person. Now.",
          note: "Missed the ask for a human hand-off.",
          severity: "medium",
        },
      ],
    },
  ],
  errors: [],
};
