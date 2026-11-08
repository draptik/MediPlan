package handlers

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func formRequest(values url.Values) *http.Request {
	r, _ := http.NewRequest(http.MethodPost, "/", strings.NewReader(values.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	return r
}

func validForm() url.Values {
	return url.Values{
		"name":         {"MedA 100mg"},
		"package_size": {"30"},
		"dose":         {"1"},
		"threshold":    {"7"},
		"notes":        {""},
	}
}

func validEditForm() url.Values {
	v := validForm()
	v.Set("current_supply", "20")
	return v
}

func TestParseMedicationForm_ValidInput(t *testing.T) {
	r := formRequest(validForm())
	params, err := parseMedicationForm(r)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if params.Name != "MedA 100mg" {
		t.Errorf("Name = %q, want %q", params.Name, "MedA 100mg")
	}

	pkgSize, _ := params.PackageSize.Int64Value()
	if pkgSize.Int64 != 30 {
		t.Errorf("PackageSize = %v, want 30", pkgSize.Int64)
	}

	dose, _ := params.DailyDose.Int64Value()
	if dose.Int64 != 1 {
		t.Errorf("DailyDose = %v, want 1", dose.Int64)
	}

	if params.ReorderThresholdDays != 7 {
		t.Errorf("ReorderThresholdDays = %d, want 7", params.ReorderThresholdDays)
	}
}

func TestParseMedicationForm_FractionalDoseIsRejected(t *testing.T) {
	v := validForm()
	v.Set("dose", "0.5")

	_, err := parseMedicationForm(formRequest(v))
	if err == nil {
		t.Error("expected error for fractional dose")
	}
}

func TestParseMedicationForm_MissingPackageSize(t *testing.T) {
	v := validForm()
	v.Del("package_size")

	_, err := parseMedicationForm(formRequest(v))
	if err == nil {
		t.Error("expected error for missing package_size")
	}
}

func TestParseMedicationForm_ZeroPackageSize(t *testing.T) {
	v := validForm()
	v.Set("package_size", "0")

	_, err := parseMedicationForm(formRequest(v))
	if err == nil {
		t.Error("expected error for package_size = 0")
	}
}

func TestParseMedicationForm_NegativePackageSize(t *testing.T) {
	v := validForm()
	v.Set("package_size", "-10")

	_, err := parseMedicationForm(formRequest(v))
	if err == nil {
		t.Error("expected error for negative package_size")
	}
}

func TestParseMedicationForm_ZeroDose(t *testing.T) {
	v := validForm()
	v.Set("dose", "0")

	_, err := parseMedicationForm(formRequest(v))
	if err == nil {
		t.Error("expected error for dose = 0")
	}
}

func TestParseMedicationForm_ZeroThreshold(t *testing.T) {
	v := validForm()
	v.Set("threshold", "0")

	_, err := parseMedicationForm(formRequest(v))
	if err == nil {
		t.Error("expected error for threshold = 0")
	}
}

func TestParseMedicationForm_NonNumericDose(t *testing.T) {
	v := validForm()
	v.Set("dose", "twice-daily")

	_, err := parseMedicationForm(formRequest(v))
	if err == nil {
		t.Error("expected error for non-numeric dose")
	}
}

func TestParseMedicationFormWithSupply_ValidInput(t *testing.T) {
	params, err := parseMedicationFormWithSupply(formRequest(validEditForm()))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	got, _ := params.CurrentSupply.Int64Value()
	if got.Int64 != 20 {
		t.Errorf("CurrentSupply = %d, want 20", got.Int64)
	}
}

func TestParseMedicationFormWithSupply_ZeroCurrentSupplyIsValid(t *testing.T) {
	v := validEditForm()
	v.Set("current_supply", "0")

	_, err := parseMedicationFormWithSupply(formRequest(v))
	if err != nil {
		t.Errorf("unexpected error for current_supply = 0: %v", err)
	}
}

func TestParseMedicationFormWithSupply_MissingCurrentSupply(t *testing.T) {
	v := validEditForm()
	v.Del("current_supply")

	_, err := parseMedicationFormWithSupply(formRequest(v))
	if err == nil {
		t.Error("expected error for missing current_supply")
	}
}

func TestParseMedicationFormWithSupply_NegativeCurrentSupply(t *testing.T) {
	v := validEditForm()
	v.Set("current_supply", "-1")

	_, err := parseMedicationFormWithSupply(formRequest(v))
	if err == nil {
		t.Error("expected error for negative current_supply")
	}
}

func TestParseMedicationFormWithSupply_NonNumericCurrentSupply(t *testing.T) {
	v := validEditForm()
	v.Set("current_supply", "lots")

	_, err := parseMedicationFormWithSupply(formRequest(v))
	if err == nil {
		t.Error("expected error for non-numeric current_supply")
	}
}

func TestParseMedicationFormWithSupply_ErrorNamesTheInvalidField(t *testing.T) {
	tests := []struct {
		field string
		value string
		want  error
	}{
		{"package_size", "0", errPackageSizeInvalid},
		{"dose", "abc", errDailyDoseInvalid},
		{"threshold", "", errThresholdInvalid},
		{"current_supply", "-1", errSupplyInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.field, func(t *testing.T) {
			v := validEditForm()
			v.Set(tt.field, tt.value)

			_, err := parseMedicationFormWithSupply(formRequest(v))
			if !errors.Is(err, tt.want) {
				t.Errorf("err = %v, want %v", err, tt.want)
			}
		})
	}
}
