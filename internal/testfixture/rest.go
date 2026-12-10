// Package testfixture serves historical Kargo response fixtures through REST routes.
package testfixture

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"

	"gopkg.in/yaml.v3"
)

// Server adapts the existing operation-oriented fixtures to the REST API.
// Routes, verbs, request bodies and response envelopes follow the server contract.
func Server(handler http.Handler) *httptest.Server {
	mux := http.NewServeMux()
	routes := map[string]string{
		"POST /v1beta1/login":                       "AdminLogin",
		"POST /v1beta1/resources":                   "CreateResource",
		"PUT /v1beta1/resources":                    "UpdateResource",
		"DELETE /v1beta1/resources":                 "DeleteResource",
		"GET /v1beta1/projects/{project}":           "GetProject",
		"DELETE /v1beta1/projects/{project}":        "DeleteProject",
		"GET /v1beta1/projects/{project}/config":    "GetProjectConfig",
		"DELETE /v1beta1/projects/{project}/config": "DeleteProjectConfig",
		"GET /v1beta1/projects/{project}/freight":   "QueryFreight",
	}
	for kind, segment := range map[string]string{"Warehouse": "warehouses", "Stage": "stages", "PromotionTask": "promotion-tasks"} {
		p := "/v1beta1/projects/{project}/" + segment + "/{name}"
		routes["GET "+p] = "Get" + kind
		if kind != "PromotionTask" {
			routes["DELETE "+p] = "Delete" + kind
		}
	}
	for route, op := range routes {
		mux.HandleFunc(route, func(w http.ResponseWriter, r *http.Request) {
			fields := map[string]any{}
			if project := r.PathValue("project"); project != "" {
				fields["project"] = project
			}
			if name := r.PathValue("name"); name != "" {
				fields["name"] = name
			}
			var manifest []byte
			switch op {
			case "GetProject", "DeleteProject":
				fields["name"] = fields["project"]
				delete(fields, "project")
			case "QueryFreight":
				fields["origins"] = r.URL.Query()["origins"]
			case "GetProjectConfig", "GetPromotionTask", "GetStage":
				fields["format"] = "RAW_FORMAT_JSON"
			case "CreateResource", "UpdateResource", "DeleteResource":
				b, err := io.ReadAll(r.Body)
				if err != nil {
					http.Error(w, err.Error(), 400)
					return
				}
				manifest = b
				fields["manifest"] = base64.StdEncoding.EncodeToString(b)
			}
			code, raw := call(handler, r.Header, op, fields)
			if code/100 == 2 && (op == "CreateResource" || op == "UpdateResource") {
				raw = storedObjectResult(handler, r.Header, manifest, raw)
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(code)
			_, _ = w.Write(raw)
		})
	}
	return httptest.NewServer(mux)
}

// call sends one operation to a fixture and converts its response to REST.
func call(handler http.Handler, header http.Header, op string, fields map[string]any) (code int, raw []byte) {
	b, _ := json.Marshal(fields)
	fixture := httptest.NewRequest(http.MethodPost, "/akuity.io.kargo.service.v1alpha1.KargoService/"+op, bytes.NewReader(b))
	fixture.Header = header.Clone()
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, fixture)
	code, raw = rec.Code, rec.Body.Bytes()
	if code/100 == 2 {
		var obj map[string]json.RawMessage
		if json.Unmarshal(raw, &obj) == nil {
			switch op {
			case "GetProject":
				raw = obj["project"]
			case "GetWarehouse":
				raw = obj["warehouse"]
			case "GetStage", "GetProjectConfig", "GetPromotionTask":
				var manifest []byte
				_ = json.Unmarshal(obj["raw"], &manifest)
				raw = manifest
			case "QueryFreight":
				var groups map[string]map[string]json.RawMessage
				if json.Unmarshal(obj["groups"], &groups) == nil {
					for _, g := range groups {
						g["items"] = g["freight"]
						delete(g, "freight")
					}
					obj["groups"], _ = json.Marshal(groups)
					raw, _ = json.Marshal(obj)
				}
			}
		}
	}
	return code, raw
}

// storedObjectResult replaces an encoded manifest in a write result with the
// object the fixture serves for the written resource. Kargo's REST API returns
// the stored object, while the historical fixtures return encoded bytes and
// serve the object on a later read.
func storedObjectResult(handler http.Handler, header http.Header, manifest, raw []byte) []byte {
	var resp struct {
		Results []map[string]json.RawMessage `json:"results"`
	}
	if json.Unmarshal(raw, &resp) != nil || len(resp.Results) == 0 {
		return raw
	}
	result := resp.Results[0]
	field := ""
	for _, name := range []string{"createdResourceManifest", "updatedResourceManifest"} {
		if v, ok := result[name]; ok && len(v) > 0 && v[0] == '"' {
			field = name
		}
	}
	if field == "" {
		return raw
	}
	var obj struct {
		Kind     string `yaml:"kind"`
		Metadata struct {
			Name      string `yaml:"name"`
			Namespace string `yaml:"namespace"`
		} `yaml:"metadata"`
	}
	if yaml.Unmarshal(manifest, &obj) != nil {
		return raw
	}
	fields := map[string]any{"project": obj.Metadata.Namespace, "name": obj.Metadata.Name}
	switch obj.Kind {
	case "Project":
		fields = map[string]any{"name": obj.Metadata.Name}
	case "ProjectConfig":
		fields = map[string]any{"project": obj.Metadata.Namespace, "format": "RAW_FORMAT_JSON"}
	case "Stage", "PromotionTask":
		fields["format"] = "RAW_FORMAT_JSON"
	}
	code, stored := call(handler, header, "Get"+obj.Kind, fields)
	if code/100 != 2 {
		return raw
	}
	result[field] = stored
	out, err := json.Marshal(resp)
	if err != nil {
		return raw
	}
	return out
}
