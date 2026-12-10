package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithValidateConfig = &StageResource{}

// ValidateConfig rejects promotion steps that set both or neither of uses and
// task_ref, or that set config together with task_ref. Unknown values are
// skipped so that configurations using variables or dynamic blocks validate.
func (r *StageResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var template types.Object
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("promotion_template"), &template)...)
	if resp.Diagnostics.HasError() || template.IsNull() || template.IsUnknown() {
		return
	}

	steps, ok := template.Attributes()["step"].(types.List)
	if !ok || steps.IsNull() || steps.IsUnknown() {
		return
	}

	for i, element := range steps.Elements() {
		step, ok := element.(types.Object)
		if !ok || step.IsNull() || step.IsUnknown() {
			continue
		}
		attrs := step.Attributes()
		uses, taskRef, config := attrs["uses"], attrs["task_ref"], attrs["config"]
		if isUnknown(uses) || isUnknown(taskRef) {
			continue
		}

		stepPath := path.Root("promotion_template").AtName("step").AtListIndex(i)
		hasUses := !isNull(uses)
		hasTaskRef := !isNull(taskRef)
		if hasUses == hasTaskRef {
			resp.Diagnostics.AddAttributeError(stepPath, "Invalid promotion step",
				"Specify exactly one of uses or task_ref.")
			continue
		}
		if !hasTaskRef {
			continue
		}
		if !isNull(config) && !isUnknown(config) {
			resp.Diagnostics.AddAttributeError(stepPath.AtName("config"), "Invalid promotion step",
				"config cannot be set when task_ref is specified.")
		}
		// name is Optional in the schema because a Required attribute inside
		// an absent single nested block is reported as missing.
		if ref, ok := taskRef.(types.Object); ok {
			if name := ref.Attributes()["name"]; isNull(name) {
				resp.Diagnostics.AddAttributeError(stepPath.AtName("task_ref").AtName("name"), "Missing task name",
					"task_ref requires a name.")
			}
		}
	}
}

func isNull(value attr.Value) bool { return value == nil || value.IsNull() }

func isUnknown(value attr.Value) bool { return value != nil && value.IsUnknown() }
