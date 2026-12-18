package nicknames

import "strings"

// GetNicknames returns a slice of nicknames for the given name.
// The name is matched case-insensitively and surrounding whitespace is
// ignored; the returned nicknames are always lowercase.
// If no nicknames are found, it returns nil.
func GetNicknames(name string) []string {
	return nicknameMap[strings.ToLower(strings.TrimSpace(name))]
}

// DataVersion returns the version (tag or branch) of the underlying
// nickname data used in this build.
func DataVersion() string {
	return dataVersion
}
