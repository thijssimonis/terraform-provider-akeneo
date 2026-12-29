package provider

import (
	"testing"

	goakeneo "github.com/ezifyio/go-akeneo"
	"github.com/hashicorp/terraform-plugin-framework/diag"
)

func TestCategoryResourceDelete(t *testing.T) {
	t.Parallel()
	assertDeleteUnsupported(t, &CategoryResource{}, "akeneo_category", "This resource does not support deletes. The Akeneo API does not support deletes for categories.")
}

func TestCategoryResource(t *testing.T) {
	t.Parallel()

	const example = `{
	  "code": "woman",
	  "parent": "winter_collection",
	  "updated": "2021-04-21T10:41:02+02:00",
	  "position": 1,
	  "labels": {
	    "en_US": "Woman",
	    "fr_FR": "Femme",
	    "de_DE": "Damen"
	  },
	  "values": {},
	  "channel_requirements": []
	}`

	api := unmarshalExample[goakeneo.Category](t, example)
	if api.Position == nil || *api.Position != 1 {
		t.Fatalf("position = %#v, want 1", api.Position)
	}
	var data CategoryResourceModel
	var diags diag.Diagnostics
	(&CategoryResource{}).mapToTfObject(&diags, &data, &api)
	requireNoDiags(t, diags)
	if data.Code.ValueString() != "woman" {
		t.Fatalf("code = %s", data.Code.ValueString())
	}
	if data.Parent.ValueString() != "winter_collection" {
		t.Fatalf("parent = %#v", data.Parent)
	}
	labels := stringMap(t, data.Labels)
	if labels["en_US"] != "Woman" || labels["fr_FR"] != "Femme" || labels["de_DE"] != "Damen" {
		t.Fatalf("labels = %#v", labels)
	}
}
