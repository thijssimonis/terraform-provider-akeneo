package provider

import (
	"testing"

	goakeneo "github.com/ezifyio/go-akeneo"
	"github.com/hashicorp/terraform-plugin-framework/diag"
)

func TestFamilyVariantResourceDelete(t *testing.T) {
	t.Parallel()
	assertDeleteUnsupported(t, &FamilyVariantResource{}, "akeneo_family_variant", "This resource does not support deletes. The Akeneo API does not support deletes for family variants.")
}

func TestFamilyVariantResource(t *testing.T) {
	t.Parallel()

	const example = `{
	  "code": "shoesVariant",
	  "labels": {
	    "en_US": "Shoes variant",
	    "fr_FR": "Variante de chaussures"
	  },
	  "variant_attribute_sets": [
	    {
	      "level": 1,
	      "attributes": ["color", "material"],
	      "axes": ["color"]
	    },
	    {
	      "level": 2,
	      "attributes": ["sku", "size"],
	      "axes": ["size"]
	    }
	  ]
	}`

	api := unmarshalExample[goakeneo.FamilyVariant](t, example)
	var data FamilyVariantResourceModel
	var diags diag.Diagnostics
	(&FamilyVariantResource{}).mapToTfObject(&diags, &data, &api)
	requireNoDiags(t, diags)
	if data.Code.ValueString() != "shoesVariant" {
		t.Fatalf("code = %s", data.Code.ValueString())
	}
	if len(data.VariantAttributeSets) != 2 {
		t.Fatalf("sets = %d", len(data.VariantAttributeSets))
	}
	if data.VariantAttributeSets[0].Level.ValueInt64() != 1 || !sameStrings(stringList(t, data.VariantAttributeSets[0].Axes), []string{"color"}) {
		t.Fatalf("level 1 = %#v", data.VariantAttributeSets[0])
	}
	if !sameStrings(stringList(t, data.VariantAttributeSets[0].Attributes), []string{"color", "material"}) {
		t.Fatalf("level 1 attributes = %#v", stringList(t, data.VariantAttributeSets[0].Attributes))
	}
	if data.VariantAttributeSets[1].Level.ValueInt64() != 2 || !sameStrings(stringList(t, data.VariantAttributeSets[1].Axes), []string{"size"}) {
		t.Fatalf("level 2 = %#v", data.VariantAttributeSets[1])
	}
	labels := stringMap(t, data.Labels)
	if labels["fr_FR"] != "Variante de chaussures" {
		t.Fatalf("labels = %#v", labels)
	}
}
