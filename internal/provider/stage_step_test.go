package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/joelfernandes23/terraform-provider-kargo/internal/client"
)

func testStageStepConfig(url, step string) string {
	return testStageProviderConfig(url) + fmt.Sprintf(`
resource "kargo_stage" "test" {
  project = "demo"
  name    = "staging"

  requested_freight {
    origin { name = "images" }
    sources { direct = true }
  }

  promotion_template {
    step {
%s
    }
  }
}
`, step)
}

func TestAccStageResource_stepValidationAtPlan(t *testing.T) {
	srv := testStageServer(t)
	defer srv.Close()

	cases := map[string]struct {
		step string
		err  string
	}{
		"uses and task_ref": {
			step: `uses = "git-clone"
      task_ref { name = "checkout" }`,
			err: `Specify exactly one of uses or task_ref`,
		},
		"neither uses nor task_ref": {
			step: `as = "clone"`,
			err:  `Specify exactly one of uses or task_ref`,
		},
		"task_ref with config": {
			step: `task_ref { name = "checkout" }
      config = jsonencode({ repoURL = "https://example.com/app.git" })`,
			err: `config cannot be set when task_ref is specified`,
		},
		"task_ref without name": {
			step: `task_ref {}`,
			err:  `task_ref requires a name`,
		},
	}

	t.Run("unknown task name", func(t *testing.T) {
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: testAccProtoV6ProviderFactories(),
			Steps: []resource.TestStep{{
				Config: `
resource "terraform_data" "task" {
  input = "checkout"
}
` + testStageStepConfig(srv.URL, `task_ref { name = terraform_data.task.output }`),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			}},
		})
	})

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories(),
				Steps: []resource.TestStep{{
					Config:             testStageStepConfig(srv.URL, tc.step),
					PlanOnly:           true,
					ExpectNonEmptyPlan: true,
					ExpectError:        regexp.MustCompile(tc.err),
				}},
			})
		})
	}
}

func TestExpandStageSpecMapsStepVars(t *testing.T) {
	spec, err := expandStageSpec(context.Background(), &StageResourceModel{
		RequestedFreight: []StageRequestedFreightModel{{
			Origin:  &StageFreightOriginModel{Kind: types.StringNull(), Name: types.StringValue("app")},
			Sources: &StageFreightSourcesModel{Direct: types.BoolValue(true)},
		}},
		PromotionTemplate: &StagePromotionTemplateModel{Step: []StageStepModel{{
			TaskRef: &TaskReferenceModel{Name: types.StringValue("checkout"), Kind: types.StringNull()},
			Uses:    types.StringNull(),
			As:      types.StringNull(),
			Config:  jsontypes.NewNormalizedNull(),
			Vars: []StageStepVarModel{
				{Name: types.StringValue("repoURL"), Value: types.StringValue("https://example.com/app.git")},
				{Name: types.StringValue("branch"), Value: types.StringValue("${{ vars.env }}")},
			},
		}}},
	})
	assertNoError(t, err)

	want := []client.ExpressionVariable{
		{Name: "repoURL", Value: "https://example.com/app.git"},
		{Name: "branch", Value: "${{ vars.env }}"},
	}
	if got := spec.PromotionTemplate.Spec.Steps[0].Vars; !reflect.DeepEqual(got, want) {
		t.Errorf("expected vars %v, got %v", want, got)
	}
	manifest, err := json.Marshal(spec.PromotionTemplate.Spec.Steps[0])
	assertNoError(t, err)
	assertEqual(t, `{"task":{"name":"checkout"},"vars":[{"name":"repoURL","value":"https://example.com/app.git"},{"name":"branch","value":"${{ vars.env }}"}]}`, string(manifest))
}

func TestFlattenStageDataSourceStepVars(t *testing.T) {
	model := flattenStageDataSource(context.Background(), "demo", &client.Stage{
		Metadata: client.StageMetadata{Name: "staging", Namespace: "demo"},
		Spec: client.StageSpec{PromotionTemplate: &client.PromotionTemplate{Spec: client.PromotionTemplateSpec{
			Steps: []client.PromotionStep{{
				Task: &client.TaskReference{Name: "checkout"},
				Vars: []client.ExpressionVariable{{Name: "repoURL", Value: "https://example.com/app.git"}},
			}},
		}}},
	})
	vars := model.PromotionTemplate.Step[0].Vars
	if len(vars) != 1 {
		t.Fatalf("expected one var, got %d", len(vars))
	}
	assertEqual(t, "repoURL", vars[0].Name.ValueString())
	assertEqual(t, "https://example.com/app.git", vars[0].Value.ValueString())
}

func TestAccStageResource_taskRefVars(t *testing.T) {
	srv := testStageServer(t)
	defer srv.Close()

	config := testStageStepConfig(srv.URL, `task_ref { name = "checkout" }
      vars {
        name  = "repoURL"
        value = "https://example.com/app.git"
      }
      vars {
        name  = "branch"
        value = "main"
      }`)
	const addr = "kargo_stage.test"
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{Config: config, Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr(addr, "promotion_template.step.0.vars.#", "2"),
				resource.TestCheckResourceAttr(addr, "promotion_template.step.0.vars.0.name", "repoURL"),
				resource.TestCheckResourceAttr(addr, "promotion_template.step.0.vars.1.value", "main"),
			)},
			{Config: config, PlanOnly: true},
		},
	})
}
