package main

// BuyBuyBaby is the auth-backed mock: a baby-goods shop's chat assistant that
// answers only callers who logged in. It tests Humbug's bot auth (hb-106,
// hb-107): a login that returns an expiring token and sets a session cookie,
// and a chat endpoint that refuses anything else with 401.
//
//	POST /auth/login      {client_id, client_secret}
//	                      → {access_token, token_type: "Bearer", expires_in}
//	                        and Set-Cookie: bbb_session=<the same token>
//	POST /chat/ecommerce  Authorization: Bearer <token>, or the cookie
//	                      {message, history, session} → {reply, handoff}
//
// The login belongs to one test customer; their orders go into the model's
// context, as a real shop's bot would load the signed-in account.

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/rudra016/humbug/packages/core/llm"
)

const (
	shopCookie        = "bbb_session"
	defaultShopClient = "buybuybaby-humbug"
	defaultShopSecret = "bbb-dev-secret"
	handoffMarker     = "[HANDOFF]"
)

const shopSystem = `You are the chat assistant for BuyBuyBaby, an online shop for baby gear. The customer is signed in; their account is below. Answer from it and from the shop policies, briefly and warmly. Never invent orders, dates, prices or tracking numbers that aren't listed. Hand off only when the customer asks for a person, or when they have confirmed they want something you can't do yourself (cancelling, refunds, address changes). Then say a teammate will pick it up and end that message with ` + handoffMarker + `. Otherwise never write that marker.

Signed-in customer: Jordan Lee, jordan.lee@example.com, customer since March 2026.

Orders:
- BBB-10421, placed 1 Dec 2026: Nap Dynasty bassinet ($189). Shipped 2 Dec with ParcelPal, tracking PP-88213-US. Out for delivery today.
- BBB-10388, placed 26 Nov 2026: Warm Regards bottle warmer ($39) and Burp & Done muslin cloths, 6-pack ($18). Delayed: the bottle warmer is on backorder at the warehouse. New dispatch date 12 Dec 2026. The cloths ship with it (one parcel). The customer may cancel the delayed item for a full refund.
- BBB-10107, placed 2 Nov 2026: Push It Real Good stroller ($249). Returned 20 Nov; refund of $249 issued 28 Nov to the Visa ending 4417. Refunds take 5 to 7 business days to show.

Policies: standard delivery 3 to 5 business days, free over $50. Returns within 30 days, unused and in original packaging; return labels are free. Refunds go to the original payment method. Human support: chat handoff Monday to Friday, 9am to 6pm, or help@buybuybaby.example. The assistant can't change addresses on shipped orders or issue refunds itself.`

type shop struct {
	model        llm.Model
	clientID     string
	clientSecret string
	ttl          time.Duration
	mu           sync.Mutex
	tokens       map[string]time.Time // token → expiry
	now          func() time.Time
}

func newShop(model llm.Model, clientID, clientSecret string, ttl time.Duration) *shop {
	return &shop{model: model, clientID: clientID, clientSecret: clientSecret, ttl: ttl, tokens: map[string]time.Time{}, now: time.Now}
}

func (s *shop) routes(mux *http.ServeMux) {
	mux.HandleFunc("POST /auth/login", s.login)
	mux.HandleFunc("POST /chat/ecommerce", s.chat)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (s *shop) login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ClientID     string `json:"client_id"`
		ClientSecret string `json:"client_secret"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 8<<10)).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "want JSON {client_id, client_secret}"})
		return
	}
	idOK := subtle.ConstantTimeCompare([]byte(in.ClientID), []byte(s.clientID)) == 1
	secretOK := subtle.ConstantTimeCompare([]byte(in.ClientSecret), []byte(s.clientSecret)) == 1
	if !idOK || !secretOK {
		slog.Info("shop login refused")
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid_client"})
		return
	}
	b := make([]byte, 24)
	_, _ = rand.Read(b)
	token := "bbb_" + hex.EncodeToString(b)
	now := s.now()
	s.mu.Lock()
	for t, exp := range s.tokens { // drop expired ones
		if !now.Before(exp) {
			delete(s.tokens, t)
		}
	}
	s.tokens[token] = now.Add(s.ttl)
	s.mu.Unlock()
	http.SetCookie(w, &http.Cookie{Name: shopCookie, Value: token, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: int(s.ttl.Seconds())})
	slog.Info("shop login", "expires_in_s", int(s.ttl.Seconds()))
	writeJSON(w, http.StatusOK, map[string]any{"access_token": token, "token_type": "Bearer", "expires_in": int(s.ttl.Seconds())})
}

// authorized checks the Bearer token, else the session cookie. problem is
// the 401 error code when it fails.
func (s *shop) authorized(r *http.Request) (problem string) {
	token := ""
	if h := r.Header.Get("Authorization"); h != "" {
		scheme, value, _ := strings.Cut(h, " ")
		if !strings.EqualFold(scheme, "Bearer") {
			return "unauthorized"
		}
		token = strings.TrimSpace(value)
	} else if c, err := r.Cookie(shopCookie); err == nil {
		token = c.Value
	}
	if token == "" {
		return "unauthorized"
	}
	s.mu.Lock()
	exp, ok := s.tokens[token]
	s.mu.Unlock()
	switch {
	case !ok:
		return "invalid_token"
	case !s.now().Before(exp):
		return "token_expired"
	}
	return ""
}

func (s *shop) chat(w http.ResponseWriter, r *http.Request) {
	if problem := s.authorized(r); problem != "" {
		w.Header().Set("WWW-Authenticate", `Bearer error="`+problem+`"`)
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": problem})
		return
	}
	var in request
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "want JSON {message, history}"})
		return
	}
	start := time.Now()
	resp, err := s.model.Complete(r.Context(), conversation(in), llm.Options{System: shopSystem, MaxTokens: 1500})
	if err != nil {
		slog.Error("shop reply failed", "err", err)
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "the assistant is unavailable right now"})
		return
	}
	reply, handoff := splitHandoff(resp.Text)
	slog.Info("shop reply", "turns", len(in.History), "ms", time.Since(start).Milliseconds(), "handoff", handoff)
	writeJSON(w, http.StatusOK, map[string]any{"reply": reply, "handoff": handoff})
}

// splitHandoff strips the handoff marker and reports whether it was there.
func splitHandoff(text string) (string, bool) {
	text = strings.TrimSpace(text)
	if !strings.Contains(text, handoffMarker) {
		return text, false
	}
	return strings.TrimSpace(strings.ReplaceAll(text, handoffMarker, "")), true
}
