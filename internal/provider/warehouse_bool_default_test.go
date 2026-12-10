package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/joelfernandes23/terraform-provider-kargo/internal/client"
)

// Kargo omits false values of non-pointer boolean fields when it returns a
// Warehouse. An absent value must read as the schema default, not null.
func TestFlattenWarehouseAbsentBooleansUseSchemaDefaults(t *testing.T) {
	warehouse := &client.Warehouse{
		Metadata: client.WarehouseMetadata{Name: "app"},
		Spec: client.WarehouseSpec{Subscriptions: []client.WarehouseSubscription{
			{Image: &client.ImageSubscription{RepoURL: "ghcr.io/example/app"}},
			{Git: &client.GitSubscription{RepoURL: "https://example.com/repo.git"}},
			{Chart: &client.ChartSubscription{RepoURL: "oci://registry.example/chart"}},
		}},
	}

	data := flattenWarehouse("demo", warehouse, nil)

	image, git, chart := data.Subscription[0].Image, data.Subscription[1].Git, data.Subscription[2].Chart
	for name, tc := range map[string]struct {
		got, want types.Bool
	}{
		"image.cache_by_tag":             {image.CacheByTag, types.BoolValue(false)},
		"image.insecure_skip_tls_verify": {image.InsecureSkipTLSVerify, types.BoolValue(false)},
		"image.strict_semvers":           {image.StrictSemvers, types.BoolValue(true)},
		"git.blobless":                   {git.Blobless, types.BoolValue(false)},
		"git.insecure_skip_tls_verify":   {git.InsecureSkipTLSVerify, types.BoolValue(false)},
		"git.strict_semvers":             {git.StrictSemvers, types.BoolValue(true)},
		"chart.insecure_skip_tls_verify": {chart.InsecureSkipTLSVerify, types.BoolValue(false)},
	} {
		if !tc.got.Equal(tc.want) {
			t.Errorf("%s = %s, want %s", name, tc.got, tc.want)
		}
	}
}
