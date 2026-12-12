// website_routes.go: read-only endpoints for the riftfit.win website.
//
// main() calls RegisterWebsiteRoutes(router, db).
//
// The routes are mounted at both /web and /api/web. Tailscale Funnel serves this
// API under /api and strips that prefix, so the website's request to
// https://<host>/api/web/... arrives here as /web/...; /api/web covers a direct
// connection without the Funnel prefix.
//
// The routes in this file are GET only and return no secrets; sign-in and
// owner-only writes are in auth_routes.go. CORS is allowed for riftfit.win, the
// riftfit Cloudflare Worker URL (and its PR preview URLs,
// https://<version>-riftfit.gdoescode.workers.dev) and the local Vite dev server.
//
// Devices on G's tailnet resolve the Funnel host name to a 100.x tailnet
// address, which Chrome treats as a local network. Chrome then asks the visitor
// for local network access and sends a preflight with
// Access-Control-Request-Private-Network, which we answer below. Visitors off
// the tailnet reach the public Funnel address and never see that prompt.
package main

import (
	"database/sql"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

var websiteOrigins = map[string]bool{
	"https://riftfit.win":                   true,
	"https://www.riftfit.win":               true,
	"https://riftfit.gdoescode.workers.dev": true,
	"http://localhost:5173":                 true,
}

func websiteCORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if websiteOrigins[origin] || strings.HasSuffix(origin, ".riftfit.pages.dev") ||
			(strings.HasPrefix(origin, "https://") && strings.HasSuffix(origin, "-riftfit.gdoescode.workers.dev")) {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Vary", "Origin")
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
			if c.GetHeader("Access-Control-Request-Private-Network") == "true" {
				c.Header("Access-Control-Allow-Private-Network", "true")
			}
		}
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

type webSummoner struct {
	Puuid         string `json:"puuid"`
	GameName      string `json:"game_name"`
	ProfileIconID *int64 `json:"profile_icon_id"`
	SummonerLevel *int64 `json:"summoner_level"`
}

type webPunishment struct {
	MatchID      string    `json:"match_id"`
	PlayedAt     time.Time `json:"played_at"`
	QueueID      *int64    `json:"queue_id"`
	GameMode     *string   `json:"game_mode"`
	DurationSec  *int64    `json:"duration_sec"`
	Champion     *string   `json:"champion"`
	Kills        *int64    `json:"kills"`
	Deaths       *int64    `json:"deaths"`
	Assists      *int64    `json:"assists"`
	CS           *int64    `json:"cs"`
	Position     *string   `json:"position"`
	VisionScore  *int64    `json:"vision_score"`
	Pushups      int64     `json:"pushups"`
	Situps       int64     `json:"situps"`
	PlankMinutes int64     `json:"plank_minutes"`
	Runs         int64     `json:"runs"`
}

type webRank struct {
	MatchID   *string   `json:"match_id"`
	QueueType string    `json:"queue_type"`
	Tier      string    `json:"tier"`
	Division  string    `json:"division"`
	LP        int64     `json:"lp"`
	At        time.Time `json:"at"`
}

func RegisterWebsiteRoutes(r *gin.Engine, db *sql.DB) {
	cfg := loadAuthConfig()
	if !cfg.loginEnabled() {
		log.Println("Website login is off: set RIFT_FIT_GOOGLE_CLIENT_ID/SECRET and/or RIFT_FIT_DISCORD_CLIENT_ID/SECRET to turn it on.")
	}
	registerWebsiteRoutesWith(r, db, cfg)
}

func registerWebsiteRoutesWith(r *gin.Engine, db *sql.DB, cfg authConfig) {
	initAuthDB(db)
	for _, prefix := range []string{"/web", "/api/web"} {
		g := r.Group(prefix, websiteCORS())
		registerWebsiteGroup(g, db)
		registerAuthRoutes(g, db, cfg) // auth_routes.go
	}
}

func registerWebsiteGroup(g *gin.RouterGroup, db *sql.DB) {
	g.OPTIONS("/*any", func(c *gin.Context) {})

	// GET /api/web/summoners/search?name=Faker
	// Case-insensitive match on the Riot game name. Returns up to 10 matches
	// because the tag line isn't stored yet.
	g.GET("/summoners/search", func(c *gin.Context) {
		name := strings.TrimSpace(c.Query("name"))
		if name == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "name is required"})
			return
		}
		rows, err := db.QueryContext(c, `
			SELECT puuid, riot_id_game_name, profile_icon_id, summoner_level
			FROM summoners
			WHERE lower(riot_id_game_name) = lower($1)
			ORDER BY id
			LIMIT 10`, name)
		if err != nil {
			webError(c, err)
			return
		}
		defer rows.Close()
		out := []webSummoner{}
		for rows.Next() {
			var s webSummoner
			var gn sql.NullString
			if err := rows.Scan(&s.Puuid, &gn, &s.ProfileIconID, &s.SummonerLevel); err != nil {
				webError(c, err)
				return
			}
			s.GameName = gn.String
			out = append(out, s)
		}
		c.JSON(http.StatusOK, out)
	})

	// GET /api/web/summoners/:puuid
	g.GET("/summoners/:puuid", func(c *gin.Context) {
		var s webSummoner
		var gn sql.NullString
		err := db.QueryRowContext(c, `
			SELECT puuid, riot_id_game_name, profile_icon_id, summoner_level
			FROM summoners WHERE puuid = $1`, c.Param("puuid")).
			Scan(&s.Puuid, &gn, &s.ProfileIconID, &s.SummonerLevel)
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "summoner not found"})
			return
		}
		if err != nil {
			webError(c, err)
			return
		}
		s.GameName = gn.String
		c.JSON(http.StatusOK, s)
	})

	// GET /api/web/summoners/:puuid/punishments?limit=200&offset=0
	// Newest first. One row per match, with the player's own stats.
	g.GET("/summoners/:puuid/punishments", func(c *gin.Context) {
		limit := clampInt(c.Query("limit"), 200, 1, 1000)
		offset := clampInt(c.Query("offset"), 0, 0, 1_000_000)
		rows, err := db.QueryContext(c, `
			SELECT m.riot_match_id,
			       m.game_start_timestamp,
			       m.queue_id, m.game_mode, m.game_duration,
			       pa.champion, pa.kills, pa.deaths, pa.assists, pa.total_minions_killed,
			       pa.position, pa.vision_score,
			       COALESCE(p.deaths_pushups, 0), COALESCE(p.cs_situps, 0),
			       COALESCE(p.loss_planks, 0), COALESCE(p.demotion_runs, 0)
			FROM punishments p
			JOIN summoners s ON s.id = p.summoner_id
			JOIN matches m ON m.id = p.match_id
			LEFT JOIN participants pa ON pa.match_id = p.match_id AND pa.summoner_id = p.summoner_id
			WHERE s.puuid = $1
			ORDER BY m.game_start_timestamp DESC
			LIMIT $2 OFFSET $3`, c.Param("puuid"), limit, offset)
		if err != nil {
			webError(c, err)
			return
		}
		defer rows.Close()
		out := []webPunishment{}
		for rows.Next() {
			var p webPunishment
			var startMs sql.NullInt64
			if err := rows.Scan(&p.MatchID, &startMs, &p.QueueID, &p.GameMode, &p.DurationSec,
				&p.Champion, &p.Kills, &p.Deaths, &p.Assists, &p.CS,
				&p.Position, &p.VisionScore,
				&p.Pushups, &p.Situps, &p.PlankMinutes, &p.Runs); err != nil {
				webError(c, err)
				return
			}
			p.PlayedAt = time.UnixMilli(startMs.Int64).UTC()
			out = append(out, p)
		}
		c.JSON(http.StatusOK, out)
	})

	// GET /api/web/summoners/:puuid/rank-history?queue=RANKED_SOLO_5x5
	// Oldest first, so it can go straight into a chart.
	g.GET("/summoners/:puuid/rank-history", func(c *gin.Context) {
		q := `
			SELECT m.riot_match_id, r.queue_type, r.tier, r.rank, r.lp, r.updated_at
			FROM rank_history r
			JOIN summoners s ON s.id = r.summoner_id
			LEFT JOIN matches m ON m.id = r.match_id
			WHERE s.puuid = $1`
		args := []any{c.Param("puuid")}
		if queue := c.Query("queue"); queue != "" {
			q += ` AND r.queue_type = $2`
			args = append(args, queue)
		}
		q += ` ORDER BY r.updated_at ASC LIMIT 2000`
		rows, err := db.QueryContext(c, q, args...)
		if err != nil {
			webError(c, err)
			return
		}
		defer rows.Close()
		out := []webRank{}
		for rows.Next() {
			var r webRank
			if err := rows.Scan(&r.MatchID, &r.QueueType, &r.Tier, &r.Division, &r.LP, &r.At); err != nil {
				webError(c, err)
				return
			}
			out = append(out, r)
		}
		c.JSON(http.StatusOK, out)
	})
}

func clampInt(raw string, def, lo, hi int) int {
	n, err := strconv.Atoi(raw)
	if err != nil {
		return def
	}
	if n < lo {
		return lo
	}
	if n > hi {
		return hi
	}
	return n
}

func webError(c *gin.Context, err error) {
	_ = c.Error(err)
	c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
}
