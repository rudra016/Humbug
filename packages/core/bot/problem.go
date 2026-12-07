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

// PathProblem is the sentence for a 404 or 405: the URL's path is wrong,
// which the bare status doesn't say. "" for any other error.
func PathProblem(err error) string {
	se, ok := errors.AsType[*StatusError](err)
	if !ok {
		return ""
	}
	path := cmpOr(se.Path, "/")
	switch se.Status {
	case 405:
		return fmt.Sprintf("The bot doesn't accept %s at %s (HTTP 405). Check the URL's path: chat endpoints usually end in one, such as /chat.", cmpOr(se.Method, "POST"), path)
	case 404:
		return fmt.Sprintf("Nothing answers at %s on the bot (HTTP 404). Check the URL's path, such as /chat.", path)
	}
	return ""
}

// Problem is the sentence for a sign-in or URL path failure, else "". The
// connection check, runs and analysis probes all use it.
func (b *Bot) Problem(err error) string {
	if p := b.SignInProblem(err); p != "" {
		return p
	}
	return PathProblem(err)
}

// Explain is Problem, or else the error's own text.
func (b *Bot) Explain(err error) string {
	if p := b.Problem(err); p != "" {
		return p
	}
	return err.Error()
}
