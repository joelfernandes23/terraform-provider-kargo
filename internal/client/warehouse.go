package client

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

type WarehouseMetadata struct {
	Name              string            `json:"name"`
	Namespace         string            `json:"namespace,omitempty"`
	UID               string            `json:"uid,omitempty"`
	ResourceVersion   string            `json:"resourceVersion,omitempty"`
	Annotations       map[string]string `json:"annotations,omitempty"`
	DeletionTimestamp *string           `json:"deletionTimestamp,omitempty"`
}

type WarehouseStatus struct {
	Conditions          []WarehouseCondition `json:"conditions,omitempty"`
	LastHandledRefresh  string               `json:"lastHandledRefresh,omitempty"`
	ObservedGeneration  ProtobufInt64        `json:"observedGeneration,omitempty"`
	LastFreightID       string               `json:"lastFreightID,omitempty"`
	DiscoveredArtifacts json.RawMessage      `json:"discoveredArtifacts,omitempty"`
}

type WarehouseCondition struct {
	Type               string    `json:"type"`
	Status             string    `json:"status"`
	Reason             string    `json:"reason,omitempty"`
	Message            string    `json:"message,omitempty"`
	LastTransitionTime KargoTime `json:"lastTransitionTime,omitempty"`
}

type Warehouse struct {
	Metadata WarehouseMetadata `json:"metadata"`
	Spec     WarehouseSpec     `json:"spec,omitempty"`
	Status   WarehouseStatus   `json:"status,omitempty"`
}

type WarehouseSpec struct {
	Subscriptions []WarehouseSubscription `json:"subscriptions"`
}

type WarehouseSubscription struct {
	Image *ImageSubscription `json:"image,omitempty"`
	Git   *GitSubscription   `json:"git,omitempty"`
	Chart *ChartSubscription `json:"chart,omitempty"`
}

type ImageSubscription struct {
	RepoURL                string `json:"repoURL"`
	Constraint             string `json:"constraint,omitempty"`
	ImageSelectionStrategy string `json:"imageSelectionStrategy,omitempty"`
	Platform               string `json:"platform,omitempty"`
}

type GitSubscription struct {
	RepoURL                 string `json:"repoURL"`
	Branch                  string `json:"branch,omitempty"`
	CommitSelectionStrategy string `json:"commitSelectionStrategy,omitempty"`
	SemverConstraint        string `json:"semverConstraint,omitempty"`
}

type ChartSubscription struct {
	RepoURL          string `json:"repoURL"`
	Name             string `json:"name,omitempty"`
	SemverConstraint string `json:"semverConstraint,omitempty"`
}

type ProtobufInt64 struct {
	value int64
	set   bool
}

func (i *ProtobufInt64) UnmarshalJSON(data []byte) error {
	value, set, err := parseJSONInt64(data)
	if err != nil {
		return err
	}
	i.value = value
	i.set = set
	return nil
}

func (i ProtobufInt64) Value() int64 {
	return i.value
}

func (i ProtobufInt64) Set() bool {
	return i.set
}

type KargoTime string

func (t *KargoTime) UnmarshalJSON(data []byte) error {
	raw := strings.TrimSpace(string(data))
	if raw == "" || raw == "null" {
		*t = ""
		return nil
	}
	if strings.HasPrefix(raw, `"`) {
		var value string
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		*t = KargoTime(value)
		return nil
	}

	var value struct {
		Seconds json.RawMessage `json:"seconds"`
		Nanos   int64           `json:"nanos"`
	}
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	seconds, set, err := parseJSONInt64(value.Seconds)
	if err != nil {
		return err
	}
	if !set {
		*t = ""
		return nil
	}
	*t = KargoTime(time.Unix(seconds, value.Nanos).UTC().Format(time.RFC3339Nano))
	return nil
}

func (t KargoTime) String() string {
	return string(t)
}

type KargoDuration string

func (d *KargoDuration) UnmarshalJSON(data []byte) error {
	raw := strings.TrimSpace(string(data))
	if raw == "" || raw == "null" {
		*d = ""
		return nil
	}
	if strings.HasPrefix(raw, `"`) {
		var value string
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		*d = KargoDuration(value)
		return nil
	}

	var value struct {
		Duration json.RawMessage `json:"duration"`
	}
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	nanos, set, err := parseJSONInt64(value.Duration)
	if err != nil {
		return err
	}
	if !set {
		*d = ""
		return nil
	}
	*d = KargoDuration(time.Duration(nanos).String())
	return nil
}

func (d KargoDuration) String() string {
	return string(d)
}

type FreightMetadata struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace,omitempty"`
}

type Freight struct {
	Metadata  FreightMetadata     `json:"metadata"`
	Alias     string              `json:"alias,omitempty"`
	Origin    *FreightOrigin      `json:"origin,omitempty"`
	Commits   []GitCommit         `json:"commits,omitempty"`
	Images    []Image             `json:"images,omitempty"`
	Charts    []Chart             `json:"charts,omitempty"`
	Artifacts []ArtifactReference `json:"artifacts,omitempty"`
	Status    FreightStatus       `json:"status,omitempty"`
}

type FreightOrigin struct {
	Kind string `json:"kind"`
	Name string `json:"name"`
}

type GitCommit struct {
	RepoURL   string `json:"repoURL"`
	ID        string `json:"id"`
	Branch    string `json:"branch,omitempty"`
	Tag       string `json:"tag,omitempty"`
	Message   string `json:"message,omitempty"`
	Author    string `json:"author,omitempty"`
	Committer string `json:"committer,omitempty"`
}

type Image struct {
	RepoURL string `json:"repoURL"`
	Tag     string `json:"tag,omitempty"`
	Digest  string `json:"digest,omitempty"`
}

type Chart struct {
	RepoURL string `json:"repoURL"`
	Name    string `json:"name,omitempty"`
	Version string `json:"version,omitempty"`
}

type ArtifactReference struct {
	ArtifactType     string `json:"artifactType"`
	SubscriptionName string `json:"subscriptionName"`
	Version          string `json:"version"`
}

type FreightStatus struct {
	CurrentlyIn map[string]CurrentStage  `json:"currentlyIn,omitempty"`
	VerifiedIn  map[string]VerifiedStage `json:"verifiedIn,omitempty"`
	ApprovedFor map[string]ApprovedStage `json:"approvedFor,omitempty"`
}

type CurrentStage struct {
	Since KargoTime `json:"since,omitempty"`
}

type VerifiedStage struct {
	VerifiedAt  KargoTime     `json:"verifiedAt,omitempty"`
	LongestSoak KargoDuration `json:"longestSoak,omitempty"`
}

type ApprovedStage struct {
	ApprovedAt KargoTime `json:"approvedAt,omitempty"`
}

type queryFreightResponse struct {
	Groups map[string]freightList `json:"groups"`
}

type freightList struct {
	Freight []Freight `json:"items"`
}

type resourceResultResponse struct {
	Results []struct {
		Error string `json:"error,omitempty"`
	} `json:"results"`
}

type warehouseManifest struct {
	APIVersion string            `json:"apiVersion"`
	Kind       string            `json:"kind"`
	Metadata   WarehouseMetadata `json:"metadata"`
	Spec       WarehouseSpec     `json:"spec"`
}

// marshalWarehouseManifest cannot fail: warehouseManifest is composed solely of
// marshal-safe types (strings, maps, slices, nested structs) with no
// json.RawMessage or custom marshaler fields.
func marshalWarehouseManifest(project, name string, spec WarehouseSpec) []byte {
	manifest, _ := json.Marshal(warehouseManifest{
		APIVersion: "kargo.akuity.io/v1alpha1",
		Kind:       "Warehouse",
		Metadata: WarehouseMetadata{
			Name:      name,
			Namespace: project,
		},
		Spec: spec,
	})
	return manifest
}

func checkResourceResult(resp resourceResultResponse) error {
	if len(resp.Results) == 0 {
		return fmt.Errorf("no result returned")
	}
	if resp.Results[0].Error != "" {
		return fmt.Errorf("%s", resp.Results[0].Error)
	}
	return nil
}

func (c *Client) CreateWarehouse(ctx context.Context, project, name string, spec WarehouseSpec) (*Warehouse, error) {
	if err := c.writeManifest(ctx, http.MethodPost, marshalWarehouseManifest(project, name, spec)); err != nil {
		return nil, fmt.Errorf("creating warehouse %q/%q: %w", project, name, err)
	}

	return c.GetWarehouse(ctx, project, name)
}

// GetWarehouse returns (nil, nil) when the Warehouse exists but is being deleted.
func (c *Client) GetWarehouse(ctx context.Context, project, name string) (*Warehouse, error) {
	var obj Warehouse
	if err := c.request(ctx, http.MethodGet, projectPath(project)+"/warehouses/"+url.PathEscape(name), nil, c.token, &obj); err != nil {
		return nil, fmt.Errorf("getting warehouse: %w", err)
	}
	if obj.Metadata.DeletionTimestamp != nil {
		return nil, nil
	}
	return &obj, nil
}

func (c *Client) ListWarehouseFreight(ctx context.Context, project, warehouse string) ([]Freight, error) {
	var resp queryFreightResponse
	path := projectPath(project) + "/freight?origins=" + url.QueryEscape(warehouse)
	if err := c.request(ctx, http.MethodGet, path, nil, c.token, &resp); err != nil {
		return nil, fmt.Errorf("listing freight for warehouse %q/%q: %w", project, warehouse, err)
	}

	group, ok := resp.Groups[""]
	if !ok {
		return []Freight{}, nil
	}
	return group.Freight, nil
}

func (c *Client) UpdateWarehouse(ctx context.Context, project, name string, spec WarehouseSpec) (*Warehouse, error) {
	if err := c.writeManifest(ctx, http.MethodPut, marshalWarehouseManifest(project, name, spec)); err != nil {
		return nil, fmt.Errorf("updating warehouse %q/%q: %w", project, name, err)
	}

	return c.GetWarehouse(ctx, project, name)
}

func (c *Client) DeleteWarehouse(ctx context.Context, project, name string) error {
	if err := c.request(ctx, http.MethodDelete, projectPath(project)+"/warehouses/"+url.PathEscape(name), nil, c.token, nil); err != nil {
		return fmt.Errorf("deleting warehouse %q/%q: %w", project, name, err)
	}
	return nil
}

func parseJSONInt64(data []byte) (value int64, set bool, err error) {
	raw := strings.TrimSpace(string(data))
	if raw == "" || raw == "null" || raw == "{}" {
		return 0, false, nil
	}
	if strings.HasPrefix(raw, `"`) {
		var value string
		if err := json.Unmarshal(data, &value); err != nil {
			return 0, false, err
		}
		if value == "" {
			return 0, false, nil
		}
		parsed, err := strconv.ParseInt(value, 10, 64)
		return parsed, true, err
	}
	parsed, err := strconv.ParseInt(raw, 10, 64)
	return parsed, true, err
}
