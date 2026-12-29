package provider

import (
	"context"
	"testing"

	goakeneo "github.com/ezifyio/go-akeneo"
	"github.com/hashicorp/terraform-plugin-framework/diag"
)

func TestFamilyResourceDelete(t *testing.T) {
	t.Parallel()
	assertDeleteUnsupported(t, &FamilyResource{}, "akeneo_family", "This resource does not support deletes. The Akeneo API does not support deletes for families.")
}

func TestFamilyResource(t *testing.T) {
	t.Parallel()

	const example = `{
	  "code": "caps",
	  "attributes": ["sku", "name", "description", "price", "color", "picture"],
	  "attribute_as_label": "name",
	  "attribute_as_image": "picture",
	  "attribute_requirements": {
	    "ecommerce": ["sku", "name", "description", "price", "color"],
	    "tablet": ["sku", "name", "description", "price"]
	  },
	  "labels": {
	    "en_US": "Caps",
	    "fr_FR": "Casquettes"
	  }
	}`

	api := unmarshalExample[goakeneo.Family](t, example)
	var data FamilyResourceModel
	var diags diag.Diagnostics
	(&FamilyResource{}).mapToTfObject(&diags, &data, &api)
	requireNoDiags(t, diags)
	if data.Code.ValueString() != "caps" || data.AttributeAsLabel.ValueString() != "name" || data.AttributeAsImage.ValueString() != "picture" {
		t.Fatalf("family identity = %s %s %s", data.Code.ValueString(), data.AttributeAsLabel.ValueString(), data.AttributeAsImage.ValueString())
	}
	if got := stringList(t, data.Attributes); !sameStrings(got, []string{"sku", "name", "description", "price", "color", "picture"}) {
		t.Fatalf("attributes = %#v", got)
	}
	reqs := listMap(t, data.AttributeRequirements)
	if !sameStrings(reqs["ecommerce"], []string{"sku", "name", "description", "price", "color"}) {
		t.Fatalf("ecommerce requirements = %#v", reqs["ecommerce"])
	}
	if !sameStrings(reqs["tablet"], []string{"sku", "name", "description", "price"}) {
		t.Fatalf("tablet requirements = %#v", reqs["tablet"])
	}
	labels := stringMap(t, data.Labels)
	if labels["en_US"] != "Caps" || labels["fr_FR"] != "Casquettes" {
		t.Fatalf("labels = %#v", labels)
	}

	var backDiags diag.Diagnostics
	back := (&FamilyResource{}).mapToApiObject(context.Background(), &backDiags, &data)
	requireNoDiags(t, backDiags)
	if back == nil || back.Code != api.Code || back.AttributeAsLabel != api.AttributeAsLabel || back.AttributeAsImage != api.AttributeAsImage {
		t.Fatalf("round trip family = %#v", back)
	}
	if !sameStrings(back.Attributes, api.Attributes) {
		t.Fatalf("round trip attributes = %#v", back.Attributes)
	}
}
