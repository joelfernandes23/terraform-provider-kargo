package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path"
	"reflect"
	"regexp"
	"sync"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/joelfernandes23/terraform-provider-kargo/internal/client"
	"github.com/joelfernandes23/terraform-provider-kargo/internal/testfixture"
)

func TestAccPromotionTaskLifecycle(t *testing.T) {
	var mu sync.Mutex
	var stored []byte
	srv := testfixture.Server(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch path.Base(r.URL.Path) {
		case "AdminLogin":
			_, _ = fmt.Fprint(w, `{"idToken":"test"}`)
		case "GetPromotionTask":
			var req map[string]string
			assertNoError(t, json.NewDecoder(r.Body).Decode(&req))
			if req["format"] != "RAW_FORMAT_JSON" || req["name"] != "checkout" || req["project"] != "demo" {
				t.Errorf("unexpected lookup %v", req)
			}
			if stored == nil {
				w.WriteHeader(http.StatusNotFound)
				_, _ = fmt.Fprint(w, `{"code":"not_found"}`)
				return
			}
			assertNoError(t, json.NewEncoder(w).Encode(map[string][]byte{"raw": stored}))
		case "CreateResource", "UpdateResource", "DeleteResource":
			var req map[string][]byte
			assertNoError(t, json.NewDecoder(r.Body).Decode(&req))
			var task client.PromotionTask
			assertNoError(t, json.Unmarshal(req["manifest"], &task))
			if task.Kind != "PromotionTask" || task.Metadata.Namespace != "demo" || task.Metadata.Name != "checkout" {
				t.Errorf("unexpected manifest %s", req["manifest"])
			}
			// Emulate omission of optional task and step fields on read.
			stored = bytes.ReplaceAll(req["manifest"], []byte(`"as":null,`), nil)
			stored = bytes.ReplaceAll(stored, []byte(`,"vars":[]`), nil)
			stored = bytes.ReplaceAll(stored, []byte(`"retry":{"timeout":"5m"}`), []byte(`"retry":{"timeout":"5m0s"}`))
			if path.Base(r.URL.Path) == "DeleteResource" {
				stored = nil
			}
			_, _ = fmt.Fprint(w, `{"results":[{}]}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	config := func(spec string) string {
		return testStageProviderConfig(srv.URL) + fmt.Sprintf(`
resource "kargo_promotion_task" "test" {
 project="demo"
 name="checkout"
 spec=jsonencode(%s)
}
`, spec)
	}
	withOmissions := config(`{steps=[{uses="git-push",as=null,retry={timeout="5m"}}],vars=[]}`)
	const addr = "kargo_promotion_task.test"
	resource.Test(t, resource.TestCase{ProtoV6ProviderFactories: testAccProtoV6ProviderFactories(), Steps: []resource.TestStep{
		{Config: config(`{steps=[{uses="git-clone"}]}`), Check: resource.TestCheckResourceAttr(addr, "id", "demo/checkout")},
		{ResourceName: addr, ImportState: true, ImportStateVerify: true},
		{Config: config(`{steps=[{uses="git-push"}]}`), Check: resource.TestCheckResourceAttr(addr, "spec", `{"steps":[{"uses":"git-push"}]}`)},
		{Config: withOmissions},
		{Config: withOmissions, PlanOnly: true},
		{Config: withOmissions, PlanOnly: true, ExpectNonEmptyPlan: true, PreConfig: func() {
			mu.Lock()
			defer mu.Unlock()
			stored = bytes.ReplaceAll(stored, []byte("git-push"), []byte("git-clone"))
		}},
	}})
	mu.Lock()
	defer mu.Unlock()
	if stored != nil {
		t.Error("task still present after destroy")
	}
}

func TestAccStageTaskReference(t *testing.T) {
	srv := testStageServer(t)
	defer srv.Close()
	config := testStageProviderConfig(srv.URL) + `
resource "kargo_stage" "test" {
 project="demo"
 name="staging"
 requested_freight {
  origin { name="images" }
  sources { direct=true }
 }
 promotion_template {
  step {
   task_ref { name="checkout" }
  }
 }
}
`
	resource.Test(t, resource.TestCase{ProtoV6ProviderFactories: testAccProtoV6ProviderFactories(), Steps: []resource.TestStep{
		{Config: config, Check: resource.TestCheckResourceAttr("kargo_stage.test", "promotion_template.step.0.task_ref.name", "checkout")},
		{Config: config, PlanOnly: true},
	}})
}

// The version matrix runs this against its disposable Kind cluster.
func TestAccPromotionTaskLive(t *testing.T) {
	if os.Getenv("KARGO_LIVE_TESTS") != "1" {
		t.Skip("requires a disposable Kargo cluster")
	}
	project := fmt.Sprintf("tf-task-%d", time.Now().UnixNano())
	config := func(taskFields, stepFields string) string {
		return fmt.Sprintf(`
provider "kargo" {}
resource "kargo_project" "test" {
 name=%q
}
resource "kargo_project_config" "test" {
 project=kargo_project.test.name
 promotion_policy {
  stage_selector { name="staging" }
  auto_promotion_enabled=false
 }
}
resource "kargo_warehouse" "test" {
 project=kargo_project.test.name
 name="images"
 subscription {
  git { repo_url="https://github.com/akuity/kargo.git" }
 }
}
data "kargo_warehouse" "test" {
 project=kargo_project.test.name
 name=kargo_warehouse.test.name
}
resource "kargo_promotion_task" "test" {
 project=kargo_project.test.name
 name="checkout"
 spec=jsonencode({%s steps=[{uses="git-clone", %s config={
 repoURL="https://github.com/example/app.git", checkout=[{branch="main", path="./src"}]
 }}]})
}
resource "kargo_stage" "test" {
 project=kargo_project.test.name
 name="staging"
 requested_freight {
  origin { name=kargo_warehouse.test.name }
  sources { direct=true }
 }
 promotion_template {
  step {
   task_ref { name=kargo_promotion_task.test.name }
   vars {
    name="branch"
    value="main"
   }
  }
 }
}
`, project, taskFields, stepFields)
	}
	withOmissions := config("vars=[],", `as=null,retry={timeout="5m"},`)
	var appliedSpec string
	const task = "kargo_promotion_task.test"
	resource.Test(t, resource.TestCase{ProtoV6ProviderFactories: testAccProtoV6ProviderFactories(), Steps: []resource.TestStep{
		{Config: config("", `as="clone",`), Check: resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttr("kargo_stage.test", "promotion_template.step.0.task_ref.name", "checkout"),
			resource.TestCheckResourceAttr("kargo_stage.test", "promotion_template.step.0.vars.0.value", "main"),
			resource.TestCheckResourceAttrWith(task, "spec", func(value string) error { appliedSpec = value; return nil }),
		)},
		{ResourceName: task, ImportState: true, ImportStateVerify: true, ImportStateVerifyIgnore: []string{"spec"},
			ImportStateCheck: func(states []*terraform.InstanceState) error {
				if len(states) != 1 {
					return fmt.Errorf("expected one imported task, got %d", len(states))
				}
				equal, diags := jsontypes.NewNormalizedValue(appliedSpec).StringSemanticEquals(context.Background(), jsontypes.NewNormalizedValue(states[0].Attributes["spec"]))
				if !equal || diags.HasError() {
					return fmt.Errorf("imported task specification differs from applied specification")
				}
				return nil
			}},
		{Config: withOmissions},
		{Config: withOmissions, PlanOnly: true},
	}})
}

func TestPromotionTaskRunnerConfigDrift(t *testing.T) {
	// These values are opaque runner inputs, even when their keys match task fields.
	for _, config := range []string{`{"as":null}`, `{"vars":[]}`, `{"continueOnError":false}`, `{"value":9007199254740993}`} {
		prior, err := comparablePromotionTaskSpec(`{"steps":[{"uses":"runner","config":` + config + `}]}`)
		assertNoError(t, err)
		for _, other := range []string{`{}`, `{"value":9007199254740992}`} {
			current, err := comparablePromotionTaskSpec(`{"steps":[{"uses":"runner","config":` + other + `}]}`)
			assertNoError(t, err)
			if reflect.DeepEqual(prior, current) {
				t.Errorf("runner configurations %s and %s compared equal", config, other)
			}
		}
	}
}

func TestPromotionTaskRetryTimeout(t *testing.T) {
	spec := func(timeout string) map[string]any {
		t.Helper()
		result, err := comparablePromotionTaskSpec(fmt.Sprintf(`{"steps":[{"uses":"runner","retry":{"timeout":%q}}]}`, timeout))
		assertNoError(t, err)
		return result
	}
	planned := spec("5m")
	for _, tc := range []struct {
		timeout string
		equal   bool
	}{{"5m0s", true}, {"6m0s", false}, {"invalid", false}} {
		if reflect.DeepEqual(planned, spec(tc.timeout)) != tc.equal {
			t.Errorf("unexpected comparison of 5m and %q", tc.timeout)
		}
	}
}

func TestAccPromotionTaskResource_invalidNameAtPlan(t *testing.T) {
	srv := testStageServer(t)
	defer srv.Close()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories(),
		Steps: []resource.TestStep{{
			Config: testStageProviderConfig(srv.URL) + `
resource "kargo_promotion_task" "test" {
  project = "demo"
  name    = "Checkout_Task"
  spec    = jsonencode({ steps = [{ uses = "git-clone" }] })
}
`,
			PlanOnly:           true,
			ExpectNonEmptyPlan: true,
			ExpectError:        regexp.MustCompile(`RFC 1123`),
		}},
	})
}
