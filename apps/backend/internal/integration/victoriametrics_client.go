package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// MetricSample represents a single parsed time-series data point from VictoriaMetrics.
type MetricSample struct {
	Timestamp time.Time
	Value     float64
}

// VictoriaMetricsClient defines PromQL range queries and health checks against VictoriaMetrics.
type VictoriaMetricsClient interface {
	Ping(ctx context.Context) error
	QueryRange(ctx context.Context, promQL string, start, end time.Time, step time.Duration) ([]MetricSample, error)
}

// HTTPVictoriaMetricsClient queries VictoriaMetrics HTTP API (/api/v1/query_range).
type HTTPVictoriaMetricsClient struct {
	baseURL    string
	httpClient *http.Client
}

// NewHTTPVictoriaMetricsClient creates a VictoriaMetrics HTTP client.
func NewHTTPVictoriaMetricsClient(baseURL string) *HTTPVictoriaMetricsClient {
	normalized := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if normalized != "" && !strings.HasPrefix(normalized, "http://") && !strings.HasPrefix(normalized, "https://") {
		normalized = "http://" + normalized
	}
	return &HTTPVictoriaMetricsClient{
		baseURL: normalized,
		httpClient: &http.Client{
			Timeout: 4 * time.Second,
		},
	}
}

// Ping checks VictoriaMetrics /health endpoint.
func (c *HTTPVictoriaMetricsClient) Ping(ctx context.Context) error {
	if c.baseURL == "" {
		return fmt.Errorf("victoriametrics url is not configured")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/health", nil)
	if err != nil {
		return err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("victoriametrics unhealthy status: %d", resp.StatusCode)
	}
	return nil
}

type vmRangeResponse struct {
	Status string `json:"status"`
	Data   struct {
		ResultType string `json:"resultType"`
		Result     []struct {
			Values [][]interface{} `json:"values"`
		} `json:"result"`
	} `json:"data"`
}

// QueryRange executes a PromQL range query and parses the first matrix series.
func (c *HTTPVictoriaMetricsClient) QueryRange(
	ctx context.Context,
	promQL string,
	start, end time.Time,
	step time.Duration,
) ([]MetricSample, error) {
	if c.baseURL == "" {
		return nil, fmt.Errorf("victoriametrics url is not configured")
	}

	params := url.Values{}
	params.Set("query", promQL)
	params.Set("start", strconv.FormatInt(start.Unix(), 10))
	params.Set("end", strconv.FormatInt(end.Unix(), 10))
	stepSeconds := int(step.Seconds())
	if stepSeconds < 15 {
		stepSeconds = 15
	}
	params.Set("step", strconv.Itoa(stepSeconds))

	reqURL := fmt.Sprintf("%s/api/v1/query_range?%s", c.baseURL, params.Encode())
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create query_range request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("execute query_range: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("victoriametrics query_range HTTP %d", resp.StatusCode)
	}

	var parsed vmRangeResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("decode query_range response: %w", err)
	}
	if parsed.Status != "success" || len(parsed.Data.Result) == 0 {
		return nil, nil
	}

	rawValues := parsed.Data.Result[0].Values
	samples := make([]MetricSample, 0, len(rawValues))
	for _, pair := range rawValues {
		if len(pair) < 2 {
			continue
		}
		tsFloat, okTs := pair[0].(float64)
		valStr, okVal := pair[1].(string)
		if !okTs || !okVal {
			continue
		}
		val, err := strconv.ParseFloat(valStr, 64)
		if err != nil {
			continue
		}
		samples = append(samples, MetricSample{
			Timestamp: time.Unix(int64(tsFloat), 0),
			Value:     val,
		})
	}

	return samples, nil
}
