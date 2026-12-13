package main

import (
	"errors"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load environment variables
	// RIFT_FIT_API_KEY is the name to use. The older names still work so the
	// service keeps starting whichever one its unit file sets.
	var apiKey string
	for _, name := range []string{"RIFT_FIT_API_KEY", "RIFTFIT_RIOT_API_KEY", "RIFT_FITNESS_TRACKER_API_KEY"} {
		if apiKey = os.Getenv(name); apiKey != "" {
			break
		}
	}
	if apiKey == "" {
		log.Fatal("RIFT_FIT_API_KEY environment variable is missing")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000" // Default fallback
	}

	// Never follow redirects: the Riot key header would be sent to wherever
	// the redirect points.
	client := &http.Client{
		Timeout: 15 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	r := gin.Default()

	// The Proxy Endpoint
	r.GET("/", func(c *gin.Context) {
		targetURL := c.Query("url")

		if err := checkRiotURL(targetURL); err != nil {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "Forbidden: Proxy only allowed for official Riot API domains.",
			})
			return
		}

		// Construct the outbound request to Riot
		req, err := http.NewRequest("GET", targetURL, nil)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid target URL architecture"})
			return
		}

		// Inject API key safely at the server layer
		req.Header.Set("X-Riot-Token", apiKey)
		req.Header.Set("Accept", "application/json")

		// Execute the request
		resp, err := client.Do(req)
		if err != nil {
			log.Printf("Proxy round-trip error: %v\n", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Proxy failed to communicate with Riot API"})
			return
		}
		defer resp.Body.Close()

		// Read and stream the response body back to the client
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse stream payload from Riot"})
			return
		}

		// Forward the exact status code, content type, and raw data layout
		c.Data(resp.StatusCode, resp.Header.Get("Content-Type"), body)
	})

	log.Printf("Riot Proxy server running on port %s\n", port)
	// "/api/riot" is stripped by Funnel but not by the Cloudflare Tunnel (prefix.go).
	log.Fatal(http.ListenAndServe(":"+port, stripPathPrefix("/api/riot", r)))
}

// checkRiotURL only lets through https URLs whose host is riotgames.com or a
// subdomain of it. The old check (strings.Contains) also accepted URLs like
// https://example.com/?x=riotgames.com, which would have sent the Riot API key
// to example.com.
func checkRiotURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return err
	}
	host := strings.ToLower(u.Hostname())
	if u.Scheme != "https" || u.User != nil || u.Port() != "" {
		return errors.New("not a plain https URL")
	}
	if host != "riotgames.com" && !strings.HasSuffix(host, ".riotgames.com") {
		return errors.New("not a Riot host")
	}
	return nil
}
