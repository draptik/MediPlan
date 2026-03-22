package handlers

import (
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

func TestParseMedicationForm_ValidInput(t *testing.T) {
	r := formRequest(validForm())
	params, err := parseMedicationForm(r)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if params.Name != "MedA 100mg" {
		t.Errorf("Name = %q, want %q", params.Name, "MedA 100mg")
	}

	pkgSize, _ := params.PackageSize.Float64Value()
	if pkgSize.Float64 != 30 {
		t.Errorf("PackageSize = %v, want 30", pkgSize.Float64)
	}

	dose, _ := params.DailyDose.Float64Value()
	if dose.Float64 != 1 {
		t.Errorf("DailyDose = %v, want 1", dose.Float64)
	}

	if params.ReorderThresholdDays != 7 {
		t.Errorf("ReorderThresholdDays = %d, want 7", params.ReorderThresholdDays)
	}
}

func TestParseMedicationForm_FractionalDose(t *testing.T) {
	v := validForm()
	v.Set("dose", "0.5")

	params, err := parseMedicationForm(formRequest(v))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	dose, _ := params.DailyDose.Float64Value()
	if dose.Float64 != 0.5 {
		t.Errorf("DailyDose = %v, want 0.5", dose.Float64)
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
