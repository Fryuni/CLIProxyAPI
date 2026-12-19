package cliproxy

import (
	"testing"

	"github.com/router-for-me/CLIProxyAPI/v8/internal/config"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/registry"
	sdkauth "github.com/router-for-me/CLIProxyAPI/v8/sdk/auth"
	coreauth "github.com/router-for-me/CLIProxyAPI/v8/sdk/cliproxy/auth"
)

func TestAntigravityCatalogPublishesGroupedModelsUnderBareNames(t *testing.T) {
	aliases := coreauth.WithAntigravityGroupAliases("antigravity", nil)
	if len(aliases) == 0 {
		t.Fatal("static Antigravity catalog yields no group aliases")
	}
	grouped := make(map[string]bool, len(aliases))
	for _, alias := range aliases {
		grouped[alias.Name] = true
	}

	service := &Service{cfg: &config.Config{}}
	auth := antigravityTestAuth(t.Name(), "http://127.0.0.1:1")
	published := make(map[string]*ModelInfo)
	for _, model := range service.antigravityModelsForHints(auth, antigravityModelCapabilityHints{}) {
		published[model.ID] = model
	}

	for _, alias := range aliases {
		if published[alias.Name] != nil {
			t.Errorf("suffixed member %q is still published", alias.Name)
		}
		bare := published[alias.Alias]
		if bare == nil {
			t.Errorf("bare name %q is not published", alias.Alias)
			continue
		}
		if bare.Thinking == nil || len(bare.Thinking.Levels) == 0 {
			t.Errorf("bare name %q lost its reasoning levels", alias.Alias)
		}
	}
	for _, model := range registry.GetAntigravityModels() {
		if !grouped[model.ID] && published[model.ID] == nil {
			t.Errorf("ungrouped model %q is no longer published", model.ID)
		}
	}
}

func TestAntigravityExcludedMemberHidesItsBareName(t *testing.T) {
	alias := coreauth.WithAntigravityGroupAliases("antigravity", nil)[0]
	service := &Service{cfg: &config.Config{}}
	auth := antigravityTestAuth(t.Name(), "http://127.0.0.1:1")
	auth.Attributes["excluded_models"] = alias.Name

	for _, model := range service.antigravityModelsForHints(auth, antigravityModelCapabilityHints{}) {
		if model.ID == alias.Alias || model.ID == alias.Name {
			t.Fatalf("excluded member %q is still published as %q", alias.Name, model.ID)
		}
	}
}

func TestAntigravityNativeFamilyKeepsAccountRouting(t *testing.T) {
	auth := antigravityTestAuth(t.Name(), "http://127.0.0.1:1")
	hints := antigravityModelCapabilityHints{
		catalogModels: map[string]sdkauth.AntigravityCatalogModel{
			"gemini-4-carbon": {}, "gemini-4-neon-low": {},
		},
		ModelIDs: map[string]struct{}{
			"gemini-4-neon-xhigh": {}, "gemini-4-neon-low": {},
			"gemini-4-carbon": {}, "gemini-4-carbon-high": {},
		}}
	models := (&Service{cfg: &config.Config{}}).antigravityModelsForHints(auth, hints)
	reg := registry.GetGlobalRegistry()
	reg.RegisterClient(auth.ID, auth.Provider, models)
	t.Cleanup(func() { reg.UnregisterClient(auth.ID) })
	if !reg.ClientSupportsModel(auth.ID, "gemini-4-neon") || reg.ClientSupportsModel(auth.ID, "gemini-4-neon-xhigh") || reg.ClientSupportsModel(auth.ID, "gemini-4-neon-low") {
		t.Fatalf("expected only the bare Gemini family, got %v", models)
	}
	if !reg.ClientSupportsModel(auth.ID, "gemini-4-carbon") || !reg.ClientSupportsModel(auth.ID, "gemini-4-carbon-high") {
		t.Fatal("a real bare model must not hide an independent variant")
	}
	manager := coreauth.NewManager(nil, nil, nil)
	manager.SetOAuthModelAlias(nil)
	if got := manager.ResolveExecutionModel(auth, "gemini-4-neon(low)"); got != "gemini-4-neon(low)" {
		t.Fatalf("native family rewritten before account-specific selection: %q", got)
	}
}
