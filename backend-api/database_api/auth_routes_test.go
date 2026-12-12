package main

// Runs the whole sign-in → claim → tick flow against a real Postgres, with
// Discord and the Riot proxy faked. Skipped unless RIFT_FIT_TEST_DATABASE_URL
// points at a throwaway database (its tables are dropped first).

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestAuthFlow(t *testing.T) {
	dsn := os.Getenv("RIFT_FIT_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set RIFT_FIT_TEST_DATABASE_URL to a throwaway Postgres database to run this test")
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, tbl := range []string{"workout_ticks", "claim_challenges", "link_tickets", "login_codes", "login_states", "sessions", "user_summoners", "user_identities", "users",
		"rank_history", "punishments", "live_games", "participants", "matches", "summoners"} {
		if _, err := db.Exec("DROP TABLE IF EXISTS " + tbl + " CASCADE"); err != nil {
			t.Fatal(err)
		}
	}
	initDB(db)
	mustExec(t, db, `INSERT INTO summoners(puuid, riot_id_game_name) VALUES ('p1', 'Alice'), ('p2', 'Bob')`)
	mustExec(t, db, `INSERT INTO matches(riot_match_id, game_start_timestamp) VALUES ('EUW1_1', 1), ('EUW1_2', 2)`)
	mustExec(t, db, `INSERT INTO punishments(match_id, summoner_id, deaths_pushups) VALUES (1, 1, 5), (2, 2, 3)`)

	// Fake Discord: any code signs in as the user named in it.
	discord := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/oauth2/token":
			_ = r.ParseForm()
			if r.Form.Get("client_secret") != "secret" {
				w.WriteHeader(401)
				return
			}
			json.NewEncoder(w).Encode(map[string]string{"access_token": "at-" + r.Form.Get("code")})
		case "/users/@me":
			id := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer at-")
			json.NewEncoder(w).Encode(map[string]any{"id": id, "username": "user" + id})
		default:
			w.WriteHeader(404)
		}
	}))
	defer discord.Close()

	// Fake Google: same idea, OpenID userinfo shape.
	google := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/token":
			_ = r.ParseForm()
			json.NewEncoder(w).Encode(map[string]string{"access_token": "g-" + r.Form.Get("code")})
		case "/userinfo":
			sub := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer g-")
			json.NewEncoder(w).Encode(map[string]any{"sub": sub, "name": "G user " + sub})
		default:
			w.WriteHeader(404)
		}
	}))
	defer google.Close()

	icon := 4000
	riot := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Query().Get("url"), "/lol/summoner/v4/summoners/by-puuid/") {
			w.WriteHeader(403)
			return
		}
		json.NewEncoder(w).Encode(map[string]int{"profileIconId": icon})
	}))
	defer riot.Close()

	gin.SetMode(gin.TestMode)
	r := gin.New()
	cfg := authConfig{
		Providers: []*oauthProvider{
			googleProvider("gid", "gsecret", google.URL+"/token", google.URL+"/userinfo"),
			discordProvider("cid", "secret", discord.URL),
		},
		APIPublicURL: "https://api.example", SiteURL: "https://site.example",
		RiotProxyURL: riot.URL + "/", RiotPlatform: "euw1",
		HTTP: http.DefaultClient,
	}
	registerWebsiteRoutesWith(r, db, cfg)

	do := func(method, path, token, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}

	// signIn runs a provider round trip and returns where the site is sent.
	signIn := func(provider, extID, linkTicket string) string {
		start := "/web/auth/" + provider + "/start?return=/p/p1"
		if linkTicket != "" {
			start += "&link=" + linkTicket
		}
		w := do("GET", start, "", "")
		if len(w.Result().Cookies()) == 0 {
			return w.Header().Get("Location") // refused before reaching the provider
		}
		loc, _ := url.Parse(w.Header().Get("Location"))
		req := httptest.NewRequest("GET", "/web/auth/"+provider+"/callback?code="+extID+"&state="+loc.Query().Get("state"), nil)
		req.AddCookie(w.Result().Cookies()[0])
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		return rec.Header().Get("Location")
	}
	exchange := func(back string) string {
		frag, _ := url.ParseQuery(strings.SplitN(back, "?", 2)[1])
		w := do("POST", "/web/auth/exchange", "", `{"code":"`+frag.Get("code")+`"}`)
		var out struct {
			Token string `json:"token"`
		}
		json.Unmarshal(w.Body.Bytes(), &out)
		return out.Token
	}

	login := func(discordID string) string {
		w := do("GET", "/web/auth/discord/start?return=/p/p1", "", "")
		if w.Code != http.StatusFound {
			t.Fatalf("start: %d", w.Code)
		}
		loc, _ := url.Parse(w.Header().Get("Location"))
		state := loc.Query().Get("state")
		if loc.Query().Get("redirect_uri") != "https://api.example/web/auth/discord/callback" {
			t.Fatalf("redirect_uri %q", loc.Query().Get("redirect_uri"))
		}
		cookie := w.Result().Cookies()[0]

		// Without the browser's state cookie the callback is refused.
		w = do("GET", "/web/auth/discord/callback?code="+discordID+"&state="+state, "", "")
		if !strings.Contains(w.Header().Get("Location"), "error=") {
			t.Fatalf("callback without cookie should fail, got %s", w.Header().Get("Location"))
		}
		// The state was not used up by that, so try again (new state).
		w = do("GET", "/web/auth/discord/start?return=/p/p1", "", "")
		loc, _ = url.Parse(w.Header().Get("Location"))
		state = loc.Query().Get("state")
		cookie = w.Result().Cookies()[0]

		req := httptest.NewRequest("GET", "/web/auth/discord/callback?code="+discordID+"&state="+state, nil)
		req.AddCookie(cookie)
		w = httptest.NewRecorder()
		r.ServeHTTP(w, req)
		back := w.Header().Get("Location")
		if !strings.HasPrefix(back, "https://site.example/#/login?code=") || !strings.Contains(back, "return=%2Fp%2Fp1") {
			t.Fatalf("callback redirect %q", back)
		}
		frag, _ := url.ParseQuery(strings.SplitN(back, "?", 2)[1])
		w = do("POST", "/web/auth/exchange", "", `{"code":"`+frag.Get("code")+`"}`)
		if w.Code != 200 {
			t.Fatalf("exchange: %d %s", w.Code, w.Body)
		}
		var out struct {
			Token string  `json:"token"`
			User  webUser `json:"user"`
		}
		json.Unmarshal(w.Body.Bytes(), &out)
		// A login code works once.
		if w := do("POST", "/web/auth/exchange", "", `{"code":"`+frag.Get("code")+`"}`); w.Code != 401 {
			t.Fatalf("second exchange: %d", w.Code)
		}
		return out.Token
	}

	alice := login("111")
	mallory := login("222")

	// Providers list shows both, Google first.
	if w := do("GET", "/web/auth/providers", "", ""); !strings.Contains(w.Body.String(), `[{"label":"Google","name":"google"},{"label":"Discord","name":"discord"}]`) {
		t.Fatalf("providers: %s", w.Body)
	}
	// Alice links Google to her account; afterwards Google signs in to the same account.
	w0 := do("POST", "/web/auth/link-ticket", alice, "")
	var lt struct {
		Ticket string `json:"ticket"`
	}
	json.Unmarshal(w0.Body.Bytes(), &lt)
	if back := signIn("google", "g-alice", lt.Ticket); back != "https://site.example/#/account?linked=google" {
		t.Fatalf("link google: %s", back)
	}
	if w := do("GET", "/web/me", alice, ""); !strings.Contains(w.Body.String(), `"providers":["discord","google"]`) {
		t.Fatalf("me after link: %s", w.Body)
	}
	aliceG := exchange(signIn("google", "g-alice", ""))
	var meD, meG webUser
	json.Unmarshal(do("GET", "/web/me", alice, "").Body.Bytes(), &meD)
	json.Unmarshal(do("GET", "/web/me", aliceG, "").Body.Bytes(), &meG)
	if meD.ID != meG.ID {
		t.Fatalf("google sign-in made a different account: %d vs %d", meD.ID, meG.ID)
	}
	// Mallory can't link Alice's Google account to hers.
	w0 = do("POST", "/web/auth/link-ticket", mallory, "")
	json.Unmarshal(w0.Body.Bytes(), &lt)
	if back := signIn("google", "g-alice", lt.Ticket); !strings.Contains(back, "#/account?error=") {
		t.Fatalf("mallory link: %s", back)
	}
	// A ticket works once.
	if back := signIn("google", "g-other", lt.Ticket); !strings.Contains(back, "error=") {
		t.Fatalf("reused ticket: %s", back)
	}
	// A brand-new Google user gets a new account.
	newbie := exchange(signIn("google", "g-new", ""))
	var meN webUser
	json.Unmarshal(do("GET", "/web/me", newbie, "").Body.Bytes(), &meN)
	if meN.ID == meD.ID || meN.DisplayName != "G user g-new" {
		t.Fatalf("new google user: %+v", meN)
	}
	// Can't unlink your only provider; can unlink one of two.
	if w := do("DELETE", "/web/auth/identities/google", newbie, ""); w.Code != 409 {
		t.Fatalf("unlink only provider: %d", w.Code)
	}
	if w := do("DELETE", "/web/auth/identities/google", alice, ""); w.Code != 200 || !strings.Contains(w.Body.String(), `"providers":["discord"]`) {
		t.Fatalf("unlink google: %d %s", w.Code, w.Body)
	}

	if w := do("GET", "/web/me", alice, ""); w.Code != 200 || !strings.Contains(w.Body.String(), "user111") {
		t.Fatalf("me: %d %s", w.Code, w.Body)
	}
	if w := do("GET", "/web/me", "", ""); w.Code != 401 {
		t.Fatalf("me without token: %d", w.Code)
	}

	tick := `{"match_id":"EUW1_1","exercises":["pushups"],"done":true}`
	if w := do("PUT", "/api/web/summoners/p1/ticks", "", tick); w.Code != 401 {
		t.Fatalf("visitor tick: %d", w.Code)
	}
	if w := do("PUT", "/api/web/summoners/p1/ticks", alice, tick); w.Code != 403 {
		t.Fatalf("unclaimed tick: %d", w.Code)
	}

	// Alice claims p1.
	w := do("POST", "/web/summoners/p1/claim", alice, "")
	if w.Code != 200 {
		t.Fatalf("claim: %d %s", w.Code, w.Body)
	}
	var ch struct {
		IconID int `json:"icon_id"`
	}
	json.Unmarshal(w.Body.Bytes(), &ch)
	if ch.IconID < 0 || ch.IconID > 28 {
		t.Fatalf("icon %d", ch.IconID)
	}
	if w := do("POST", "/web/summoners/p1/claim/verify", alice, ""); w.Code != 409 {
		t.Fatalf("verify before change: %d", w.Code)
	}
	icon = ch.IconID
	if w := do("POST", "/web/summoners/p1/claim/verify", alice, ""); w.Code != 200 || !strings.Contains(w.Body.String(), `"summoners":["p1"]`) {
		t.Fatalf("verify: %d %s", w.Code, w.Body)
	}
	// Mallory has no challenge for p1, so can't verify even though the icon matches.
	if w := do("POST", "/web/summoners/p1/claim/verify", mallory, ""); w.Code != 410 {
		t.Fatalf("mallory verify: %d", w.Code)
	}

	if w := do("PUT", "/api/web/summoners/p1/ticks", alice, tick); w.Code != 204 {
		t.Fatalf("owner tick: %d %s", w.Code, w.Body)
	}
	if w := do("PUT", "/api/web/summoners/p1/ticks", mallory, tick); w.Code != 403 {
		t.Fatalf("other user tick: %d", w.Code)
	}
	// Bulk import; the match that isn't p1's is skipped.
	bulk := `[{"match_id":"EUW1_1","exercises":["situps"],"done":true},{"match_id":"EUW1_2","exercises":["pushups"],"done":true}]`
	if w := do("PUT", "/web/summoners/p1/ticks", alice, bulk); w.Code != 204 {
		t.Fatalf("bulk: %d %s", w.Code, w.Body)
	}
	if w := do("PUT", "/web/summoners/p1/ticks", alice, `{"match_id":"EUW1_1","exercises":["deadlifts"],"done":true}`); w.Code != 400 {
		t.Fatalf("bad exercise: %d", w.Code)
	}
	w = do("GET", "/web/summoners/p1/ticks", "", "")
	if w.Code != 200 || strings.Count(w.Body.String(), "EUW1_1") != 2 || strings.Contains(w.Body.String(), "EUW1_2") {
		t.Fatalf("ticks: %s", w.Body)
	}
	untick := `{"match_id":"EUW1_1","exercises":["situps"],"done":false}`
	do("PUT", "/web/summoners/p1/ticks", alice, untick)
	if w := do("GET", "/web/summoners/p1/ticks", "", ""); strings.Count(w.Body.String(), "EUW1_1") != 1 {
		t.Fatalf("after untick: %s", w.Body)
	}

	// CORS preflight for an authorised PUT from the site.
	req := httptest.NewRequest("OPTIONS", "/web/summoners/p1/ticks", nil)
	req.Header.Set("Origin", "https://riftfit.win")
	req.Header.Set("Access-Control-Request-Method", "PUT")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if !strings.Contains(rec.Header().Get("Access-Control-Allow-Methods"), "PUT") ||
		!strings.Contains(rec.Header().Get("Access-Control-Allow-Headers"), "Authorization") {
		t.Fatalf("preflight headers: %v", rec.Header())
	}

	// Logout ends the session.
	do("POST", "/web/auth/logout", alice, "")
	if w := do("GET", "/web/me", alice, ""); w.Code != 401 {
		t.Fatalf("me after logout: %d", w.Code)
	}
}

func mustExec(t *testing.T, db *sql.DB, q string) {
	t.Helper()
	if _, err := db.Exec(q); err != nil {
		t.Fatal(err)
	}
}
