package client

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func promotionTaskTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return &Client{baseURL: srv.URL, token: "test-token", httpClient: srv.Client()}
}

func writeJSON(t *testing.T, w http.ResponseWriter, status int, body string) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(body))
}

func TestGetPromotionTask(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		c := promotionTaskTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			assertEqual(t, http.MethodGet, r.Method)
			assertEqual(t, "/v1beta1/projects/demo/promotion-tasks/checkout", r.URL.Path)
			assertEqual(t, "Bearer test-token", r.Header.Get("Authorization"))
			writeJSON(t, w, http.StatusOK, `{"apiVersion":"kargo.akuity.io/v1alpha1","kind":"PromotionTask","metadata":{"name":"checkout","namespace":"demo"},"spec":{"steps":[{"uses":"git-clone"}]}}`)
		})

		task, err := c.GetPromotionTask(context.Background(), "demo", "checkout")
		assertNoError(t, err)
		if task == nil {
			t.Fatal("expected a promotion task")
		}
		assertEqual(t, "checkout", task.Metadata.Name)
		assertEqual(t, "demo", task.Metadata.Namespace)
		assertEqual(t, `{"steps":[{"uses":"git-clone"}]}`, string(task.Spec))
	})

	t.Run("terminating", func(t *testing.T) {
		c := promotionTaskTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(t, w, http.StatusOK, `{"metadata":{"name":"checkout","namespace":"demo","deletionTimestamp":"2026-01-01T00:00:00Z"}}`)
		})

		task, err := c.GetPromotionTask(context.Background(), "demo", "checkout")
		assertNoError(t, err)
		if task != nil {
			t.Errorf("expected nil for a terminating task, got %+v", task)
		}
	})

	t.Run("not_found", func(t *testing.T) {
		c := promotionTaskTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(t, w, http.StatusNotFound, `{"error":"promotiontask not found"}`)
		})

		_, err := c.GetPromotionTask(context.Background(), "demo", "gone")
		assertErrorContains(t, err, "getting promotion task")
		if !IsNotFound(err) {
			t.Errorf("expected IsNotFound to recognize wrapped error: %v", err)
		}
	})
}

func TestWritePromotionTask(t *testing.T) {
	spec := json.RawMessage(`{"steps":[{"uses":"git-clone"}]}`)
	tests := []struct {
		name   string
		method string
		call   func(*Client) error
	}{
		{"create", http.MethodPost, func(c *Client) error {
			return c.CreatePromotionTask(context.Background(), "demo", "checkout", spec)
		}},
		{"update", http.MethodPut, func(c *Client) error {
			return c.UpdatePromotionTask(context.Background(), "demo", "checkout", spec)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := promotionTaskTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				assertEqual(t, tt.method, r.Method)
				assertEqual(t, "/v1beta1/resources", r.URL.Path)
				body, err := io.ReadAll(r.Body)
				assertNoError(t, err)
				var manifest PromotionTask
				assertNoError(t, json.Unmarshal(body, &manifest))
				assertEqual(t, "kargo.akuity.io/v1alpha1", manifest.APIVersion)
				assertEqual(t, "PromotionTask", manifest.Kind)
				assertEqual(t, "checkout", manifest.Metadata.Name)
				assertEqual(t, "demo", manifest.Metadata.Namespace)
				assertEqual(t, string(spec), string(manifest.Spec))
				writeJSON(t, w, http.StatusOK, `{"results":[{}]}`)
			})

			assertNoError(t, tt.call(c))
		})
	}

	t.Run("invalid_spec", func(t *testing.T) {
		c := promotionTaskTestClient(t, func(_ http.ResponseWriter, _ *http.Request) {
			t.Error("server must not be called when the manifest cannot be built")
		})

		err := c.CreatePromotionTask(context.Background(), "demo", "checkout", json.RawMessage(`{invalid`))
		if err == nil {
			t.Fatal("expected an error for an invalid spec")
		}
	})

	t.Run("result_error", func(t *testing.T) {
		c := promotionTaskTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(t, w, http.StatusOK, `{"results":[{"error":"spec.steps: invalid"}]}`)
		})

		err := c.UpdatePromotionTask(context.Background(), "demo", "checkout", spec)
		assertErrorContains(t, err, "spec.steps: invalid")
	})

	t.Run("server_error", func(t *testing.T) {
		c := promotionTaskTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(t, w, http.StatusConflict, `{"error":"promotiontask already exists"}`)
		})

		err := c.CreatePromotionTask(context.Background(), "demo", "checkout", spec)
		assertErrorContains(t, err, "promotiontask already exists")
	})
}

func TestDeletePromotionTask(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		c := promotionTaskTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			assertEqual(t, http.MethodDelete, r.Method)
			assertEqual(t, "/v1beta1/resources", r.URL.Path)
			writeJSON(t, w, http.StatusOK, `{"results":[{}]}`)
		})

		assertNoError(t, c.DeletePromotionTask(context.Background(), "demo", "checkout"))
	})

	t.Run("not_found", func(t *testing.T) {
		c := promotionTaskTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodDelete {
				t.Errorf("unexpected %s request after a not-found delete", r.Method)
			}
			writeJSON(t, w, http.StatusNotFound, `{"error":"promotiontask not found"}`)
		})

		err := c.DeletePromotionTask(context.Background(), "demo", "gone")
		if !IsNotFound(err) {
			t.Errorf("expected a not-found error, got %v", err)
		}
	})

	t.Run("error_then_gone", func(t *testing.T) {
		c := promotionTaskTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodDelete {
				writeJSON(t, w, http.StatusInternalServerError, `{"error":"boom"}`)
				return
			}
			writeJSON(t, w, http.StatusNotFound, `{"error":"promotiontask not found"}`)
		})

		assertNoError(t, c.DeletePromotionTask(context.Background(), "demo", "checkout"))
	})

	t.Run("error_then_terminating", func(t *testing.T) {
		c := promotionTaskTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodDelete {
				writeJSON(t, w, http.StatusInternalServerError, `{"error":"boom"}`)
				return
			}
			writeJSON(t, w, http.StatusOK, `{"metadata":{"name":"checkout","namespace":"demo","deletionTimestamp":"2026-01-01T00:00:00Z"}}`)
		})

		assertNoError(t, c.DeletePromotionTask(context.Background(), "demo", "checkout"))
	})

	t.Run("error_task_still_present", func(t *testing.T) {
		c := promotionTaskTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodDelete {
				writeJSON(t, w, http.StatusInternalServerError, `{"error":"boom"}`)
				return
			}
			writeJSON(t, w, http.StatusOK, `{"metadata":{"name":"checkout","namespace":"demo"}}`)
		})

		err := c.DeletePromotionTask(context.Background(), "demo", "checkout")
		assertErrorContains(t, err, "boom")
	})
}
