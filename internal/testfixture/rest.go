// Package testfixture serves historical Kargo response fixtures through REST routes.
package testfixture

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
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
				fields["manifest"] = base64.StdEncoding.EncodeToString(b)
			}
			b, _ := json.Marshal(fields)
			fixture := httptest.NewRequest(http.MethodPost, "/akuity.io.kargo.service.v1alpha1.KargoService/"+op, bytes.NewReader(b))
			fixture.Header = r.Header.Clone()
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, fixture)
			raw := rec.Body.Bytes()
			if rec.Code/100 == 2 {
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
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(rec.Code)
			_, _ = w.Write(raw)
		})
	}
	return httptest.NewServer(mux)
}
