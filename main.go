package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Post represents a social media post from the SSE stream
type Post struct {
	Timestamp int64 `json:"timestamp"`
	Likes     int   `json:"likes,omitempty"`
	Comments  int   `json:"comments,omitempty"`
	Favorites int   `json:"favorites,omitempty"`
	Retweets  int   `json:"retweets,omitempty"`
}

// AnalysisResponse represents the JSON response structure
type AnalysisResponse struct {
	TotalPosts       int   `json:"total_posts"`
	MinimumTimestamp int64 `json:"minimum_timestamp"`
	MaximumTimestamp int64 `json:"maximum_timestamp"`
	AvgLikes         int   `json:"avg_likes,omitempty"`
	AvgComments      int   `json:"avg_comments,omitempty"`
	AvgFavorites     int   `json:"avg_favorites,omitempty"`
	AvgRetweets      int   `json:"avg_retweets,omitempty"`
}

func main() {
	// Only handle /analysis endpoint, everything else returns 404
	http.HandleFunc("/analysis", handleAnalysis)
	http.HandleFunc("/", handle404)

	fmt.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

// handle404 returns 404 for all non-analysis endpoints
func handle404(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/analysis" {
		http.NotFound(w, r)
		return
	}
}

// handleAnalysis processes the /analysis endpoint
func handleAnalysis(w http.ResponseWriter, r *http.Request) {
	// Only allow GET requests
	if r.Method != http.MethodGet {
		http.NotFound(w, r)
		return
	}

	// Parse query parameters
	duration := r.URL.Query().Get("duration")
	dimension := r.URL.Query().Get("dimension")

	if duration == "" || dimension == "" {
		http.Error(w, "Missing required parameters: duration and dimension", http.StatusBadRequest)
		return
	}

	// Validate dimension parameter
	validDimensions := map[string]bool{
		"likes":     true,
		"comments":  true,
		"favorites": true,
		"retweets":  true,
	}
	if !validDimensions[dimension] {
		http.Error(w, "Invalid dimension. Must be one of: likes, comments, favorites, retweets", http.StatusBadRequest)
		return
	}

	// Parse duration
	analyseDuration, err := parseDuration(duration)
	if err != nil {
		http.Error(w, fmt.Sprintf("Invalid duration format: %v", err), http.StatusBadRequest)
		return
	}

	// Consume SSE stream and analyze data
	analysis, err := analyzeStream(analyseDuration, dimension)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error analyzing stream: %v", err), http.StatusInternalServerError)
		return
	}

	// Return JSON response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(analysis)
}

// parseDuration converts duration strings like "30s", "5m", "1h" to time.Duration
func parseDuration(duration string) (time.Duration, error) {
	// First try Go's built-in parser for complex formats
	if parsed, err := time.ParseDuration(duration); err == nil {
		return parsed, nil
	}

	// Handle simple suffixes as fallback
	if strings.HasSuffix(duration, "s") {
		seconds, err := strconv.Atoi(strings.TrimSuffix(duration, "s"))
		if err != nil {
			return 0, err
		}
		return time.Duration(seconds) * time.Second, nil
	}
	if strings.HasSuffix(duration, "m") {
		minutes, err := strconv.Atoi(strings.TrimSuffix(duration, "m"))
		if err != nil {
			return 0, err
		}
		return time.Duration(minutes) * time.Minute, nil
	}
	if strings.HasSuffix(duration, "h") {
		hours, err := strconv.Atoi(strings.TrimSuffix(duration, "h"))
		if err != nil {
			return 0, err
		}
		return time.Duration(hours) * time.Hour, nil
	}

	return 0, fmt.Errorf("invalid duration format: %s", duration)
}

// analyzeStream consumes the SSE stream for the specified duration and returns analysis
func analyzeStream(duration time.Duration, dimension string) (*AnalysisResponse, error) {
	// Create HTTP client with timeout
	client := &http.Client{
		Timeout: duration + 10*time.Second, // Add buffer time
	}

	// Connect to the SSE stream
	resp, err := client.Get("https://stream.upfluence.co/stream")
	if err != nil {
		return nil, fmt.Errorf("failed to connect to stream: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("stream returned status %d", resp.StatusCode)
	}

	// Track analysis data
	posts := []Post{}
	startTime := time.Now()
	scanner := bufio.NewScanner(resp.Body)

	// Process stream events until duration expires
	for scanner.Scan() {
		// Check if duration has elapsed
		if time.Since(startTime) >= duration {
			break
		}

		line := strings.TrimSpace(scanner.Text())
		
		// Skip empty lines and SSE metadata
		if line == "" || strings.HasPrefix(line, ":") || strings.HasPrefix(line, "event:") || strings.HasPrefix(line, "id:") {
			continue
		}

		// Process data lines
		if strings.HasPrefix(line, "data: ") {
			data := strings.TrimPrefix(line, "data: ")
			post, err := parsePost(data)
			if err != nil {
				// Log error but continue processing other posts
				log.Printf("Error parsing post: %v", err)
				continue
			}
			if post != nil {
				posts = append(posts, *post)
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading stream: %w", err)
	}

	// Calculate analysis results
	return calculateAnalysis(posts, dimension), nil
}

// parsePost extracts relevant data from a JSON post event
func parsePost(data string) (*Post, error) {
	// Parse the JSON to extract post data
	var rawPost map[string]interface{}
	if err := json.Unmarshal([]byte(data), &rawPost); err != nil {
		return nil, err
	}

	// Find the post object (it's nested under the post type key)
	var postData map[string]interface{}
	for _, value := range rawPost {
		// Skip non-post keys
		if postMap, ok := value.(map[string]interface{}); ok {
			postData = postMap
			break
		}
	}

	if postData == nil {
		return nil, fmt.Errorf("no post data found")
	}

	// Extract timestamp (required field)
	timestampFloat, ok := postData["timestamp"].(float64)
	if !ok {
		return nil, fmt.Errorf("missing or invalid timestamp")
	}

	post := &Post{
		Timestamp: int64(timestampFloat),
	}

	// Extract optional dimension fields
	if likes, ok := postData["likes"].(float64); ok {
		post.Likes = int(likes)
	}
	if comments, ok := postData["comments"].(float64); ok {
		post.Comments = int(comments)
	}
	if favorites, ok := postData["favorites"].(float64); ok {
		post.Favorites = int(favorites)
	}
	if retweets, ok := postData["retweets"].(float64); ok {
		post.Retweets = int(retweets)
	}

	return post, nil
}

// calculateAnalysis computes the required statistics from collected posts
func calculateAnalysis(posts []Post, dimension string) *AnalysisResponse {
	if len(posts) == 0 {
		return &AnalysisResponse{
			TotalPosts:       0,
			MinimumTimestamp: 0,
			MaximumTimestamp: 0,
		}
	}

	// Initialize tracking variables
	totalPosts := len(posts)
	minTimestamp := posts[0].Timestamp
	maxTimestamp := posts[0].Timestamp
	sum := 0

	// Process all posts to find min/max timestamps and sum the dimension values
	for _, post := range posts {
		if post.Timestamp < minTimestamp {
			minTimestamp = post.Timestamp
		}
		if post.Timestamp > maxTimestamp {
			maxTimestamp = post.Timestamp
		}

		// Add dimension value to sum
		switch dimension {
		case "likes":
			sum += post.Likes
		case "comments":
			sum += post.Comments
		case "favorites":
			sum += post.Favorites
		case "retweets":
			sum += post.Retweets
		}
	}

	// Calculate average
	average := 0
	if totalPosts > 0 {
		average = sum / totalPosts
	}

	// Create response with the appropriate field name based on dimension
	response := &AnalysisResponse{
		TotalPosts:       totalPosts,
		MinimumTimestamp: minTimestamp,
		MaximumTimestamp: maxTimestamp,
	}

	// Set the correct average field based on dimension
	switch dimension {
	case "likes":
		response.AvgLikes = average
	case "comments":
		response.AvgComments = average
	case "favorites":
		response.AvgFavorites = average
	case "retweets":
		response.AvgRetweets = average
	}

	return response
}