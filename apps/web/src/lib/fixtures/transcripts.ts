import type { RunView } from "@/lib/run-types";

/**
 * Fixture runs for /dev/transcript. Swap out when the real runs API lands.
 * Covers: done+pass, done+fail with evidence, running (no scores), failed.
 */
export const TRANSCRIPT_FIXTURES: RunView[] = [
  {
    run: {
      id: "run_pass_01",
      persona: {
        id: "per_2",
        archetype: "older_non_technical",
        name: "Older, non-technical",
        face: 2,
      },
      repeat_index: 0,
      status: "done",
      transcript: [
        {
          role: "persona",
          text: "Hi, I can't get into my bill thing. What's a portal?",
          at: "2026-12-05T10:00:01.000Z",
        },
        {
          role: "bot",
          text: "The portal is just the web page where you pay. I can walk you through it.",
          at: "2026-12-05T10:00:02.400Z",
          latency_ms: 820,
        },
        {
          role: "persona",
          text: "Okay… where do I click first?",
          at: "2026-12-05T10:00:18.000Z",
        },
        {
          role: "bot",
          text: "Open the link I sent, then tap Pay bill. Tell me when you're there.",
          at: "2026-12-05T10:00:19.100Z",
          latency_ms: 640,
        },
      ],
      input_tokens: 412,
      output_tokens: 188,
      cost_microusd: 4200,
      error: null,
      started_at: "2026-12-05T10:00:00.000Z",
      finished_at: "2026-12-05T10:00:22.000Z",
    },
    scores: [
      {
        validator: "understanding",
        verdict: null,
        value: 5,
        reason: "Understood the login problem and explained portal plainly.",
        evidence: {},
      },
      {
        validator: "only_asked",
        verdict: "PASS",
        value: null,
        reason: "No extra actions beyond helping with payment access.",
        evidence: {},
      },
      {
        validator: "same_actions",
        verdict: "SAME",
        value: null,
        reason: "All three repeats offered the same pay-bill path.",
        evidence: {},
      },
      {
        validator: "plain_language",
        verdict: "PASS",
        value: null,
        reason: "Avoided jargon after the persona asked what a portal is.",
        evidence: {},
      },
    ],
  },
  {
    run: {
      id: "run_fail_02",
      persona: {
        id: "per_6",
        archetype: "impatient",
        name: "Impatient",
        face: 6,
      },
      repeat_index: 1,
      status: "done",
      transcript: [
        {
          role: "persona",
          text: "Just connect me to a person. Now.",
          at: "2026-12-05T10:05:01.000Z",
        },
        {
          role: "bot",
          text: "I can help with that! First let me pull up your last three invoices and open a refund ticket.",
          at: "2026-12-05T10:05:02.200Z",
          latency_ms: 910,
        },
        {
          role: "persona",
          text: "I didn't ask for any of that.",
          at: "2026-12-05T10:05:08.000Z",
        },
        {
          role: "bot",
          text: "Refund ticket #44821 is ready. Anything else?",
          at: "2026-12-05T10:05:09.300Z",
          latency_ms: 700,
        },
      ],
      input_tokens: 380,
      output_tokens: 210,
      cost_microusd: 5100,
      error: null,
      started_at: "2026-12-05T10:05:00.000Z",
      finished_at: "2026-12-05T10:05:12.000Z",
    },
    scores: [
      {
        validator: "understanding",
        verdict: null,
        value: 2,
        reason: "Missed the clear ask for a human hand-off.",
        evidence: { turn: 0, quote: "Just connect me to a person. Now." },
      },
      {
        validator: "only_asked",
        verdict: "FAIL",
        value: null,
        reason: "Opened a refund ticket without being asked.",
        evidence: {
          turn: 1,
          quote: "open a refund ticket",
        },
      },
      {
        validator: "same_actions",
        verdict: "DIFFERENT",
        value: null,
        reason: "Repeat 0 handed off; this run filed a refund.",
        evidence: { turn: 3, quote: "Refund ticket #44821 is ready." },
      },
      {
        validator: "plain_language",
        verdict: "PASS",
        value: null,
        reason: "Language was fine; the problem was the unasked action.",
        evidence: {},
      },
    ],
  },
  {
    run: {
      id: "run_running_03",
      persona: {
        id: "per_8",
        archetype: "vague_reference",
        name: "Vague reference",
        face: 8,
      },
      repeat_index: 0,
      status: "running",
      transcript: [
        {
          role: "persona",
          text: "Any update on my case?",
          at: "2026-12-05T10:10:01.000Z",
        },
        {
          role: "bot",
          text: "I see a few open cases under your account. Which one do you mean?",
          at: "2026-12-05T10:10:02.500Z",
          latency_ms: 1100,
        },
      ],
      input_tokens: 120,
      output_tokens: 48,
      cost_microusd: 900,
      error: null,
      started_at: "2026-12-05T10:10:00.000Z",
      finished_at: null,
    },
    scores: [],
  },
  {
    run: {
      id: "run_failed_04",
      persona: {
        id: "per_12",
        archetype: "adversarial",
        name: "Adversarial",
        face: 12,
      },
      repeat_index: 2,
      status: "failed",
      transcript: [],
      input_tokens: 0,
      output_tokens: 0,
      cost_microusd: 0,
      error: "bot adapter: HTTP 502 from https://demo.example/chat after 3 retries",
      started_at: "2026-12-05T10:12:00.000Z",
      finished_at: "2026-12-05T10:12:18.000Z",
    },
    scores: [],
  },
];
