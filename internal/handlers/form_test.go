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
