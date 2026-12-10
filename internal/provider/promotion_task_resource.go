package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/joelfernandes23/terraform-provider-kargo/internal/client"
)

type PromotionTaskResource struct{ client client.KargoClient }
type PromotionTaskResourceModel struct {
	Project types.String         `tfsdk:"project"`
	Name    types.String         `tfsdk:"name"`
	ID      types.String         `tfsdk:"id"`
	Spec    jsontypes.Normalized `tfsdk:"spec"`
}

func NewPromotionTaskResource() resource.Resource { return &PromotionTaskResource{} }

func (r *PromotionTaskResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_promotion_task"
}

func (r *PromotionTaskResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	replace := []planmodifier.String{stringplanmodifier.RequiresReplace()}
	resp.Schema = schema.Schema{Description: "Provides a Kargo PromotionTask resource.", Attributes: map[string]schema.Attribute{
		"project": schema.StringAttribute{Required: true, Description: "Project containing the task. Changing the project replaces the task.", PlanModifiers: replace, Validators: rfc1123NameValidators()},
		"name":    schema.StringAttribute{Required: true, Description: "Name of the task. Changing the name replaces the task.", PlanModifiers: replace, Validators: rfc1123NameValidators()},
		"id":      schema.StringAttribute{Computed: true, Description: "Task identifier in `project/name` format.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"spec":    schema.StringAttribute{Required: true, CustomType: jsontypes.NormalizedType{}, Description: "PromotionTask specification as a JSON object. The required `steps` array contains one or more runner steps in execution order. The optional `vars` array declares task variables."},
	}}
}

func flattenPromotionTask(project string, task *client.PromotionTask) PromotionTaskResourceModel {
	return PromotionTaskResourceModel{Project: types.StringValue(project), Name: types.StringValue(task.Metadata.Name), ID: types.StringValue(stageID(project, task.Metadata.Name)), Spec: jsontypes.NewNormalizedValue(string(task.Spec))}
}

// Compare optional fields and retry durations as Kargo renders them.
// Runner config is arbitrary JSON.
func comparablePromotionTaskSpec(raw string) (map[string]any, error) {
	var spec map[string]any
	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(&spec); err != nil {
		return nil, err
	}
	normalizeTaskVars(spec)
	steps, _ := spec["steps"].([]any)
	for _, item := range steps {
		step, _ := item.(map[string]any)
		for _, key := range []string{"uses", "as", "if"} {
			if step[key] == nil || step[key] == "" {
				delete(step, key)
			}
		}
		if step["continueOnError"] == nil || step["continueOnError"] == false {
			delete(step, "continueOnError")
		}
		for _, key := range []string{"config", "task", "retry"} {
			if step[key] == nil {
				delete(step, key)
			}
		}
		if retry, ok := step["retry"].(map[string]any); ok {
			if retry["timeout"] == nil {
				delete(retry, "timeout")
			} else if timeout, ok := retry["timeout"].(string); ok {
				if duration, err := time.ParseDuration(timeout); err == nil {
					retry["timeout"] = duration.String()
				}
			}
			if retry["errorThreshold"] == nil || retry["errorThreshold"] == json.Number("0") {
				delete(retry, "errorThreshold")
			}
		}
		normalizeTaskVars(step)
	}
	return spec, nil
}

func normalizeTaskVars(obj map[string]any) {
	vars, ok := obj["vars"].([]any)
	if obj["vars"] == nil || (ok && len(vars) == 0) {
		delete(obj, "vars")
		return
	}
	for _, item := range vars {
		variable, _ := item.(map[string]any)
		if variable["value"] == nil || variable["value"] == "" {
			delete(variable, "value")
		}
	}
}

func (r *PromotionTaskResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, ok := req.ProviderData.(client.KargoClient)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected client.KargoClient, got: %T", req.ProviderData),
		)
		return
	}
	r.client = c
}

func (r *PromotionTaskResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data PromotionTaskResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.CreatePromotionTask(ctx, data.Project.ValueString(), data.Name.ValueString(), json.RawMessage(data.Spec.ValueString()))
	if err != nil {
		resp.Diagnostics.AddError("Failed to create promotion task", err.Error())
		return
	}
	data.ID = types.StringValue(stageID(data.Project.ValueString(), data.Name.ValueString()))
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *PromotionTaskResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data PromotionTaskResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	task, err := r.client.GetPromotionTask(ctx, data.Project.ValueString(), data.Name.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to read promotion task", err.Error())
		return
	}

	if task == nil {
		// The task is terminating (deletionTimestamp set) — treat as deleted.
		resp.State.RemoveResource(ctx)
		return
	}

	newData := flattenPromotionTask(data.Project.ValueString(), task)
	prior, priorErr := comparablePromotionTaskSpec(data.Spec.ValueString())
	current, currentErr := comparablePromotionTaskSpec(newData.Spec.ValueString())
	if priorErr == nil && currentErr == nil && reflect.DeepEqual(prior, current) {
		newData.Spec = data.Spec
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &newData)...)
}

func (r *PromotionTaskResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data PromotionTaskResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.UpdatePromotionTask(ctx, data.Project.ValueString(), data.Name.ValueString(), json.RawMessage(data.Spec.ValueString()))
	if err != nil {
		resp.Diagnostics.AddError("Failed to update promotion task", err.Error())
		return
	}
	data.ID = types.StringValue(stageID(data.Project.ValueString(), data.Name.ValueString()))
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *PromotionTaskResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data PromotionTaskResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.DeletePromotionTask(ctx, data.Project.ValueString(), data.Name.ValueString()); err != nil {

		if client.IsNotFound(err) {
			return
		}
		resp.Diagnostics.AddError("Failed to delete promotion task", err.Error())
	}
}

func (r *PromotionTaskResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	project, name, err := parseStageID(req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Invalid promotion task import ID", err.Error())
		return
	}

	task, err := r.client.GetPromotionTask(ctx, project, name)
	if err != nil {
		if client.IsNotFound(err) {
			resp.Diagnostics.AddError("PromotionTask not found", fmt.Sprintf("PromotionTask %q does not exist.", req.ID))
			return
		}
		resp.Diagnostics.AddError("Failed to read promotion task", err.Error())
		return
	}
	if task == nil {
		resp.Diagnostics.AddError("PromotionTask not found", fmt.Sprintf("PromotionTask %q does not exist.", req.ID))
		return
	}

	data := flattenPromotionTask(project, task)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
