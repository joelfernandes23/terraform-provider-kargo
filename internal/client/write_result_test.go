package client

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

// staleReadClient serves writes with the stored object and answers every GET
// with 404, as Kargo does when its cache has not yet seen a new object.
func staleReadClient(t *testing.T, result string) *Client {
	t.Helper()
	return promotionTaskTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1beta1/resources" && (r.Method == http.MethodPost || r.Method == http.MethodPut) {
			writeJSON(t, w, http.StatusOK, `{"results":[`+result+`]}`)
			return
		}
		writeJSON(t, w, http.StatusNotFound, `{"error":"not found"}`)
	})
}

func TestWritesReturnStoredObject(t *testing.T) {
	ctx := context.Background()
	stage := `{"metadata":{"name":"test","namespace":"demo"},"spec":{"shard":"stored","requestedFreight":[]}}`
	warehouse := `{"metadata":{"name":"source","namespace":"demo"},"spec":{"interval":"5m0s","subscriptions":[]}}`
	config := `{"metadata":{"name":"demo","namespace":"demo"},"spec":{"promotionPolicies":[{"stageSelector":{"name":"stored"}}]}}`

	tests := []struct {
		name   string
		result string
		call   func(*Client) (string, error)
		want   string
	}{
		{name: "create project", result: `{"createdResourceManifest":{"metadata":{"name":"demo"}}}`, want: "demo", call: func(c *Client) (string, error) {
			p, err := c.CreateProject(ctx, "demo")
			if p == nil {
				return "", err
			}
			return p.Metadata.Name, err
		}},
		{name: "create stage", result: `{"createdResourceManifest":` + stage + `}`, want: "stored", call: func(c *Client) (string, error) {
			s, err := c.CreateStage(ctx, "demo", "test", StageSpec{})
			if s == nil {
				return "", err
			}
			return s.Spec.Shard, err
		}},
		{name: "update stage", result: `{"updatedResourceManifest":` + stage + `}`, want: "stored", call: func(c *Client) (string, error) {
			s, err := c.UpdateStage(ctx, "demo", "test", StageSpec{})
			if s == nil {
				return "", err
			}
			return s.Spec.Shard, err
		}},
		{name: "create warehouse", result: `{"createdResourceManifest":` + warehouse + `}`, want: "5m0s", call: func(c *Client) (string, error) {
			w, err := c.CreateWarehouse(ctx, "demo", "source", WarehouseSpec{})
			if w == nil {
				return "", err
			}
			return w.Spec.Interval, err
		}},
		{name: "update warehouse", result: `{"updatedResourceManifest":` + warehouse + `}`, want: "5m0s", call: func(c *Client) (string, error) {
			w, err := c.UpdateWarehouse(ctx, "demo", "source", WarehouseSpec{})
			if w == nil {
				return "", err
			}
			return w.Spec.Interval, err
		}},
		{name: "update that creates warehouse", result: `{"createdResourceManifest":` + warehouse + `}`, want: "5m0s", call: func(c *Client) (string, error) {
			w, err := c.UpdateWarehouse(ctx, "demo", "source", WarehouseSpec{})
			if w == nil {
				return "", err
			}
			return w.Spec.Interval, err
		}},
		{name: "create project config", result: `{"createdResourceManifest":` + config + `}`, want: "stored", call: func(c *Client) (string, error) {
			pc, err := c.CreateProjectConfig(ctx, "demo", ProjectConfigSpec{})
			if pc == nil || len(pc.Spec.PromotionPolicies) == 0 {
				return "", err
			}
			return pc.Spec.PromotionPolicies[0].StageSelector.Name, err
		}},
		{name: "update project config", result: `{"updatedResourceManifest":` + config + `}`, want: "stored", call: func(c *Client) (string, error) {
			pc, err := c.UpdateProjectConfig(ctx, "demo", ProjectConfigSpec{})
			if pc == nil || len(pc.Spec.PromotionPolicies) == 0 {
				return "", err
			}
			return pc.Spec.PromotionPolicies[0].StageSelector.Name, err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.call(staleReadClient(t, tt.result))
			assertNoError(t, err)
			assertEqual(t, tt.want, got)
		})
	}
}

func TestWriteManifestStoredObjectErrors(t *testing.T) {
	tests := []struct {
		name   string
		result string
		want   string
	}{
		{name: "missing", result: `{}`, want: "no resource manifest returned"},
		{name: "null", result: `{"createdResourceManifest":null}`, want: "no resource manifest returned"},
		{name: "malformed", result: `{"createdResourceManifest":"dGVzdA=="}`, want: "decoding resource manifest"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := staleReadClient(t, tt.result).CreateWarehouse(context.Background(), "demo", "source", WarehouseSpec{})
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("expected error containing %q, got %v", tt.want, err)
			}
		})
	}
}
