package client

import (
	"context"
	"fmt"
	"net/http"
)

type ProjectMetadata struct {
	Name              string            `json:"name"`
	UID               string            `json:"uid,omitempty"`
	ResourceVersion   string            `json:"resourceVersion,omitempty"`
	Annotations       map[string]string `json:"annotations,omitempty"`
	DeletionTimestamp any               `json:"deletionTimestamp,omitempty"`
}

type ProjectStatus struct {
	Phase      string             `json:"phase,omitempty"`
	Conditions []ProjectCondition `json:"conditions,omitempty"`
}

type ProjectCondition struct {
	Type               string    `json:"type"`
	Status             string    `json:"status"`
	Reason             string    `json:"reason,omitempty"`
	Message            string    `json:"message,omitempty"`
	LastTransitionTime KargoTime `json:"lastTransitionTime,omitempty"`
}

type Project struct {
	Metadata ProjectMetadata `json:"metadata"`
	Status   ProjectStatus   `json:"status,omitempty"`
}

func (c *Client) CreateProject(ctx context.Context, name string) (*Project, error) {
	manifest := fmt.Sprintf(`apiVersion: kargo.akuity.io/v1alpha1
kind: Project
metadata:
  name: %s`, name)

	var project Project
	if err := c.writeManifest(ctx, http.MethodPost, []byte(manifest), &project); err != nil {
		return nil, fmt.Errorf("creating project %q: %w", name, err)
	}
	return &project, nil
}

func (c *Client) GetProject(ctx context.Context, name string) (*Project, error) {
	var obj Project
	if err := c.request(ctx, http.MethodGet, projectPath(name), nil, c.token, &obj); err != nil {
		return nil, fmt.Errorf("getting project: %w", err)
	}
	if obj.Metadata.DeletionTimestamp != nil {
		return nil, nil
	}
	return &obj, nil
}

func (c *Client) DeleteProject(ctx context.Context, name string) error {
	if err := c.request(ctx, http.MethodDelete, projectPath(name), nil, c.token, nil); err != nil {
		return fmt.Errorf("deleting project %q: %w", name, err)
	}
	return nil
}
