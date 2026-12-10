package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

// identifierAttributes are top-level arguments that name a Kubernetes object.
// Every resource and data source that accepts them must validate them as
// RFC 1123 names so invalid values fail at plan instead of at apply.
var identifierAttributes = []string{"project", "name"}

type stringValidated interface {
	IsRequired() bool
	IsOptional() bool
	StringValidators() []validator.String
}

func TestSchemaIdentifiersUseRFC1123Validators(t *testing.T) {
	ctx := context.Background()
	p := &KargoProvider{}
	checked := 0

	var meta resource.MetadataResponse
	for _, newResource := range p.Resources(ctx) {
		r := newResource()
		r.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "kargo"}, &meta)
		var resp resource.SchemaResponse
		r.Schema(ctx, resource.SchemaRequest{}, &resp)
		for _, name := range identifierAttributes {
			if attr, ok := resp.Schema.Attributes[name]; ok {
				checked += checkRFC1123(ctx, t, meta.TypeName+"."+name, attr)
			}
		}
	}

	var dsMeta datasource.MetadataResponse
	for _, newDataSource := range p.DataSources(ctx) {
		d := newDataSource()
		d.Metadata(ctx, datasource.MetadataRequest{ProviderTypeName: "kargo"}, &dsMeta)
		var resp datasource.SchemaResponse
		d.Schema(ctx, datasource.SchemaRequest{}, &resp)
		for _, name := range identifierAttributes {
			if attr, ok := resp.Schema.Attributes[name]; ok {
				checked += checkRFC1123(ctx, t, "data."+dsMeta.TypeName+"."+name, attr)
			}
		}
	}
	if checked == 0 {
		t.Fatal("no identifier attributes were checked; the schema inspection is broken")
	}
}

func checkRFC1123(ctx context.Context, t *testing.T, label string, attr any) int {
	t.Helper()
	a, ok := attr.(stringValidated)
	if !ok || (!a.IsRequired() && !a.IsOptional()) {
		return 0 // not a configurable string argument
	}
	have := map[string]bool{}
	for _, v := range a.StringValidators() {
		have[v.Description(ctx)] = true
	}
	for _, want := range rfc1123NameValidators() {
		if !have[want.Description(ctx)] {
			t.Errorf("%s: missing validator %q; add Validators: rfc1123NameValidators()", label, want.Description(ctx))
		}
	}
	return 1
}
