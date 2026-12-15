package nicknames

// GetNicknames returns a slice of nicknames for the given name.
// If no nicknames are found, it returns nil.
func GetNicknames(name string) []string {
	return nicknameMap[name]
}

// DataVersion returns the version (tag or branch) of the underlying
// nickname data used in this build.
func DataVersion() string {
	return dataVersion
}
