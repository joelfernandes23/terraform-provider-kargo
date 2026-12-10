package provider

import (
	"encoding/json"
	"testing"

	"github.com/joelfernandes23/terraform-provider-kargo/internal/client"
)

// Kargo returns empty labelSelector and indexSelector objects for every
// target. They must not appear in generic_actions.
func TestFlattenWebhookReceiverOmitsEmptySelectors(t *testing.T) {
	var receiver client.WebhookReceiverConfig
	assertNoError(t, json.Unmarshal([]byte(`{"name":"generic","generic":{"secretRef":{"name":"secret"},"actions":[{"action":"Refresh","targetSelectionCriteria":[
		{"kind":"Warehouse","name":"app","labelSelector":{},"indexSelector":{"matchIndices":null}},
		{"kind":"Warehouse","labelSelector":{"matchLabels":{"tier":"one"}},"indexSelector":{"matchIndices":[{"key":"k","operator":"Equals","value":"v"}]}}
	]}]}}`), &receiver))

	got := flattenWebhookReceiver(receiver).GenericActions.ValueString()

	want := `[{"action":"Refresh","targetSelectionCriteria":[{"kind":"Warehouse","name":"app"},{"kind":"Warehouse","labelSelector":{"matchLabels":{"tier":"one"}},"indexSelector":{"matchIndices":[{"key":"k","operator":"Equals","value":"v"}]}}]}]`
	if got != want {
		t.Errorf("generic_actions =\n%s\nwant\n%s", got, want)
	}
}
