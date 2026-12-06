package bot

import (
	"errors"
	"fmt"
	"strings"
)

// SignInProblem is the sentence for a bot that refused Humbug's sign-in: a
// failed login, or a 401 or 403 from the bot. The connection check, runs and
// analysis probes all say the same thing. "" for any other error.
func (b *Bot) SignInProblem(err error) string {
	if errors.Is(err, ErrLogin) {
		return fmt.Sprintf("Humbug couldn't log in to the bot (%s). Check the login URL, its body and the secrets it uses.",
			strings.TrimPrefix(err.Error(), ErrLogin.Error()+": "))
	}
	se, ok := errors.AsType[*StatusError](err)
	if !ok || (se.Status != 401 && se.Status != 403) {
		return ""
	}
	if b.auth == nil {
		return fmt.Sprintf("The bot needs a sign-in (HTTP %d). Set up Authentication in Edit bot.", se.Status)
	}
	return fmt.Sprintf("The bot turned Humbug away after logging in (HTTP %d). Check that a header sends the login's {{token}}, or that the login sets a session cookie.", se.Status)
}

// Explain is SignInProblem, or else the error's own text.
func (b *Bot) Explain(err error) string {
	if p := b.SignInProblem(err); p != "" {
		return p
	}
	return err.Error()
}
