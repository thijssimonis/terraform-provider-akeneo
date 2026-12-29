package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/thijssimonis/terraform-provider-akeneo/internal/akeneox"
)

func TestAttributeGroupResourceDelete(t *testing.T) {
	t.Parallel()
	assertDeleteUnsupported(t, &AttributeGroupResource{}, "akeneo_attribute_group", "This resource does not support deletes. The Akeneo API does not support deletes for attribute group.")
}

func TestAttributeGroupResource(t *testing.T) {
	t.Parallel()

	const example = `{
	  "code": "marketing",
	  "sort_order": 4,
	  "attributes": ["sku", "name", "description", "response_time", "release_date", "price"],
	  "labels": {
	    "en_US": "Marketing",
	    "fr_FR": "Marketing"
	  }
	}`

	api := unmarshalExample[akeneox.AttributeGroup](t, example)
	if !sameStrings(api.Attributes, []string{"sku", "name", "description", "response_time", "release_date", "price"}) {
		t.Fatalf("example attributes = %#v", api.Attributes)
	}
	var data AttributeGroupResourceModel
	var diags diag.Diagnostics
	(&AttributeGroupResource{}).mapToTfObject(&diags, &data, &api)
	requireNoDiags(t, diags)
	if data.Code.ValueString() != "marketing" || data.SortOrder.ValueInt64() != 4 {
		t.Fatalf("group = %s %d", data.Code.ValueString(), data.SortOrder.ValueInt64())
	}
	labels := stringMap(t, data.Labels)
	if labels["en_US"] != "Marketing" || labels["fr_FR"] != "Marketing" {
		t.Fatalf("labels = %#v", labels)
	}
}
