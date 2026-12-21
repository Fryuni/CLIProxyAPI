package registry

import "testing"

func TestAvailableModelsKeepsHealthyProviderDuringCredentialQuota(t *testing.T) {
	r := newTestModelRegistry()
	model := &ModelInfo{ID: "gpt-5.6-luna", OwnedBy: "openai", Type: "openai"}
	r.RegisterClient("healthy-api-provider", "codex", []*ModelInfo{model})
	r.RegisterClient("exhausted-oauth-account", "codex", []*ModelInfo{model})
	_, epoch := r.GetModelsAndEpochForClient("exhausted-oauth-account")
	if !r.ApplyClientModelProjections("exhausted-oauth-account", epoch, 1, []ClientModelProjection{{
		ModelID: model.ID, Suspended: true, SuspendReason: "credential_quota", QuotaExceeded: true,
	}}) {
		t.Fatal("failed to apply the observed OAuth quota state")
	}
	if got := r.GetAvailableModels("openai"); len(got) != 1 {
		t.Errorf("/v1/models hid a model with a healthy API provider: got %v", got)
	}
	if got := r.GetAvailableModelsByProvider("codex"); len(got) != 1 {
		t.Errorf("provider catalog hid a model with a healthy API provider: got %v", got)
	}
	if got := r.GetAvailableModelInfos(); len(got) != 1 {
		t.Errorf("metadata catalog hid a model with a healthy API provider: got %v", got)
	}
	if got := r.GetModelCount(model.ID); got != 1 {
		t.Errorf("healthy API provider count = %d, want 1", got)
	}
	_, epoch = r.GetModelsAndEpochForClient("healthy-api-provider")
	if !r.ApplyClientModelProjections("healthy-api-provider", epoch, 1, []ClientModelProjection{{
		ModelID: model.ID, Suspended: true, SuspendReason: "manual",
	}}) {
		t.Fatal("failed to suspend the second provider")
	}
	if got := r.GetAvailableModels("openai"); len(got) != 1 {
		t.Errorf("catalog lost the only enabled provider during cooldown: %v", got)
	}
	if got := r.GetAvailableModelsByProvider("codex"); len(got) != 1 {
		t.Errorf("provider catalog lost the only enabled provider during cooldown: %v", got)
	}
	if got := r.GetModelCount(model.ID); got != 0 {
		t.Errorf("unavailable provider count = %d, want 0", got)
	}
}

func TestSharedModelDiscoveryUsesOfferingClientMetadata(t *testing.T) {
	r := newTestModelRegistry()
	r.RegisterClient("cooling", "codex", []*ModelInfo{{ID: "shared", OwnedBy: "active"}})
	r.RegisterClient("denied", "xai", []*ModelInfo{{
		ID: "shared", OwnedBy: "denied", SupportsWebSearch: true, NativeCapabilities: testNativeCapabilities(new(true)),
	}})
	r.SuspendClientModel("cooling", "shared", "quota")
	if models := r.GetAvailableModels("openai"); len(models) != 1 || models[0]["owned_by"] != "denied" {
		t.Fatalf("expected latest registered owner before suspension, got %v", models)
	}
	check := func() {
		t.Helper()
		if models := r.GetAvailableModels("openai"); len(models) != 1 || models[0]["owned_by"] != "active" {
			t.Errorf("unexpected discovery metadata: %v", models)
		}
		infos := r.GetAvailableModelInfos()
		if len(infos) != 1 || infos[0].OwnedBy != "active" || infos[0].SupportsWebSearch || infos[0].NativeCapabilities != nil {
			t.Error("discovery used metadata from an unavailable client")
		}
	}
	r.SuspendClientModel("denied", "shared", "unauthorized")
	check()
	r.UnregisterClient("denied")
	check()
}
