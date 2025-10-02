package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"
)

// TestParseDuration tests the duration parsing functionality
func TestParseDuration(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected time.Duration
		hasError bool
	}{
		{
			name:     "Parse seconds",
			input:    "30s",
			expected: 30 * time.Second,
			hasError: false,
		},
		{
			name:     "Parse minutes",
			input:    "5m",
			expected: 5 * time.Minute,
			hasError: false,
		},
		{
			name:     "Parse hours",
			input:    "2h",
			expected: 2 * time.Hour,
			hasError: false,
		},
		{
			name:     "Parse single digit seconds",
			input:    "1s",
			expected: 1 * time.Second,
			hasError: false,
		},
		{
			name:     "Parse large numbers",
			input:    "120m",
			expected: 120 * time.Minute,
			hasError: false,
		},
		{
			name:     "Parse complex duration (fallback)",
			input:    "1h30m",
			expected: 90 * time.Minute,
			hasError: false,
		},
		{
			name:     "Invalid format",
			input:    "invalid",
			expected: 0,
			hasError: true,
		},
		{
			name:     "Invalid number",
			input:    "abc5s",
			expected: 0,
			hasError: true,
		},
		{
			name:     "Empty string",
			input:    "",
			expected: 0,
			hasError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parseDuration(tt.input)
			
			if tt.hasError {
				if err == nil {
					t.Errorf("Expected error for input %s, but got none", tt.input)
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error for input %s: %v", tt.input, err)
				}
				if result != tt.expected {
					t.Errorf("Expected %v, got %v for input %s", tt.expected, result, tt.input)
				}
			}
		})
	}
}

// TestParsePost tests the JSON post parsing functionality
func TestParsePost(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected *Post
		hasError bool
	}{
		{
			name: "Parse Instagram media",
			input: `{"instagram_media":{"id":123,"timestamp":1696291200,"likes":42,"comments":5,"text":"test post"}}`,
			expected: &Post{
				Timestamp: 1696291200,
				Likes:     42,
				Comments:  5,
			},
			hasError: false,
		},
		{
			name: "Parse tweet with retweets",
			input: `{"tweet":{"id":456,"timestamp":1696291300,"likes":100,"retweets":25,"text":"test tweet"}}`,
			expected: &Post{
				Timestamp: 1696291300,
				Likes:     100,
				Retweets:  25,
			},
			hasError: false,
		},
		{
			name: "Parse post with favorites",
			input: `{"pin":{"id":789,"timestamp":1696291400,"favorites":15,"likes":8}}`,
			expected: &Post{
				Timestamp: 1696291400,
				Likes:     8,
				Favorites: 15,
			},
			hasError: false,
		},
		{
			name: "Parse post with all dimensions",
			input: `{"facebook_status":{"id":999,"timestamp":1696291500,"likes":50,"comments":10,"favorites":5,"retweets":20}}`,
			expected: &Post{
				Timestamp: 1696291500,
				Likes:     50,
				Comments:  10,
				Favorites: 5,
				Retweets:  20,
			},
			hasError: false,
		},
		{
			name: "Parse post with only timestamp",
			input: `{"youtube_video":{"id":111,"timestamp":1696291600,"title":"test video"}}`,
			expected: &Post{
				Timestamp: 1696291600,
			},
			hasError: false,
		},
		{
			name:     "Invalid JSON",
			input:    `{"invalid json":}`,
			expected: nil,
			hasError: true,
		},
		{
			name:     "Missing timestamp",
			input:    `{"article":{"id":222,"title":"test article"}}`,
			expected: nil,
			hasError: true,
		},
		{
			name:     "Empty object",
			input:    `{}`,
			expected: nil,
			hasError: true,
		},
		{
			name:     "No post data",
			input:    `{"not_a_post_type":"value"}`,
			expected: nil,
			hasError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parsePost(tt.input)
			
			if tt.hasError {
				if err == nil {
					t.Errorf("Expected error for input %s, but got none", tt.input)
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error for input %s: %v", tt.input, err)
				}
				if !reflect.DeepEqual(result, tt.expected) {
					t.Errorf("Expected %+v, got %+v for input %s", tt.expected, result, tt.input)
				}
			}
		})
	}
}

// TestCalculateAnalysis tests the analysis calculation functionality
func TestCalculateAnalysis(t *testing.T) {
	tests := []struct {
		name      string
		posts     []Post
		dimension string
		expected  *AnalysisResponse
	}{
		{
			name: "Calculate likes analysis",
			posts: []Post{
				{Timestamp: 1000, Likes: 10, Comments: 5},
				{Timestamp: 2000, Likes: 20, Comments: 8},
				{Timestamp: 1500, Likes: 30, Comments: 12},
			},
			dimension: "likes",
			expected: &AnalysisResponse{
				TotalPosts:       3,
				MinimumTimestamp: 1000,
				MaximumTimestamp: 2000,
				AvgLikes:         20, // (10+20+30)/3
			},
		},
		{
			name: "Calculate comments analysis",
			posts: []Post{
				{Timestamp: 3000, Likes: 100, Comments: 15},
				{Timestamp: 4000, Likes: 200, Comments: 25},
			},
			dimension: "comments",
			expected: &AnalysisResponse{
				TotalPosts:       2,
				MinimumTimestamp: 3000,
				MaximumTimestamp: 4000,
				AvgComments:      20, // (15+25)/2
			},
		},
		{
			name: "Calculate favorites analysis",
			posts: []Post{
				{Timestamp: 5000, Favorites: 5},
				{Timestamp: 6000, Favorites: 15},
				{Timestamp: 7000, Favorites: 10},
			},
			dimension: "favorites",
			expected: &AnalysisResponse{
				TotalPosts:       3,
				MinimumTimestamp: 5000,
				MaximumTimestamp: 7000,
				AvgFavorites:     10, // (5+15+10)/3
			},
		},
		{
			name: "Calculate retweets analysis",
			posts: []Post{
				{Timestamp: 8000, Retweets: 100},
				{Timestamp: 9000, Retweets: 200},
			},
			dimension: "retweets",
			expected: &AnalysisResponse{
				TotalPosts:       2,
				MinimumTimestamp: 8000,
				MaximumTimestamp: 9000,
				AvgRetweets:      150, // (100+200)/2
			},
		},
		{
			name:      "Empty posts",
			posts:     []Post{},
			dimension: "likes",
			expected: &AnalysisResponse{
				TotalPosts:       0,
				MinimumTimestamp: 0,
				MaximumTimestamp: 0,
			},
		},
		{
			name: "Single post",
			posts: []Post{
				{Timestamp: 1234, Likes: 42},
			},
			dimension: "likes",
			expected: &AnalysisResponse{
				TotalPosts:       1,
				MinimumTimestamp: 1234,
				MaximumTimestamp: 1234,
				AvgLikes:         42,
			},
		},
		{
			name: "Zero values",
			posts: []Post{
				{Timestamp: 1000, Likes: 0},
				{Timestamp: 2000, Likes: 0},
			},
			dimension: "likes",
			expected: &AnalysisResponse{
				TotalPosts:       2,
				MinimumTimestamp: 1000,
				MaximumTimestamp: 2000,
				AvgLikes:         0,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := calculateAnalysis(tt.posts, tt.dimension)
			
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("Expected %+v, got %+v", tt.expected, result)
			}
		})
	}
}

// TestHandleAnalysisEndpoint tests the HTTP endpoint functionality
func TestHandleAnalysisEndpoint(t *testing.T) {
	tests := []struct {
		name           string
		method         string
		url            string
		expectedStatus int
		expectJSON     bool
	}{
		{
			name:           "Valid GET request with parameters",
			method:         "GET",
			url:            "/analysis?duration=1s&dimension=likes",
			expectedStatus: http.StatusOK,
			expectJSON:     true,
		},
		{
			name:           "Missing duration parameter",
			method:         "GET",
			url:            "/analysis?dimension=likes",
			expectedStatus: http.StatusBadRequest,
			expectJSON:     false,
		},
		{
			name:           "Missing dimension parameter",
			method:         "GET",
			url:            "/analysis?duration=5s",
			expectedStatus: http.StatusBadRequest,
			expectJSON:     false,
		},
		{
			name:           "Invalid dimension",
			method:         "GET",
			url:            "/analysis?duration=5s&dimension=invalid",
			expectedStatus: http.StatusBadRequest,
			expectJSON:     false,
		},
		{
			name:           "Invalid duration format",
			method:         "GET",
			url:            "/analysis?duration=invalid&dimension=likes",
			expectedStatus: http.StatusBadRequest,
			expectJSON:     false,
		},
		{
			name:           "POST method not allowed",
			method:         "POST",
			url:            "/analysis?duration=5s&dimension=likes",
			expectedStatus: http.StatusNotFound,
			expectJSON:     false,
		},
		{
			name:           "PUT method not allowed",
			method:         "PUT",
			url:            "/analysis?duration=5s&dimension=likes",
			expectedStatus: http.StatusNotFound,
			expectJSON:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.url, nil)
			w := httptest.NewRecorder()
			
			handleAnalysis(w, req)
			
			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}
			
			if tt.expectJSON {
				contentType := w.Header().Get("Content-Type")
				if !strings.Contains(contentType, "application/json") {
					t.Errorf("Expected JSON content type, got %s", contentType)
				}
				
				var response AnalysisResponse
				err := json.Unmarshal(w.Body.Bytes(), &response)
				if err != nil {
					t.Errorf("Failed to parse JSON response: %v", err)
				}
			}
		})
	}
}

// TestHandle404 tests the 404 handler functionality
func TestHandle404(t *testing.T) {
	tests := []struct {
		name           string
		url            string
		expectedStatus int
	}{
		{
			name:           "Root path returns 404",
			url:            "/",
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "Invalid path returns 404",
			url:            "/invalid",
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "Partial analysis path returns 404",
			url:            "/analy",
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "Case sensitive path returns 404",
			url:            "/Analysis",
			expectedStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", tt.url, nil)
			w := httptest.NewRecorder()
			
			handle404(w, req)
			
			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}
		})
	}
}

// BenchmarkParseDuration benchmarks the duration parsing function
func BenchmarkParseDuration(b *testing.B) {
	inputs := []string{"30s", "5m", "2h", "1h30m"}
	
	for i := 0; i < b.N; i++ {
		input := inputs[i%len(inputs)]
		_, _ = parseDuration(input)
	}
}

// BenchmarkParsePost benchmarks the post parsing function
func BenchmarkParsePost(b *testing.B) {
	input := `{"instagram_media":{"id":123,"timestamp":1696291200,"likes":42,"comments":5,"text":"test post"}}`
	
	for i := 0; i < b.N; i++ {
		_, _ = parsePost(input)
	}
}

// BenchmarkCalculateAnalysis benchmarks the analysis calculation function
func BenchmarkCalculateAnalysis(b *testing.B) {
	posts := []Post{
		{Timestamp: 1000, Likes: 10, Comments: 5},
		{Timestamp: 2000, Likes: 20, Comments: 8},
		{Timestamp: 1500, Likes: 30, Comments: 12},
	}
	
	for i := 0; i < b.N; i++ {
		_ = calculateAnalysis(posts, "likes")
	}
}