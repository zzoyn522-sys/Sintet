package main

import (
	"context"
	"github.com/pion/webrtc/v4"
	"testing"
)

func TestPassiveSameAccountLauncherDoesNotClaimLobby(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	owner := newSocialManager(lobbyFixture(t), ctx)
	observer := newSocialManager(lobbyFixture(t), ctx)
	room := &socialRoom{Code: "123456", Host: "same-account", Version: manualLobbyProfile, HostEpoch: 5}
	offers := []socialPeer{{ID: "peer", Guest: "guest", Offer: &webrtc.SessionDescription{Type: webrtc.SDPTypeOffer}}}
	for _, m := range []*socialManager{owner, observer} {
		m.account = "same-account"
		m.state.Room = room
		m.state.Peers = offers
	}
	selection, err := owner.prepareLobbyHost(ctx, manualLobbyProfile)
	if err != nil {
		t.Fatal(err)
	}
	owner.applyLobbyHostLocked(selection)
	if got := owner.reserveHostOffersLocked(room, offers); len(got) != 1 {
		t.Fatal("creator failed to reserve offer", got)
	}
	if got := observer.reserveHostOffersLocked(room, offers); len(got) != 0 || len(observer.peers) != 0 {
		t.Fatal("passive same-account session stole offer", got)
	}
	observer.updateHostedWorld(12345)
	state := observer.snapshot()
	if !state.HostNeedsPack || state.WorldReady || state.LANPort != 0 {
		t.Fatal("passive instance advertised a world or hid recovery")
	}
	if !owner.ownsLobbyHostLocked(room) {
		t.Fatal("creator lost ownership")
	}
	changed := *room
	changed.HostEpoch++
	if owner.ownsLobbyHostLocked(&changed) || len(owner.reserveHostOffersLocked(&changed, offers)) != 0 {
		t.Fatal("old epoch accepted")
	}
	observer.applyLobbyHostLocked(selection)
	if got := observer.reserveHostOffersLocked(room, offers); len(got) != 1 {
		t.Fatal("explicit restore failed", got)
	}
	observer.disconnect()
	if observer.ownsLobbyHostLocked(room) {
		t.Fatal("disconnect retained ownership")
	}
	observer.state.Room = &changed
	observer.applyLobbyHostLocked(selection)
	if !observer.ownsLobbyHostLocked(&changed) || observer.ownsLobbyHostLocked(room) {
		t.Fatal("handoff epoch not adopted")
	}
}
