package metric

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
)

type QueryResult struct {
	Metric map[string]string `json:"metric"`
	Values [][]interface{}   `json:"values"` // [timestamp, value]
}

// PrometheusResponse matches /api/v1/query_range output
type PrometheusResponse struct {
	Status string `json:"status"`
	Data   struct {
		ResultType string        `json:"resultType"`
		Result     []QueryResult `json:"result"`
	} `json:"data"`
}

// MockPrometheusServer simulates a Prometheus server for testing
type MockPrometheusServer struct {
	*httptest.Server
	QueryResults map[string]PrometheusResponse
}

// NewMockPrometheusServer creates a new mock server
func NewMockPrometheusServer() *MockPrometheusServer {
	mock := &MockPrometheusServer{
		QueryResults: make(map[string]PrometheusResponse),
	}
	mock.Server = httptest.NewServer(mock)
	return mock
}

// ServeHTTP implements http.Handler
func (m *MockPrometheusServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/api/v1/query_range" {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "failed to read body", http.StatusBadRequest)
		return
	}
	// 🔑 URL-decode the query parameter
	query, err := url.QueryUnescape(string(body))
	if err != nil {
		http.Error(w, "failed to unescape body", http.StatusBadRequest)
	}
	for k, v := range m.QueryResults {
		if strings.Contains(query, k) {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(v)
			return
		}
	}

	// Return empty matrix for unknown queries
	resp := PrometheusResponse{
		Status: "success",
	}
	resp.Data.ResultType = "matrix"
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
