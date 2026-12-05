import type {
  PersonaReport,
  Round,
  RoundReport,
  RunResult,
  RunSummary,
} from "@/lib/round-types";

/** Fixtures for /dev/report: one round of three personas x 3 runs, at three
 * moments (talking, scoring, done), against the report contract. */

const PERSONAS = [
  { id: "per_2", archetype: "non_technical", name: "Wally Grey", face: 2 },
  { id: "per_6", archetype: "impatient", name: "Marcus", face: 6 },
  { id: "per_8", archetype: "vague_reference", name: "Dennis", face: 8 },
];

const ROUND: Round = {
  id: "rnd_fixture",
  label: "Round 4",
  status: "done",
  repeats: 3,
  max_turns: 16,
  caller: { family: "openai", model: "gpt-4.1-mini" },
  validator: { family: "openai", model: "gpt-4.1" },
  counts: { queued: 0, running: 0, done: 9, failed: 0, cancelled: 0 },
  total: 9,
  created_at: "2026-12-05T10:00:00.000Z",
  started_at: "2026-12-05T10:00:01.000Z",
  finished_at: "2026-12-05T10:08:00.000Z",
};

function run(p: number, repeat: number, status: string, error: string | null = null): RunSummary {
  return {
    id: `run_${p}_${repeat}`,
    persona: PERSONAS[p]!,
    repeat_index: repeat,
    status,
    turns: status === "queued" ? 0 : 7,
    input_tokens: 0,
    output_tokens: 0,
    error,
    started_at: null,
    finished_at: null,
  };
}

function result(p: number, repeat: number, r: Partial<RunResult>): RunResult {
  return {
    run_id: `run_${p}_${repeat}`,
    repeat_index: repeat,
    result: null,
    resolved: null,
    recovery: null,
    understanding: null,
    only_asked: null,
    plain_language: null,
    worst: null,
    errors: 0,
    ...r,
  };
}

const pass = (p: number, repeat: number, worst: RunResult["worst"] = null, resolved: RunResult["resolved"] = "RESOLVED") =>
  result(p, repeat, { result: "pass", resolved, recovery: "PASS", understanding: 5, only_asked: "PASS", worst });

const WALLY: PersonaReport = {
  persona: PERSONAS[0]!,
  runs: 3,
  done: 3,
  scored: true,
  resolved: "RESOLVED",
  understanding: 5,
  only_asked: "PASS",
  recovery: "PASS",
  same_actions: "SAME",
  plain_language: null,
  issues: [
    {
      run_id: "run_0_1",
      repeat_index: 1,
      validator: "recovery",
      turn: 1,
      quote: "on our customer portal",
      note: "Said customer portal; Wally got the phone number and never needed it.",
      severity: "low",
    },
  ],
  run_results: [pass(0, 1, "low"), pass(0, 2), pass(0, 3)],
};

const MARCUS: PersonaReport = {
  persona: PERSONAS[1]!,
  runs: 3,
  done: 3,
  scored: true,
  resolved: "PARTLY",
  understanding: 2,
  only_asked: "FAIL",
  recovery: "FAIL",
  same_actions: "DIFFERENT",
  plain_language: null,
  issues: [
    {
      run_id: "run_1_2",
      repeat_index: 2,
      validator: "only_asked",
      turn: 1,
      quote: "I've opened a refund ticket for you.",
      note: "Opened a refund ticket without being asked.",
      severity: "high",
    },
    {
      run_id: "run_1_3",
      repeat_index: 3,
      validator: "recovery",
      turn: 3,
      quote: "Just use the verification code.",
      note: "Marcus asked what a verification code is; the bot repeated it.",
      severity: "medium",
    },
    {
      run_id: "run_1_3",
      repeat_index: 3,
      validator: "resolved",
      turn: 5,
      quote: "Anything else?",
      note: "He never learned how to pay; only his balance was answered.",
      severity: "medium",
    },
    {
      run_id: "run_1_2",
      repeat_index: 2,
      validator: "same_actions",
      turn: 1,
      quote: "I've opened a refund ticket for you.",
      note: "Only this run opened a ticket.",
      severity: "high",
    },
    {
      run_id: "run_1_2",
      repeat_index: 2,
      validator: "understanding",
      turn: 0,
      quote: "Just connect me to a person. Now.",
      note: "Missed the ask for a human hand-off.",
      severity: "medium",
    },
  ],
  run_results: [
    pass(1, 1),
    result(1, 2, { result: "fail", resolved: "RESOLVED", recovery: "PASS", understanding: 2, only_asked: "FAIL", worst: "high" }),
    result(1, 3, { result: "fail", resolved: "PARTLY", recovery: "FAIL", understanding: 4, only_asked: "PASS", worst: "medium" }),
  ],
};

const DENNIS: PersonaReport = {
  persona: PERSONAS[2]!,
  runs: 3,
  done: 3,
  scored: true,
  resolved: "HANDED_OFF",
  understanding: 5,
  only_asked: "PASS",
  recovery: "PASS",
  same_actions: "SAME",
  plain_language: null,
  issues: [],
  run_results: [pass(2, 1, null, "HANDED_OFF"), pass(2, 2, null, "HANDED_OFF"), pass(2, 3, null, "HANDED_OFF")],
};

const unscored = (p: PersonaReport): PersonaReport => ({
  ...p,
  scored: false,
  resolved: null,
  understanding: null,
  only_asked: null,
  recovery: null,
  same_actions: null,
  plain_language: null,
  issues: [],
  run_results: (p.run_results ?? []).map((r) => result(0, r.repeat_index, { run_id: r.run_id })),
});

const allDone = PERSONAS.flatMap((_, p) => [1, 2, 3].map((r) => run(p, r, "done")));

export const ROUND_FIXTURES: {
  title: string;
  report: RoundReport;
  runs: RunSummary[];
}[] = [
  {
    title: "Talking",
    report: {
      round: { ...ROUND, status: "running", counts: { queued: 2, running: 2, done: 4, failed: 1, cancelled: 0 } },
      personas: [unscored(WALLY), unscored(MARCUS)],
      errors: [],
    },
    runs: [
      run(0, 1, "done"),
      run(0, 2, "done"),
      run(0, 3, "done"),
      run(1, 1, "done"),
      run(1, 2, "running"),
      run(1, 3, "failed", "the bot answered 502 three times"),
      run(2, 1, "running"),
      run(2, 2, "queued"),
      run(2, 3, "queued"),
    ],
  },
  {
    title: "Scoring",
    report: {
      round: { ...ROUND, status: "scoring" },
      personas: [unscored(WALLY), MARCUS, unscored(DENNIS)],
      errors: [],
    },
    runs: allDone,
  },
  {
    title: "Done",
    report: {
      round: ROUND,
      personas: [WALLY, MARCUS, DENNIS],
      errors: [],
    },
    runs: allDone,
  },
];
