package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

// ==========================================
// Structs for Data Validation & Payloads
// ==========================================

type SummonerPayload struct {
	Puuid          string `json:"puuid"                binding:"required"`
	RiotIdGameName string `json:"riot_id_game_name"    binding:"required"`
	ProfileIconId  int    `json:"profile_icon_id"`
	SummonerLevel  int    `json:"summoner_level"`
}

type ParticipantPayload struct {
	MatchId            string  `json:"match_id"    binding:"required"`
	Puuid              string  `json:"puuid"       binding:"required"`
	Champion           string  `json:"champion_name"`
	Kills              int     `json:"kills"`
	Deaths             int     `json:"deaths"`
	Assists            int     `json:"assists"`
	Kda                float64 `json:"kda"`
	Team               string  `json:"team"`
	Position           string  `json:"individual_position"`
	GoldEarned         int     `json:"gold_earned"`
	TotalMinionsKilled int     `json:"total_minions_killed"`
	VisionScore        int     `json:"vision_score"`
}

type MatchPayload struct {
	MatchId            string `json:"match_id"                binding:"required"`
	GameStartTimestamp int64  `json:"game_start_timestamp"    binding:"required"`
	GameMode           string `json:"game_mode"`
	GameDuration       int    `json:"game_duration"`
	MapId              int    `json:"map_id"`
	QueueId            int    `json:"queue_id"`
}

type LiveSnapshotPayload struct {
	Puuid   string `json:"puuid" binding:"required"`
	Kills   int    `json:"kills"`
	Deaths  int    `json:"deaths"`
	Assists int    `json:"assists"`
}

type PunishmentPayload struct {
	MatchId       string `json:"match_id"   binding:"required"`
	Puuid         string `json:"puuid"      binding:"required"`
	DeathsPushups int    `json:"death_pushups"`
	CsSitups      int    `json:"cs_situps"`
	LossPlanks    int    `json:"loss_planks"`
	DemotionRuns  int    `json:"demotion_runs"`
}

type RankPayload struct {
	MatchId   string `json:"match_id"        binding:"required"`
	Puuid     string `json:"puuid"           binding:"required"`
	QueueType string `json:"queue_type"      binding:"required"`
	Tier      string `json:"tier"            binding:"required"`
	Rank      string `json:"rank"            binding:"required"`
	LP        int    `json:"league_points"`
}

// ==========================================
// Dependency Injection Struct
// ==========================================

type Handler struct {
	DB *sql.DB
}

// ==========================================
// Main Function & Initialization
// ==========================================

func main() {
	// RIFT_FIT_DATABASE_URL is the name to use. The older names still work so
	// the service keeps starting whichever one its unit file sets.
	connStr := getenvAny("RIFT_FIT_DATABASE_URL", "RIFTFIT_DATABASE_URL", "RIFT_FITNESS_TRACKER_DATABASE_URL")
	if connStr == "" {
		log.Fatal("RIFT_FIT_DATABASE_URL environment variable is missing")
	}

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	initDB(db)

	h := &Handler{DB: db}
	r := gin.Default()

	api := r.Group("/")
	{
		matches := api.Group("/matches")
		{
			matches.GET("/:id/exists", h.CheckMatchExists)
			matches.POST("/live", h.LiveTick)
			matches.POST("", h.StoreMatch)
		}
		rank := api.Group("/rank")
		{
			rank.GET("/:puuid/:timestamp", h.GetRankAtTime)
			rank.POST("", h.StoreRank)
		}
		summoner := api.Group("/summoner")
		{
			summoner.GET("/:puuid", h.GetSummonerByPuuid)
			summoner.POST("", h.UpsertSummoner)
		}
		api.POST("/participants", h.StoreParticipant)
		api.POST("/punishments", h.StorePunishment)
	}

	// Read-only routes for the riftfit.win website (website_routes.go).
	RegisterWebsiteRoutes(r, db)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}
	// "/api" is stripped by Funnel but not by the Cloudflare Tunnel (prefix.go).
	log.Fatal(http.ListenAndServe(":"+port, stripPathPrefix("/api", r)))
}

// getenvAny returns the first non-empty environment variable out of names.
func getenvAny(names ...string) string {
	for _, n := range names {
		if v := os.Getenv(n); v != "" {
			return v
		}
	}
	return ""
}

func initDB(db *sql.DB) {
	schemas := []string{
		`CREATE TABLE IF NOT EXISTS summoners(
			id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			puuid TEXT NOT NULL UNIQUE,
			riot_id_game_name TEXT,
			profile_icon_id INTEGER,
			summoner_level INTEGER
		);`,
		`CREATE TABLE IF NOT EXISTS matches(
			id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			riot_match_id TEXT NOT NULL UNIQUE, 
			game_start_timestamp BIGINT,
			game_mode TEXT,
			game_duration INTEGER,
			map_id INTEGER,
			queue_id INTEGER
		);`,
		`CREATE TABLE IF NOT EXISTS participants(
			id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			match_id BIGINT NOT NULL REFERENCES matches(id),
			summoner_id BIGINT NOT NULL REFERENCES summoners(id),
			champion TEXT,
			kills INTEGER,
			deaths INTEGER,
			assists INTEGER,
			kda REAL,
			team TEXT,
			position TEXT,
			gold_earned INTEGER,
			total_minions_killed INTEGER,
			vision_score INTEGER,
			UNIQUE(match_id, summoner_id)
		);`,
		// Added for support punishments; CREATE TABLE IF NOT EXISTS won't add it to an existing table
		`ALTER TABLE participants ADD COLUMN IF NOT EXISTS vision_score INTEGER;`,
		`CREATE TABLE IF NOT EXISTS live_games(
			id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			summoner_id BIGINT NOT NULL REFERENCES summoners(id),
			timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			kills INTEGER,
			deaths INTEGER,
			assists INTEGER
		);`,
		`CREATE TABLE IF NOT EXISTS punishments(
			id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			match_id BIGINT NOT NULL REFERENCES matches(id),
			summoner_id BIGINT NOT NULL REFERENCES summoners(id),
			timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			deaths_pushups INTEGER DEFAULT 0,
			cs_situps INTEGER DEFAULT 0,
			loss_planks INTEGER DEFAULT 0,
			demotion_runs INTEGER DEFAULT 0,
			UNIQUE(match_id, summoner_id)
		);`,
		`CREATE TABLE IF NOT EXISTS rank_history(
			id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			match_id BIGINT NOT NULL REFERENCES matches(id),
			summoner_id BIGINT NOT NULL REFERENCES summoners(id),
			queue_type TEXT,
			tier TEXT,
			rank TEXT,
			lp INTEGER,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(match_id, summoner_id)
		);`,
	}

	for _, schema := range schemas {
		if _, err := db.Exec(schema); err != nil {
			log.Fatalf("Error creating table: %v", err)
		}
	}
	log.Println("Database schemas initialized successfully.")
}

// ==========================================
// HTTP Route Handlers
// ==========================================

func (h *Handler) CheckMatchExists(c *gin.Context) {
	matchId := c.Param("id")
	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM matches WHERE riot_match_id = $1)`

	err := h.DB.QueryRow(query, matchId).Scan(&exists)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"exists": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"exists": exists})
}

func (h *Handler) GetRankAtTime(c *gin.Context) {
	puuid := c.Param("puuid")
	matchTimestampStr := c.Param("timestamp")
	matchTimestampMs, err := strconv.ParseInt(matchTimestampStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid timestamp"})
		return
	}

	matchTimestampSec := float64(matchTimestampMs) / 1000.0

	query := `SELECT tier, rank, lp FROM rank_history 
			  WHERE summoner_id = (SELECT id FROM summoners WHERE puuid = $1)
			  ORDER BY ABS(EXTRACT(EPOCH FROM updated_at) - $2) ASC LIMIT 1`

	var tier, rank string
	var lp int
	http_err := h.DB.QueryRow(query, puuid, matchTimestampSec).Scan(&tier, &rank, &lp)
	if http_err != nil {
		if http_err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "No rank history found for this summoner"})
			return
		}

		log.Printf("Database error: %v", http_err) // Fixed logging variable
		c.JSON(http.StatusInternalServerError, gin.H{"error": http_err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"tier": tier, "rank": rank, "lp": lp})
}

func (h *Handler) GetSummonerByPuuid(c *gin.Context) {
	puuid := c.Param("puuid")

	query := `SELECT puuid, riot_id_game_name, profile_icon_id, summoner_level 
			  FROM summoners WHERE puuid = $1`

	var s SummonerPayload
	err := h.DB.QueryRow(query, puuid).Scan(&s.Puuid, &s.RiotIdGameName, &s.ProfileIconId, &s.SummonerLevel)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Summoner not found"})
			return
		}
		log.Printf("Database error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, s)
}

func (h *Handler) LiveTick(c *gin.Context) {
	var p LiveSnapshotPayload
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	query := `
		INSERT INTO live_games(summoner_id, kills, deaths, assists)
		VALUES ((SELECT id FROM summoners WHERE puuid = $1), $2, $3, $4)`

	_, err := h.DB.Exec(query, p.Puuid, p.Kills, p.Deaths, p.Assists)
	if err != nil {
		log.Printf("Database error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "live tick saved"})
}

func (h *Handler) UpsertSummoner(c *gin.Context) {
	var p SummonerPayload
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	query := `
		INSERT INTO summoners(puuid, riot_id_game_name, profile_icon_id, summoner_level)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (puuid) DO UPDATE SET
			riot_id_game_name = EXCLUDED.riot_id_game_name,
			profile_icon_id = EXCLUDED.profile_icon_id,
			summoner_level = EXCLUDED.summoner_level`

	_, err := h.DB.Exec(query, p.Puuid, p.RiotIdGameName, p.ProfileIconId, p.SummonerLevel)
	if err != nil {
		log.Printf("Database error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "summoner saved"})
}

func (h *Handler) StoreMatch(c *gin.Context) {
	var p MatchPayload
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	query := `
		INSERT INTO matches(riot_match_id, game_start_timestamp, game_mode, game_duration, map_id, queue_id)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (riot_match_id) DO NOTHING`

	_, err := h.DB.Exec(query, p.MatchId, p.GameStartTimestamp, p.GameMode, p.GameDuration, p.MapId, p.QueueId)
	if err != nil {
		log.Printf("Database error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "match saved"})
}

func (h *Handler) StoreParticipant(c *gin.Context) {
	var p ParticipantPayload
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	query := `
		INSERT INTO participants(match_id, summoner_id, champion, kills, deaths, assists, kda, team, position, gold_earned, total_minions_killed, vision_score)
		VALUES (
			(SELECT id FROM matches WHERE riot_match_id = $1), 
			(SELECT id FROM summoners WHERE puuid = $2), 
			$3, $4, $5, $6, $7, $8, $9, $10, $11, $12
		)`

	_, err := h.DB.Exec(query, p.MatchId, p.Puuid, p.Champion, p.Kills, p.Deaths, p.Assists, p.Kda, p.Team, p.Position, p.GoldEarned, p.TotalMinionsKilled, p.VisionScore)
	if err != nil {
		log.Printf("Database error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "participant saved"})
}

func (h *Handler) StorePunishment(c *gin.Context) {
	var p PunishmentPayload
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	query := `
		INSERT INTO punishments(match_id, summoner_id, deaths_pushups, cs_situps, loss_planks, demotion_runs)
		VALUES (
			(SELECT id FROM matches WHERE riot_match_id = $1),
			(SELECT id FROM summoners WHERE puuid = $2),
			$3, $4, $5, $6
		)
		ON CONFLICT (match_id, summoner_id) DO NOTHING`

	_, err := h.DB.Exec(query, p.MatchId, p.Puuid, p.DeathsPushups, p.CsSitups, p.LossPlanks, p.DemotionRuns)
	if err != nil {
		log.Printf("Database error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "punishment saved"})
}

func (h *Handler) StoreRank(c *gin.Context) {
	var p RankPayload
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	query := `
		INSERT INTO rank_history(match_id, summoner_id, queue_type, tier, rank, lp)
		VALUES (
			(SELECT id FROM matches WHERE riot_match_id = $1),
			(SELECT id FROM summoners WHERE puuid = $2),
			$3, $4, $5, $6
		)
		ON CONFLICT (match_id, summoner_id) DO NOTHING`

	_, err := h.DB.Exec(query, p.MatchId, p.Puuid, p.QueueType, p.Tier, p.Rank, p.LP)
	if err != nil {
		log.Printf("Database error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save rank: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "rank saved"})
}
