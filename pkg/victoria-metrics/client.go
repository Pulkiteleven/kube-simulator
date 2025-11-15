package victoriaMetrics

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	BaseVMSelectURL    = "https://vmselect-infra-internal-prd.meeshogcp.in/select/100/prometheus/api/v1/query_range"
	BaseVMSelectGetURL = "https://vmselect-infra-internal-prd.meeshogcp.in/select/100/prometheus/api/v1/query"
)

// QueryResult represents the response from VMSelect
type QueryResult struct {
	Status string `json:"status"`
	Data   struct {
		ResultType string `json:"resultType"`
		Result     []struct {
			Metric map[string]string `json:"metric"`
			Values [][]interface{}   `json:"values,omitempty"` // For time series queries
			Value  []interface{}     `json:"value,omitempty"`  // For instant queries (single values)
		} `json:"result"`
	} `json:"data"`
}

type Client struct {
	httpClient *http.Client
}

func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 300 * time.Second,
		},
	}
}

// Query executes a VMSelect query using POST method with form-encoded body
func (c *Client) Query(ctx context.Context, query string, start, end string, step string) (*QueryResult, error) {
	// fmt.Println("Query")
	// fmt.Println(query)


	// Convert RFC3339 to Unix timestamps
	start = fixURLEncodedTime(start)
	end = fixURLEncodedTime(end)

	startUnix, err := convertToUnixTimestamp(start)
	if err != nil {
		// fmt.Printf("❌ Start time conversion error: %v\n", err)
		// return nil, fmt.Errorf("invalid start time: %w", err)
	}

	endUnix, err := convertToUnixTimestamp(end)
	if err != nil {
		// fmt.Printf("❌ End time conversion error: %v\n", err)
		// return nil, fmt.Errorf("invalid end time: %w", err)
	}

	// fmt.Printf("🔧 Time conversion: %s -> %s, %s -> %s\n", start, startUnix, end, endUnix)

	// Create form data for the request body
	formData := url.Values{}
	formData.Add("query", query)
	formData.Add("start", startUnix)
	formData.Add("end", endUnix)
	formData.Add("step", step)

	// Use base URL without query parameters
	queryURL := BaseVMSelectURL

	// Create request with form-encoded body
	req, err := http.NewRequestWithContext(ctx, "POST", queryURL, bytes.NewBufferString(formData.Encode()))
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	// ENHANCED DEBUGGING: Read response body regardless of status
	body, readErr := io.ReadAll(resp.Body)
	if readErr != nil {
		return nil, fmt.Errorf("reading response body: %w", readErr)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d, body: %s", resp.StatusCode, string(body))
	}

	var result QueryResult
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	// fmt.Printf("🔍 Parsed Result Status: %s\n", result.Status)
	// fmt.Printf("🔍 Result Type: %s\n", result.Data.ResultType)
	// fmt.Printf("🔍 Number of Results: %d\n", len(result.Data.Result))

	// Log first result if any
	if len(result.Data.Result) > 0 {
		// fmt.Printf("🔍 First Result Metric: %+v\n", result.Data.Result[0].Metric)
		// fmt.Printf("🔍 First Result Values Count: %d\n", len(result.Data.Result[0].Values))
	}

	return &result, nil
}



func convertToUnixTimestamp(timeStr string) (string, error) {
	// Try RFC3339 format first
	if t, err := time.Parse(time.RFC3339, timeStr); err == nil {
		return strconv.FormatInt(t.Unix(), 10), nil
	}

	// Try without timezone
	if t, err := time.Parse("2006-01-02T15:04:05", timeStr); err == nil {
		return strconv.FormatInt(t.Unix(), 10), nil
	}

	// Check if it's already a Unix timestamp
	if _, err := strconv.ParseInt(timeStr, 10, 64); err == nil {
		return timeStr, nil
	}

	return "", fmt.Errorf("unsupported time format: %s", timeStr)
}

func fixURLEncodedTime(timeStr string) string {
	return strings.ReplaceAll(timeStr, " ", "+")
}


