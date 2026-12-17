package registrations

import "testing"

func TestValidateFieldValue(t *testing.T) {
	t.Parallel()
	if err := validateFieldValue("NUMBER", nil, "Age", "42"); err != nil {
		t.Fatalf("valid number rejected: %v", err)
	}
	if err := validateFieldValue("NUMBER", nil, "Age", "abc"); err == nil {
		t.Fatal("expected invalid number error")
	}
	if err := validateFieldValue("URL", nil, "GitHub", "https://github.com/nst"); err != nil {
		t.Fatalf("valid URL rejected: %v", err)
	}
	if err := validateFieldValue("URL", nil, "GitHub", "not-a-url"); err == nil {
		t.Fatal("expected invalid URL error")
	}
	if err := validateFieldValue("BOOLEAN", nil, "Consent", "true"); err != nil {
		t.Fatalf("valid boolean rejected: %v", err)
	}
	if err := validateFieldValue("BOOLEAN", nil, "Consent", "maybe"); err == nil {
		t.Fatal("expected invalid boolean error")
	}
	if err := validateFieldValue("SELECT", []string{"A", "B"}, "Track", "A"); err != nil {
		t.Fatalf("valid select rejected: %v", err)
	}
	if err := validateFieldValue("SELECT", []string{"A", "B"}, "Track", "C"); err == nil {
		t.Fatal("expected invalid select error")
	}
	if err := validateFieldValue("MULTISELECT", []string{"Go", "TS"}, "Skills", `["Go"]`); err != nil {
		t.Fatalf("valid multiselect rejected: %v", err)
	}
	if err := validateFieldValue("MULTISELECT", []string{"Go", "TS"}, "Skills", `["Rust"]`); err == nil {
		t.Fatal("expected invalid multiselect error")
	}
}
