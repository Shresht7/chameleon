package palette

import "testing"

func TestValidateAndNormalizeColorHex(t *testing.T) {
	testCases := []struct {
		desc    string
		color   string
		want    string
		wantErr bool
	}{
		{"valid hex with #", "#3e92ed", "#3e92ed", false},
		{"valid hex without #", "ff9e17", "#ff9e17", false},
		{"invalid hex too short", "#FFF", "", true},
		{"invalid hex too long", "#FFFFFFFF", "", true},
		{"invalid hex non-hex characters", "#GGHHII", "", true},
		{"valid hex lowercase", "#abcdef", "#abcdef", false},
		{"valid hex mixed case", "#AbCdEf", "#AbCdEf", false},
	}

	for _, testCase := range testCases {
		t.Run(testCase.desc, func(t *testing.T) {
			got, err := validateAndNormalizeColorHex(testCase.color)
			if (err != nil) != testCase.wantErr {
				t.Errorf("validateAndNormalizeColorHex(%q) error = %v, wantErr %v", testCase.color, err, testCase.wantErr)
				return
			}
			if got != testCase.want {
				t.Errorf("validateAndNormalizeColorHex(%q) = %q, want %q", testCase.color, got, testCase.want)
			}
		})
	}
}
