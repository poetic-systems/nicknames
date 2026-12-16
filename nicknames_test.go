package nicknames

import (
	"fmt"
	"testing"
)

func TestGetNicknames(t *testing.T) {
	tests := []struct {
		name     string
		expected []string
	}{
		{
			name:     "aaron",
			expected: []string{"erin", "ron", "ronnie"},
		},
		{
			name:     "abbigail",
			expected: []string{"abbe", "abbey", "abbi", "abbie", "abby", "gail", "nabby"},
		},
		{
			name:     "Aaron",
			expected: []string{"erin", "ron", "ronnie"},
		},
		{
			name:     "  ABBIGAIL ",
			expected: []string{"abbe", "abbey", "abbi", "abbie", "abby", "gail", "nabby"},
		},
		{
			name:     "nonexistent",
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GetNicknames(tt.name)
			if len(got) != len(tt.expected) {
				t.Errorf("GetNicknames(%q) = %v, want %v", tt.name, got, tt.expected)
				return
			}
			for i := range got {
				if got[i] != tt.expected[i] {
					t.Errorf("GetNicknames(%q) = %v, want %v", tt.name, got, tt.expected)
					return
				}
			}
		})
	}
}

func TestDataVersion(t *testing.T) {
	version := DataVersion()
	if version == "" {
		t.Error("DataVersion() returned an empty string")
	}
	fmt.Printf("Current Data Version: %s\n", version)
}
