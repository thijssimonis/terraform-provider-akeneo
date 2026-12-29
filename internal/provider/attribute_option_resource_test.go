package provider

import (
	"testing"

	goakeneo "github.com/ezifyio/go-akeneo"
	"github.com/hashicorp/terraform-plugin-framework/diag"
)

func TestAttributeOptionResourceDelete(t *testing.T) {
	t.Parallel()
	assertDeleteUnsupported(t, &AttributeOptionResource{}, "akeneo_attribute_option", "This resource does not support deletes. The Akeneo API does not support deletes for attribute options.")
}

func TestAttributeOptionResource(t *testing.T) {
	t.Parallel()

	const example = `{
	  "code": "black",
	  "attribute": "a_simple_select",
	  "sort_order": 2,
	  "labels": {
	    "en_US": "Black",
	    "fr_FR": "Noir"
	  }
	}`

	api := unmarshalExample[goakeneo.AttributeOption](t, example)
	var data AttributeOptionResourceModel
	var diags diag.Diagnostics
	(&AttributeOptionResource{}).mapToTfObject(&diags, &data, &api)
	requireNoDiags(t, diags)
	if data.Code.ValueString() != "black" || data.Attribute.ValueString() != "a_simple_select" || data.SortOrder.ValueInt64() != 2 {
		t.Fatalf("option = %s %s %d", data.Code.ValueString(), data.Attribute.ValueString(), data.SortOrder.ValueInt64())
	}
	labels := stringMap(t, data.Labels)
	if labels["en_US"] != "Black" || labels["fr_FR"] != "Noir" {
		t.Fatalf("labels = %#v", labels)
	}
}
