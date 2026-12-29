package provider

import (
	"testing"

	goakeneo "github.com/ezifyio/go-akeneo"
	"github.com/hashicorp/terraform-plugin-framework/diag"
)

// Community Edition attribute types from the catalog structure reference.
// Enterprise-only types are left out: asset collection, reference entity,
// reference entity collection, and table.
// https://api.akeneo.com/concepts/catalog-structure.html#attribute
func TestAttributeResourceDelete(t *testing.T) {
	t.Parallel()
	assertDeleteUnsupported(t, &AttributeResource{}, "akeneo_attribute", "This resource does not support deletes. The Akeneo API does not support deletes for attributes.")
}

func TestAttributeResource(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		example string
		check   func(t *testing.T, data AttributeResourceModel)
	}{
		{
			name: "pim_catalog_identifier",
			example: `{
			  "code": "sku",
			  "type": "pim_catalog_identifier",
			  "group": "other",
			  "group_labels": {"en_US": "Other", "fr_FR": "Autre"},
			  "unique": true,
			  "useable_as_grid_filter": true,
			  "allowed_extensions": [],
			  "metric_family": null,
			  "default_metric_unit": null,
			  "reference_data_name": null,
			  "available_locales": [],
			  "max_characters": 255,
			  "validation_rule": "regexp",
			  "validation_regexp": "^[A-Z0-9]+$",
			  "wysiwyg_enabled": false,
			  "number_min": null,
			  "number_max": null,
			  "decimals_allowed": false,
			  "negative_allowed": false,
			  "date_min": null,
			  "date_max": null,
			  "max_file_size": null,
			  "minimum_input_length": null,
			  "sort_order": 1,
			  "localizable": false,
			  "scopable": false,
			  "default_value": null,
			  "labels": {"en_US": "SKU", "fr_FR": "SKU"},
			  "is_mandatory": false
			}`,
			check: func(t *testing.T, data AttributeResourceModel) {
				if !data.Unique.ValueBool() || data.MaxCharacters.ValueInt64() != 255 {
					t.Fatalf("unique=%v max_characters=%v", data.Unique.ValueBool(), data.MaxCharacters)
				}
				if data.ValidationRule.ValueString() != "regexp" || data.ValidationRegexp.ValueString() != "^[A-Z0-9]+$" {
					t.Fatalf("validation = %s %s", data.ValidationRule.ValueString(), data.ValidationRegexp.ValueString())
				}
				if !data.MaxFileSize.IsNull() {
					t.Fatalf("max_file_size = %v", data.MaxFileSize)
				}
			},
		},
		{
			name: "pim_catalog_text",
			example: `{
			  "code": "name",
			  "type": "pim_catalog_text",
			  "group": "marketing",
			  "group_labels": {"en_US": "Marketing", "fr_FR": "Marketing"},
			  "unique": false,
			  "useable_as_grid_filter": true,
			  "allowed_extensions": ["txt"],
			  "metric_family": null,
			  "default_metric_unit": null,
			  "reference_data_name": null,
			  "available_locales": ["en_US", "fr_FR"],
			  "max_characters": 255,
			  "validation_rule": "email",
			  "validation_regexp": null,
			  "wysiwyg_enabled": null,
			  "number_min": null,
			  "number_max": null,
			  "decimals_allowed": null,
			  "negative_allowed": null,
			  "date_min": null,
			  "date_max": null,
			  "max_file_size": null,
			  "minimum_input_length": null,
			  "sort_order": 2,
			  "localizable": true,
			  "scopable": true,
			  "default_value": null,
			  "labels": {"en_US": "Name", "fr_FR": "Nom"}
			}`,
			check: func(t *testing.T, data AttributeResourceModel) {
				if !data.Localizable.ValueBool() || !data.Scopable.ValueBool() || data.MaxCharacters.ValueInt64() != 255 {
					t.Fatalf("localizable=%v scopable=%v max_characters=%v", data.Localizable.ValueBool(), data.Scopable.ValueBool(), data.MaxCharacters)
				}
				if data.ValidationRule.ValueString() != "email" {
					t.Fatalf("validation_rule = %s", data.ValidationRule.ValueString())
				}
				if got := stringList(t, data.AvailableLocales); !sameStrings(got, []string{"en_US", "fr_FR"}) {
					t.Fatalf("available_locales = %#v", got)
				}
				if got := stringList(t, data.AllowedExtensions); !sameStrings(got, []string{"txt"}) {
					t.Fatalf("allowed_extensions = %#v", got)
				}
			},
		},
		{
			name: "pim_catalog_textarea",
			example: `{
			  "code": "description",
			  "type": "pim_catalog_textarea",
			  "group": "marketing",
			  "group_labels": {"en_US": "Marketing", "fr_FR": "Marketing"},
			  "unique": false,
			  "useable_as_grid_filter": false,
			  "allowed_extensions": [],
			  "metric_family": null,
			  "default_metric_unit": null,
			  "reference_data_name": null,
			  "available_locales": [],
			  "max_characters": null,
			  "validation_rule": null,
			  "validation_regexp": null,
			  "wysiwyg_enabled": true,
			  "number_min": null,
			  "number_max": null,
			  "decimals_allowed": null,
			  "negative_allowed": null,
			  "date_min": null,
			  "date_max": null,
			  "max_file_size": null,
			  "minimum_input_length": null,
			  "sort_order": 3,
			  "localizable": true,
			  "scopable": true,
			  "default_value": null,
			  "labels": {"en_US": "Description", "fr_FR": "Description"}
			}`,
			check: func(t *testing.T, data AttributeResourceModel) {
				if !data.WysiwygEnabled.ValueBool() || !data.Localizable.ValueBool() {
					t.Fatalf("wysiwyg=%v localizable=%v", data.WysiwygEnabled.ValueBool(), data.Localizable.ValueBool())
				}
			},
		},
		{
			name: "pim_catalog_simpleselect",
			example: `{
			  "code": "color",
			  "type": "pim_catalog_simpleselect",
			  "group": "marketing",
			  "group_labels": {"en_US": "Marketing", "fr_FR": "Marketing"},
			  "unique": false,
			  "useable_as_grid_filter": true,
			  "allowed_extensions": [],
			  "metric_family": null,
			  "default_metric_unit": null,
			  "reference_data_name": null,
			  "available_locales": [],
			  "max_characters": null,
			  "validation_rule": null,
			  "validation_regexp": null,
			  "wysiwyg_enabled": null,
			  "number_min": null,
			  "number_max": null,
			  "decimals_allowed": null,
			  "negative_allowed": null,
			  "date_min": null,
			  "date_max": null,
			  "max_file_size": null,
			  "minimum_input_length": null,
			  "sort_order": 4,
			  "localizable": false,
			  "scopable": false,
			  "default_value": null,
			  "labels": {"en_US": "Color", "fr_FR": "Couleur"}
			}`,
			check: func(t *testing.T, data AttributeResourceModel) {
				if data.Type.ValueString() != "pim_catalog_simpleselect" {
					t.Fatalf("type = %s", data.Type.ValueString())
				}
			},
		},
		{
			name: "pim_catalog_multiselect",
			example: `{
			  "code": "material",
			  "type": "pim_catalog_multiselect",
			  "group": "marketing",
			  "group_labels": {"en_US": "Marketing", "fr_FR": "Marketing"},
			  "unique": false,
			  "useable_as_grid_filter": true,
			  "allowed_extensions": [],
			  "metric_family": null,
			  "default_metric_unit": null,
			  "reference_data_name": null,
			  "available_locales": [],
			  "max_characters": null,
			  "validation_rule": null,
			  "validation_regexp": null,
			  "wysiwyg_enabled": null,
			  "number_min": null,
			  "number_max": null,
			  "decimals_allowed": null,
			  "negative_allowed": null,
			  "date_min": null,
			  "date_max": null,
			  "max_file_size": null,
			  "minimum_input_length": null,
			  "sort_order": 5,
			  "localizable": false,
			  "scopable": false,
			  "default_value": null,
			  "labels": {"en_US": "Material", "fr_FR": "Matière"}
			}`,
			check: func(t *testing.T, data AttributeResourceModel) {
				if data.Type.ValueString() != "pim_catalog_multiselect" {
					t.Fatalf("type = %s", data.Type.ValueString())
				}
			},
		},
		{
			name:    "pim_catalog_boolean",
			example: attributeStandardExample("auto_exposure", "pim_catalog_boolean", "technical"),
			check: func(t *testing.T, data AttributeResourceModel) {
				if data.DefaultValue.IsNull() || data.DefaultValue.ValueBool() {
					t.Fatalf("default_value = %v", data.DefaultValue)
				}
			},
		},
		{
			name: "pim_catalog_date",
			example: `{
			  "code": "release_date",
			  "type": "pim_catalog_date",
			  "group": "marketing",
			  "group_labels": {"en_US": "Marketing", "fr_FR": "Marketing"},
			  "unique": false,
			  "useable_as_grid_filter": true,
			  "allowed_extensions": [],
			  "metric_family": null,
			  "default_metric_unit": null,
			  "reference_data_name": null,
			  "available_locales": [],
			  "max_characters": null,
			  "validation_rule": null,
			  "validation_regexp": null,
			  "wysiwyg_enabled": false,
			  "number_min": null,
			  "number_max": null,
			  "decimals_allowed": false,
			  "negative_allowed": false,
			  "date_min": "2017-06-28T08:00:00",
			  "date_max": "2017-08-08T22:00:00",
			  "max_file_size": null,
			  "minimum_input_length": null,
			  "sort_order": 1,
			  "localizable": false,
			  "scopable": false,
			  "default_value": null,
			  "labels": {"en_US": "Sale date", "fr_FR": "Date des soldes"},
			  "is_mandatory": false,
			  "decimal_places_strategy": null,
			  "decimal_places": null
			}`,
			check: func(t *testing.T, data AttributeResourceModel) {
				if data.DateMin.ValueString() != "2017-06-28T08:00:00" || data.DateMax.ValueString() != "2017-08-08T22:00:00" {
					t.Fatalf("dates = %s %s", data.DateMin.ValueString(), data.DateMax.ValueString())
				}
			},
		},
		{
			name: "pim_catalog_number",
			example: `{
			  "code": "total_megapixels",
			  "type": "pim_catalog_number",
			  "group": "technical",
			  "group_labels": {"en_US": "Technical", "fr_FR": "Technique"},
			  "unique": false,
			  "useable_as_grid_filter": true,
			  "allowed_extensions": [],
			  "metric_family": null,
			  "default_metric_unit": null,
			  "reference_data_name": null,
			  "available_locales": [],
			  "max_characters": null,
			  "validation_rule": null,
			  "validation_regexp": null,
			  "wysiwyg_enabled": null,
			  "number_min": "0",
			  "number_max": "100",
			  "decimals_allowed": true,
			  "negative_allowed": false,
			  "date_min": null,
			  "date_max": null,
			  "max_file_size": null,
			  "minimum_input_length": null,
			  "sort_order": 6,
			  "localizable": false,
			  "scopable": false,
			  "default_value": null,
			  "labels": {"en_US": "Total megapixels", "fr_FR": "Mégapixels totaux"}
			}`,
			check: func(t *testing.T, data AttributeResourceModel) {
				if !data.DecimalsAllowed.ValueBool() || data.NegativeAllowed.ValueBool() {
					t.Fatalf("decimals=%v negative=%v", data.DecimalsAllowed.ValueBool(), data.NegativeAllowed.ValueBool())
				}
				numberMin, _ := data.NumberMin.ValueBigFloat().Float64()
				numberMax, _ := data.NumberMax.ValueBigFloat().Float64()
				if numberMin != 0 || numberMax != 100 {
					t.Fatalf("number range = %v %v", numberMin, numberMax)
				}
			},
		},
		{
			name: "pim_catalog_metric",
			example: `{
			  "code": "weight",
			  "type": "pim_catalog_metric",
			  "group": "technical",
			  "group_labels": {"en_US": "Technical", "fr_FR": "Technique"},
			  "unique": false,
			  "useable_as_grid_filter": true,
			  "allowed_extensions": [],
			  "metric_family": "Weight",
			  "default_metric_unit": "KILOGRAM",
			  "reference_data_name": null,
			  "available_locales": [],
			  "max_characters": null,
			  "validation_rule": null,
			  "validation_regexp": null,
			  "wysiwyg_enabled": null,
			  "number_min": "0",
			  "number_max": null,
			  "decimals_allowed": true,
			  "negative_allowed": false,
			  "date_min": null,
			  "date_max": null,
			  "max_file_size": null,
			  "minimum_input_length": null,
			  "sort_order": 7,
			  "localizable": false,
			  "scopable": false,
			  "default_value": null,
			  "labels": {"en_US": "Weight", "fr_FR": "Poids"}
			}`,
			check: func(t *testing.T, data AttributeResourceModel) {
				if data.MetricFamily.ValueString() != "Weight" || data.DefaultMetricUnit.ValueString() != "KILOGRAM" {
					t.Fatalf("metric = %s %s", data.MetricFamily.ValueString(), data.DefaultMetricUnit.ValueString())
				}
				if !data.DecimalsAllowed.ValueBool() {
					t.Fatal("decimals_allowed is false")
				}
			},
		},
		{
			name: "pim_catalog_price_collection",
			example: `{
			  "code": "price",
			  "type": "pim_catalog_price_collection",
			  "group": "marketing",
			  "group_labels": {"en_US": "Marketing", "fr_FR": "Marketing"},
			  "unique": false,
			  "useable_as_grid_filter": true,
			  "allowed_extensions": [],
			  "metric_family": null,
			  "default_metric_unit": null,
			  "reference_data_name": null,
			  "available_locales": [],
			  "max_characters": null,
			  "validation_rule": null,
			  "validation_regexp": null,
			  "wysiwyg_enabled": null,
			  "number_min": "0",
			  "number_max": null,
			  "decimals_allowed": true,
			  "negative_allowed": false,
			  "date_min": null,
			  "date_max": null,
			  "max_file_size": null,
			  "minimum_input_length": null,
			  "sort_order": 8,
			  "localizable": false,
			  "scopable": false,
			  "default_value": null,
			  "labels": {"en_US": "Price", "fr_FR": "Prix"}
			}`,
			check: func(t *testing.T, data AttributeResourceModel) {
				if !data.DecimalsAllowed.ValueBool() || data.NegativeAllowed.ValueBool() {
					t.Fatalf("decimals=%v negative=%v", data.DecimalsAllowed.ValueBool(), data.NegativeAllowed.ValueBool())
				}
			},
		},
		{
			name: "pim_catalog_image",
			example: `{
			  "code": "picture",
			  "type": "pim_catalog_image",
			  "group": "media",
			  "group_labels": {"en_US": "Media", "fr_FR": "Média"},
			  "unique": false,
			  "useable_as_grid_filter": false,
			  "allowed_extensions": ["gif", "jfif", "jif", "jpeg", "jpg", "pdf", "png", "psd", "tif", "tiff"],
			  "metric_family": null,
			  "default_metric_unit": null,
			  "reference_data_name": null,
			  "available_locales": ["en_US", "fr_FR"],
			  "max_characters": null,
			  "validation_rule": null,
			  "validation_regexp": null,
			  "wysiwyg_enabled": null,
			  "number_min": null,
			  "number_max": null,
			  "decimals_allowed": null,
			  "negative_allowed": null,
			  "date_min": null,
			  "date_max": null,
			  "max_file_size": "1024",
			  "minimum_input_length": null,
			  "sort_order": 9,
			  "localizable": false,
			  "scopable": false,
			  "default_value": null,
			  "labels": {"en_US": "Picture", "fr_FR": "Image"}
			}`,
			check: func(t *testing.T, data AttributeResourceModel) {
				if got := stringList(t, data.AvailableLocales); !sameStrings(got, []string{"en_US", "fr_FR"}) {
					t.Fatalf("available_locales = %#v", got)
				}
				got := stringList(t, data.AllowedExtensions)
				want := []string{"gif", "jfif", "jif", "jpeg", "jpg", "pdf", "png", "psd", "tif", "tiff"}
				if !sameStrings(got, want) {
					t.Fatalf("allowed_extensions = %#v", got)
				}
				if data.MaxFileSize.IsNull() || data.MaxFileSize.ValueInt64() != 1024 {
					t.Fatalf("max_file_size = %v", data.MaxFileSize)
				}
				if !data.MaxCharacters.IsNull() {
					t.Fatalf("max_characters = %v", data.MaxCharacters)
				}
			},
		},
		{
			name: "pim_catalog_file",
			example: `{
			  "code": "notice",
			  "type": "pim_catalog_file",
			  "group": "media",
			  "group_labels": {"en_US": "Media", "fr_FR": "Média"},
			  "unique": false,
			  "useable_as_grid_filter": false,
			  "allowed_extensions": ["csv", "doc", "docx", "mp3", "pdf"],
			  "metric_family": null,
			  "default_metric_unit": null,
			  "reference_data_name": null,
			  "available_locales": ["en_US", "fr_FR"],
			  "max_characters": null,
			  "validation_rule": null,
			  "validation_regexp": null,
			  "wysiwyg_enabled": null,
			  "number_min": null,
			  "number_max": null,
			  "decimals_allowed": null,
			  "negative_allowed": null,
			  "date_min": null,
			  "date_max": null,
			  "max_file_size": "5000",
			  "minimum_input_length": null,
			  "sort_order": 10,
			  "localizable": false,
			  "scopable": false,
			  "default_value": null,
			  "labels": {"en_US": "Notice", "fr_FR": "Notice"}
			}`,
			check: func(t *testing.T, data AttributeResourceModel) {
				if got := stringList(t, data.AvailableLocales); !sameStrings(got, []string{"en_US", "fr_FR"}) {
					t.Fatalf("available_locales = %#v", got)
				}
				got := stringList(t, data.AllowedExtensions)
				if !sameStrings(got, []string{"csv", "doc", "docx", "mp3", "pdf"}) {
					t.Fatalf("allowed_extensions = %#v", got)
				}
				if data.MaxFileSize.IsNull() || data.MaxFileSize.ValueInt64() != 5000 {
					t.Fatalf("max_file_size = %v", data.MaxFileSize)
				}
				if !data.MaxCharacters.IsNull() {
					t.Fatalf("max_characters = %v", data.MaxCharacters)
				}
			},
		},
		{
			name: "pim_reference_data_simpleselect",
			example: `{
			  "code": "brand",
			  "type": "pim_reference_data_simpleselect",
			  "group": "marketing",
			  "group_labels": {"en_US": "Marketing", "fr_FR": "Marketing"},
			  "unique": false,
			  "useable_as_grid_filter": true,
			  "allowed_extensions": [],
			  "metric_family": null,
			  "default_metric_unit": null,
			  "reference_data_name": "brand",
			  "available_locales": [],
			  "max_characters": null,
			  "validation_rule": null,
			  "validation_regexp": null,
			  "wysiwyg_enabled": null,
			  "number_min": null,
			  "number_max": null,
			  "decimals_allowed": null,
			  "negative_allowed": null,
			  "date_min": null,
			  "date_max": null,
			  "max_file_size": null,
			  "minimum_input_length": null,
			  "sort_order": 11,
			  "localizable": false,
			  "scopable": false,
			  "default_value": null,
			  "labels": {"en_US": "Brand", "fr_FR": "Marque"}
			}`,
			check: func(t *testing.T, data AttributeResourceModel) {
				if data.ReferenceDataName.ValueString() != "brand" {
					t.Fatalf("reference_data_name = %s", data.ReferenceDataName.ValueString())
				}
			},
		},
		{
			name: "pim_reference_data_multiselect",
			example: `{
			  "code": "designers",
			  "type": "pim_reference_data_multiselect",
			  "group": "marketing",
			  "group_labels": {"en_US": "Marketing", "fr_FR": "Marketing"},
			  "unique": false,
			  "useable_as_grid_filter": true,
			  "allowed_extensions": [],
			  "metric_family": null,
			  "default_metric_unit": null,
			  "reference_data_name": "designer",
			  "available_locales": [],
			  "max_characters": null,
			  "validation_rule": null,
			  "validation_regexp": null,
			  "wysiwyg_enabled": null,
			  "number_min": null,
			  "number_max": null,
			  "decimals_allowed": null,
			  "negative_allowed": null,
			  "date_min": null,
			  "date_max": null,
			  "max_file_size": null,
			  "minimum_input_length": null,
			  "sort_order": 12,
			  "localizable": false,
			  "scopable": false,
			  "default_value": null,
			  "labels": {"en_US": "Designers", "fr_FR": "Designers"}
			}`,
			check: func(t *testing.T, data AttributeResourceModel) {
				if data.ReferenceDataName.ValueString() != "designer" {
					t.Fatalf("reference_data_name = %s", data.ReferenceDataName.ValueString())
				}
			},
		},
	}

	if len(tests) != 14 {
		t.Fatalf("community edition attribute types = %d, want 14", len(tests))
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			api := unmarshalExample[goakeneo.Attribute](t, test.example)
			var data AttributeResourceModel
			var diags diag.Diagnostics
			(&AttributeResource{}).mapToTfObject(&diags, &data, &api)
			requireNoDiags(t, diags)
			if data.Code.ValueString() != api.Code || data.Type.ValueString() != test.name || data.Group.ValueString() != api.Group {
				t.Fatalf("identity = %s %s %s", data.Code.ValueString(), data.Type.ValueString(), data.Group.ValueString())
			}
			labels := stringMap(t, data.Labels)
			if labels["en_US"] == "" {
				t.Fatalf("labels = %#v", labels)
			}
			test.check(t, data)
		})
	}
}

func attributeStandardExample(code, attributeType, group string) string {
	return `{
	  "code": "` + code + `",
	  "type": "` + attributeType + `",
	  "group": "` + group + `",
	  "group_labels": {"de_DE": "Technische", "en_US": "Technical", "fr_FR": "Technique"},
	  "localizable": false,
	  "scopable": false,
	  "labels": {"de_DE": "Auto exposure", "en_US": "Auto exposure", "fr_FR": "Auto exposure"},
	  "unique": false,
	  "useable_as_grid_filter": true,
	  "allowed_extensions": null,
	  "metric_family": null,
	  "default_metric_unit": null,
	  "reference_data_name": null,
	  "available_locales": null,
	  "max_characters": null,
	  "validation_rule": null,
	  "validation_regexp": null,
	  "wysiwyg_enabled": null,
	  "number_min": null,
	  "number_max": null,
	  "decimals_allowed": null,
	  "negative_allowed": null,
	  "date_min": null,
	  "date_max": null,
	  "max_file_size": null,
	  "minimum_input_length": null,
	  "sort_order": 39,
	  "default_value": false
	}`
}

/*
func TestAccExampleResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccExampleResourceConfig("one"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("akeneo_example.test", "configurable_attribute", "one"),
					resource.TestCheckResourceAttr("akeneo_example.test", "defaulted", "example value when not configured"),
					resource.TestCheckResourceAttr("akeneo_example.test", "id", "example-id"),
				),
			},
			// ImportState testing
			{
				ResourceName:      "akeneo_example.test",
				ImportState:       true,
				ImportStateVerify: true,
				// This is not normally necessary, but is here because this
				// example code does not have an actual upstream service.
				// Once the Read method is able to refresh information from
				// the upstream service, this can be removed.
				ImportStateVerifyIgnore: []string{"configurable_attribute", "defaulted"},
			},
			// Update and Read testing
			{
				Config: testAccExampleResourceConfig("two"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("akeneo_example.test", "configurable_attribute", "two"),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func testAccExampleResourceConfig(configurableAttribute string) string {
	return fmt.Sprintf(`
resource "akeneo_example" "test" {
  configurable_attribute = %[1]q
}
`, configurableAttribute)
}
*/
