package validator

import "testing"

func TestPhoneRxAndNormalization(t *testing.T) {
	accepted := []string{
		"0911223344",
		"0712345678",
		"+251911223344",
		"+251712345678",
		"0911 22 33 44",
		"0911-22-33-44",
	}

	for _, raw := range accepted {
		norm := NormalizePhone(raw)
		if !Matches(norm, PhoneRx) {
			t.Errorf("expected %q (normalized %q) to be accepted", raw, norm)
		}
	}

	refused := []string{
		"",
		"911223344",
		"09112233445",
		"0811223344",
		"091122334a",
		"+254712345678",
	}

	for _, raw := range refused {
		norm := NormalizePhone(raw)
		if Matches(norm, PhoneRx) {
			t.Errorf("expected %q (normalized %q) to be refused", raw, norm)
		}
	}
}

func TestInAndUnique(t *testing.T) {
	if !In("Bole", "Bole", "Kazanchis", "Piassa", "Megenagna") {
		t.Error("expected Bole to be in served areas")
	}
	if In("Ayat", "Bole", "Kazanchis", "Piassa", "Megenagna") {
		t.Error("expected Ayat not to be in served areas")
	}
	if !Unique([]string{"d1", "d2", "d3"}) {
		t.Error("expected unique slice to pass")
	}
	if Unique([]string{"d1", "d2", "d1"}) {
		t.Error("expected duplicate slice to fail")
	}
}
