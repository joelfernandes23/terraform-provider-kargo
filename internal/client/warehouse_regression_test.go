package client

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestGenericWarehouseSubscriptionManifest(t *testing.T) {
	limit := int64(17)
	sub := WarehouseSubscription{Name: "packages", Generic: &GenericSubscription{
		Type: "npm", Config: json.RawMessage(`{"package":"example"}`), DiscoveryLimit: &limit,
	}}
	raw, err := json.Marshal(sub)
	assertNoError(t, err)
	var envelope map[string]json.RawMessage
	assertNoError(t, json.Unmarshal(raw, &envelope))
	if len(envelope) != 1 {
		t.Fatalf("Kargo requires exactly one subscription key: %s", raw)
	}
	var fields map[string]json.RawMessage
	assertNoError(t, json.Unmarshal(envelope["npm"], &fields))
	if string(fields["name"]) != `"packages"` || string(fields["config"]) != `{"package":"example"}` || string(fields["discoveryLimit"]) != "17" {
		t.Fatalf("incorrect generic subscription shape: %s", raw)
	}
	var decoded WarehouseSubscription
	assertNoError(t, json.Unmarshal(raw, &decoded))
	if decoded.Name != "packages" || decoded.Generic == nil || decoded.Generic.DiscoveryLimit == nil || *decoded.Generic.DiscoveryLimit != 17 || string(decoded.Generic.Config) != `{"package":"example"}` {
		t.Fatalf("generic subscription round trip lost fields: %#v", decoded)
	}
	assertNoError(t, json.Unmarshal([]byte(`{"git":{"repoURL":"https://example.com/repo"}}`), &decoded))
	if decoded.Generic != nil || decoded.Name != "" || decoded.Git == nil {
		t.Fatalf("decoding reused value retained stale subscription: %#v", decoded)
	}
}

func TestWarehouseUpdateConflictRetries(t *testing.T) {
	for _, tc := range []struct {
		name      string
		message   string
		failures  int
		wantCalls int
		wantError bool
	}{
		{"transient conflict", "the object has been modified", 2, 3, false},
		{"persistent conflict", "the object has been modified", 5, 3, true},
		{"unrelated conflict", "resource exists", 5, 1, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			c, srv := testClientWithServer(t, func(w http.ResponseWriter, r *http.Request) {
				calls++
				if calls <= tc.failures {
					w.WriteHeader(http.StatusConflict)
					assertNoError(t, json.NewEncoder(w).Encode(map[string]string{"error": tc.message}))
					return
				}
				_, _ = w.Write([]byte(`{"results":[{"updatedResourceManifest":{"metadata":{"name":"name"}}}]}`))
			})
			defer srv.Close()
			err := c.updateWarehouseManifest(context.Background(), []byte("manifest"), &Warehouse{})
			if (err != nil) != tc.wantError || calls != tc.wantCalls {
				t.Fatalf("calls=%d error=%v, want calls=%d error=%t", calls, err, tc.wantCalls, tc.wantError)
			}
		})
	}
}

func TestGetWarehouseRejectsMalformedResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assertEqual(t, "/v1beta1/projects/project/warehouses/name", r.URL.Path)
		_, _ = w.Write([]byte("{"))
	}))
	defer srv.Close()
	c := &Client{baseURL: srv.URL, token: "test-token", httpClient: srv.Client()}
	_, err := c.GetWarehouse(context.Background(), "project", "name")
	assertErrorContains(t, err, "getting warehouse")
	assertErrorContains(t, err, "decoding response")
}

func TestWarehouseSubscriptionRejectsInvalidShapes(t *testing.T) {
	for _, input := range []string{`null`, `[]`, `{}`, `{"git":null}`, `{"npm":42}`, `{"git":{},"image":{}}`, `{"git":{"repoURL":42}}`, `{"npm":{"discoveryLimit":"invalid"}}`} {
		t.Run(input, func(t *testing.T) {
			var sub WarehouseSubscription
			if err := json.Unmarshal([]byte(input), &sub); err == nil {
				t.Fatalf("expected malformed subscription to fail: %s", input)
			}
		})
	}
}

func TestWarehouseUpdateConflictCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c, srv := testClientWithServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte(`{"error":"the object has been modified"}`))
	})
	defer srv.Close()
	// Cancel during the backoff, after the first request has returned its conflict.
	timer := time.AfterFunc(50*time.Millisecond, cancel)
	defer timer.Stop()
	if err := c.updateWarehouseManifest(ctx, []byte("manifest"), &Warehouse{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
}
