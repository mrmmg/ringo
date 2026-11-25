package phone

import "testing"

func TestNormalize(t *testing.T) {
	cases := map[string]string{
		"۱۰۴":               "104",
		"٠٩١٢ ٣٤٥-٦٧٨٩":     "09123456789",
		"0912 345 6789":     "09123456789",
		"+98 (21) 123.4567": "+98211234567",
		"0098212":           "+98212",
		"  102 ":            "102",
		"1+2":               "12",
		"":                  "",
		"*97":               "*97",
	}
	for in, want := range cases {
		if got := Normalize(in); got != want {
			t.Errorf("Normalize(%q)=%q want %q", in, got, want)
		}
	}
}
