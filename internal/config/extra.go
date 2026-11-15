package config

// knownPluginFields lists the plugin properties that are handled by the
// PluginConfig struct itself. Every other property is considered
// plugin-specific configuration and ends up in Extra.
var knownPluginFields = map[string]bool{"name": true, "external": true}

// collectExtra stores the plugin properties that are not covered by
// knownPluginFields in p.Extra.
func (p *PluginConfig) collectExtra(raw map[string]any) {
	extra := make(map[string]any)
	for key, value := range raw {
		if !knownPluginFields[key] {
			extra[key] = value
		}
	}
	p.Extra = extra
}
