package main

import (
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"
	"time"
)

const defaultLocalURL = "http://localhost:8080"

func isServerAvailable(rawURL string) bool {
	u, err := url.Parse(rawURL)
	if err != nil || u.Host == "" {
		return false
	}

	conn, err := net.DialTimeout("tcp", u.Host, 100*time.Millisecond)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

func getBaseURLAndClient(t *testing.T) (string, *http.Client) {
	t.Helper()

	if isServerAvailable(defaultLocalURL) {
		t.Logf("Using running local server: %s", defaultLocalURL)
		return defaultLocalURL, &http.Client{Timeout: 5 * time.Second}
	}

	if envURL := os.Getenv("TEST_SERVER_URL"); envURL != "" {
		if isServerAvailable(envURL) {
			t.Logf("Using server from TEST_SERVER_URL: %s", envURL)
			return envURL, &http.Client{Timeout: 5 * time.Second}
		}
		t.Logf("TEST_SERVER_URL (%s) is set, but unreachable — falling back to httptest", envURL)
	}

	ts := httptest.NewServer(getMainMux())
	t.Cleanup(ts.Close)
	t.Logf("Using embedded httptest server: %s", ts.URL)

	return ts.URL, ts.Client()
}

type StatusCase struct {
	name           string
	path           string
	expectedStatus int
}

func startGetRouteStatusCase(testCases []StatusCase, t *testing.T) {
	baseURL, client := getBaseURLAndClient(t)

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			resp, err := client.Get(baseURL + tc.path)
			if err != nil {
				t.Fatalf("failed to send GET request to %s: %v", tc.path, err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != tc.expectedStatus {
				t.Errorf("GET %s: got status %d, expected %d", tc.path, resp.StatusCode, tc.expectedStatus)
			}
		})
	}
}

func TestGetMainRouteStatus(t *testing.T) {
	testCases := []StatusCase{
		{
			name:           "root without trailing slash",
			path:           "",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "root with trailing slash",
			path:           "/",
			expectedStatus: http.StatusOK,
		},
	}

	startGetRouteStatusCase(testCases, t)
}

func TestGetWrongRoutesStatus(t *testing.T) {
	testCases := []StatusCase{
		{
			name:           "only numbers",
			path:           "/123123123",
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "only rand characters",
			path:           "/sdfsdfdsfsdfdsf",
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "only rand characters",
			path:           "/sdfsdfdsfsdfdsf",
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "login with postfix",
			path:           "/login/cool",
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "register with postfix",
			path:           "/register/cool",
			expectedStatus: http.StatusNotFound,
		},
	}

	startGetRouteStatusCase(testCases, t)
}
