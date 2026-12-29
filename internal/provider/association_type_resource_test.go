package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/thijssimonis/terraform-provider-akeneo/internal/akeneox"
)

func TestAssociationTypeResourceDelete(t *testing.T) {
	t.Parallel()
	assertDeleteUnsupported(t, &AssociationTypeResource{}, "akeneo_association_type", "This resource does not support deletes. The Akeneo API does not support deletes for association types.")
}

func TestAssociationTypeResource(t *testing.T) {
	t.Parallel()

	const example = `{
	  "code": "X_SELL",
	  "labels": {
	    "en_US": "Cross sell",
	    "fr_FR": "Vente croisée"
	  },
	  "is_quantified": false,
	  "is_two_way": false
	}`

	api := unmarshalExample[akeneox.AssociationType](t, example)
	var data AssociationTypeResourceModel
	var diags diag.Diagnostics
	(&AssociationTypeResource{}).mapToTfObject(&diags, &data, &api)
	requireNoDiags(t, diags)
	if data.Code.ValueString() != "X_SELL" || data.IsQuantified.ValueBool() || data.IsTwoWay.ValueBool() {
		t.Fatalf("association = %s quantified=%v two_way=%v", data.Code.ValueString(), data.IsQuantified.ValueBool(), data.IsTwoWay.ValueBool())
	}
	labels := stringMap(t, data.Labels)
	if labels["en_US"] != "Cross sell" || labels["fr_FR"] != "Vente croisée" {
		t.Fatalf("labels = %#v", labels)
	}
}
