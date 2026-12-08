package main

import (
	"io"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load environment variables
	apiKey := os.Getenv("RIFT_FITNESS_TRACKER_API_KEY")
	if apiKey == "" {
		log.Fatal("RIFT_FITNESS_TRACKER_API_KEY environment variable is missing")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000" // Default fallback
	}

	r := gin.Default()

	// The Proxy Endpoint
	r.GET("/", func(c *gin.Context) {
		targetURL := c.Query("url")

		if targetURL == "" || !strings.Contains(targetURL, "riotgames.com") {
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
		client := &http.Client{}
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
	r.Run(":" + port)
}