package cliproxy

import (
	"testing"

	"github.com/router-for-me/CLIProxyAPI/v8/internal/config"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/registry"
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

// aliasBareGroupModelsUnderMemberIDs also indexes each bare group model under
// its member ID, so upstream catalog tests find members the fork renames (ADR-0036).
func aliasBareGroupModelsUnderMemberIDs(byID map[string]*ModelInfo) {
	for _, alias := range coreauth.WithAntigravityGroupAliases("antigravity", nil) {
		if byID[alias.Name] == nil && byID[alias.Alias] != nil {
			byID[alias.Name] = byID[alias.Alias]
		}
	}
}
