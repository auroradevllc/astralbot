package plugins

// Meta holds the plugin information for a plugin
// It can represent either a file plugin (filled by filename) or directory/archive plugin
// which is loaded via plugin.json
type Meta struct {
	Name string `json:"name"`
	Main string `json:"main"`
}
