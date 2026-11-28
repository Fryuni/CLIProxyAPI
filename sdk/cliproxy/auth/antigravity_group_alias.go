package auth

import (
	"slices"
	"strings"

	internalconfig "github.com/router-for-me/CLIProxyAPI/v8/internal/config"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/registry"
)

const antigravityAliasChannel = "antigravity"

// antigravityGroupAliases returns one built-in alias per Antigravity grouped
// model: the bare group name for the level-suffixed member the registry
// publishes, such as gemini-4-neon for gemini-4-neon-xhigh. The executor then
// switches to the member matching the requested thinking level.
//
// shortcut: a grouped member is recognized by an ID ending in one of its own
// thinking levels, read from the static registry; switch to the account's
// groupedModels if upstream ever publishes a group under another member name.
func antigravityGroupAliases() []internalconfig.OAuthModelAlias {
	models := registry.GetAntigravityModels()
	taken := make(map[string]struct{}, len(models))
	for _, model := range models {
		if model != nil {
			taken[strings.ToLower(model.ID)] = struct{}{}
		}
	}
	var aliases []internalconfig.OAuthModelAlias
	for _, model := range models {
		if model == nil || model.Thinking == nil {
			continue
		}
		id := strings.ToLower(model.ID)
		suffix := ""
		for _, level := range model.Thinking.Levels {
			if candidate := "-" + strings.ToLower(level); len(candidate) > len(suffix) && strings.HasSuffix(id, candidate) {
				suffix = candidate
			}
		}
		if len(suffix) < 2 || len(suffix) == len(id) {
			continue
		}
		group := model.ID[:len(model.ID)-len(suffix)]
		// A real model or an earlier member already owns this name.
		if _, exists := taken[strings.ToLower(group)]; exists {
			continue
		}
		taken[strings.ToLower(group)] = struct{}{}
		alias := internalconfig.OAuthModelAlias{Name: model.ID, Alias: group}
		if label := " (" + suffix[1:] + ")"; strings.HasSuffix(strings.ToLower(model.DisplayName), label) {
			alias.DisplayName = model.DisplayName[:len(model.DisplayName)-len(label)]
		}
		aliases = append(aliases, alias)
	}
	return aliases
}

// WithAntigravityGroupAliases appends the built-in group aliases to the
// configured aliases of the Antigravity channel. A configured alias keeps its
// name when both use it.
func WithAntigravityGroupAliases(channel string, aliases []internalconfig.OAuthModelAlias) []internalconfig.OAuthModelAlias {
	if channel != antigravityAliasChannel {
		return aliases
	}
	configured := make(map[string]struct{}, len(aliases))
	for _, entry := range aliases {
		configured[strings.ToLower(strings.TrimSpace(entry.Alias))] = struct{}{}
	}
	out := slices.Clone(aliases)
	for _, entry := range antigravityGroupAliases() {
		if _, exists := configured[strings.ToLower(entry.Alias)]; !exists {
			out = append(out, entry)
		}
	}
	return out
}
