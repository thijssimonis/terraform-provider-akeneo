package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/thijssimonis/terraform-provider-akeneo/internal/akeneox"
)

func TestMeasurementFamilyResourceDelete(t *testing.T) {
	t.Parallel()
	assertDeleteUnsupported(t, &MeasurementFamilyResource{}, "akeneo_measurement_family", "This resource does not support deletes. The Akeneo API does not support deletes for measurement family.")
}

func TestMeasurementFamilyResource(t *testing.T) {
	t.Parallel()

	const example = `{
	  "code": "AREA",
	  "labels": {
	    "en_US": "Area",
	    "fr_FR": "Surface"
	  },
	  "standard_unit_code": "SQUARE_METER",
	  "units": {
	    "SQUARE_MILLIMETER": {
	      "code": "SQUARE_MILLIMETER",
	      "labels": {
	        "en_US": "Square millimeter",
	        "fr_FR": "Millimètre carré"
	      },
	      "convert_from_standard": [
	        {"operator": "mul", "value": "0.000001"}
	      ],
	      "symbol": "mm²"
	    },
	    "SQUARE_CENTIMETER": {
	      "code": "SQUARE_CENTIMETER",
	      "labels": {
	        "en_US": "Square centimeter",
	        "fr_FR": "Centimètre carré"
	      },
	      "convert_from_standard": [
	        {"operator": "mul", "value": "0.0001"}
	      ],
	      "symbol": "cm²"
	    },
	    "SQUARE_METER": {
	      "code": "SQUARE_METER",
	      "labels": {
	        "en_US": "Square meter",
	        "fr_FR": "Mètre carré"
	      },
	      "convert_from_standard": [
	        {"operator": "mul", "value": "1"}
	      ],
	      "symbol": "m²"
	    }
	  }
	}`

	api := unmarshalExample[akeneox.MeasurementFamily](t, example)
	var data MeasurementFamilyResourceModel
	var diags diag.Diagnostics
	(&MeasurementFamilyResource{}).mapToTfObject(&diags, &data, &api)
	requireNoDiags(t, diags)
	if data.Code.ValueString() != "AREA" || data.StandardUnitCode.ValueString() != "SQUARE_METER" {
		t.Fatalf("measurement = %s %s", data.Code.ValueString(), data.StandardUnitCode.ValueString())
	}
	labels := stringMap(t, data.Labels)
	if labels["en_US"] != "Area" || labels["fr_FR"] != "Surface" {
		t.Fatalf("labels = %#v", labels)
	}
	if len(data.Units) != 3 {
		t.Fatalf("units = %d", len(data.Units))
	}
	millimeter := measurementUnit(t, data.Units, "SQUARE_MILLIMETER")
	if millimeter.Symbol.ValueString() != "mm²" {
		t.Fatalf("symbol = %s", millimeter.Symbol.ValueString())
	}
	if len(millimeter.ConvertFromStandard) != 1 || millimeter.ConvertFromStandard[0].Operator.ValueString() != "mul" || millimeter.ConvertFromStandard[0].Value.ValueString() != "0.000001" {
		t.Fatalf("conversion = %#v", millimeter.ConvertFromStandard)
	}
	unitLabels := stringMap(t, millimeter.Labels)
	if unitLabels["fr_FR"] != "Millimètre carré" {
		t.Fatalf("unit labels = %#v", unitLabels)
	}

	var backDiags diag.Diagnostics
	back := (&MeasurementFamilyResource{}).mapToApiObject(context.Background(), &backDiags, &data)
	requireNoDiags(t, backDiags)
	if back == nil || back.StandardUnitCode != "SQUARE_METER" || back.Units["SQUARE_METER"].Symbol != "m²" {
		t.Fatalf("round trip = %#v", back)
	}
}

func measurementUnit(t *testing.T, units []MeasurementFamilyResourceUnitModel, code string) MeasurementFamilyResourceUnitModel {
	t.Helper()
	for _, unit := range units {
		if unit.Code.ValueString() == code {
			return unit
		}
	}
	t.Fatalf("missing unit %s", code)
	return MeasurementFamilyResourceUnitModel{}
}
