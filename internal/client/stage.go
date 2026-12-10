package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

type StageMetadata struct {
	Name              string            `json:"name"`
	Namespace         string            `json:"namespace,omitempty"`
	UID               string            `json:"uid,omitempty"`
	ResourceVersion   string            `json:"resourceVersion,omitempty"`
	Annotations       map[string]string `json:"annotations,omitempty"`
	DeletionTimestamp *string           `json:"deletionTimestamp,omitempty"`
}

type Stage struct {
	Metadata StageMetadata `json:"metadata"`
	Spec     StageSpec     `json:"spec,omitempty"`
	Status   StageStatus   `json:"status,omitempty"`
}

type StageSpec struct {
	Shard             string             `json:"shard,omitempty"`
	RequestedFreight  []FreightRequest   `json:"requestedFreight"`
	PromotionTemplate *PromotionTemplate `json:"promotionTemplate,omitempty"`
}

type FreightRequest struct {
	Origin  FreightOrigin  `json:"origin"`
	Sources FreightSources `json:"sources"`
}

type FreightSources struct {
	Direct bool     `json:"direct,omitempty"`
	Stages []string `json:"stages,omitempty"`
}

type PromotionTemplate struct {
	Spec PromotionTemplateSpec `json:"spec"`
}

type PromotionTemplateSpec struct {
	Steps []PromotionStep `json:"steps"`
}

type TaskReference struct {
	Name string `json:"name"`
	Kind string `json:"kind,omitempty"`
}

// ExpressionVariable is a named value passed to a promotion step.
type ExpressionVariable struct {
	Name  string `json:"name"`
	Value string `json:"value,omitempty"`
}

type PromotionStep struct {
	Task   *TaskReference       `json:"task,omitempty"`
	Uses   string               `json:"uses,omitempty"`
	As     string               `json:"as,omitempty"`
	Vars   []ExpressionVariable `json:"vars,omitempty"`
	Config json.RawMessage      `json:"config,omitempty"`
}

// StageStatus models the raw-manifest status block, which is standard k8s JSON
// (plain int64, RFC3339 strings) — no custom unmarshalers needed.
type StageStatus struct {
	Conditions           []StageCondition         `json:"conditions,omitempty"`
	LastHandledRefresh   string                   `json:"lastHandledRefresh,omitempty"`
	FreightHistory       []StageFreightCollection `json:"freightHistory,omitempty"`
	FreightSummary       string                   `json:"freightSummary,omitempty"`
	Health               *StageHealth             `json:"health,omitempty"`
	ObservedGeneration   int64                    `json:"observedGeneration,omitempty"`
	LastPromotion        *StagePromotionReference `json:"lastPromotion,omitempty"`
	AutoPromotionEnabled bool                     `json:"autoPromotionEnabled,omitempty"`
	// currentPromotion, metadata, health.config/output, verificationHistory
	// deliberately unmodeled: opaque or ephemeral server-controlled JSON that
	// must never round-trip into Terraform state (see plan threat T-10-01/T-10-02).
}

type StageCondition struct {
	Type               string    `json:"type"`
	Status             string    `json:"status"`
	Reason             string    `json:"reason,omitempty"`
	Message            string    `json:"message,omitempty"`
	LastTransitionTime KargoTime `json:"lastTransitionTime,omitempty"`
}

type StageHealth struct {
	Status string   `json:"status,omitempty"`
	Issues []string `json:"issues,omitempty"`
}

type StageFreightCollection struct {
	ID    string                           `json:"id"`
	Items map[string]StageFreightReference `json:"items,omitempty"` // key: "Warehouse/<name>"
}

type StageFreightReference struct {
	Name      string              `json:"name,omitempty"`
	Origin    FreightOrigin       `json:"origin,omitempty"`
	Commits   []GitCommit         `json:"commits,omitempty"`
	Images    []Image             `json:"images,omitempty"`
	Charts    []Chart             `json:"charts,omitempty"`
	Artifacts []ArtifactReference `json:"artifacts,omitempty"`
}

type StagePromotionReference struct {
	Name       string                `json:"name"`
	FinishedAt string                `json:"finishedAt,omitempty"`
	Status     *StagePromotionStatus `json:"status,omitempty"`
}

type StagePromotionStatus struct {
	Phase string `json:"phase,omitempty"`
}

// GetStage returns (nil, nil) when the Stage exists but is being deleted.
func (c *Client) GetStage(ctx context.Context, project, name string) (*Stage, error) {
	var obj Stage
	if err := c.request(ctx, http.MethodGet, projectPath(project)+"/stages/"+url.PathEscape(name), nil, c.token, &obj); err != nil {
		return nil, fmt.Errorf("getting stage: %w", err)
	}
	if obj.Metadata.DeletionTimestamp != nil {
		return nil, nil
	}
	return &obj, nil
}

type stageManifest struct {
	APIVersion string        `json:"apiVersion"`
	Kind       string        `json:"kind"`
	Metadata   StageMetadata `json:"metadata"`
	Spec       StageSpec     `json:"spec"`
}

func marshalStageManifest(project, name string, spec StageSpec) ([]byte, error) {
	return json.Marshal(stageManifest{
		APIVersion: "kargo.akuity.io/v1alpha1",
		Kind:       "Stage",
		Metadata: StageMetadata{
			Name:      name,
			Namespace: project,
		},
		Spec: spec,
	})
}

func (c *Client) CreateStage(ctx context.Context, project, name string, spec StageSpec) (*Stage, error) {
	manifest, err := marshalStageManifest(project, name, spec)
	if err != nil {
		return nil, fmt.Errorf("creating stage %q/%q manifest: %w", project, name, err)
	}

	var stage Stage
	if err := c.writeManifest(ctx, http.MethodPost, manifest, &stage); err != nil {
		return nil, fmt.Errorf("creating stage %q/%q: %w", project, name, err)
	}
	return &stage, nil
}

func (c *Client) UpdateStage(ctx context.Context, project, name string, spec StageSpec) (*Stage, error) {
	manifest, err := marshalStageManifest(project, name, spec)
	if err != nil {
		return nil, fmt.Errorf("updating stage %q/%q manifest: %w", project, name, err)
	}

	var stage Stage
	if err := c.writeManifest(ctx, http.MethodPut, manifest, &stage); err != nil {
		return nil, fmt.Errorf("updating stage %q/%q: %w", project, name, err)
	}
	return &stage, nil
}

// DeleteStage preserves HTTP 404 for callers that handle an absent Stage.
func (c *Client) DeleteStage(ctx context.Context, project, name string) error {
	if err := c.request(ctx, http.MethodDelete, projectPath(project)+"/stages/"+url.PathEscape(name), nil, c.token, nil); err != nil {
		return fmt.Errorf("deleting stage %q/%q: %w", project, name, err)
	}
	return nil
}
