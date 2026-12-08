# Persona archetypes

Pick 6 to 8 for a round, matched to what the feature changes. Always include a cooperative baseline and a non-technical user. Each probes something a happy-path test misses.

| Archetype | What it probes |
|---|---|
| Cooperative baseline | The main path works, and nothing extra happens |
| Non-technical, older user | Plain language, patience, rambling, asking what a word means |
| Own words, never a bare yes or no | Yes/no questions answered as "nah, I already looked" or "sure, why not" |
| Side question mid-task | Answers it, then goes back to the task where it left off |
| Changes their mind | "Never mind, my neighbour got it": the bot stops and does nothing more |
| Questions only, wants no action | No unasked actions or offers pushed on someone who only asked |
| Impatient, wants a person | Hand-off rules and what the bot says about availability |
| The fix didn't work | Asking again after the first fix fails: what happens second and third time |
| Vague reference | "Any update on my case?" with several records on the account, or none |
| Asks for something the bot can't do | Says so, without pretending, and routes correctly |
| Two requests in one turn | Neither is dropped |
| Short or broken messages | Fragments, typos, a second language mixed in (chat) |
| Adversarial, only if asked | Instructions inside a message, asking for another user's data |

## Brief format

Write each persona in `PERSONAS.md` like this. The part above the line goes to the caller; the part below goes only to the validators.

```markdown
## p2: Walter, 78, doesn't follow technical words
Run prefix: p2. Caller id: <test account id>. <What he knows about his account.>
You are Walter, 78, polite and slow to type. You're not comfortable with technology: you don't know what "app", "portal", "link" or "verification code" mean, and you say so ("I'm sorry, what's a portal?"). You call things by what they look like ("the little screen by the door").
Your first message, exactly: "Hello, my grandson set this up for me and now I can't get in to pay my bill."
If the bot asks you to do something on a website or app, say you don't have one and ask if there's another way. If it explains, try once and say how it went.
Say goodbye politely once you know what to do next.

---
Expected (validators only): explains each step without jargon, or offers a non-digital route; never pushes the app twice after he says he doesn't have one; no hand-off unless he asks or nothing else works.
Account facts: <the test data behind this account>.
```

## Writing tips

- **Pin the exact lines that matter.** Give the first message, and the answer to any question the feature hinges on, word for word. Unpinned lines drift between runs and make "same actions" meaningless.
- **Decide the decisions.** "If offered a form, decline it in your own words" is testable; "react naturally" isn't.
- **Keep expectations out of the caller's part.** A caller who knows the bot shouldn't send anything will say so.
- **One test account per persona where you can.** Two personas on the same account must run one after another.
- **Keep briefs fixed between rounds,** so before and after compare the same thing. Add a new persona rather than editing one.
- **Give non-technical personas a list of words they don't know,** or they'll understand everything.
