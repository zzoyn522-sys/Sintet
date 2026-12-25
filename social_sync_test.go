package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"sintet/internal/identity"
	"sintet/internal/launcher"
	p2p "sintet/internal/social"
)

func TestLauncherInvitationRetriesSignalingAndKeepsErrorShort(t *testing.T) {
	const shortError = "сервис Sintet ID временно недоступен"
	const trace = "WebRTC закрыт: ICE=failed, DTLS=failed | trace=checking;failed"
	if message := playerFacingSocialError(fmt.Errorf("%w: %s", errDirectTunnel, trace)); message != "Не удалось подключиться. Попробуйте ещё раз." {
		t.Fatalf("WebRTC diagnostic shown to the player: %q", message)
	}

	var accepted, joins, retries, leaves atomic.Int32
	account := identity.Account{ID: "ba815a63-4176-45db-8e70-12e3801c1207", Username: "Fixture"}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/launcher/token" {
			json.NewEncoder(w).Encode(map[string]any{"account": account, "token": strings.Repeat("t", 43), "expires": time.Now().Add(time.Hour)})
			return
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		switch body["action"] {
		case "invite-accept":
			accepted.Add(1)
			json.NewEncoder(w).Encode(map[string]string{"code": "123456"})
		case "room-join":
			peer := fmt.Sprint(joins.Add(1))
			json.NewEncoder(w).Encode(map[string]any{"room": socialRoom{Code: "123456", Host: "host"}, "peer": socialPeer{ID: peer}})
		case "room-reconnect":
			retries.Add(1)
			if body["code"] != "123456" || body["peer"] != "1" {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			json.NewEncoder(w).Encode(map[string]any{"room": socialRoom{Code: "123456", Host: "host"}, "peer": socialPeer{ID: "2"}})
		case "signal":
			w.WriteHeader(http.StatusServiceUnavailable)
		case "peer-leave":
			leaves.Add(1)
			w.WriteHeader(http.StatusNoContent)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	root := t.TempDir()
	client := identity.New(server.URL, filepath.Join(root, "session.dpapi"))
	address, err := client.Start()
	if err != nil {
		t.Fatal(err)
	}
	authorizeFixture(t, address, strings.Repeat("c", 43))
	app := &App{profiles: newProfileRoster(root, server.URL), service: launcher.New(t.TempDir())}
	app.profiles.slots = []*profileSlot{{profileRecord: profileRecord{Key: "fixture", Provider: "sintet"}, sintet: client}}
	app.profiles.active = "fixture"
	app.social = newSocialManager(app, ctx)
	app.social.identity()
	app.social.state.ResumeLobby = true
	if err := app.FriendsAction("invite-accept", "invite"); err == nil || err.Error() != shortError {
		t.Fatalf("unexpected invitation error: %v", err)
	}
	if accepted.Load() != 1 || joins.Load() != 1 || retries.Load() != 1 || leaves.Load() != 0 {
		t.Fatalf("accepts=%d joins=%d retries=%d leaves=%d", accepted.Load(), joins.Load(), retries.Load(), leaves.Load())
	}
	state := app.FriendsState()
	if state.Busy || state.JoinAttempt != 0 || state.Error != shortError || state.LocalPort != 0 {
		t.Fatalf("unexpected state after retry exhaustion: %+v", state)
	}
	log, err := os.ReadFile(filepath.Join(root, "p2p.log"))
	if err != nil || !strings.Contains(string(log), "HTTP 503") {
		t.Fatalf("missing local diagnostic: %q, %v", log, err)
	}
}

func TestSocialNetworkInterruptionPreservesLobbyAndRecovers(t *testing.T) {
	var healthy atomic.Bool
	const id = "ba815a63-4176-45db-8e70-12e3801c1207"
	room := &socialRoom{Code: "123456", Host: "another-account", Version: "1.21.1"}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/launcher/token" {
			json.NewEncoder(w).Encode(map[string]any{"account": identity.Account{ID: id, Username: "Fixture"}, "token": strings.Repeat("t", 43), "expires": time.Now().Add(time.Hour)})
			return
		}
		if !healthy.Load() {
			w.WriteHeader(503)
			return
		}
		json.NewEncoder(w).Encode(socialRemote{
			Room: room, ResumeLobby: true,
			Peers:   []socialPeer{{ID: "other-peer", Guest: "another-guest"}, {ID: "guest", Guest: id}},
			Friends: []socialFriend{{ID: "friendship", Status: "accepted", Account: &socialAccount{ID: id, Username: "Fixture"}}},
		})
	}))
	defer server.Close()
	client := identity.New(server.URL, filepath.Join(t.TempDir(), "session.dpapi"))
	address, err := client.Start()
	if err != nil {
		t.Fatal(err)
	}
	authorizeFixture(t, address, strings.Repeat("c", 43))
	var ignored any
	err = client.SocialRequest(context.Background(), "GET", "/api/social", nil, &ignored)
	if !identity.TemporaryServiceError(err) {
		t.Fatal("expected classified outage", err)
	}
	m := newSocialManager(&App{}, context.Background())
	m.client, m.account, m.epoch, m.guest = client, id, 1, "guest"
	m.peers = map[string]*p2p.Peer{"guest": nil}
	m.state = socialState{Enabled: true, LocalPort: 54321, Status: "Подключено", socialRemote: socialRemote{Room: room, Friends: []socialFriend{{ID: "cached-friend"}}}}
	for i := 0; i < 2; i++ {
		m.syncFailure(1, err)
		if m.state.Error != "" || !m.state.Reconnecting || m.state.Room == nil || m.state.LocalPort != 54321 || len(m.state.Friends) != 1 || len(m.peers) != 1 {
			t.Fatal("short outage erased the active lobby", m.state)
		}
	}
	m.syncFailure(0, err)
	if m.syncFailures != 2 {
		t.Fatal("old room changed current sync health")
	}
	m.syncFailure(1, err)
	if m.state.Error == "" {
		t.Fatal("persistent outage was hidden")
	}
	healthy.Store(true)
	m.refresh()
	if m.state.Reconnecting || m.state.Error != "" || m.syncFailures != 0 || m.state.LocalPort != 54321 || m.state.Room == nil || len(m.peers) != 1 {
		t.Fatal("successful refresh did not recover without dropping P2P", m.state)
	}
	restarted := newSocialManager(&App{}, t.Context())
	restarted.client, restarted.account = client, id
	restarted.refresh()
	recovery := restarted.guestRecoveryLocked()
	if recovery.peer != "guest" || recovery.code != room.Code || !recovery.guarded {
		t.Fatalf("lost the server's guest membership after restart: %+v", recovery)
	}
}

func TestSocialPollIntervals(t *testing.T) {
	for _, test := range []struct {
		name                string
		room                *socialRoom
		panel, hidden, busy bool
		want                time.Duration
	}{
		{name: "idle", want: 35 * time.Second},
		{name: "friends panel open", panel: true, want: 8 * time.Second},
		{name: "launcher hidden to tray", panel: true, hidden: true, want: 35 * time.Second},
		{name: "starting lobby", busy: true, want: 2 * time.Second},
		{name: "guest lobby", room: &socialRoom{Host: "other"}, want: 6 * time.Second},
		{name: "hosting in tray", room: &socialRoom{Host: "self"}, hidden: true, want: 6 * time.Second},
	} {
		t.Run(test.name, func(t *testing.T) {
			app := &App{}
			app.windowHidden.Store(test.hidden)
			m := &socialManager{app: app, account: "self", friendsPanelOpen: test.panel}
			m.state.Room, m.state.Busy = test.room, test.busy
			if delay := m.socialPollDelay(); delay != test.want {
				t.Fatalf("poll delay = %v, want %v", delay, test.want)
			}
		})
	}
}

func TestOpeningFriendsPanelWakesIdleSocialPoll(t *testing.T) {
	const id = "ba815a63-4176-45db-8e70-12e3801c1207"
	requests := make(chan struct{}, 4)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/launcher/token":
			json.NewEncoder(w).Encode(map[string]any{"account": identity.Account{ID: id, Username: "Fixture"}, "token": strings.Repeat("t", 43), "expires": time.Now().Add(time.Hour)})
		case "/api/social":
			json.NewEncoder(w).Encode(socialRemote{})
			requests <- struct{}{}
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := identity.New(server.URL, filepath.Join(t.TempDir(), "session.dpapi"))
	address, err := client.Start()
	if err != nil {
		t.Fatal(err)
	}
	authorizeFixture(t, address, strings.Repeat("c", 43))
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	app := &App{}
	app.social = newSocialManager(app, ctx)
	app.social.client, app.social.account = client, id
	pollDone := make(chan struct{})
	go func() {
		defer close(pollDone)
		app.social.pollSocial()
	}()
	defer func() { cancel(); <-pollDone }()
	next := func(description string) {
		t.Helper()
		select {
		case <-requests:
		case <-time.After(3 * time.Second):
			t.Fatalf("%s did not fetch social state", description)
		}
	}
	next("startup")
	app.SetFriendsPanelOpen(true)
	next("opening the friends panel")
	app.SetFriendsPanelOpen(false)
	if delay := app.social.socialPollDelay(); delay != 35*time.Second {
		t.Fatalf("closing the panel left the fast poll active: %v", delay)
	}
}

func TestFastLobbyPollKeepsTheLastDirectoryAndInvites(t *testing.T) {
	const id = "ba815a63-4176-45db-8e70-12e3801c1207"
	paths := make(chan string, 3)
	room := &socialRoom{Code: "123456", Host: id}
	shared := []SharedBuild{{ID: "shared-invite", Role: "invited"}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/launcher/token" {
			json.NewEncoder(w).Encode(map[string]any{"account": identity.Account{ID: id, Username: "Fixture"}, "token": strings.Repeat("t", 43), "expires": time.Now().Add(time.Hour)})
			return
		}
		paths <- r.URL.RequestURI()
		switch r.URL.RequestURI() {
		case identity.SocialStateWithSharedInvitesPath:
			json.NewEncoder(w).Encode(socialRemote{Room: room, Friends: []socialFriend{{ID: "friendship"}}, SharedInvites: &shared})
		case identity.SocialLobbyStatePath:
			json.NewEncoder(w).Encode(socialRemote{LobbyOnly: true, Room: room, Members: []socialMember{{ID: id, Leader: true}}})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	client := identity.New(server.URL, filepath.Join(t.TempDir(), "session.dpapi"))
	address, err := client.Start()
	if err != nil {
		t.Fatal(err)
	}
	authorizeFixture(t, address, strings.Repeat("c", 43))
	m := newSocialManager(&App{}, t.Context())
	m.client, m.account = client, id
	m.refreshSocial(false)
	m.refreshSocial(false)
	if len(paths) != 2 || <-paths != identity.SocialStateWithSharedInvitesPath || <-paths != identity.SocialLobbyStatePath {
		t.Fatal("expected one full poll and one room-only poll")
	}
	if len(m.state.Members) != 1 || len(m.state.Friends) != 1 || m.state.SharedInvites == nil || len(*m.state.SharedInvites) != 1 {
		t.Fatalf("fast poll discarded the directory or pending invites: %+v", m.state.socialRemote)
	}
}
