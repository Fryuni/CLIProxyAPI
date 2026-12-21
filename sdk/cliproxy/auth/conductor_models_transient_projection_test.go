package auth

import (
	"context"
	"net/http"
	"testing"
	"testing/synctest"
	"time"

	internalconfig "github.com/router-for-me/CLIProxyAPI/v8/internal/config"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/registry"
)

func openAIListedModelSet(models []map[string]any) map[string]bool {
	out := make(map[string]bool, len(models))
	for _, m := range models {
		if id, _ := m["id"].(string); id != "" {
			out[id] = true
		}
	}
	return out
}

func TestManager_ClientModelProjection_TransientCooldownExpiresWithForkedAlias(t *testing.T) {
	previousCooldown := transientErrorCooldownSeconds.Load()
	transientErrorCooldownSeconds.Store(0)
	t.Cleanup(func() { transientErrorCooldownSeconds.Store(previousCooldown) })

	m := NewManager(nil, nil, nil)
	m.SetOAuthModelAlias(map[string][]internalconfig.OAuthModelAlias{
		"xai": {{
			Name:         "grok-4.7",
			Alias:        "grok-4.7-cp",
			Fork:         true,
			ForceMapping: true,
		}},
	})

	auth := &Auth{
		ID:       "xai-transient-7421",
		Provider: "xai",
		Status:   StatusActive,
	}
	if _, errRegister := m.Register(context.Background(), auth); errRegister != nil {
		t.Fatalf("register auth: %v", errRegister)
	}

	reg := registry.GetGlobalRegistry()
	nowUnix := time.Now().Unix()
	reg.RegisterClient(auth.ID, "xai", []*registry.ModelInfo{
		{ID: "grok-4.7", OwnedBy: "xai", Created: nowUnix},
		{ID: "grok-4.7-cp", OwnedBy: "xai", Created: nowUnix},
		{ID: "grok-4.6", OwnedBy: "xai", Created: nowUnix},
	})
	t.Cleanup(func() { reg.UnregisterClient(auth.ID) })

	m.MarkResult(context.Background(), Result{
		AuthID:   auth.ID,
		Provider: "xai",
		Model:    "grok-4.7",
		Success:  false,
		Error: &Error{
			HTTPStatus: http.StatusRequestTimeout,
			Message:    "xai stream error: stream disconnected",
		},
	})

	snap, ok := m.GetByID(auth.ID)
	if !ok || snap == nil {
		t.Fatal("expected auth snapshot after MarkResult")
	}
	state := existingModelState(snap, "grok-4.7")
	if state == nil || !state.Unavailable || state.NextRetryAfter.IsZero() {
		t.Fatalf("expected active transient model cooldown, got %+v", state)
	}

	listedDuring := openAIListedModelSet(reg.GetAvailableModels("openai"))
	if !listedDuring["grok-4.7"] || !listedDuring["grok-4.7-cp"] {
		t.Fatalf("expected grok-4.7 and grok-4.7-cp to stay listed during live transient cooldown, got %v", listedDuring)
	}
	if !listedDuring["grok-4.6"] {
		t.Fatalf("expected unaffected sibling grok-4.6 to remain listed, got %v", listedDuring)
	}

	during := state.NextRetryAfter.Add(-time.Second)
	after := state.NextRetryAfter.Add(time.Second)

	for _, modelID := range []string{"grok-4.7", "grok-4.7-cp"} {
		selectionModel := m.selectionModelForAuth(snap, modelID)
		blockedDuring, _, _ := isAuthBlockedForModel(snap, selectionModel, during)
		if !blockedDuring {
			t.Fatalf("expected selector to block %s during transient cooldown", modelID)
		}
		projDuring := m.clientModelProjectionForAuth(snap, modelID, during)
		if !projDuring.Suspended {
			t.Fatalf("expected %s to be projected suspended during transient cooldown: %+v", modelID, projDuring)
		}
		if !projDuring.SuspendUntil.Equal(state.NextRetryAfter) {
			t.Fatalf("expected %s SuspendUntil=%v, got %v", modelID, state.NextRetryAfter, projDuring.SuspendUntil)
		}

		blockedAfter, _, _ := isAuthBlockedForModel(snap, selectionModel, after)
		if blockedAfter {
			t.Fatalf("expected selector to unblock %s after transient cooldown expired", modelID)
		}
		projAfter := m.clientModelProjectionForAuth(snap, modelID, after)
		if projAfter.Suspended {
			t.Fatalf("expected %s projection Suspended=false once NextRetryAfter passed, got %+v", modelID, projAfter)
		}
		if !projAfter.SuspendUntil.IsZero() {
			t.Fatalf("expected %s SuspendUntil to be zero once expired, got %v", modelID, projAfter.SuspendUntil)
		}
	}

	// Simulate the recorded transient deadline now lying in the past without a
	// new MarkResult or credential refresh: /v1/models must list both models.
	epoch := reg.ClientRegistrationEpoch(auth.ID)
	staleUntil := time.Now().Add(-time.Second)
	if !reg.ApplyClientModelProjections(auth.ID, epoch, snap.Generation, []registry.ClientModelProjection{
		{ModelID: "grok-4.7", Suspended: true, SuspendReason: "xai stream error: stream disconnected", SuspendUntil: staleUntil},
		{ModelID: "grok-4.7-cp", Suspended: true, SuspendReason: "xai stream error: stream disconnected", SuspendUntil: staleUntil},
		{ModelID: "grok-4.6"},
	}) {
		t.Fatal("projection with past deadline rejected")
	}
	listedAfter := openAIListedModelSet(reg.GetAvailableModels("openai"))
	if !listedAfter["grok-4.7"] || !listedAfter["grok-4.7-cp"] || !listedAfter["grok-4.6"] {
		t.Fatalf("expected /v1/models to list grok-4.7 and grok-4.7-cp after deadline passed, got %v", listedAfter)
	}
}

func TestManager_ClientModelProjection_OpenEndedAuthGatesStayUnbounded(t *testing.T) {
	now := time.Now()
	transientUntil := now.Add(time.Minute)
	m := NewManager(nil, nil, nil)

	cases := []struct {
		name string
		auth *Auth
	}{
		{
			name: "disabled_auth_with_model_transient_deadline",
			auth: &Auth{
				ID:       "disabled-with-transient",
				Provider: "xai",
				Disabled: true,
				Status:   StatusDisabled,
				ModelStates: map[string]*ModelState{
					"grok-4.7": {
						Unavailable:    true,
						Status:         StatusError,
						StatusMessage:  "xai stream error: stream disconnected",
						NextRetryAfter: transientUntil,
					},
				},
			},
		},
		{
			name: "disabled_auth_with_active_model_quota",
			auth: &Auth{
				ID:       "disabled-with-quota",
				Provider: "xai",
				Disabled: true,
				Status:   StatusDisabled,
				ModelStates: map[string]*ModelState{
					"grok-4.7": {
						Unavailable:    true,
						Status:         StatusError,
						NextRetryAfter: transientUntil,
						Quota: QuotaState{
							Exceeded:      true,
							Reason:        "quota",
							NextRecoverAt: transientUntil,
						},
					},
				},
			},
		},
		{
			name: "disabled_auth_with_auth_level_deadline",
			auth: &Auth{
				ID:             "disabled-auth-level",
				Provider:       "xai",
				Disabled:       true,
				Unavailable:    true,
				NextRetryAfter: transientUntil,
			},
		},
		{
			name: "terminal_unauthorized_auth_without_model_state",
			auth: &Auth{
				ID:          "unauthorized-no-model-state",
				Provider:    "xai",
				Unavailable: true,
				Status:      StatusError,
				LastError: &Error{
					HTTPStatus: http.StatusUnauthorized,
					Code:       "unauthorized",
					Message:    "refresh token invalid",
				},
			},
		},
		{
			name: "terminal_unauthorized_auth_with_model_transient_deadline",
			auth: &Auth{
				ID:          "unauthorized-with-transient",
				Provider:    "xai",
				Unavailable: true,
				Status:      StatusError,
				LastError: &Error{
					HTTPStatus: http.StatusUnauthorized,
					Code:       "unauthorized",
					Message:    "refresh token invalid",
				},
				ModelStates: map[string]*ModelState{
					"grok-4.7": {
						Unavailable:    true,
						Status:         StatusError,
						StatusMessage:  "xai stream error: stream disconnected",
						NextRetryAfter: transientUntil,
					},
				},
			},
		},
		{
			name: "disabled_model_under_credential_quota",
			auth: &Auth{
				ModelStates: map[string]*ModelState{
					"grok-4.7": {
						Quota:                 QuotaState{Exceeded: true, Reason: "credential_quota", NextRecoverAt: transientUntil},
						credentialQuotaShadow: &ModelState{Status: StatusDisabled},
					},
				},
			},
		},
		{
			name: "disabled_model_state_with_transient_deadline",
			auth: &Auth{
				ID:       "model-disabled-with-transient",
				Provider: "xai",
				Status:   StatusActive,
				ModelStates: map[string]*ModelState{
					"grok-4.7": {
						Unavailable:    true,
						Status:         StatusDisabled,
						StatusMessage:  "model disabled",
						NextRetryAfter: transientUntil,
					},
				},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			proj := m.clientModelProjectionForAuth(tc.auth, "grok-4.7", now)
			if !proj.Suspended {
				t.Fatalf("expected Suspended=true, got %+v", proj)
			}
			if !proj.SuspendUntil.IsZero() {
				t.Fatalf("open-ended gate must not carry finite SuspendUntil, got %v", proj.SuspendUntil)
			}
			if proj.SuspendReason == "quota" || proj.SuspendReason == "credential_quota" {
				t.Fatalf("open-ended disabled/unauthorized gate must not carry quota SuspendReason, got %q", proj.SuspendReason)
			}
		})
	}
}

func TestManager_ClientModelProjection_CredentialQuotaIgnoresExpiredModelTransientError(t *testing.T) {
	now := time.Now()
	recoverAt := now.Add(time.Hour)
	m := NewManager(nil, nil, nil)
	auth := &Auth{
		ID:       "xai-cred-quota-stale-transient",
		Provider: "xai",
		Status:   StatusError,
		Quota: QuotaState{
			Exceeded:      true,
			Reason:        "credential_quota",
			NextRecoverAt: recoverAt,
		},
		ModelStates: map[string]*ModelState{
			"grok-4.7": {
				Unavailable:    true,
				Status:         StatusError,
				StatusMessage:  "xai stream error: stream disconnected",
				NextRetryAfter: now.Add(-time.Minute),
				LastError: &Error{
					HTTPStatus: http.StatusRequestTimeout,
					Message:    "xai stream error: stream disconnected",
				},
			},
		},
	}

	proj := m.clientModelProjectionForAuth(auth, "grok-4.7", now)
	if !proj.Suspended {
		t.Fatalf("expected model under live credential_quota to be suspended, got %+v", proj)
	}
	if proj.SuspendReason != "credential_quota" {
		t.Fatalf("expected SuspendReason=%q so sole-credential quota stays listed, got %q", "credential_quota", proj.SuspendReason)
	}
	if !proj.SuspendUntil.Equal(recoverAt) {
		t.Fatalf("expected SuspendUntil=%v, got %v", recoverAt, proj.SuspendUntil)
	}

	// Sibling model with no ModelState entry also inherits the credential_quota deadline.
	siblingProj := m.clientModelProjectionForAuth(auth, "grok-4.6", now)
	if !siblingProj.Suspended || siblingProj.SuspendReason != "credential_quota" || !siblingProj.SuspendUntil.Equal(recoverAt) {
		t.Fatalf("unexpected sibling projection under credential_quota: %+v", siblingProj)
	}
}

func TestManager_ClientModelProjection_CredentialQuotaExtendsShortNonQuotaModelError(t *testing.T) {
	now := time.Now()
	credQuotaUntil := now.Add(time.Hour)
	shortErrUntil := now.Add(5 * time.Second)
	m := NewManager(nil, nil, nil)

	auth := &Auth{
		ID:       "xai-cred-quota-short-err-8777",
		Provider: "xai",
		Status:   StatusError,
		Quota: QuotaState{
			Exceeded:      true,
			Reason:        "credential_quota",
			NextRecoverAt: credQuotaUntil,
		},
		ModelStates: map[string]*ModelState{
			"grok-4.7-issue-8777": {
				Unavailable:    true,
				Status:         StatusError,
				StatusMessage:  "error",
				NextRetryAfter: shortErrUntil,
				LastError: &Error{
					HTTPStatus: http.StatusInternalServerError,
					Message:    "error",
				},
			},
		},
	}

	// Selector blocks the model until the longer credential_quota deadline.
	blocked, _, blockedUntil := isAuthBlockedForModel(auth, "grok-4.7-issue-8777", now)
	if !blocked || !blockedUntil.Equal(credQuotaUntil) {
		t.Fatalf("selector blocked=%v until=%v, want blocked=true until=%v", blocked, blockedUntil, credQuotaUntil)
	}

	proj := m.clientModelProjectionForAuth(auth, "grok-4.7-issue-8777", now)
	if !proj.Suspended {
		t.Fatalf("expected Suspended=true, got %+v", proj)
	}
	if !proj.QuotaExceeded {
		t.Fatalf("expected QuotaExceeded=true under active credential_quota, got %+v", proj)
	}
	if !proj.SuspendUntil.Equal(credQuotaUntil) {
		t.Fatalf("expected SuspendUntil=%v (credential_quota), got %v", credQuotaUntil, proj.SuspendUntil)
	}
	if proj.SuspendReason != "credential_quota" {
		t.Fatalf("expected SuspendReason=%q so sole-credential quota stays listed for the 60m window, got %q", "credential_quota", proj.SuspendReason)
	}

	// Verify registry keeps the sole-credential model listed while counting it unavailable and quota-exceeded.
	reg := registry.GetGlobalRegistry()
	nowUnix := now.Unix()
	reg.RegisterClient(auth.ID, "xai", []*registry.ModelInfo{
		{ID: "grok-4.7-issue-8777", OwnedBy: "xai", Created: nowUnix},
		{ID: "grok-4.6-issue-8777", OwnedBy: "xai", Created: nowUnix},
	})
	t.Cleanup(func() { reg.UnregisterClient(auth.ID) })

	siblingProj := m.clientModelProjectionForAuth(auth, "grok-4.6-issue-8777", now)
	if !siblingProj.Suspended || !siblingProj.QuotaExceeded || siblingProj.SuspendReason != "credential_quota" || !siblingProj.SuspendUntil.Equal(credQuotaUntil) {
		t.Fatalf("unexpected sibling projection under credential_quota: %+v", siblingProj)
	}

	epoch := reg.ClientRegistrationEpoch(auth.ID)
	if !reg.ApplyClientModelProjections(auth.ID, epoch, 1, []registry.ClientModelProjection{proj, siblingProj}) {
		t.Fatal("expected ApplyClientModelProjections to accept projections")
	}
	if !reg.IsModelSuspendedForClient(auth.ID, "grok-4.7-issue-8777") || !reg.IsModelQuotaExceededForClient(auth.ID, "grok-4.7-issue-8777") {
		t.Fatal("expected model with short non-quota error under credential_quota to be suspended and quota-exceeded in registry")
	}
	if !reg.IsModelSuspendedForClient(auth.ID, "grok-4.6-issue-8777") || !reg.IsModelQuotaExceededForClient(auth.ID, "grok-4.6-issue-8777") {
		t.Fatal("expected unseeded sibling model under credential_quota to be suspended and quota-exceeded in registry")
	}
	if got := reg.GetModelCount("grok-4.7-issue-8777"); got != 0 {
		t.Fatalf("GetModelCount(grok-4.7-issue-8777) = %d, want 0", got)
	}
	listed := openAIListedModelSet(reg.GetAvailableModels("openai"))
	if !listed["grok-4.7-issue-8777"] || !listed["grok-4.6-issue-8777"] {
		t.Fatalf("expected sole-credential quota models to remain listed in /v1/models, got grok-4.7=%v grok-4.6=%v", listed["grok-4.7-issue-8777"], listed["grok-4.6-issue-8777"])
	}

	// Auth with no ModelStates entry at all also reports QuotaExceeded=true under credential_quota.
	noStatesAuth := &Auth{
		ID:       "xai-cred-quota-no-states-8777",
		Provider: "xai",
		Status:   StatusError,
		Quota: QuotaState{
			Exceeded:      true,
			Reason:        "credential_quota",
			NextRecoverAt: credQuotaUntil,
		},
	}
	noStatesProj := m.clientModelProjectionForAuth(noStatesAuth, "grok-4.7-issue-8777", now)
	if !noStatesProj.Suspended || !noStatesProj.QuotaExceeded || noStatesProj.SuspendReason != "credential_quota" || !noStatesProj.SuspendUntil.Equal(credQuotaUntil) {
		t.Fatalf("unexpected no-ModelStates projection under credential_quota: %+v", noStatesProj)
	}
}

func TestManager_ClientModelProjection_CredentialQuotaPreservesLongerNonQuotaBlocks(t *testing.T) {
	now := time.Now()
	credQuotaUntil := now.Add(time.Hour)
	m := NewManager(nil, nil, nil)

	t.Run("longer_model_non_quota_error_keeps_deadline_and_reason", func(t *testing.T) {
		longerModelUntil := now.Add(12 * time.Hour)
		auth := &Auth{
			ID:       "xai-cred-quota-longer-model-err",
			Provider: "xai",
			Status:   StatusError,
			Quota: QuotaState{
				Exceeded:      true,
				Reason:        "credential_quota",
				NextRecoverAt: credQuotaUntil,
			},
			ModelStates: map[string]*ModelState{
				"grok-4.7": {
					Unavailable:    true,
					Status:         StatusError,
					StatusMessage:  "model_not_supported",
					NextRetryAfter: longerModelUntil,
				},
			},
		}

		proj := m.clientModelProjectionForAuth(auth, "grok-4.7", now)
		if !proj.Suspended || !proj.QuotaExceeded {
			t.Fatalf("expected Suspended=true and QuotaExceeded=true, got %+v", proj)
		}
		if !proj.SuspendUntil.Equal(longerModelUntil) {
			t.Fatalf("expected SuspendUntil=%v, got %v", longerModelUntil, proj.SuspendUntil)
		}
		if proj.SuspendReason != "model_not_supported" {
			t.Fatalf("expected SuspendReason=%q to preserve longer non-quota block, got %q", "model_not_supported", proj.SuspendReason)
		}
	})

	t.Run("longer_credential_retry_keeps_non_quota_reason", func(t *testing.T) {
		shortErrUntil := now.Add(5 * time.Second)
		longerCredRetryUntil := now.Add(2 * time.Hour)
		auth := &Auth{
			ID:                   "xai-cred-quota-longer-cred-retry",
			Provider:             "xai",
			Status:               StatusError,
			credentialRetryAfter: longerCredRetryUntil,
			Quota: QuotaState{
				Exceeded:      true,
				Reason:        "credential_quota",
				NextRecoverAt: credQuotaUntil,
			},
			ModelStates: map[string]*ModelState{
				"grok-4.7": {
					Unavailable:    true,
					Status:         StatusError,
					StatusMessage:  "error",
					NextRetryAfter: shortErrUntil,
				},
			},
		}

		proj := m.clientModelProjectionForAuth(auth, "grok-4.7", now)
		if !proj.Suspended || !proj.QuotaExceeded {
			t.Fatalf("expected Suspended=true and QuotaExceeded=true, got %+v", proj)
		}
		if !proj.SuspendUntil.Equal(longerCredRetryUntil) {
			t.Fatalf("expected SuspendUntil=%v, got %v", longerCredRetryUntil, proj.SuspendUntil)
		}
		if proj.SuspendReason == "quota" || proj.SuspendReason == "credential_quota" {
			t.Fatalf("longer non-quota credentialRetryAfter must not be labeled as quota, got %q", proj.SuspendReason)
		}
	})

	t.Run("open_ended_credential_quota_overrides_short_non_quota_error", func(t *testing.T) {
		shortErrUntil := now.Add(5 * time.Second)
		auth := &Auth{
			ID:       "xai-open-ended-cred-quota",
			Provider: "xai",
			Status:   StatusError,
			Quota: QuotaState{
				Exceeded: true,
				Reason:   "credential_quota",
			},
			ModelStates: map[string]*ModelState{
				"grok-4.7": {
					Unavailable:    true,
					Status:         StatusError,
					StatusMessage:  "error",
					NextRetryAfter: shortErrUntil,
				},
			},
		}

		proj := m.clientModelProjectionForAuth(auth, "grok-4.7", now)
		if !proj.Suspended || !proj.QuotaExceeded || !proj.SuspendUntil.IsZero() {
			t.Fatalf("expected open-ended Suspended=true QuotaExceeded=true SuspendUntil=zero, got %+v", proj)
		}
		if proj.SuspendReason != "credential_quota" {
			t.Fatalf("expected SuspendReason=%q, got %q", "credential_quota", proj.SuspendReason)
		}
	})

	t.Run("open_ended_model_non_quota_error_not_reclassified_by_finite_credential_quota", func(t *testing.T) {
		auth := &Auth{
			ID:       "xai-open-ended-model-err",
			Provider: "xai",
			Status:   StatusError,
			Quota: QuotaState{
				Exceeded:      true,
				Reason:        "credential_quota",
				NextRecoverAt: credQuotaUntil,
			},
			ModelStates: map[string]*ModelState{
				"grok-4.7": {
					Unavailable:   true,
					Status:        StatusError,
					StatusMessage: "permanent_error",
				},
			},
		}

		proj := m.clientModelProjectionForAuth(auth, "grok-4.7", now)
		if !proj.Suspended || !proj.QuotaExceeded || !proj.SuspendUntil.IsZero() {
			t.Fatalf("expected open-ended Suspended=true QuotaExceeded=true SuspendUntil=zero, got %+v", proj)
		}
		if proj.SuspendReason != "permanent_error" {
			t.Fatalf("expected open-ended non-quota model error to keep SuspendReason=%q, got %q", "permanent_error", proj.SuspendReason)
		}
	})
}

func TestModelDiscoveryRejectsUnavailableOfferingsUntilRetry(t *testing.T) {
	now := time.Now()
	retry := now.Add(time.Hour)
	m := NewManager(nil, nil, nil)
	reg := registry.GetGlobalRegistry()
	auth := &Auth{
		ID:             t.Name(),
		Provider:       "codex",
		Status:         StatusError,
		Unavailable:    true,
		NextRetryAfter: retry,
		Quota:          QuotaState{Exceeded: true, Reason: "quota", NextRecoverAt: now.Add(time.Minute)},
	}
	model := t.Name() + "-model"
	reg.RegisterClient(auth.ID, auth.Provider, []*registry.ModelInfo{{ID: model}})
	t.Cleanup(func() { reg.UnregisterClient(auth.ID) })
	epoch := reg.ClientRegistrationEpoch(auth.ID)
	for i, status := range []int{http.StatusUnauthorized, http.StatusNotFound, http.StatusServiceUnavailable} {
		auth.LastError = &Error{HTTPStatus: status, Message: "upstream failure"}
		proj := m.clientModelProjectionForAuth(auth, model, now)
		if !reg.ApplyClientModelProjections(auth.ID, epoch, uint64(i+1), []registry.ClientModelProjection{proj}) {
			t.Fatal("projection rejected")
		}
		if listed := openAIListedModelSet(reg.GetAvailableModels("openai"))[model]; listed != (status == http.StatusServiceUnavailable) {
			t.Errorf("HTTP %d during cooldown, listed = %v", status, listed)
		}
	}
}

func TestModelDiscoveryPreservesRejectionsDuringQuota(t *testing.T) {
	withQuotaCooldownEnabled(t)
	m := NewManager(nil, nil, nil)
	reg := registry.GetGlobalRegistry()
	models := []string{"discovery-denied", "discovery-challenge", "discovery-unsupported", "discovery-billing", "discovery-sibling"}
	auth := registerIssue7731Auth(t, m, t.Name(), "codex", "test-token", models)
	retry := time.Minute
	for i, failure := range []*Error{
		{HTTPStatus: http.StatusForbidden, Message: "permission denied"},
		{HTTPStatus: http.StatusForbidden, Message: "cloudflare challenge required"},
		{HTTPStatus: http.StatusNotFound, Message: "model not supported"},
		{HTTPStatus: http.StatusPaymentRequired, Message: "payment required"},
	} {
		m.MarkResult(t.Context(), Result{AuthID: auth.ID, Provider: auth.Provider, Model: models[i], Error: failure, RetryAfter: &retry})
	}
	check := func() {
		t.Helper()
		listed := openAIListedModelSet(reg.GetAvailableModels("openai"))
		for _, model := range models {
			want := model != "discovery-denied" && model != "discovery-unsupported"
			if listed[model] != want {
				t.Errorf("%s listed = %v", model, listed[model])
			}
		}
	}
	check()
	before, _ := m.GetByID(auth.ID)
	denied := "discovery-denied"
	modelQuota := quotaResult(auth.ID, denied)
	modelQuota.RetryAfter = new(time.Hour)
	m.MarkResult(t.Context(), modelQuota)
	check()
	current, _ := m.GetByID(auth.ID)
	rejectionEnd := before.ModelStates[denied].NextRetryAfter
	quotaEnd := current.ModelStates[denied].Quota.NextRecoverAt
	during := m.clientModelProjectionForAuth(current, denied, time.Now())
	if !during.HiddenUntil.Equal(rejectionEnd) || !during.SuspendUntil.Equal(quotaEnd) || !quotaEnd.After(rejectionEnd) {
		t.Fatalf("same-model quota lost rejection or retry deadline: %+v", during)
	}
	atRetry := m.clientModelProjectionForAuth(current, denied, rejectionEnd)
	if !atRetry.HiddenUntil.IsZero() || !atRetry.SuspendUntil.Equal(quotaEnd) || atRetry.SuspendReason != "quota" {
		t.Fatalf("expected only the model quota after rejection expires: %+v", atRetry)
	}

	quota := quotaResult(auth.ID, "discovery-sibling")
	quota.CredentialScope = true
	quota.RetryAfter = new(time.Hour)
	m.MarkResult(t.Context(), quota)
	check()
	after, _ := m.GetByID(auth.ID)
	model := "discovery-unsupported"
	until := before.ModelStates[model].NextRetryAfter
	if !after.Quota.NextRecoverAt.After(until) {
		t.Fatal("expected credential quota to outlast model rejection")
	}
	proj := m.clientModelProjectionForAuth(after, model, time.Now())
	if !proj.HiddenUntil.Equal(until) || !proj.SuspendUntil.Equal(after.Quota.NextRecoverAt) {
		t.Fatalf("discovery and routing deadlines = %v, %v, want %v, %v", proj.HiddenUntil, proj.SuspendUntil, until, after.Quota.NextRecoverAt)
	}
	if blocked, _, _ := isAuthBlockedForModel(after, model, until); !blocked {
		t.Fatal("routing resumed before credential quota recovery")
	}
}

func checkModelDiscovery(t *testing.T, model string, listed bool, routable int) {
	t.Helper()
	reg := registry.GetGlobalRegistry()
	if got := openAIListedModelSet(reg.GetAvailableModels("openai"))[model]; got != listed {
		t.Errorf("listed = %v, want %v", got, listed)
	}
	if got := reg.GetModelCount(model); got != routable {
		t.Errorf("routable clients = %d, want %d", got, routable)
	}
}

func TestModelDiscoveryRejectionUsesOwnRetryAfter(t *testing.T) {
	withQuotaCooldownEnabled(t)
	synctest.Test(t, func(t *testing.T) {
		m := NewManager(nil, nil, nil)
		model := t.Name()
		auth := registerIssue7731Auth(t, m, model, "codex", "test-token", []string{model})
		fail := func(status int, message string, retry time.Duration) {
			m.MarkResult(t.Context(), Result{
				AuthID: auth.ID, Provider: auth.Provider, Model: model,
				Error: &Error{HTTPStatus: status, Message: message}, RetryAfter: &retry,
			})
		}

		fail(http.StatusServiceUnavailable, "temporary", 10*time.Minute)
		checkModelDiscovery(t, model, true, 0)
		fail(http.StatusNotFound, "model not supported", time.Minute)
		checkModelDiscovery(t, model, false, 0)
		fail(http.StatusTooManyRequests, "quota", time.Hour)
		checkModelDiscovery(t, model, false, 0)
		time.Sleep(time.Minute)
		checkModelDiscovery(t, model, true, 0)
		time.Sleep(59 * time.Minute)
		checkModelDiscovery(t, model, true, 1)

		// A later transient error must not erase a live rejection either.
		fail(http.StatusNotFound, "model not supported", time.Minute)
		fail(http.StatusServiceUnavailable, "temporary", 10*time.Minute)
		checkModelDiscovery(t, model, false, 0)
		time.Sleep(time.Minute)
		checkModelDiscovery(t, model, true, 0)
	})
}

func TestModelDiscoveryAfterPeerFailureMerge(t *testing.T) {
	for _, rejectionFirst := range []bool{true, false} {
		synctest.Test(t, func(t *testing.T) {
			model := t.Name()
			report := func(status int, message string, retry time.Duration) *Auth {
				node := &Auth{ID: model, Provider: "codex", Status: StatusActive}
				ApplyCredentialFeedback(node, Result{
					Model: model, ObservedAt: time.Now(), RetryAfter: &retry,
					Error: &Error{HTTPStatus: status, Message: message},
				}, time.Now(), CredentialResultPolicy{})
				time.Sleep(time.Second)
				return node
			}
			var shared, peer *Auth
			if rejectionFirst {
				shared = report(http.StatusNotFound, "model not supported", time.Minute)
				peer = report(http.StatusServiceUnavailable, "temporary", 10*time.Minute)
			} else {
				shared = report(http.StatusServiceUnavailable, "temporary", 10*time.Minute)
				peer = report(http.StatusNotFound, "model not supported", time.Minute)
			}
			retry, recoverAt := shared.ModelStates[model].NextRetryAfter, peer.ModelStates[model].NextRetryAfter
			if !rejectionFirst {
				retry, recoverAt = recoverAt, retry
			}
			if !MergeCredentialModelFeedback(shared, peer, time.Now(), false, false) {
				t.Fatal("newer peer failure was ignored")
			}
			if shared.ModelStates[model].NonQuota.Error.HTTPStatus != peer.ModelStates[model].NonQuota.Error.HTTPStatus {
				t.Fatal("merge lost the newer peer error")
			}
			reg := registry.GetGlobalRegistry()
			reg.RegisterClient(shared.ID, shared.Provider, []*registry.ModelInfo{{ID: model}})
			defer reg.UnregisterClient(shared.ID)
			proj := NewManager(nil, nil, nil).clientModelProjectionForAuth(shared, model, time.Now())
			if !reg.ApplyClientModelProjections(shared.ID, reg.ClientRegistrationEpoch(shared.ID), 1, []registry.ClientModelProjection{proj}) {
				t.Fatal("peer projection rejected")
			}
			checkModelDiscovery(t, model, false, 0)
			time.Sleep(time.Until(retry))
			checkModelDiscovery(t, model, true, 0)
			time.Sleep(time.Until(recoverAt))
			checkModelDiscovery(t, model, true, 1)
		})
	}
}
