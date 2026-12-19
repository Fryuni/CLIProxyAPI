package auth

import (
	"slices"
	"strings"
	"testing"

	internalconfig "github.com/router-for-me/CLIProxyAPI/v8/internal/config"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/registry"
)

func TestAntigravityGroupAliasesNameOnlyLevelSuffixedMembers(t *testing.T) {
	static := make(map[string]*registry.ModelInfo)
	for _, model := range registry.GetAntigravityModels() {
		static[model.ID] = model
	}
	aliases := antigravityGroupAliases()
	if len(aliases) == 0 {
		t.Fatal("static Antigravity catalog yields no group aliases")
	}
	for _, alias := range aliases {
		member := static[alias.Name]
		if member == nil || member.Thinking == nil {
			t.Fatalf("alias %q targets %q, which is not a static thinking model", alias.Alias, alias.Name)
		}
		level := strings.TrimPrefix(alias.Name, alias.Alias+"-")
		if level == alias.Name || !slices.Contains(member.Thinking.Levels, level) {
			t.Fatalf("alias %q -> %q does not strip one of the member's levels %v", alias.Alias, alias.Name, member.Thinking.Levels)
		}
		if static[alias.Alias] != nil {
			t.Fatalf("alias %q shadows a static model", alias.Alias)
		}
		if strings.HasSuffix(strings.ToLower(alias.DisplayName), "("+level+")") {
			t.Fatalf("alias %q display name %q keeps the level label", alias.Alias, alias.DisplayName)
		}
	}
}

func TestBareAntigravityGroupNameResolvesToPublishedMember(t *testing.T) {
	alias := antigravityGroupAliases()[0]
	auth := &Auth{ID: t.Name(), Provider: "antigravity"}
	reg := registry.GetGlobalRegistry()
	reg.RegisterClient(auth.ID, auth.Provider, []*registry.ModelInfo{{ID: alias.Alias, OAuthAlias: alias.Alias, OAuthAliasSource: alias.Name}})
	t.Cleanup(func() { reg.UnregisterClient(auth.ID) })

	manager := NewManager(nil, nil, nil)
	manager.SetOAuthModelAlias(nil)
	if got := manager.ResolveExecutionModel(auth, alias.Alias+"(low)"); got != alias.Name+"(low)" {
		t.Fatalf("ResolveExecutionModel(%q) = %q, want %q", alias.Alias+"(low)", got, alias.Name+"(low)")
	}
	if got := manager.ResolveExecutionModel(&Auth{ID: "claude", Provider: "claude"}, alias.Alias); got != alias.Alias {
		t.Fatalf("non-Antigravity credential resolved %q to %q", alias.Alias, got)
	}

	// A configured alias that reuses the bare name keeps its own target.
	manager.SetOAuthModelAlias(map[string][]internalconfig.OAuthModelAlias{
		"antigravity": {{Name: "configured-target", Alias: alias.Alias}},
	})
	if got := manager.ResolveExecutionModel(auth, alias.Alias); got != "configured-target" {
		t.Fatalf("configured alias lost to the built-in one: got %q", got)
	}
}
