# Upfluence Stream Analysis API

A production-ready HTTP API server that consumes real-time social media posts from the Upfluence SSE stream and provides statistical analysis based on user-specified parameters.

## Description

This service connects to Upfluence's Server-Sent Events (SSE) stream at `https://stream.upfluence.co/stream`, collects posts for a specified duration, and returns aggregated statistics about various engagement metrics (likes, comments, favorites, retweets).

The API is designed to be simple, efficient, and production-ready with proper error handling, input validation, and resource management.

## Technical Choices & Architecture

### Language & Framework
- **Go**: Chosen for its excellent standard library, built-in concurrency support, efficient memory usage, and strong HTTP capabilities
- **Standard Library Only**: Uses only Go's standard library as required, providing a lightweight solution with no external dependencies

### Architecture Decisions

1. **Single Endpoint Design**: The server exposes only the `/analysis` endpoint and returns 404 for all other paths as specified
2. **Streaming Processing**: Connects to the SSE stream and processes events in real-time rather than buffering everything in memory
3. **Timeout Management**: Uses context-aware HTTP client with appropriate timeouts to prevent hanging connections
4. **JSON Response Formatting**: Dynamic field naming based on the requested dimension (e.g., `avg_likes`, `avg_comments`)

### Key Components

- **HTTP Server**: Simple HTTP server listening on port 8080
- **SSE Consumer**: Bufio scanner for efficient line-by-line processing of the stream
- **Duration Parser**: Supports common time formats (5s, 10m, 24h) with fallback to Go's built-in parser
- **Post Parser**: Flexible JSON parser that handles different social media post types
- **Analysis Calculator**: Computes statistics in a single pass for efficiency

## Trade-offs & Considerations

### Current Implementation
- **Memory Usage**: Posts are collected in memory during analysis. For very long durations with high throughput, this could become memory-intensive
- **Blocking Operations**: The analysis endpoint blocks for the entire duration, which means concurrent requests could tie up server resources
- **Error Recovery**: If the stream connection fails, the entire analysis fails rather than using partial data

### Production Improvements
Given more time, I would implement:

1. **Streaming Aggregation**: Calculate statistics incrementally without storing all posts in memory
2. **Concurrent Request Handling**: Use goroutines and channels to handle multiple concurrent analysis requests
3. **Graceful Degradation**: Return partial results if the stream connection is interrupted
4. **Metrics & Monitoring**: Add structured logging, metrics collection, and health check endpoints
5. **Rate Limiting**: Implement request rate limiting to prevent abuse
6. **Configuration**: Make stream URL, port, and timeouts configurable via environment variables
7. **Advanced Testing**: Add load testing and end-to-end integration tests with real stream scenarios

### Scalability Considerations
- **Memory**: With streaming aggregation, memory usage would be O(1) regardless of duration or post volume
- **CPU**: Current implementation is CPU-efficient with single-pass processing
- **Concurrency**: Could handle multiple concurrent requests with proper goroutine management
- **Network**: Currently limited by single connection to upstream SSE stream

## Installation & Usage

### Prerequisites
- Go 1.19 or later
- Internet connection to access the Upfluence stream

### Installation
```bash
# Clone the repository
git clone <repository-url>
cd itwslop

# Build the application
go build -o analysis-server main.go
```

### Running the Server
```bash
# Run directly with Go
go run main.go

# Or run the compiled binary
./analysis-server
```

The server will start on `http://localhost:8080`

### API Usage

#### Endpoint
`GET /analysis?duration=<duration>&dimension=<dimension>`

#### Parameters
- `duration`: Time duration for analysis (e.g., "30s", "5m", "1h")
- `dimension`: Metric to analyze, one of: "likes", "comments", "favorites", "retweets"

#### Example Requests
```bash
# Analyze likes for 30 seconds
curl "http://localhost:8080/analysis?duration=30s&dimension=likes"

# Analyze comments for 5 minutes
curl "http://localhost:8080/analysis?duration=5m&dimension=comments"

# Analyze retweets for 1 hour
curl "http://localhost:8080/analysis?duration=1h&dimension=retweets"
```

#### Example Response
```json
{
  "total_posts": 20,
  "minimum_timestamp": 1696291200,
  "maximum_timestamp": 1696291230,
  "avg_likes": 42
}
```

#### Error Responses
- `400 Bad Request`: Missing or invalid parameters
- `404 Not Found`: Invalid endpoint (only `/analysis` is supported)
- `500 Internal Server Error`: Stream connection or processing errors

### Testing the Stream Connection
You can verify the upstream stream works with:
```bash
curl 'https://stream.upfluence.co/stream'
```

## Development

### Code Structure
- `main.go`: Single file containing all functionality
- Well-commented code explaining key decisions
- Error handling throughout the request lifecycle
- Input validation for all parameters

### Adding Features
The modular design makes it easy to extend:
- Add new dimensions by updating the validation map and switch statements
- Extend duration parsing by modifying `parseDuration()`
- Add new post types by updating the JSON parsing logic

### Testing

The application includes a comprehensive test suite covering all major functionality:

#### Running Tests
```bash
# Run all tests
go test

# Run tests with verbose output
go test -v

# Run specific test functions
go test -run TestParseDuration
go test -run TestHandleAnalysisEndpoint
```

#### Test Coverage
```bash
# Generate coverage report
go test -cover

# Generate detailed coverage by function
go test -coverprofile=coverage.out
go tool cover -func=coverage.out

# Generate HTML coverage report
go test -coverprofile=coverage.out
go tool cover -html=coverage.out -o coverage.html
```

Current test coverage: **83.7%** of statements

#### Test Categories
- **Unit Tests**: Individual function testing (duration parsing, post parsing, analysis calculation)
- **HTTP Integration Tests**: Full endpoint testing with real stream data
- **Error Handling Tests**: Invalid inputs, malformed data, edge cases
- **Benchmark Tests**: Performance measurement for key functions

#### Test Structure
- `TestParseDuration`: Tests duration parsing with various formats (9 test cases)
- `TestParsePost`: Tests JSON post parsing for different social media types (9 test cases)  
- `TestCalculateAnalysis`: Tests statistical calculations (7 test cases)
- `TestHandleAnalysisEndpoint`: Tests HTTP endpoint behavior (7 test cases)
- `TestHandle404`: Tests 404 behavior for non-analysis endpoints (4 test cases)
- `BenchmarkParseDuration`: Performance benchmarks

The test suite covers both happy paths and error conditions, ensuring robust behavior in production.

### Debugging
The server includes error logging for stream parsing issues while continuing to process valid posts, ensuring robust operation even with malformed data.