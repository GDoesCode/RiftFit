// auth_routes.go: website accounts (issue #27).
//
// Visitors can read every profile. To change anything (today: ticking off
// workouts) you sign in with Discord and claim your Riot account by setting a
// summoner icon we ask for, which proves you control that account.
//
// The site (riftfit.win) and this API (*.ts.net) are different sites, so
// browsers won't send a cookie from one to the other. The site sends the
// session as "Authorization: Bearer <token>" instead. Only the SHA-256 of a
// token is stored.
//
// Settings (environment variables):
//
//	RIFT_FIT_DISCORD_CLIENT_ID / RIFT_FIT_DISCORD_CLIENT_SECRET  required for login;
//	    without them the login routes answer 503 and everything else still works.
//	RIFT_FIT_API_PUBLIC_URL  public base of this API as the browser sees it
//	    (default https://homeserver.tailc3477d.ts.net/api). The Discord redirect
//	    URL is <this>/web/auth/discord/callback.
//	RIFT_FIT_SITE_URL        where to send people after login (default https://riftfit.win)
//	RIFT_FIT_RIOT_PROXY_URL  the riot_api service (default http://127.0.0.1:3000/)
//	RIFT_FIT_RIOT_PLATFORM   Riot platform host prefix (default euw1)
package main

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math/big"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	sessionTTL       = 30 * 24 * time.Hour
	loginStateTTL    = 10 * time.Minute
	loginCodeTTL     = 2 * time.Minute
	claimTTL         = 10 * time.Minute
	oauthStateCookie = "rf_oauth_state"
)

// Exercises a tick can be for. Same keys as the website uses.
var tickExercises = map[string]bool{"pushups": true, "situps": true, "plank_minutes": true, "runs": true}

// The default icons every League account owns, so anyone can switch to them.
const defaultIconCount = 29 // ids 0..28

var returnPathRe = regexp.MustCompile(`^/[A-Za-z0-9/_\-.%~]*$`)

type authConfig struct {
	DiscordClientID     string
	DiscordClientSecret string
	APIPublicURL        string
	SiteURL             string
	RiotProxyURL        string
	RiotPlatform        string
	DiscordAPI          string // overridable in tests
	HTTP                *http.Client
}

func loadAuthConfig() authConfig {
	or := func(v, def string) string {
		if v == "" {
			return def
		}
		return v
	}
	return authConfig{
		DiscordClientID:     getenvAny("RIFT_FIT_DISCORD_CLIENT_ID"),
		DiscordClientSecret: getenvAny("RIFT_FIT_DISCORD_CLIENT_SECRET"),
		APIPublicURL:        strings.TrimRight(or(getenvAny("RIFT_FIT_API_PUBLIC_URL"), "https://homeserver.tailc3477d.ts.net/api"), "/"),
		SiteURL:             strings.TrimRight(or(getenvAny("RIFT_FIT_SITE_URL"), "https://riftfit.win"), "/"),
		RiotProxyURL:        or(getenvAny("RIFT_FIT_RIOT_PROXY_URL"), "http://127.0.0.1:3000/"),
		RiotPlatform:        or(getenvAny("RIFT_FIT_RIOT_PLATFORM"), "euw1"),
		DiscordAPI:          "https://discord.com/api",
		HTTP:                &http.Client{Timeout: 15 * time.Second},
	}
}

func (a authConfig) loginEnabled() bool {
	return a.DiscordClientID != "" && a.DiscordClientSecret != ""
}

func (a authConfig) redirectURI() string {
	return a.APIPublicURL + "/web/auth/discord/callback"
}

// initAuthDB only creates tables that don't exist yet. It never changes or
// drops the tables the desktop app writes to.
func initAuthDB(db *sql.DB) {
	schemas := []string{
		`CREATE TABLE IF NOT EXISTS users(
			id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			discord_id TEXT NOT NULL UNIQUE,
			display_name TEXT,
			avatar TEXT,
			created_at TIMESTAMPTZ NOT NULL DEFAULT now()
		);`,
		`CREATE TABLE IF NOT EXISTS user_summoners(
			summoner_id BIGINT PRIMARY KEY REFERENCES summoners(id),
			user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			claimed_at TIMESTAMPTZ NOT NULL DEFAULT now()
		);`,
		`CREATE TABLE IF NOT EXISTS sessions(
			token_hash TEXT PRIMARY KEY,
			user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			expires_at TIMESTAMPTZ NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS login_states(
			state TEXT PRIMARY KEY,
			return_path TEXT NOT NULL,
			expires_at TIMESTAMPTZ NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS login_codes(
			code_hash TEXT PRIMARY KEY,
			user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			expires_at TIMESTAMPTZ NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS claim_challenges(
			user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			summoner_id BIGINT NOT NULL REFERENCES summoners(id),
			icon_id INTEGER NOT NULL,
			expires_at TIMESTAMPTZ NOT NULL,
			PRIMARY KEY (user_id, summoner_id)
		);`,
		`CREATE TABLE IF NOT EXISTS workout_ticks(
			summoner_id BIGINT NOT NULL REFERENCES summoners(id),
			match_id BIGINT NOT NULL REFERENCES matches(id),
			exercise TEXT NOT NULL,
			done_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			PRIMARY KEY (summoner_id, match_id, exercise)
		);`,
	}
	for _, s := range schemas {
		if _, err := db.Exec(s); err != nil {
			log.Fatalf("Error creating auth table: %v", err)
		}
	}
}

type webUser struct {
	ID          int64    `json:"id"`
	DisplayName string   `json:"display_name"`
	Avatar      string   `json:"avatar_url"`
	Summoners   []string `json:"summoners"` // PUUIDs this user has claimed
}

type tickChange struct {
	MatchID   string   `json:"match_id"  binding:"required"`
	Exercises []string `json:"exercises" binding:"required"`
	Done      bool     `json:"done"`
}

type webTick struct {
	MatchID  string `json:"match_id"`
	Exercise string `json:"exercise"`
}

func registerAuthRoutes(g *gin.RouterGroup, db *sql.DB, cfg authConfig) {
	// ---------- Discord login ----------

	// GET /auth/discord/start?return=/p/<puuid>
	// A full-page navigation from the site, not a fetch.
	g.GET("/auth/discord/start", func(c *gin.Context) {
		if !cfg.loginEnabled() {
			c.String(http.StatusServiceUnavailable, "Login isn't set up on this server yet.")
			return
		}
		ret := c.Query("return")
		if !returnPathRe.MatchString(ret) || strings.HasPrefix(ret, "//") {
			ret = "/"
		}
		state := randomToken()
		if _, err := db.ExecContext(c, `INSERT INTO login_states(state, return_path, expires_at) VALUES($1, $2, $3)`,
			state, ret, time.Now().Add(loginStateTTL)); err != nil {
			webError(c, err)
			return
		}
		// Ties the callback to this browser, so a stranger's login link can't
		// sign you in as them.
		http.SetCookie(c.Writer, &http.Cookie{
			Name: oauthStateCookie, Value: state, Path: "/", MaxAge: int(loginStateTTL.Seconds()),
			HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode,
		})
		q := url.Values{
			"client_id":     {cfg.DiscordClientID},
			"redirect_uri":  {cfg.redirectURI()},
			"response_type": {"code"},
			"scope":         {"identify"},
			"state":         {state},
		}
		c.Redirect(http.StatusFound, "https://discord.com/oauth2/authorize?"+q.Encode())
	})

	// GET /auth/discord/callback?code=..&state=..
	g.GET("/auth/discord/callback", func(c *gin.Context) {
		fail := func(msg string) {
			c.Redirect(http.StatusFound, cfg.SiteURL+"/#/login?error="+url.QueryEscape(msg))
		}
		if !cfg.loginEnabled() {
			fail("Login isn't set up on this server yet.")
			return
		}
		state := c.Query("state")
		cookie, _ := c.Cookie(oauthStateCookie)
		http.SetCookie(c.Writer, &http.Cookie{Name: oauthStateCookie, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, Secure: true})
		if state == "" || cookie != state {
			fail("That sign-in link expired. Please try again.")
			return
		}
		var ret string
		err := db.QueryRowContext(c, `DELETE FROM login_states WHERE state = $1 AND expires_at > now() RETURNING return_path`, state).Scan(&ret)
		if err != nil {
			fail("That sign-in link expired. Please try again.")
			return
		}
		if c.Query("code") == "" {
			fail("Discord sign-in was cancelled.")
			return
		}
		du, err := cfg.discordUser(c.Query("code"))
		if err != nil {
			log.Printf("discord login: %v", err)
			fail("Discord sign-in didn't work. Please try again.")
			return
		}
		var userID int64
		err = db.QueryRowContext(c, `
			INSERT INTO users(discord_id, display_name, avatar) VALUES($1, $2, $3)
			ON CONFLICT (discord_id) DO UPDATE SET display_name = EXCLUDED.display_name, avatar = EXCLUDED.avatar
			RETURNING id`, du.ID, du.name(), du.avatarURL()).Scan(&userID)
		if err != nil {
			webError(c, err)
			return
		}
		// Hand the site a short-lived one-time code rather than the session
		// itself, so the long-lived token never sits in a URL or history.
		code := randomToken()
		if _, err := db.ExecContext(c, `INSERT INTO login_codes(code_hash, user_id, expires_at) VALUES($1, $2, $3)`,
			hashToken(code), userID, time.Now().Add(loginCodeTTL)); err != nil {
			webError(c, err)
			return
		}
		c.Redirect(http.StatusFound, cfg.SiteURL+"/#/login?code="+code+"&return="+url.QueryEscape(ret))
	})

	// POST /auth/exchange {"code": ".."} -> {"token": "..", "user": {..}}
	g.POST("/auth/exchange", func(c *gin.Context) {
		var body struct {
			Code string `json:"code" binding:"required"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "code is required"})
			return
		}
		var userID int64
		err := db.QueryRowContext(c, `DELETE FROM login_codes WHERE code_hash = $1 AND expires_at > now() RETURNING user_id`,
			hashToken(body.Code)).Scan(&userID)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "That sign-in link expired. Please try again."})
			return
		}
		token := randomToken()
		if _, err := db.ExecContext(c, `INSERT INTO sessions(token_hash, user_id, expires_at) VALUES($1, $2, $3)`,
			hashToken(token), userID, time.Now().Add(sessionTTL)); err != nil {
			webError(c, err)
			return
		}
		// Housekeeping: drop expired rows now and then.
		_, _ = db.ExecContext(c, `DELETE FROM sessions WHERE expires_at < now()`)
		_, _ = db.ExecContext(c, `DELETE FROM login_states WHERE expires_at < now()`)
		_, _ = db.ExecContext(c, `DELETE FROM login_codes WHERE expires_at < now()`)
		_, _ = db.ExecContext(c, `DELETE FROM claim_challenges WHERE expires_at < now()`)
		u, err := loadUser(c, db, userID)
		if err != nil {
			webError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"token": token, "user": u})
	})

	authed := func(c *gin.Context) (int64, bool) {
		userID, err := sessionUser(c, db)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Please sign in."})
			return 0, false
		}
		return userID, true
	}

	// GET /me
	g.GET("/me", func(c *gin.Context) {
		userID, ok := authed(c)
		if !ok {
			return
		}
		u, err := loadUser(c, db, userID)
		if err != nil {
			webError(c, err)
			return
		}
		c.JSON(http.StatusOK, u)
	})

	// POST /auth/logout
	g.POST("/auth/logout", func(c *gin.Context) {
		if tok := bearerToken(c); tok != "" {
			_, _ = db.ExecContext(c, `DELETE FROM sessions WHERE token_hash = $1`, hashToken(tok))
		}
		c.Status(http.StatusNoContent)
	})

	// ---------- Claiming a Riot account ----------

	// POST /summoners/:puuid/claim -> {"icon_id": 7, "expires_at": ".."}
	g.POST("/summoners/:puuid/claim", func(c *gin.Context) {
		userID, ok := authed(c)
		if !ok {
			return
		}
		summonerID, err := summonerIDFor(c, db, c.Param("puuid"))
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "summoner not found"})
			return
		} else if err != nil {
			webError(c, err)
			return
		}
		current, err := cfg.currentIcon(c.Param("puuid"))
		if err != nil {
			log.Printf("claim: icon lookup: %v", err)
			c.JSON(http.StatusBadGateway, gin.H{"error": "Couldn't reach Riot to check your icon. Please try again."})
			return
		}
		icon := current
		for icon == current {
			n, _ := rand.Int(rand.Reader, big.NewInt(defaultIconCount))
			icon = int(n.Int64())
		}
		expires := time.Now().Add(claimTTL)
		_, err = db.ExecContext(c, `
			INSERT INTO claim_challenges(user_id, summoner_id, icon_id, expires_at) VALUES($1, $2, $3, $4)
			ON CONFLICT (user_id, summoner_id) DO UPDATE SET icon_id = EXCLUDED.icon_id, expires_at = EXCLUDED.expires_at`,
			userID, summonerID, icon, expires)
		if err != nil {
			webError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"icon_id": icon, "expires_at": expires.UTC()})
	})

	// POST /summoners/:puuid/claim/verify -> the updated user
	g.POST("/summoners/:puuid/claim/verify", func(c *gin.Context) {
		userID, ok := authed(c)
		if !ok {
			return
		}
		summonerID, err := summonerIDFor(c, db, c.Param("puuid"))
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "summoner not found"})
			return
		}
		var want int
		err = db.QueryRowContext(c, `SELECT icon_id FROM claim_challenges WHERE user_id = $1 AND summoner_id = $2 AND expires_at > now()`,
			userID, summonerID).Scan(&want)
		if err != nil {
			c.JSON(http.StatusGone, gin.H{"error": "That check ran out of time. Start again to get a new icon."})
			return
		}
		got, err := cfg.currentIcon(c.Param("puuid"))
		if err != nil {
			log.Printf("claim verify: icon lookup: %v", err)
			c.JSON(http.StatusBadGateway, gin.H{"error": "Couldn't reach Riot to check your icon. Please try again."})
			return
		}
		if got != want {
			c.JSON(http.StatusConflict, gin.H{"error": "Your icon hasn't changed yet. It can take a minute to show up, so try again shortly.", "current_icon_id": got})
			return
		}
		// Whoever can change the icon controls the account, so a verified claim
		// also takes the profile over from any earlier owner.
		tx, err := db.BeginTx(c, nil)
		if err != nil {
			webError(c, err)
			return
		}
		defer tx.Rollback()
		if _, err := tx.ExecContext(c, `
			INSERT INTO user_summoners(summoner_id, user_id) VALUES($1, $2)
			ON CONFLICT (summoner_id) DO UPDATE SET user_id = EXCLUDED.user_id, claimed_at = now()`,
			summonerID, userID); err != nil {
			webError(c, err)
			return
		}
		if _, err := tx.ExecContext(c, `DELETE FROM claim_challenges WHERE summoner_id = $1`, summonerID); err != nil {
			webError(c, err)
			return
		}
		if err := tx.Commit(); err != nil {
			webError(c, err)
			return
		}
		u, err := loadUser(c, db, userID)
		if err != nil {
			webError(c, err)
			return
		}
		c.JSON(http.StatusOK, u)
	})

	// DELETE /summoners/:puuid/claim — let go of a profile you own.
	g.DELETE("/summoners/:puuid/claim", func(c *gin.Context) {
		userID, ok := authed(c)
		if !ok {
			return
		}
		_, err := db.ExecContext(c, `
			DELETE FROM user_summoners
			WHERE user_id = $1 AND summoner_id = (SELECT id FROM summoners WHERE puuid = $2)`, userID, c.Param("puuid"))
		if err != nil {
			webError(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	})

	// ---------- Workout ticks ----------

	// GET /summoners/:puuid/ticks — public, read-only.
	g.GET("/summoners/:puuid/ticks", func(c *gin.Context) {
		rows, err := db.QueryContext(c, `
			SELECT m.riot_match_id, t.exercise
			FROM workout_ticks t
			JOIN summoners s ON s.id = t.summoner_id
			JOIN matches m ON m.id = t.match_id
			WHERE s.puuid = $1`, c.Param("puuid"))
		if err != nil {
			webError(c, err)
			return
		}
		defer rows.Close()
		out := []webTick{}
		for rows.Next() {
			var t webTick
			if err := rows.Scan(&t.MatchID, &t.Exercise); err != nil {
				webError(c, err)
				return
			}
			out = append(out, t)
		}
		c.JSON(http.StatusOK, out)
	})

	// PUT /summoners/:puuid/ticks — owner only.
	// Body: one change {"match_id","exercises":[..],"done"} or a list of them.
	g.PUT("/summoners/:puuid/ticks", func(c *gin.Context) {
		userID, ok := authed(c)
		if !ok {
			return
		}
		var summonerID int64
		err := db.QueryRowContext(c, `
			SELECT s.id FROM summoners s JOIN user_summoners us ON us.summoner_id = s.id
			WHERE s.puuid = $1 AND us.user_id = $2`, c.Param("puuid"), userID).Scan(&summonerID)
		if err == sql.ErrNoRows {
			c.JSON(http.StatusForbidden, gin.H{"error": "Only this profile's owner can tick off workouts."})
			return
		} else if err != nil {
			webError(c, err)
			return
		}
		raw, err := io.ReadAll(io.LimitReader(c.Request.Body, 1<<20))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "bad body"})
			return
		}
		var changes []tickChange
		if err := json.Unmarshal(raw, &changes); err != nil {
			var one tickChange
			if err := json.Unmarshal(raw, &one); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "bad body"})
				return
			}
			changes = []tickChange{one}
		}
		if len(changes) > 2000 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "too many changes"})
			return
		}
		tx, err := db.BeginTx(c, nil)
		if err != nil {
			webError(c, err)
			return
		}
		defer tx.Rollback()
		for _, ch := range changes {
			// Only matches this player actually owes a punishment for.
			var matchID int64
			err := tx.QueryRowContext(c, `
				SELECT p.match_id FROM punishments p JOIN matches m ON m.id = p.match_id
				WHERE p.summoner_id = $1 AND m.riot_match_id = $2`, summonerID, ch.MatchID).Scan(&matchID)
			if err == sql.ErrNoRows {
				continue // unknown match: skip rather than fail an import
			} else if err != nil {
				webError(c, err)
				return
			}
			for _, ex := range ch.Exercises {
				if !tickExercises[ex] {
					c.JSON(http.StatusBadRequest, gin.H{"error": "unknown exercise " + ex})
					return
				}
				if ch.Done {
					_, err = tx.ExecContext(c, `INSERT INTO workout_ticks(summoner_id, match_id, exercise) VALUES($1, $2, $3)
						ON CONFLICT DO NOTHING`, summonerID, matchID, ex)
				} else {
					_, err = tx.ExecContext(c, `DELETE FROM workout_ticks WHERE summoner_id = $1 AND match_id = $2 AND exercise = $3`,
						summonerID, matchID, ex)
				}
				if err != nil {
					webError(c, err)
					return
				}
			}
		}
		if err := tx.Commit(); err != nil {
			webError(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	})
}

// ---------- helpers ----------

func randomToken() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

func hashToken(t string) string {
	sum := sha256.Sum256([]byte(t))
	return hex.EncodeToString(sum[:])
}

func bearerToken(c *gin.Context) string {
	h := c.GetHeader("Authorization")
	if len(h) > 7 && strings.EqualFold(h[:7], "Bearer ") {
		return strings.TrimSpace(h[7:])
	}
	return ""
}

func sessionUser(c *gin.Context, db *sql.DB) (int64, error) {
	tok := bearerToken(c)
	if tok == "" {
		return 0, errors.New("no token")
	}
	var userID int64
	err := db.QueryRowContext(c, `SELECT user_id FROM sessions WHERE token_hash = $1 AND expires_at > now()`, hashToken(tok)).Scan(&userID)
	return userID, err
}

func summonerIDFor(c *gin.Context, db *sql.DB, puuid string) (int64, error) {
	var id int64
	err := db.QueryRowContext(c, `SELECT id FROM summoners WHERE puuid = $1`, puuid).Scan(&id)
	return id, err
}

func loadUser(c *gin.Context, db *sql.DB, userID int64) (webUser, error) {
	u := webUser{ID: userID, Summoners: []string{}}
	var name, avatar sql.NullString
	if err := db.QueryRowContext(c, `SELECT display_name, avatar FROM users WHERE id = $1`, userID).Scan(&name, &avatar); err != nil {
		return u, err
	}
	u.DisplayName, u.Avatar = name.String, avatar.String
	rows, err := db.QueryContext(c, `
		SELECT s.puuid FROM user_summoners us JOIN summoners s ON s.id = us.summoner_id
		WHERE us.user_id = $1 ORDER BY us.claimed_at`, userID)
	if err != nil {
		return u, err
	}
	defer rows.Close()
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return u, err
		}
		u.Summoners = append(u.Summoners, p)
	}
	return u, rows.Err()
}

type discordUser struct {
	ID         string  `json:"id"`
	Username   string  `json:"username"`
	GlobalName *string `json:"global_name"`
	Avatar     *string `json:"avatar"`
}

func (d discordUser) name() string {
	if d.GlobalName != nil && *d.GlobalName != "" {
		return *d.GlobalName
	}
	return d.Username
}

func (d discordUser) avatarURL() string {
	if d.Avatar == nil || *d.Avatar == "" {
		return ""
	}
	return fmt.Sprintf("https://cdn.discordapp.com/avatars/%s/%s.png?size=64", d.ID, *d.Avatar)
}

// discordUser trades the login code for an access token and reads who signed in.
func (a authConfig) discordUser(code string) (discordUser, error) {
	var du discordUser
	form := url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"redirect_uri":  {a.redirectURI()},
		"client_id":     {a.DiscordClientID},
		"client_secret": {a.DiscordClientSecret},
	}
	resp, err := a.HTTP.PostForm(a.DiscordAPI+"/oauth2/token", form)
	if err != nil {
		return du, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return du, fmt.Errorf("token exchange: %d %s", resp.StatusCode, b)
	}
	var tok struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tok); err != nil {
		return du, err
	}
	req, _ := http.NewRequest("GET", a.DiscordAPI+"/users/@me", nil)
	req.Header.Set("Authorization", "Bearer "+tok.AccessToken)
	resp2, err := a.HTTP.Do(req)
	if err != nil {
		return du, err
	}
	defer resp2.Body.Close()
	if resp2.StatusCode != http.StatusOK {
		return du, fmt.Errorf("users/@me: %d", resp2.StatusCode)
	}
	if err := json.NewDecoder(resp2.Body).Decode(&du); err != nil {
		return du, err
	}
	if du.ID == "" {
		return du, errors.New("discord returned no user id")
	}
	return du, nil
}

// currentIcon asks Riot (through the riot_api proxy, which holds the key) for
// the account's summoner icon right now.
func (a authConfig) currentIcon(puuid string) (int, error) {
	target := fmt.Sprintf("https://%s.api.riotgames.com/lol/summoner/v4/summoners/by-puuid/%s",
		a.RiotPlatform, url.PathEscape(puuid))
	resp, err := a.HTTP.Get(a.RiotProxyURL + "?url=" + url.QueryEscape(target))
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("riot summoner lookup: %d", resp.StatusCode)
	}
	var s struct {
		ProfileIconID *int `json:"profileIconId"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&s); err != nil {
		return 0, err
	}
	if s.ProfileIconID == nil {
		return 0, errors.New("riot returned no profileIconId")
	}
	return *s.ProfileIconID, nil
}
