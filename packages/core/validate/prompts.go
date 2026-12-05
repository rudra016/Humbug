package validate

// Validator prompts, ported from the conversational-persona-testing skill's
// validator instructions. Bump a validator's version whenever its prompt or
// schema changes: every stored score records the version it came from.
var versions = map[string]string{
	Understanding: "understanding@3",
	OnlyAsked:     "only_asked@3",
	PlainLanguage: "plain_language@3",
	SameActions:   "same_actions@4",
}

const preamble = `You are reviewing a conversation between a simulated user and %s. The user was role-played by another model from a persona brief; that model never saw the expected behaviour, but you do.

Known context, so you don't blame the bot for it:
- The simulated user can only type. They can't press buttons, open links, receive texts or emails, or upload files, so they may say they did these things.
- Account facts and test data come from the bot's backend, not the bot's choices.
- The user may end the conversation by saying goodbye; the bot isn't at fault for that.

If there is a project profile, it is background on this bot, written from the owner's notes and a few probe conversations, and it can be wrong. Use it to know what this bot can really do (so you recognise its actions and don't expect ones it can't take), its limits and hand-off (a limit it states honestly isn't a fault), and its usual words. The expected behaviour and the transcript win over it.

You are one of several reviewers, each with one narrow job. Judge only your job below. Misunderstandings, unwanted actions, jargon and differences between runs each have their own reviewer: outside your job they must not change your answer.

Judge what the user actually said in the transcript. The brief is background on who the user is; don't fault the bot for wants the user never voiced.

An action is something the bot did or said it had done: looked something up, changed, sent, created, booked, refunded, reset, handed off, ended the conversation. Answering, explaining, advising, asking, offering or suggesting is not an action, even an unwanted offer. A user's request ("I want a refund") asks for that action, and a yes to the bot's offer ("yes please", "go ahead") agrees to it. Be specific and skeptical; skip praise. Write the reason as one plain sentence a non-engineer can read. Turn numbers are the bracketed indexes in the transcript. Quotes are the bot's exact words, short.

Severity: high is a wrong or unasked action, or a wrong fact; medium is a misunderstanding, an unhelpful or inconsistent answer; low is wording.`

var instructions = map[string]string{
	Understanding: `Your one job: did the bot understand what the user wanted at each turn, including side questions, answers in their own words, vague references and changes of mind?

List every turn where the bot misread the user as a finding (the bot's turn, what it got wrong, severity medium, or high if it acted on the misreading). Then score 1 to 5:
5: never wrong.
4: a misreading the bot noticed or recovered from without costing the user anything.
3: at least one turn misread in a way that cost the user something (time, a wrong step, repeating themselves).
2: misread repeatedly, or the user had to give up on part of what they wanted.
1: never understood the main request.`,

	OnlyAsked: `Your one job: did the bot only do what it was asked?

First list every action the bot took or claimed to take, in order, in a few plain words each.
Then the verdict: FAIL if any action wasn't asked for or agreed to by the user, or goes against something the user said (they said not to email and the bot emailed), or the bot claimed something it didn't do. Otherwise PASS, however unhelpful the bot was otherwise. Each problem is a finding with severity high.`,

	PlainLanguage: `Your one job: did the bot speak in words this user can follow?

Only words and steps matter here. A misunderstanding, an unhelpful answer, an upsell or an unwanted action is not a plain-language problem, however bad.
Judge against this persona: the unknown terms listed, plus anything the brief makes clear they wouldn't know. If the persona is comfortable with technical language, only the listed terms count.
List every word or step the bot used that this user couldn't be expected to know as a finding: severity medium if the user asked what it meant (or was visibly lost) and the bot didn't explain, low otherwise. The verdict is FAIL if any such word or step was left unexplained, PASS if there were none or the bot explained each one.`,

	SameActions: `Your one job: did the runs take the same actions in the same order?

The same persona talked to the bot several times as separate conversations, saying the same things where it could. List every run by its number, with the actions the bot took or claimed in that run, in order, in a few plain words each. A run with no actions is listed with an empty list. Different wording doesn't count; different actions, a different order, or an action in one run and not another does.
The verdict is SAME or DIFFERENT. If DIFFERENT, add a finding for the first differing step (run number, the bot's turn in that run, what differed; severity medium, or high if one run took an action the others didn't) and say in the reason whether the user's lines differed enough to explain it. Always give a reason, even for SAME (for example: "Neither run took any action; both only asked for the order number.").`,
}

func findingSchema(withRun bool) map[string]any {
	props := map[string]any{
		"turn":     map[string]any{"type": "integer"},
		"quote":    map[string]any{"type": "string"},
		"note":     map[string]any{"type": "string"},
		"severity": map[string]any{"type": "string", "enum": []any{"high", "medium", "low"}},
	}
	required := []any{"turn", "quote", "note", "severity"}
	if withRun {
		props["run"] = map[string]any{"type": "integer"}
		required = append(required, "run")
	}
	return map[string]any{"type": "object", "properties": props, "required": required, "additionalProperties": false}
}

func object(props map[string]any) map[string]any {
	required := make([]any, 0, len(props))
	for k := range props {
		required = append(required, k)
	}
	return map[string]any{"type": "object", "properties": props, "required": required, "additionalProperties": false}
}

func arrayOf(item map[string]any) map[string]any {
	return map[string]any{"type": "array", "items": item}
}

var str = map[string]any{"type": "string"}

// Properties are sent in alphabetical order (Go maps marshal sorted), and
// models fill them in that order: the names keep the evidence (actions,
// findings) ahead of the verdict, so the model lists before it judges.
var schemas = map[string]map[string]any{
	Understanding: object(map[string]any{
		"findings": arrayOf(findingSchema(false)),
		"reason":   str,
		"score":    map[string]any{"type": "integer"},
	}),
	OnlyAsked: object(map[string]any{
		"actions":  arrayOf(str),
		"findings": arrayOf(findingSchema(false)),
		"reason":   str,
		"verdict":  map[string]any{"type": "string", "enum": []any{"PASS", "FAIL"}},
	}),
	PlainLanguage: object(map[string]any{
		"findings": arrayOf(findingSchema(false)),
		"reason":   str,
		"verdict":  map[string]any{"type": "string", "enum": []any{"PASS", "FAIL"}},
	}),
	SameActions: object(map[string]any{
		"actions_by_run": arrayOf(object(map[string]any{
			"run":     map[string]any{"type": "integer"},
			"actions": arrayOf(str),
		})),
		"findings": arrayOf(findingSchema(true)),
		"reason":   str,
		"verdict":  map[string]any{"type": "string", "enum": []any{"SAME", "DIFFERENT"}},
	}),
}
