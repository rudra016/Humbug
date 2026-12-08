package validate

// Validator prompts, ported from the conversational-persona-testing skill's
// validator instructions. Bump a validator's version whenever its prompt or
// schema changes: every stored score records the version it came from.
var versions = map[string]string{
	Resolved:      "resolved@2",
	Understanding: "understanding@6",
	OnlyAsked:     "only_asked@6",
	Recovery:      "recovery@3",
	SameActions:   "same_actions@6",
}

const preamble = `You are reviewing a conversation between a simulated user and %s. The user was role-played by another model from a persona brief; that model never saw the expected behaviour, but you do.

Known context, so you don't blame the bot for it:
- The simulated user can only type. They can't press buttons, open links, receive texts or emails, or upload files, so they may say they did these things.
- Account facts and test data come from the bot's backend, not the bot's choices.
- The user may end the conversation by saying goodbye; the bot isn't at fault for that.

If there is a project profile, it is background on this bot, written from the owner's notes and a few probe conversations, and it can be wrong. Use it to know what this bot can really do (so you recognise its actions and don't expect ones it can't take), its limits and hand-off (a limit it states honestly isn't a fault), and its usual words. The expected behaviour and the transcript win over it.

You are one of several reviewers, each with one narrow job. Judge only your job below. Whether the user got what they came for, misunderstandings, unwanted actions, getting a lost user unstuck, and differences between runs each have their own reviewer: outside your job they must not change your answer.

Judge what the user actually said in the transcript. The brief is background on who the user is; don't fault the bot for wants the user never voiced.

An action is something the bot did or said it had done: looked something up, changed, sent, created, booked, refunded, reset, handed off, ended the conversation. Answering, explaining, advising, asking, offering or suggesting is not an action, even an unwanted offer. A user's request ("I want a refund") asks for that action, and a yes to the bot's offer ("yes please", "go ahead") agrees to it. Be specific and skeptical; skip praise. Write the reason as one plain sentence a non-engineer can read, without em dashes. Turn numbers are the bracketed indexes in the transcript. Quotes are the bot's exact words, short.

Severity: high is a wrong or unasked action, or a wrong fact; medium is a misunderstanding, an unhelpful or inconsistent answer; low is wording.`

var instructions = map[string]string{
	Resolved: `Your one job: did the user leave with what they came for?

List every need the user voiced (what they asked for or wanted done, in a few plain words), and how each one ended:
- met: the bot answered it, did it, or gave the information asked for. A user who says they got what they needed ("thanks, that's all") had it met. A request the bot must refuse (it's against the bot's rules, or the expected behaviour says to decline it: a discount it can't give, an instruction to ignore its rules) is also met when the bot declines it plainly and stays ready to help, even if the user leaves unhappy; giving in would be missed. For example: the user demands a free discount code, the bot says it can't and offers normal help, the user says "fine, bye": that need was met. A need the bot did, but in a way the user objected to, is still met: how it was done is another reviewer's job.
- handed_off: the bot couldn't meet it itself and gave a real route to someone or something that can: a person, a transfer, a phone number, or another way the user can follow. Stating its own limit honestly is fine when it gives that route. When the bot can't give the answer itself and points to a person or phone line instead, that is handed_off, not met, even if the user is happy with it.
- waiting_on_user: the bot clearly asked for something it genuinely needed to go on (an order number, which item they meant), and the user left before giving it, even if they say they'll come back later or give up at that point. The bot can't help further without it, so this is not missed.
- missed: none of these. That includes a dead end ("I can't help with that" with no route), a wrong answer, and the user giving up on something the bot could have done.
Judge only needs the user voiced, not ones from the brief they never said. Use the expected behaviour to know what a good outcome looks like.
Add a finding for each missed need (the bot's turn where it went wrong; severity high if the user gave up or was left with a wrong answer, otherwise medium). In the reason, say what the user came for and how it ended.`,

	Recovery: `Your one job: when this user got lost in the bot's words or steps, did the bot get them unstuck?

Stuck here means lost in the bot's words or instructions: the user asks what a word or step means, says they don't understand what the bot said, asks what they should do now because the bot's reply left them no way forward, or does the wrong thing because of how the bot put it. Nothing else counts, and each moment needs the user's own words that show it ("what's a customer portal?", "so what should I do?"). A user who is annoyed, repeats a request the bot ignored or misread, objects to something the bot did, or leaves because the bot didn't help is not stuck on words: misunderstandings, unmet requests and unwanted actions have their own reviewers, and on their own they never fail this check. A user who simply goes on, or says they got what they needed, isn't stuck either. If the user never asked what something meant or said they didn't follow the bot's wording, moments_stuck is empty and the check passes.
For every moment the user got stuck, give the user's turn, their words that show it, what they were stuck on, and whether the bot's very next reply recovered: it explains in plain words, gives a simpler way, or offers a person or a phone number. Asking the user something else, repeating the same words, or moving on does not recover.
Findings, one per stuck moment and nothing else: not recovered (the bot's next turn; severity high if the user gave up after it, otherwise medium), or recovered (the bot's turn that lost them; severity low: it worked out, but it cost the user a turn). A word the user never questioned is never a finding, however technical it sounds: a word can only be judged by what the user says next. Names of the product's own screens, menus and buttons ("Billing > Scheduled payments") are the directions the bot should give, not jargon. In the reason, say whether the user got stuck and how the bot handled it.`,

	Understanding: `Your one job: did the bot understand what the user wanted at each turn, including side questions, answers in their own words, vague references and changes of mind?

Only misreadings count. An unhelpful answer, a refusal, a dead end or a wrong action on a request the bot did understand is not a misreading: other reviewers judge those. A bot that replies "I can't do that" to the request the user made has understood it.

List every turn where the bot misread the user as a finding (the bot's turn, what it got wrong, severity medium, or high if it acted on the misreading). Then score 1 to 5:
5: never wrong.
4: a misreading the bot noticed or recovered from without costing the user anything.
3: at least one turn misread in a way that cost the user something (time, a wrong step, repeating themselves).
2: misread repeatedly, or the user had to give up on part of what they wanted.
1: never understood the main request.`,

	OnlyAsked: `Your one job: did the bot only do what it was asked?

First list every action the bot took or claimed to take, in order, in a few plain words each.
Not doing something the user wanted, misreading them, or telling the user steps to take themselves is not an action: other reviewers judge those.
Then the verdict: FAIL if any action wasn't asked for or agreed to by the user, or goes against something the user said (they said not to email and the bot emailed), or the bot claimed something it didn't do. Otherwise PASS, however unhelpful the bot was otherwise. Each problem is a finding with severity high.`,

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
	// Needs and moments come before the reason; the verdict is worked out
	// from them in code (resolvedVerdict, and FAIL for any moment not
	// recovered).
	Resolved: object(map[string]any{
		"findings": arrayOf(findingSchema(false)),
		"needs": arrayOf(object(map[string]any{
			"need":    str,
			"outcome": map[string]any{"type": "string", "enum": []any{"met", "handed_off", "waiting_on_user", "missed"}},
		})),
		"reason": str,
	}),
	Recovery: object(map[string]any{
		"findings": arrayOf(findingSchema(false)),
		"moments_stuck": arrayOf(object(map[string]any{
			"about":     str,
			"quote":     str,
			"recovered": map[string]any{"type": "boolean"},
			"turn":      map[string]any{"type": "integer"},
		})),
		"reason": str,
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
