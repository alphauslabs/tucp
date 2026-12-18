package invoice

import "testing"

func TestNormalizeOrgIds(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"", ""},
		{" ,  , ", ""},
		{" MSP-a ", "MSP-a"},
		{"MSP-a, MSP-b , , org-123 ", "MSP-a,MSP-b,org-123"},
	}
	for _, tc := range tests {
		if got := normalizeOrgIds(tc.in); got != tc.want {
			t.Errorf("normalizeOrgIds(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
