package provider

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func assertDeleteUnsupported(t *testing.T, res resource.Resource, typeName, detail string) {
	t.Helper()
	ctx := context.Background()

	meta := resource.MetadataResponse{}
	res.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "akeneo"}, &meta)
	if meta.TypeName != typeName {
		t.Fatalf("type name = %s, want %s", meta.TypeName, typeName)
	}

	resp := resource.DeleteResponse{}
	res.Delete(ctx, resource.DeleteRequest{}, &resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("delete returned no error")
	}
	errors := resp.Diagnostics.Errors()
	if len(errors) != 1 {
		t.Fatalf("delete errors = %d, want 1", len(errors))
	}
	if errors[0].Summary() != "This resource does not support deletes" {
		t.Fatalf("delete summary = %q", errors[0].Summary())
	}
	if errors[0].Detail() != detail {
		t.Fatalf("delete detail = %q, want %q", errors[0].Detail(), detail)
	}
}

func unmarshalExample[T any](t *testing.T, raw string) T {
	t.Helper()
	var value T
	if err := json.Unmarshal([]byte(raw), &value); err != nil {
		t.Fatalf("unmarshal example: %v", err)
	}
	return value
}

func requireNoDiags(t *testing.T, diags diag.Diagnostics) {
	t.Helper()
	if diags.HasError() {
		t.Fatalf("diagnostics: %v", diags)
	}
}

func stringList(t *testing.T, list types.List) []string {
	t.Helper()
	if list.IsNull() || list.IsUnknown() {
		t.Fatalf("list is null")
	}
	var typed []types.String
	diags := list.ElementsAs(context.Background(), &typed, false)
	if diags.HasError() {
		t.Fatalf("list: %v", diags)
	}
	out := make([]string, len(typed))
	for i, value := range typed {
		out[i] = value.ValueString()
	}
	return out
}

func stringMap(t *testing.T, value types.Map) map[string]string {
	t.Helper()
	if value.IsNull() || value.IsUnknown() {
		t.Fatalf("map is null")
	}
	var typed map[string]types.String
	diags := value.ElementsAs(context.Background(), &typed, false)
	if diags.HasError() {
		t.Fatalf("map: %v", diags)
	}
	out := make(map[string]string, len(typed))
	for key, item := range typed {
		out[key] = item.ValueString()
	}
	return out
}

func listMap(t *testing.T, value types.Map) map[string][]string {
	t.Helper()
	var typed map[string]types.List
	diags := value.ElementsAs(context.Background(), &typed, false)
	if diags.HasError() {
		t.Fatalf("map of lists: %v", diags)
	}
	out := make(map[string][]string, len(typed))
	for key, item := range typed {
		out[key] = stringList(t, item)
	}
	return out
}

func sameStrings(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range want {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}
