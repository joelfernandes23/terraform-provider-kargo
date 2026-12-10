package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestResolveEnvDefaults(t *testing.T) {
	t.Run("fills empty fields from env", func(t *testing.T) {
		t.Setenv(envAPIURL, "https://env-api")
		t.Setenv(envBearerToken, "env-token")
		t.Setenv(envAdminPassword, "env-pass")
		t.Setenv(envInsecureSkipTLSVerify, "true")

		cfg := Config{}
		cfg.resolveEnvDefaults()

		assertEqual(t, "https://env-api", cfg.APIURL)
		assertEqual(t, "env-token", cfg.BearerToken)
		assertEqual(t, "env-pass", cfg.AdminPassword)
		if !cfg.InsecureSkipTLSVerify {
			t.Error("expected InsecureSkipTLSVerify to be true")
		}
	})

	t.Run("explicit config takes precedence over env", func(t *testing.T) {
		t.Setenv(envAPIURL, "https://env-api")
		t.Setenv(envBearerToken, "env-token")

		cfg := Config{
			APIURL:      "https://explicit-api",
			BearerToken: "explicit-token",
		}
		cfg.resolveEnvDefaults()

		assertEqual(t, "https://explicit-api", cfg.APIURL)
		assertEqual(t, "explicit-token", cfg.BearerToken)
	})

	t.Run("insecure defaults to false", func(t *testing.T) {
		t.Setenv(envInsecureSkipTLSVerify, "")
		cfg := Config{}
		cfg.resolveEnvDefaults()

		if cfg.InsecureSkipTLSVerify {
			t.Error("expected InsecureSkipTLSVerify to default to false")
		}
	})

	t.Run("insecure env must be true (case-insensitive)", func(t *testing.T) {
		t.Setenv(envInsecureSkipTLSVerify, "TRUE")
		cfg := Config{}
		cfg.resolveEnvDefaults()
		if !cfg.InsecureSkipTLSVerify {
			t.Error("expected InsecureSkipTLSVerify to be true for 'TRUE'")
		}
	})

	t.Run("insecure env with non-true value stays false", func(t *testing.T) {
		t.Setenv(envInsecureSkipTLSVerify, "yes")
		cfg := Config{}
		cfg.resolveEnvDefaults()
		if cfg.InsecureSkipTLSVerify {
			t.Error("expected InsecureSkipTLSVerify to be false for 'yes'")
		}
	})

	t.Run("explicit insecure true not overridden by env", func(t *testing.T) {
		t.Setenv(envInsecureSkipTLSVerify, "false")
		cfg := Config{InsecureSkipTLSVerify: true}
		cfg.resolveEnvDefaults()
		if !cfg.InsecureSkipTLSVerify {
			t.Error("expected InsecureSkipTLSVerify to remain true")
		}
	})
}

func TestNewClient_MissingAPIURL(t *testing.T) {
	t.Setenv(envAPIURL, "")
	_, err := NewClient(context.Background(), Config{BearerToken: "tok"})
	assertErrorContains(t, err, "api_url is required")
}

func TestNewClient_MissingAuth(t *testing.T) {
	t.Setenv(envBearerToken, "")
	t.Setenv(envAdminPassword, "")
	_, err := NewClient(context.Background(), Config{APIURL: "https://example.com"})
	assertErrorContains(t, err, "authentication required")
}

func TestNewClient_BearerToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
		t.Error("no requests should be made during bearer token auth")
	}))
	defer srv.Close()

	c, err := NewClient(context.Background(), Config{
		APIURL:      srv.URL,
		BearerToken: "my-token",
	})
	assertNoError(t, err)
	assertEqual(t, "my-token", c.token)
}

func TestNewClient_AdminPassword(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assertEqual(t, http.MethodPost, r.Method)
		assertSuffix(t, r.URL.Path, "/v1beta1/login")
		assertEqual(t, "Bearer admin-pass", r.Header.Get("Authorization"))
		w.Header().Set("Content-Type", "application/json")
		assertNoError(t, json.NewEncoder(w).Encode(adminLoginResponse{IDToken: "jwt-from-server"})) //nolint:gosec // test fixture
	}))
	defer srv.Close()

	c, err := NewClient(context.Background(), Config{
		APIURL:        srv.URL,
		AdminPassword: "admin-pass",
	})
	assertNoError(t, err)
	assertEqual(t, "jwt-from-server", c.token)
}

func TestNewClient_AdminLoginFailure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"code":"unauthenticated","message":"wrong password"}`))
	}))
	defer srv.Close()

	_, err := NewClient(context.Background(), Config{
		APIURL:        srv.URL,
		AdminPassword: "wrong",
	})
	assertErrorContains(t, err, "admin login failed")
}

func TestNewClient_AdminLoginEmptyToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		assertNoError(t, json.NewEncoder(w).Encode(adminLoginResponse{IDToken: ""}))
	}))
	defer srv.Close()

	_, err := NewClient(context.Background(), Config{
		APIURL:        srv.URL,
		AdminPassword: "admin",
	})
	assertErrorContains(t, err, "no token")
}

func TestNewClient_AdminLoginBadJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`not json`))
	}))
	defer srv.Close()

	_, err := NewClient(context.Background(), Config{
		APIURL:        srv.URL,
		AdminPassword: "admin",
	})
	assertErrorContains(t, err, "decoding response for POST /login")
}

func TestNewClient_BearerTokenPreferredOverAdminPassword(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
		t.Error("admin login should not be called when bearer token is set")
	}))
	defer srv.Close()

	c, err := NewClient(context.Background(), Config{
		APIURL:        srv.URL,
		BearerToken:   "my-token",
		AdminPassword: "admin",
	})
	assertNoError(t, err)
	assertEqual(t, "my-token", c.token)
}

func TestNewClient_TrailingSlashTrimmed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
		t.Error("unexpected call")
	}))
	defer srv.Close()

	c, err := NewClient(context.Background(), Config{
		APIURL:      srv.URL + "///",
		BearerToken: "tok",
	})
	assertNoError(t, err)
	assertEqual(t, srv.URL, c.baseURL)
}

func TestRequest(t *testing.T) {
	t.Run("sends auth header and unmarshals response", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assertEqual(t, "Bearer test-token", r.Header.Get("Authorization"))
			assertEqual(t, "text/plain", r.Header.Get("Content-Type"))
			assertSuffix(t, r.URL.Path, "/TestMethod")

			var body map[string]string
			assertNoError(t, json.NewDecoder(r.Body).Decode(&body))
			assertEqual(t, "bar", body["foo"])

			w.Header().Set("Content-Type", "application/json")
			assertNoError(t, json.NewEncoder(w).Encode(map[string]string{"result": "ok"}))
		}))
		defer srv.Close()

		c := &Client{baseURL: srv.URL, token: "test-token", httpClient: srv.Client()}
		var resp map[string]string
		err := c.request(context.Background(), http.MethodPost, "/TestMethod", []byte(`{"foo":"bar"}`), c.token, &resp)
		assertNoError(t, err)
		assertEqual(t, "ok", resp["result"])
	})

	t.Run("nil dest skips unmarshal", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()

		c := &Client{baseURL: srv.URL, token: "tok", httpClient: srv.Client()}
		err := c.request(context.Background(), http.MethodPost, "/SomeMethod", nil, c.token, nil)
		assertNoError(t, err)
	})

	t.Run("non-200 returns error", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte("not found"))
		}))
		defer srv.Close()

		c := &Client{baseURL: srv.URL, token: "tok", httpClient: srv.Client()}
		err := c.request(context.Background(), http.MethodPost, "/Missing", nil, c.token, nil)
		assertErrorContains(t, err, "HTTP 404")
	})

	t.Run("non-200 with Connect error JSON", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"not_found","message":"thing not found"}`))
		}))
		defer srv.Close()

		c := &Client{baseURL: srv.URL, token: "tok", httpClient: srv.Client()}
		err := c.request(context.Background(), http.MethodPost, "/Missing", nil, c.token, nil)
		assertErrorContains(t, err, "not_found")
		if !IsNotFound(err) {
			t.Error("expected IsNotFound to return true")
		}
	})

	t.Run("bad response JSON returns error", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(`{bad json`))
		}))
		defer srv.Close()

		c := &Client{baseURL: srv.URL, token: "tok", httpClient: srv.Client()}
		var resp map[string]string
		err := c.request(context.Background(), http.MethodPost, "/BadJSON", nil, c.token, &resp)
		assertErrorContains(t, err, "decoding response")
	})

	t.Run("connection error", func(t *testing.T) {
		c := &Client{baseURL: "http://127.0.0.1:1", token: "tok", httpClient: &http.Client{}}
		err := c.request(context.Background(), http.MethodPost, "/Fail", nil, c.token, nil)
		assertErrorContains(t, err, "executing request")
	})

	t.Run("context cancellation", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()

		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		c := &Client{baseURL: srv.URL, token: "tok", httpClient: srv.Client()}
		err := c.request(ctx, http.MethodPost, "/Canceled", nil, c.token, nil)
		assertErrorContains(t, err, "executing request")
	})
}

func TestRequest_InvalidURL(t *testing.T) {
	c := &Client{baseURL: "://bad-url", token: "tok", httpClient: &http.Client{}}
	err := c.request(context.Background(), http.MethodPost, "/Test", nil, c.token, nil)
	assertErrorContains(t, err, "creating request")
}

func TestRequest_ReadBodyError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", "100")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := &Client{baseURL: srv.URL, token: "tok", httpClient: srv.Client()}
	err := c.request(context.Background(), http.MethodPost, "/ReadFail", nil, c.token, nil)
	assertErrorContains(t, err, "reading response body")
}

func TestNewClient_EnvVarAuth(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		assertNoError(t, json.NewEncoder(w).Encode(adminLoginResponse{IDToken: "env-jwt"}))
	}))
	defer srv.Close()

	t.Setenv(envAPIURL, srv.URL)
	t.Setenv(envAdminPassword, "env-admin")

	c, err := NewClient(context.Background(), Config{})
	assertNoError(t, err)
	assertEqual(t, "env-jwt", c.token)
}

func TestNewClient_DefaultTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
		t.Error("no requests expected")
	}))
	defer srv.Close()

	c, err := NewClient(context.Background(), Config{
		APIURL:      srv.URL,
		BearerToken: "tok",
	})
	assertNoError(t, err)

	if c.httpClient.Timeout != 30*time.Second {
		t.Errorf("expected 30s timeout, got %v", c.httpClient.Timeout)
	}
}

func TestNewClient_CustomTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
		t.Error("no requests expected")
	}))
	defer srv.Close()

	c, err := NewClient(context.Background(), Config{
		APIURL:      srv.URL,
		BearerToken: "tok",
		Timeout:     10 * time.Second,
	})
	assertNoError(t, err)

	if c.httpClient.Timeout != 10*time.Second {
		t.Errorf("expected 10s timeout, got %v", c.httpClient.Timeout)
	}
}

func assertEqual(t *testing.T, expected, actual string) {
	t.Helper()
	if expected != actual {
		t.Errorf("expected %q, got %q", expected, actual)
	}
}

func assertNoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func assertErrorContains(t *testing.T, err error, substr string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error containing %q, got nil", substr)
	}
	if !contains(err.Error(), substr) {
		t.Errorf("expected error containing %q, got %q", substr, err.Error())
	}
}

func assertSuffix(t *testing.T, s, suffix string) {
	t.Helper()
	if len(s) < len(suffix) || s[len(s)-len(suffix):] != suffix {
		t.Errorf("expected %q to end with %q", s, suffix)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || s != "" && containsInner(s, substr))
}

func containsInner(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func TestRequestErrorCodes(t *testing.T) {
	cases := []struct {
		method string
		status int
		code   string
	}{
		{http.MethodGet, http.StatusBadRequest, "invalid_argument"},
		{http.MethodGet, http.StatusUnauthorized, "unauthenticated"},
		{http.MethodGet, http.StatusForbidden, "permission_denied"},
		{http.MethodGet, http.StatusNotFound, "not_found"},
		{http.MethodPost, http.StatusConflict, "already_exists"},
		{http.MethodPut, http.StatusConflict, "aborted"},
		{http.MethodPost, http.StatusUnprocessableEntity, "invalid_argument"},
		{http.MethodGet, http.StatusTooManyRequests, "resource_exhausted"},
		{http.MethodGet, http.StatusInternalServerError, "internal"},
		{http.MethodPut, http.StatusPreconditionFailed, "failed_precondition"},
		{http.MethodGet, http.StatusNotImplemented, "unimplemented"},
		{http.MethodGet, http.StatusServiceUnavailable, "unavailable"},
		{http.MethodGet, http.StatusGatewayTimeout, "deadline_exceeded"},
		{http.MethodGet, http.StatusTeapot, "unknown"},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprintf("%s %d", tc.method, tc.status), func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(`{"error":"boom"}`))
			}))
			defer srv.Close()

			c := &Client{baseURL: srv.URL, token: "tok", httpClient: srv.Client()}
			err := c.request(context.Background(), tc.method, "/x", nil, c.token, nil)
			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("expected APIError, got %v", err)
			}
			assertEqual(t, tc.code, apiErr.Code)
			assertEqual(t, "boom", apiErr.Message)
		})
	}
}
