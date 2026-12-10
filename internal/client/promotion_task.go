package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

type PromotionTask struct {
	APIVersion string          `json:"apiVersion"`
	Kind       string          `json:"kind"`
	Metadata   StageMetadata   `json:"metadata"`
	Spec       json.RawMessage `json:"spec,omitempty"`
}

func (c *Client) GetPromotionTask(ctx context.Context, project, name string) (*PromotionTask, error) {
	var obj PromotionTask
	if err := c.request(ctx, http.MethodGet, projectPath(project)+"/promotion-tasks/"+url.PathEscape(name), nil, c.token, &obj); err != nil {
		return nil, fmt.Errorf("getting promotion task: %w", err)
	}
	if obj.Metadata.DeletionTimestamp != nil {
		return nil, nil
	}
	return &obj, nil
}

func (c *Client) writePromotionTask(ctx context.Context, method, project, name string, spec json.RawMessage) error {
	manifest, err := json.Marshal(PromotionTask{APIVersion: "kargo.akuity.io/v1alpha1", Kind: "PromotionTask", Metadata: StageMetadata{Name: name, Namespace: project}, Spec: spec})
	if err != nil {
		return err
	}
	return c.writeManifest(ctx, method, manifest, nil)
}

func (c *Client) CreatePromotionTask(ctx context.Context, project, name string, spec json.RawMessage) error {
	return c.writePromotionTask(ctx, http.MethodPost, project, name, spec)
}
func (c *Client) UpdatePromotionTask(ctx context.Context, project, name string, spec json.RawMessage) error {
	return c.writePromotionTask(ctx, http.MethodPut, project, name, spec)
}
func (c *Client) DeletePromotionTask(ctx context.Context, project, name string) error {
	err := c.writePromotionTask(ctx, http.MethodDelete, project, name, nil)
	if err != nil && !IsNotFound(err) {
		// Per-manifest deletion errors do not carry a structured status code.
		task, readErr := c.GetPromotionTask(ctx, project, name)
		if IsNotFound(readErr) || (readErr == nil && task == nil) {
			return nil
		}
	}
	return err
}
