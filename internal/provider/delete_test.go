package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func TestResourceDeleteUnsupported(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	p := &AkeneoProvider{}

	wantDetail := map[string]string{
		"akeneo_association_type":   "This resource does not support deletes. The Akeneo API does not support deletes for association types.",
		"akeneo_attribute":          "This resource does not support deletes. The Akeneo API does not support deletes for attributes.",
		"akeneo_attribute_group":    "This resource does not support deletes. The Akeneo API does not support deletes for attribute group.",
		"akeneo_attribute_option":   "This resource does not support deletes. The Akeneo API does not support deletes for attribute options.",
		"akeneo_category":           "This resource does not support deletes. The Akeneo API does not support deletes for categories.",
		"akeneo_channel":            "This resource does not support deletes. The Akeneo API does not support deletes for channels.",
		"akeneo_family":             "This resource does not support deletes. The Akeneo API does not support deletes for families.",
		"akeneo_family_variant":     "This resource does not support deletes. The Akeneo API does not support deletes for family variants.",
		"akeneo_measurement_family": "This resource does not support deletes. The Akeneo API does not support deletes for measurement family.",
	}

	seen := map[string]bool{}
	for _, factory := range p.Resources(ctx) {
		res := factory()

		meta := resource.MetadataResponse{}
		res.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "akeneo"}, &meta)

		want, ok := wantDetail[meta.TypeName]
		if !ok {
			t.Errorf("no expected delete error for %s", meta.TypeName)
			continue
		}
		seen[meta.TypeName] = true

		resp := resource.DeleteResponse{}
		res.Delete(ctx, resource.DeleteRequest{}, &resp)
		if !resp.Diagnostics.HasError() {
			t.Errorf("%s delete returned no error", meta.TypeName)
			continue
		}

		errors := resp.Diagnostics.Errors()
		if len(errors) != 1 {
			t.Errorf("%s delete errors = %d, want 1", meta.TypeName, len(errors))
			continue
		}
		if errors[0].Summary() != "This resource does not support deletes" {
			t.Errorf("%s delete summary = %q", meta.TypeName, errors[0].Summary())
		}
		if errors[0].Detail() != want {
			t.Errorf("%s delete detail = %q, want %q", meta.TypeName, errors[0].Detail(), want)
		}
	}

	for name := range wantDetail {
		if !seen[name] {
			t.Errorf("provider did not register %s", name)
		}
	}
}
