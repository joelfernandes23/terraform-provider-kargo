package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/joelfernandes23/terraform-provider-kargo/internal/client"
)

// fakePromotionTaskClient implements the PromotionTask methods of
// client.KargoClient. Calling any other method panics.
type fakePromotionTaskClient struct {
	client.KargoClient
	task      *client.PromotionTask
	getErr    error
	writeErr  error
	deleteErr error
}

func (f *fakePromotionTaskClient) GetPromotionTask(context.Context, string, string) (*client.PromotionTask, error) {
	return f.task, f.getErr
}

func (f *fakePromotionTaskClient) CreatePromotionTask(context.Context, string, string, json.RawMessage) error {
	return f.writeErr
}

func (f *fakePromotionTaskClient) UpdatePromotionTask(context.Context, string, string, json.RawMessage) error {
	return f.writeErr
}

func (f *fakePromotionTaskClient) DeletePromotionTask(context.Context, string, string) error {
	return f.deleteErr
}

var (
	errPromotionTaskBoom     = errors.New("boom")
	errPromotionTaskNotFound = &client.APIError{HTTPStatus: 404, Code: "not_found", Message: "gone"}
)

func promotionTaskSchema(t *testing.T) schema.Schema {
	t.Helper()
	resp := &fwresource.SchemaResponse{}
	(&PromotionTaskResource{}).Schema(context.Background(), fwresource.SchemaRequest{}, resp)
	return resp.Schema
}

// promotionTaskState returns a state for the schema, holding model when it is non-nil.
func promotionTaskState(t *testing.T, s schema.Schema, model *PromotionTaskResourceModel) tfsdk.State {
	t.Helper()
	state := tfsdk.State{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(context.Background()), nil)}
	if model != nil {
		if diags := state.Set(context.Background(), model); diags.HasError() {
			t.Fatalf("setting state: %v", diags)
		}
	}
	return state
}

func promotionTaskModel() *PromotionTaskResourceModel {
	return &PromotionTaskResourceModel{
		Project: types.StringValue("demo"),
		Name:    types.StringValue("checkout"),
		ID:      types.StringValue("demo/checkout"),
		Spec:    jsontypes.NewNormalizedValue(`{"steps":[{"uses":"git-clone"}]}`),
	}
}

func errorSummaries(diags diag.Diagnostics) []string {
	summaries := []string{}
	for _, d := range diags.Errors() {
		summaries = append(summaries, d.Summary())
	}
	return summaries
}

func assertErrorSummary(t *testing.T, diags diag.Diagnostics, want string) {
	t.Helper()
	got := errorSummaries(diags)
	if len(got) != 1 || got[0] != want {
		t.Errorf("expected one %q error, got %v", want, got)
	}
}

func TestPromotionTaskResourceConfigure(t *testing.T) {
	for _, tc := range []struct {
		name    string
		data    any
		wantErr bool
	}{
		{"nil", nil, false},
		{"client", &client.Client{}, false},
		{"wrong type", "wrong", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resp := &fwresource.ConfigureResponse{}
			(&PromotionTaskResource{}).Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: tc.data}, resp)
			if resp.Diagnostics.HasError() != tc.wantErr {
				t.Errorf("HasError() = %v, want %v: %v", resp.Diagnostics.HasError(), tc.wantErr, resp.Diagnostics)
			}
		})
	}
}

func TestPromotionTaskResourceCreateError(t *testing.T) {
	s := promotionTaskSchema(t)
	r := &PromotionTaskResource{client: &fakePromotionTaskClient{writeErr: errPromotionTaskBoom}}
	plan := promotionTaskState(t, s, promotionTaskModel())
	resp := &fwresource.CreateResponse{State: promotionTaskState(t, s, nil)}

	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: s, Raw: plan.Raw}}, resp)

	assertErrorSummary(t, resp.Diagnostics, "Failed to create promotion task")
	if !resp.State.Raw.IsNull() {
		t.Error("state must stay empty when create fails")
	}
}

func TestPromotionTaskResourceUpdateError(t *testing.T) {
	s := promotionTaskSchema(t)
	r := &PromotionTaskResource{client: &fakePromotionTaskClient{writeErr: errPromotionTaskBoom}}
	prior := promotionTaskState(t, s, promotionTaskModel())
	resp := &fwresource.UpdateResponse{State: prior}

	r.Update(context.Background(), fwresource.UpdateRequest{Plan: tfsdk.Plan{Schema: s, Raw: prior.Raw}, State: prior}, resp)

	assertErrorSummary(t, resp.Diagnostics, "Failed to update promotion task")
}

func TestPromotionTaskResourceRead(t *testing.T) {
	for _, tc := range []struct {
		name        string
		client      *fakePromotionTaskClient
		wantError   string
		wantRemoved bool
	}{
		{name: "not found", client: &fakePromotionTaskClient{getErr: errPromotionTaskNotFound}, wantRemoved: true},
		{name: "terminating", client: &fakePromotionTaskClient{}, wantRemoved: true},
		{name: "error", client: &fakePromotionTaskClient{getErr: errPromotionTaskBoom}, wantError: "Failed to read promotion task"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := promotionTaskSchema(t)
			prior := promotionTaskState(t, s, promotionTaskModel())
			resp := &fwresource.ReadResponse{State: prior}

			(&PromotionTaskResource{client: tc.client}).Read(context.Background(), fwresource.ReadRequest{State: prior}, resp)

			if tc.wantError != "" {
				assertErrorSummary(t, resp.Diagnostics, tc.wantError)
				return
			}
			if resp.Diagnostics.HasError() {
				t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
			}
			if resp.State.Raw.IsNull() != tc.wantRemoved {
				t.Errorf("state removed = %v, want %v", resp.State.Raw.IsNull(), tc.wantRemoved)
			}
		})
	}
}

func TestPromotionTaskResourceDelete(t *testing.T) {
	for _, tc := range []struct {
		name      string
		err       error
		wantError string
	}{
		{name: "success"},
		{name: "not found", err: errPromotionTaskNotFound},
		{name: "error", err: errPromotionTaskBoom, wantError: "Failed to delete promotion task"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := promotionTaskSchema(t)
			prior := promotionTaskState(t, s, promotionTaskModel())
			resp := &fwresource.DeleteResponse{State: prior}

			(&PromotionTaskResource{client: &fakePromotionTaskClient{deleteErr: tc.err}}).Delete(context.Background(), fwresource.DeleteRequest{State: prior}, resp)

			if tc.wantError != "" {
				assertErrorSummary(t, resp.Diagnostics, tc.wantError)
				return
			}
			if resp.Diagnostics.HasError() {
				t.Errorf("unexpected diagnostics: %v", resp.Diagnostics)
			}
		})
	}
}

func TestPromotionTaskResourceImportState(t *testing.T) {
	task := &client.PromotionTask{Metadata: client.StageMetadata{Name: "checkout", Namespace: "demo"}, Spec: json.RawMessage(`{"steps":[{"uses":"git-clone"}]}`)}
	for _, tc := range []struct {
		name      string
		id        string
		client    *fakePromotionTaskClient
		wantError string
	}{
		{name: "success", id: "demo/checkout", client: &fakePromotionTaskClient{task: task}},
		{name: "invalid id", id: "checkout", client: &fakePromotionTaskClient{}, wantError: "Invalid promotion task import ID"},
		{name: "not found", id: "demo/checkout", client: &fakePromotionTaskClient{getErr: errPromotionTaskNotFound}, wantError: "PromotionTask not found"},
		{name: "terminating", id: "demo/checkout", client: &fakePromotionTaskClient{}, wantError: "PromotionTask not found"},
		{name: "error", id: "demo/checkout", client: &fakePromotionTaskClient{getErr: errPromotionTaskBoom}, wantError: "Failed to read promotion task"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := promotionTaskSchema(t)
			resp := &fwresource.ImportStateResponse{State: promotionTaskState(t, s, nil)}

			(&PromotionTaskResource{client: tc.client}).ImportState(context.Background(), fwresource.ImportStateRequest{ID: tc.id}, resp)

			if tc.wantError != "" {
				assertErrorSummary(t, resp.Diagnostics, tc.wantError)
				return
			}
			if resp.Diagnostics.HasError() {
				t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
			}
			var got PromotionTaskResourceModel
			if diags := resp.State.Get(context.Background(), &got); diags.HasError() {
				t.Fatalf("reading imported state: %v", diags)
			}
			if got.ID.ValueString() != "demo/checkout" || got.Spec.ValueString() != `{"steps":[{"uses":"git-clone"}]}` {
				t.Errorf("unexpected imported state: %+v", got)
			}
		})
	}
}

func TestComparablePromotionTaskSpecNormalization(t *testing.T) {
	if _, err := comparablePromotionTaskSpec(`not json`); err == nil {
		t.Error("expected an error for invalid JSON")
	}

	for _, tc := range []struct {
		name          string
		planned, read string
	}{
		{
			name:    "null retry timeout",
			planned: `{"steps":[{"uses":"runner","retry":{"timeout":null,"errorThreshold":0}}]}`,
			read:    `{"steps":[{"uses":"runner","retry":{}}]}`,
		},
		{
			name:    "empty variable value",
			planned: `{"vars":[{"name":"branch","value":""}],"steps":[{"uses":"runner","vars":[{"name":"dir","value":null}]}]}`,
			read:    `{"vars":[{"name":"branch"}],"steps":[{"uses":"runner","vars":[{"name":"dir"}]}]}`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			planned, err := comparablePromotionTaskSpec(tc.planned)
			assertNoError(t, err)
			read, err := comparablePromotionTaskSpec(tc.read)
			assertNoError(t, err)
			plannedJSON, _ := json.Marshal(planned)
			readJSON, _ := json.Marshal(read)
			if !bytes.Equal(plannedJSON, readJSON) {
				t.Errorf("planned %s and read %s should compare equal", plannedJSON, readJSON)
			}
		})
	}
}
