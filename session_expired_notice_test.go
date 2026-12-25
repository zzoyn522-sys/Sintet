package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"sintet/internal/identity"
	"sintet/internal/launcher"
)

func TestExpiredSintetLogoutRequiresMatchingActiveAccount(t *testing.T) {
	account := identity.Account{ID: "ba815a63-4176-45db-8e70-12e3801c1207", Username: "Fixture"}
	token := strings.Repeat("a", 43)
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/launcher/token":
			_ = json.NewEncoder(w).Encode(map[string]any{"account": account, "token": token, "expires": time.Now().Add(time.Hour)})
		case "/api/launcher/session":
			if r.Header.Get("Authorization") != "Bearer "+token {
				t.Error("unexpected credential")
				w.WriteHeader(401)
				return
			}
			if r.Method == http.MethodDelete {
				w.WriteHeader(204)
				return
			}
			w.WriteHeader(401)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "Session expired"})
		default:
			http.NotFound(w, r)
		}
	}))
	defer site.Close()
	root := t.TempDir()
	old := identity.New(site.URL, filepath.Join(root, "identity.dpapi"))
	address, err := old.Start()
	if err != nil {
		t.Fatal(err)
	}
	authorizeFixture(t, address, token)
	app := &App{profiles: newProfileRoster(root, site.URL), service: launcher.New(root)}
	const key = "legacy-sintet"
	app.profiles.find(key).sintet.ServiceBase = site.URL
	if err = app.LogoutExpiredSintetSession(key); err != nil || app.IdentityState("Player").Active != key {
		t.Fatal("unconfirmed expiry removed profile", err)
	}
	app.syncActiveProfile(context.Background())
	if state := app.IdentityState("Player"); state.Active != key || !state.SessionExpired || len(state.DeletionNotices) != 0 {
		t.Fatal("confirmation must retain the current profile until click", state)
	}
	if err = app.SelectAccount(defaultProfile); err != nil {
		t.Fatal(err)
	}
	if err = app.LogoutExpiredSintetSession(key); err != nil || app.profiles.find(key) == nil || app.IdentityState("Player").Active != defaultProfile {
		t.Fatal("stale notice logged out the wrong account", err)
	}
	if err = app.SelectAccount(key); err != nil {
		t.Fatal(err)
	}
	if err = app.LogoutExpiredSintetSession(key); err != nil || app.profiles.find(key) != nil || app.IdentityState("Player").Active != defaultProfile {
		t.Fatal("explicit expired account logout did not follow existing fallback", err)
	}
}
