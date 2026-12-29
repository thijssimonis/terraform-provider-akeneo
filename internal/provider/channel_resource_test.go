package provider

import (
	"testing"

	goakeneo "github.com/ezifyio/go-akeneo"
	"github.com/hashicorp/terraform-plugin-framework/diag"
)

func TestChannelResourceDelete(t *testing.T) {
	t.Parallel()
	assertDeleteUnsupported(t, &ChannelResource{}, "akeneo_channel", "This resource does not support deletes. The Akeneo API does not support deletes for channels.")
}

func TestChannelResource(t *testing.T) {
	t.Parallel()

	const example = `{
	  "code": "ecommerce",
	  "currencies": ["USD", "EUR"],
	  "locales": ["de_DE", "en_US", "fr_FR"],
	  "category_tree": "master",
	  "conversion_units": {
	    "weight": "KILOGRAM"
	  },
	  "labels": {
	    "en_US": "Ecommerce",
	    "de_DE": "Ecommerce",
	    "fr_FR": "Ecommerce"
	  }
	}`

	api := unmarshalExample[goakeneo.Channel](t, example)
	var data ChannelResourceModel
	var diags diag.Diagnostics
	(&ChannelResource{}).mapToTfObject(&diags, &data, &api)
	requireNoDiags(t, diags)
	if data.Code.ValueString() != "ecommerce" || data.CategoryTree.ValueString() != "master" {
		t.Fatalf("channel = %s %s", data.Code.ValueString(), data.CategoryTree.ValueString())
	}
	if !sameStrings(stringList(t, data.Currencies), []string{"USD", "EUR"}) {
		t.Fatalf("currencies = %#v", stringList(t, data.Currencies))
	}
	if !sameStrings(stringList(t, data.Locales), []string{"de_DE", "en_US", "fr_FR"}) {
		t.Fatalf("locales = %#v", stringList(t, data.Locales))
	}
	labels := stringMap(t, data.Labels)
	if labels["en_US"] != "Ecommerce" || labels["de_DE"] != "Ecommerce" || labels["fr_FR"] != "Ecommerce" {
		t.Fatalf("labels = %#v", labels)
	}
	units := stringMap(t, data.ConversionUnits)
	if units["weight"] != "KILOGRAM" {
		t.Fatalf("conversion units = %#v", units)
	}
}
