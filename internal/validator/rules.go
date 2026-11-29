package validator

import (
	"regexp"
	"strings"
)

// MaxOrderSantim caps dish/item amounts at 5,000.00 ETB (500,000 santim) to block typos.
const MaxOrderSantim = 5_000_00

// PhoneRx matches Ethiopian mobile numbers starting with 09 or 07 followed by eight digits.
var PhoneRx = regexp.MustCompile(`^0[79][0-9]{8}$`)

// NormalizePhone strips spaces/hyphens and converts a leading +251 prefix to 0.
func NormalizePhone(raw string) string {
	s := strings.TrimSpace(raw)
	s = strings.ReplaceAll(s, " ", "")
	s = strings.ReplaceAll(s, "-", "")
	if strings.HasPrefix(s, "+251") {
		s = "0" + strings.TrimPrefix(s, "+251")
	}
	return s
}
