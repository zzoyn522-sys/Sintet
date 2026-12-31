package main

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/pion/webrtc/v4"
	"sintet/internal/identity"
	"sintet/internal/launcher"
	"sintet/internal/packsync"
	p2p "sintet/internal/social"
)

type socialAccount struct {
	PublicID     string   `json:"publicID,omitempty"`
	Badges       []string `json:"badges,omitempty"`
	Provider     string   `json:"provider,omitempty"`
	AvatarDigest string   `json:"avatarDigest,omitempty"`
	AvatarURL    string   `json:"avatarUrl,omitempty"`
	ID           string   `json:"id"`
	Username     string   `json:"username"`
	Handle       string   `json:"handle,omitempty"`
}
type socialPresence struct {
	Status   string          `json:"status"`
	Version  string          `json:"version"`
	Activity *socialActivity `json:"activity,omitempty"`
}
type socialFriend struct {
	JoinableLobby bool                  `json:"joinableLobby,omitempty"`
	ID            string                `json:"id"`
	Account       *socialAccount        `json:"account"`
	Status        string                `json:"status"`
	Incoming      bool                  `json:"incoming"`
	Presence      *socialPresence       `json:"presence"`
	Totals        *friendActivityTotals `json:"totals,omitempty"`
}
type socialInvite struct {
	ID      string         `json:"id"`
	Code    string         `json:"room_code"`
	Game    string         `json:"game,omitempty"`
	Build   string         `json:"build,omitempty"`
	Loader  string         `json:"loader,omitempty"`
	Account *socialAccount `json:"account"`
}
type socialRoom struct {
	HostEpoch      int64  `json:"host_epoch,omitempty"`
	FriendsOpen    bool   `json:"friends_open,omitempty"`
	DiscordPartyID string `json:"discord_party_id,omitempty"`
	MixedLogin     bool   `json:"mixed_login,omitempty"`
	Capacity       int    `json:"capacity,omitempty"`
	Code           string `json:"code"`
	Host           string `json:"host"`
	Version        string `json:"version"`
	PackName       string `json:"pack_name,omitempty"`
	Loader         string `json:"loader,omitempty"`
}

const manualLobbyProfile = "sintet:manual"
const maximumLobbyCapacity = 150

func (r *socialRoom) manual() bool { return r != nil && r.Version == manualLobbyProfile }

type socialPeer struct {
	GameProfile *lobbyGameProfile          `json:"gameProfile,omitempty"`
	Rejection   string                     `json:"rejection,omitempty"`
	ID          string                     `json:"id"`
	Guest       string                     `json:"guest"`
	Offer       *webrtc.SessionDescription `json:"offer"`
	Answer      *webrtc.SessionDescription `json:"answer"`
}
type socialMember struct {
	VoiceEnabled  bool     `json:"voiceEnabled,omitempty"`
	VoiceMic      bool     `json:"voiceMic,omitempty"`
	VoiceSpeaking bool     `json:"voiceSpeaking,omitempty"`
	VoiceMuted    bool     `json:"voiceMuted,omitempty"`
	Badges        []string `json:"badges,omitempty"`
	Provider      string   `json:"provider,omitempty"`
	AvatarDigest  string   `json:"avatarDigest,omitempty"`
	AvatarURL     string   `json:"avatarUrl,omitempty"`
	ID            string   `json:"id"`
	Username      string   `json:"username"`
	Handle        string   `json:"handle,omitempty"`
	Leader        bool     `json:"leader"`
	Preparation   string   `json:"preparation,omitempty"`
	Percent       int      `json:"percent,omitempty"`
}
type socialRemote struct {
	LobbyOnly              bool            `json:"lobbyOnly,omitempty"`
	SharedInvites          *[]SharedBuild  `json:"sharedInvites,omitempty"`
	FriendLobbiesAvailable bool            `json:"friendLobbiesAvailable,omitempty"`
	Self                   *socialAccount  `json:"self,omitempty"`
	ResumeLobby            bool            `json:"resumeLobby,omitempty"`
	RelayEnabled           bool            `json:"relayEnabled,omitempty"`
	Privacy                presencePrivacy `json:"privacy"`
	Members                []socialMember  `json:"members"`
	Friends                []socialFriend  `json:"friends"`
	Invites                []socialInvite  `json:"invites"`
	Room                   *socialRoom     `json:"room"`
	Peers                  []socialPeer    `json:"peers"`
}

type socialState struct {
	WorldTransfer     worldTransferView `json:"worldTransfer"`
	SavedLobbyWorlds  []savedLobbyWorld `json:"savedLobbyWorlds,omitempty"`
	SavedWorldStatus  string            `json:"savedWorldStatus,omitempty"`
	VoiceEnabled      bool              `json:"voiceEnabled"`
	VoiceSpatial      bool              `json:"voiceSpatial"`
	VoiceRange        int               `json:"voiceRange"`
	VoiceMixer        *voiceMixer       `json:"voiceMixer,omitempty"`
	VoiceError        string            `json:"voiceError,omitempty"`
	DiscordJoinNotice int64             `json:"discordJoinNotice,omitempty"`
	DiscordJoinError  string            `json:"discordJoinError,omitempty"`
	LobbyProvider     string            `json:"lobbyProvider,omitempty"`
	LobbyProfile      *socialAccount    `json:"lobbyProfile,omitempty"`
	LobbyTURNUsage    *turnUsageView    `json:"lobbyTurnUsage,omitempty"`
	TURNActive        bool              `json:"turnActive,omitempty"`
	TURNUsage         *turnUsageView    `json:"turnUsage,omitempty"`
	TURNNotice        int64             `json:"turnNotice,omitempty"`
	PreGameLobby      bool              `json:"preGameLobby"`
	Pack              *packStatus       `json:"pack,omitempty"`
	Quality           *p2p.LinkQuality  `json:"quality,omitempty"`
	ServerPing        *int              `json:"serverPing,omitempty"`
	NetworkPeers      []socialLink      `json:"networkPeers,omitempty"`
	Leader            bool              `json:"leader"`
	Offline           bool              `json:"offline"`
	Reconnecting      bool              `json:"reconnecting"`
	socialRemote
	Enabled        bool   `json:"enabled"`
	Busy           bool   `json:"busy"`
	JoinAttempt    int    `json:"joinAttempt,omitempty"`
	LobbyConnected bool   `json:"lobbyConnected"`
	HostNeedsPack  bool   `json:"hostNeedsPack,omitempty"`
	NoPack         bool   `json:"noPack,omitempty"`
	HostProfile    string `json:"hostProfile,omitempty"`
	Status         string `json:"connection"`
	Error          string `json:"error"`
	LANPort        int    `json:"lanPort"`
	LocalPort      int    `json:"localPort"`
	Ping           int64  `json:"ping"`
	HostName       string `json:"hostName"`
	Connected      int    `json:"connected"`
	GameReady      bool   `json:"gameReady"`
	GameJoining    bool   `json:"gameJoining"`
	GameRunning    bool   `json:"gameRunning"`
	WorldReady     bool   `json:"worldReady"`
	worldIssue     string
	AutoConnect    bool `json:"autoConnect"`
	InWorld        bool `json:"inWorld"`
}

type socialLink struct {
	Badges   []string `json:"badges,omitempty"`
	Name     string   `json:"name"`
	Provider string   `json:"provider,omitempty"`
	p2p.LinkQuality
}
type socialManager struct {
	worldHandoff                      worldHandoff
	voiceMix                          voiceMixer
	voice                             lobbyVoice
	voiceActions                      sync.Mutex
	roomTURNMu                        sync.Mutex
	roomTURNCache                     roomTURNCheck
	hostPack                          *packsync.Snapshot
	hostProfile                       string
	hostRoomCode                      string
	hostRoomEpoch                     int64
	guestPort                         int
	guestWorldDigest                  string
	guestVersionOnly                  bool
	memberPreparation                 map[string]lobbyPreparation
	rosterVersion, guestRosterVersion uint64
	lobbyConnectBusy                  bool
	autoJoinAttempts                  int
	autoJoinRetryAt                   time.Time
	guestPack                         *guestPack
	packCancel                        context.CancelFunc
	packConsent                       string
	lastGuestRecovery                 time.Time
	app                               *App
	ctx                               context.Context
	mu                                sync.Mutex
	identityMu                        sync.Mutex
	refreshMu                         sync.Mutex
	socialPollWake                    chan struct{}
	friendsPanelOpen                  bool
	packChecking                      bool
	gameMu                            sync.Mutex
	observedPort                      int
	observedWorld                     bool
	loggedRemote                      bool
	loggedServer                      string
	connectingAt                      time.Time
	bridgeWorld                       bool
	bridgeLANPort                     int
	bridgeMode                        string
	bridgeServer                      string
	bridgeLatency                     int
	bridgeWorldSeen                   time.Time
	logTail                           string
	actions                           sync.Mutex
	state                             socialState
	client                            *identity.Client
	externalSlot                      string
	externalRetry                     time.Time
	account                           string
	peers                             map[string]*p2p.Peer
	epoch                             uint64
	guest                             string
	roomCancel                        context.CancelFunc
	address, secret                   string
	bridgeSeen                        time.Time
	bridgeMixedSeen                   time.Time
	shaderBridge                      shaderReloadBridge
	lobbyAdmissions                   map[int]*lobbyGameAdmission
	gameCommand                       uint64
	gameCommandPort                   int
	gameCommandUntil                  time.Time
	gameCommandEpoch                  uint64
	gameCommandMenu                   bool
	gameJoinUntil                     time.Time
	server                            *http.Server
	syncFailures                      int
	socialRetryAt                     time.Time
	lastSocialDirectory               time.Time
	lastSharedInvites                 time.Time
	sharedMusicCover                  string
	lastPresence                      presencePublication
	presenceRetryAt                   time.Time
	privacyRevision                   uint64
	lastBadgeRefresh                  time.Time
	overlayBadges                     overlayBadgeCatalog
}

func newSocialManager(app *App, ctx context.Context) *socialManager {
	m := &socialManager{app: app, ctx: ctx, peers: make(map[string]*p2p.Peer), socialPollWake: make(chan struct{}, 1)}
	m.loadVoiceMixer()
	m.state.Friends = []socialFriend{}
	m.state.Invites = []socialInvite{}
	return m
}
func (m *socialManager) snapshot() socialState {
	serverPing := m.serverLatency()
	m.mu.Lock()
	defer m.mu.Unlock()
	state := m.state
	state.ServerPing = serverPing
	state.WorldTransfer = m.worldTransferViewLocked()
	if m.state.Room == nil && m.state.LobbyProvider == "sintet" && m.worldHandoff.savedFor == m.account {
		state.SavedLobbyWorlds = append([]savedLobbyWorld(nil), m.worldHandoff.saved...)
		if strings.HasPrefix(m.worldHandoff.attempt, "resume:") {
			state.SavedWorldStatus = m.worldHandoff.stage
			if state.SavedWorldStatus == "" {
				state.SavedWorldStatus = m.worldHandoff.failure
			}
		}
	}
	if m.client != nil {
		if own := m.client.SavedAccount(); own != nil {
			state.LobbyProfile = &socialAccount{ID: own.ID, Username: own.Username, Handle: own.Handle, Provider: state.LobbyProvider, AvatarURL: own.AvatarURL}
			if state.Self != nil && state.Self.ID == own.ID {
				state.LobbyProfile.Badges = state.Self.Badges
			}
		}
	}
	state.Self = nil
	state.PreGameLobby = true
	state.Members = append([]socialMember(nil), state.Members...)
	state.VoiceEnabled, state.VoiceError = m.voice.run != nil, m.voice.failure
	state.VoiceSpatial = !m.voice.flat
	state.VoiceRange = lobbyVoiceRange(m.voice.radius)
	mix := m.voiceMix
	state.VoiceMixer = &mix
	for i := range state.Members {
		member := &state.Members[i]
		user := m.voice.users[member.ID]
		if user != nil {
			member.VoiceMuted = user.muted
			member.VoiceEnabled = time.Since(user.seen) < 3*time.Second && user.flags&voiceListening != 0
			member.VoiceMic = member.VoiceEnabled && user.flags&voiceMicrophone != 0
			member.VoiceSpeaking = !user.muted && time.Since(user.spoke) < 300*time.Millisecond
		}
		if member.ID == m.account {
			member.VoiceEnabled, member.VoiceMic = state.VoiceEnabled, state.VoiceEnabled && m.voice.mic
		}
	}
	// UI and overlay snapshots need membership IDs only. SDP stays in signaling.
	state.Peers = make([]socialPeer, 0, len(m.state.Peers))
	for _, peer := range m.state.Peers {
		state.Peers = append(state.Peers, socialPeer{ID: peer.ID, Guest: peer.Guest})
	}
	if state.Pack != nil {
		copy := *state.Pack
		state.Pack = &copy
	}
	if m.app != nil {
		state.Offline = !m.app.InternetAvailable()
	}
	state.Leader = state.Room != nil && state.Room.Host == m.account
	state.NoPack = state.Room != nil && state.NoPack
	if state.Leader {
		state.NoPack = state.Room.manual() && m.hostPack == nil
	}
	state.HostNeedsPack = state.Leader && (!m.ownsLobbyHostLocked(state.Room) || !state.NoPack && m.hostPack == nil)
	if state.Leader && !m.ownsLobbyHostLocked(state.Room) {
		state.WorldReady, state.LANPort = false, 0
	}
	if state.Leader {
		state.HostProfile = m.hostProfile
		if state.Room.manual() {
			state.HostProfile = manualLobbyProfile
		}
	}
	state.LobbyConnected = state.Room != nil && (state.Leader || m.guestPort != 0 && m.peers[m.guest] != nil && m.peers[m.guest].Connected())
	byMember := make(map[string]int, len(state.Members))
	guests := make(map[string]string, len(state.Peers))
	for i := range state.Members {
		byMember[state.Members[i].ID] = i
		if report, ok := m.memberPreparation[state.Members[i].ID]; ok {
			state.Members[i].Preparation, state.Members[i].Percent = report.Phase, report.Percent
		}
	}
	if state.Leader {
		for _, signal := range state.Peers {
			guests[signal.ID] = signal.Guest
			peer := m.peers[signal.ID]
			if peer != nil && peer.Connected() {
				continue
			}
			if i, ok := byMember[signal.Guest]; ok {
				state.Members[i].Preparation = "connecting"
			}
		}
	}
	state.GameReady = time.Since(m.bridgeSeen) <= 3*time.Second
	state.GameJoining = !state.InWorld && m.gameJoinPendingLocked()
	state.Connected = 0
	for id, peer := range m.peers {
		if peer == nil || !peer.Connected() {
			continue
		}
		if peer.Relayed() && peer.PackFilesAvailable() {
			state.TURNActive = true
		}
		if id != m.guest {
			state.Connected++
		}
		if state.Room != nil && (state.Leader || id == m.guest) {
			quality := peer.Quality()
			name, memberID := state.HostName, state.Room.Host
			provider := ""
			var badges []string
			if state.Leader {
				name = "Гость"
				memberID = guests[id]
			}
			if i, ok := byMember[memberID]; ok && (!state.Leader || !state.Members[i].Leader) {
				name = state.Members[i].Username
				provider = state.Members[i].Provider
				badges = state.Members[i].Badges
			}
			if name == "" {
				name = "Хост"
			}
			state.NetworkPeers = append(state.NetworkPeers, socialLink{Name: name, Provider: provider, Badges: badges, LinkQuality: quality})
			if state.Quality == nil {
				state.Quality = &quality
			} else {
				state.Quality.KBPerSec += quality.KBPerSec
				if quality.PingMS != nil && (state.Quality.PingMS == nil || *quality.PingMS > *state.Quality.PingMS) {
					state.Quality.PingMS = quality.PingMS
				}
				if quality.Loss != nil && (state.Quality.Loss == nil || *quality.Loss > *state.Quality.Loss) {
					state.Quality.Loss = quality.Loss
				}
				if linkQualityRank[quality.Level] > linkQualityRank[state.Quality.Level] {
					state.Quality.Level = quality.Level
				}
			}
		}
	}
	sort.Slice(state.NetworkPeers, func(i, j int) bool { return state.NetworkPeers[i].Name < state.NetworkPeers[j].Name })
	if state.Quality != nil && state.Quality.PingMS != nil {
		state.Ping = *state.Quality.PingMS
	}
	if state.HostNeedsPack {
		state.Status = ""
	} else if !state.Leader && state.Pack != nil && state.Pack.Phase == "error" && state.Pack.Digest == "" {
		state.Status = ""
	} else if state.LobbyConnected && !state.Busy {
		if !state.WorldReady {
			if state.worldIssue != "" {
				state.Status = lobbyWorldWaitMessage(state.worldIssue)
			} else if state.Leader && state.NoPack {
				state.Status = "Запусти Minecraft и открой мир для сети"
			} else if state.Leader {
				state.Status = "Запусти сборку и открой мир для сети"
			} else {
				state.Status = "Ждём, пока лидер откроет мир для сети"
			}
		} else if state.Leader {
			state.Status = "Мир открыт для участников"
		}
	}
	return state
}

var linkQualityRank = map[string]int{"unknown": 0, "good": 1, "unstable": 2, "poor": 3}

func (m *socialManager) logError(err error) {
	if err == nil || m.app == nil || m.app.profiles == nil {
		return
	}
	path := filepath.Join(m.app.profiles.root, "p2p.log")
	file, e := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if e != nil {
		return
	}
	defer file.Close()
	fmt.Fprintf(file, "%s %s\n", time.Now().Format(time.RFC3339), identity.ServiceDiagnostic(err))
}
func (m *socialManager) error(err error) {
	m.logError(err)
	m.mu.Lock()
	if err != nil {
		m.state.Error = playerFacingSocialError(err)
	} else {
		m.state.Error = ""
	}
	m.mu.Unlock()
}
func (m *socialManager) errorForEpoch(epoch uint64, err error) {
	m.logError(err)
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.epoch == epoch && err != nil {
		m.state.Error = playerFacingSocialError(err)
	}
}

func (m *socialManager) syncFailure(epoch uint64, err error) {
	if m.ctx != nil && m.ctx.Err() != nil {
		return
	}
	if !identity.TemporaryServiceError(err) {
		m.errorForEpoch(epoch, err)
		return
	}
	m.mu.Lock()
	if m.epoch != epoch {
		m.mu.Unlock()
		return
	}
	m.syncFailures++
	if retryAt := identity.ServiceRetryAt(err); retryAt.After(m.socialRetryAt) {
		m.socialRetryAt = retryAt
	}
	count := m.syncFailures
	m.state.Reconnecting = true
	if count >= 3 {
		m.state.Error = "Связь с Sintet ID прервана. Повторяем подключение…"
	}
	m.mu.Unlock()
	if count == 1 || count%6 == 0 {
		m.logError(err)
	}
}

func playerFacingSocialError(err error) string {
	if err == nil {
		return ""
	}
	if launcher.IsDiskFull(err) {
		return lobbyDiskFullMessage
	}
	text := err.Error()
	if strings.Contains(text, turnLimitMessage) {
		return turnLimitMessage
	}
	if identity.TemporaryServiceError(err) {
		return "сервис Sintet ID временно недоступен"
	}
	if errors.Is(err, errDirectTunnel) || strings.Contains(text, "WebRTC закрыт") || strings.Contains(text, "P2P") || strings.Contains(text, "соединиться напрямую") {
		return "Не удалось подключиться. Попробуйте ещё раз."
	}
	return text
}

var diagnosticStates = regexp.MustCompile(`ICE=([a-z-]+), (?:connection|DTLS)=([a-z-]+)`)

func (m *socialManager) sendDiagnostic(event string, err error) {
	if event == "error" && err == nil {
		return
	}
	m.mu.Lock()
	client := m.client
	external := m.state.LobbyProvider != "" && m.state.LobbyProvider != "sintet"
	m.mu.Unlock()
	if client == nil || external {
		return
	}
	code, ice, connection := "none", "", ""
	detail := ""
	if err != nil {
		text := err.Error()
		if _, tail, ok := strings.Cut(text, " | trace="); ok {
			detail = tail
			if len(detail) > 3500 {
				detail = detail[:3500]
			}
		}
		code = "other"
		switch {
		case strings.Contains(text, "WebRTC"):
			code = "webrtc_closed"
		case strings.Contains(text, "closed network"):
			code = "network_closed"
		case strings.Contains(text, "deadline"):
			code = "timeout"
		case strings.Contains(text, "сервис"):
			code = "service_unavailable"
		}
		if match := diagnosticStates.FindStringSubmatch(text); len(match) == 3 {
			ice, connection = match[1], match[2]
		}
	}
	body := map[string]any{"action": "diagnostic", "id": uuid.NewString(), "event": event, "error_code": code, "ice_state": ice, "connection_state": connection, "launcher_version": launcherVersion, "detail": detail}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		_ = client.SocialRequest(ctx, "POST", "/api/social", body, nil)
	}()
}
func (m *socialManager) request(ctx context.Context, method, path string, body, out any) error {
	m.mu.Lock()
	client := m.client
	m.mu.Unlock()
	if client == nil {
		return errors.New("сессия лобби ещё не открыта")
	}
	call, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	return client.SocialRequest(call, method, path, body, out)
}
func (m *socialManager) post(ctx context.Context, body, out any) error {
	return m.request(ctx, "POST", "/api/social", body, out)
}
func (m *socialManager) identity() {
	m.identityMu.Lock()
	defer m.identityMu.Unlock()
	m.refreshLobbyIdentity()
}

func (m *socialManager) refreshLobbyIdentity() {
	m.app.authMu.Lock()
	var client *identity.Client
	var id, provider string
	active := m.app.profiles.active
	slot := m.app.profiles.find(active)
	if active == defaultProfile {
		provider = "local"
	} else if slot != nil {
		provider = slot.Provider
	}
	if slot != nil && slot.Provider == "sintet" {
		client = slot.sintet
		if account := client.SavedAccount(); account != nil {
			id = account.ID
		}
	}
	m.app.authMu.Unlock()
	m.mu.Lock()
	if provider != "sintet" && provider != "" && m.externalSlot == active && m.client != nil {
		client, id = m.client, m.account
	} else {
		m.externalSlot = ""
	}
	changed := m.account != id || m.state.LobbyProvider != provider
	m.mu.Unlock()
	if changed {
		m.disconnect()
		m.mu.Lock()
		m.state = socialState{socialRemote: socialRemote{Friends: []socialFriend{}, Invites: []socialInvite{}}}
		m.account = id
		m.syncFailures = 0
		m.socialRetryAt = time.Time{}
		m.lastSocialDirectory = time.Time{}
		m.lastSharedInvites = time.Time{}
		m.presenceRetryAt = time.Time{}
		m.externalRetry = time.Time{}
		m.mu.Unlock()
	}
	m.mu.Lock()
	m.client = client
	m.state.LobbyProvider = provider
	m.state.Enabled = id != "" || provider != "" && provider != "sintet"
	m.mu.Unlock()
	if changed && client != nil {
		m.wakeSocialPoll()
	}
}

const lanPortEvent = `(?:Started serving on|Local game hosted on port)\s+(?:\[(\d{1,5})\]|(\d{1,5})\b)`

var lanPortPattern = regexp.MustCompile(`(?i)` + lanPortEvent)

func detectedLANPort(log string) int {
	indices := lanPortPattern.FindAllStringSubmatchIndex(log, -1)
	if len(indices) == 0 {
		return 0
	}
	last := indices[len(indices)-1]
	if strings.LastIndex(log, "Stopping server") > last[0] {
		return 0
	}
	start, end := last[2], last[3]
	if start < 0 {
		start, end = last[4], last[5]
	}
	port, _ := strconv.Atoi(log[start:end])
	if port < 1 || port > 65535 {
		return 0
	}
	return port
}

var gameEventPattern = regexp.MustCompile(`(?i)` + lanPortEvent + `|Stopping server|Starting integrated minecraft server`)

func (m *socialManager) resetGameLog() {
	m.mu.Lock()
	m.voice.pose = voiceGamePose{}
	m.bridgeMixedSeen = time.Time{}
	m.mu.Unlock()
	m.gameMu.Lock()
	m.observedPort = 0
	m.observedWorld = false
	m.loggedRemote = false
	m.loggedServer = ""
	m.connectingAt = time.Time{}
	m.bridgeWorld = false
	m.bridgeLANPort = -1
	m.bridgeMode = ""
	m.bridgeServer = ""
	m.bridgeLatency = -1
	m.bridgeWorldSeen = time.Time{}
	m.logTail = ""
	m.gameMu.Unlock()
	m.mu.Lock()
	m.bridgeSeen = time.Time{}
	m.gameCommandPort = 0
	m.gameJoinUntil = time.Time{}
	m.mu.Unlock()
}
func (m *socialManager) observeGameLog(data []byte) {
	m.gameMu.Lock()
	defer m.gameMu.Unlock()
	text := m.logTail + string(data)
	end := strings.LastIndexByte(text, '\n')
	if end < 0 {
		if len(text) > 4096 {
			text = text[len(text)-4096:]
		}
		m.logTail = text
		return
	}
	m.logTail = text[end+1:]
	if len(m.logTail) > 4096 {
		m.logTail = m.logTail[len(m.logTail)-4096:]
	}
	for _, match := range gameEventPattern.FindAllStringSubmatch(text[:end], -1) {
		switch {
		case strings.EqualFold(match[0], "Stopping server"):
			m.observedPort = 0
			m.observedWorld = false
		case strings.EqualFold(match[0], "Starting integrated minecraft server"):
			m.observedPort = 0
			m.observedWorld = true
		default:
			value := match[1]
			if value == "" {
				value = match[2]
			}
			port, _ := strconv.Atoi(value)
			if port > 0 && port <= 65535 {
				m.observedPort = port
				m.observedWorld = true
			}
		}
	}
	m.observeRemoteGameLines(text[:end])
}
func (m *socialManager) game() (string, string, int) {
	activity, profile, port := m.gameActivity()
	return activity.legacyStatus(), profile, port
}
func (m *socialManager) run() {
	tick := time.NewTicker(5 * time.Second)
	defer tick.Stop()
	defer m.disconnect()
	go m.pollSocial()
	for {
		m.identity()
		m.mu.Lock()
		client, provider, retry := m.client, m.state.LobbyProvider, m.externalRetry
		m.mu.Unlock()
		if provider != "" && provider != "sintet" && time.Now().After(retry) &&
			(client == nil || time.Until(client.LobbySessionExpires()) <= 5*time.Minute) {
			if _, err := m.lobbyClient(m.ctx); err != nil {
				m.logError(err)
				m.mu.Lock()
				m.externalRetry = time.Now().Add(time.Minute)
				m.mu.Unlock()
			}
		}
		if m.snapshot().Enabled {
			activity, version, port := m.gameActivity()
			before := m.snapshot()
			if before.Room != nil && before.Leader {
				m.updateHostedWorld(port)
			}
			m.mu.Lock()
			if room := m.state.Room; room == nil || room.Host != m.account {
				m.state.LANPort = port
			}
			if activity.Mode != "launcher" && provider == "sintet" && activity.accountID != m.account {
				activity, version = socialActivity{Mode: "launcher"}, ""
			}
			status := activity.legacyStatus()
			if m.state.Room != nil {
				activity.Mode, activity.Server = "lobby", ""
			}
			pollEpoch := m.epoch
			m.mu.Unlock()
			if err := m.publishPresence(activity, status, version); err != nil {
				m.syncFailure(pollEpoch, err)
			}
		} else {
			m.app.presenceMedia(false)
		}
		select {
		case <-m.ctx.Done():
			return
		case <-tick.C:
		}
	}
}

func (m *socialManager) wakeSocialPoll() {
	select {
	case m.socialPollWake <- struct{}{}:
	default:
	}
}

func (m *socialManager) socialPollDelay() time.Duration {
	m.mu.Lock()
	defer m.mu.Unlock()
	delay := 35 * time.Second
	panelVisible := m.friendsPanelOpen && (m.app == nil || !m.app.windowHidden.Load())
	switch {
	case m.state.Busy || m.lobbyConnectBusy:
		delay = 2 * time.Second
	case m.state.Room != nil:
		delay = 6 * time.Second
		for _, peer := range m.peers {
			if peer == nil || !peer.Connected() {
				delay = 2 * time.Second
				break
			}
		}
	case panelVisible:
		delay = 8 * time.Second
	}
	if m.syncFailures >= 2 {
		delay = max(delay, time.Duration(5<<min(m.syncFailures-1, 4))*time.Second)
	}
	return max(delay, time.Until(m.socialRetryAt))
}

// Signaling and state reads run independently of presence uploads.
func (m *socialManager) pollSocial() {
	timer := time.NewTimer(0)
	defer timer.Stop()
	for {
		forceFull := false
		select {
		case <-m.ctx.Done():
			return
		case <-timer.C:
		case <-m.socialPollWake:
			forceFull = true
		}
		if m.ctx.Err() != nil {
			return
		}
		m.mu.Lock()
		enabled := m.client != nil
		m.mu.Unlock()
		if enabled {
			m.refreshSocial(forceFull)
		}
		timer.Reset(m.socialPollDelay())
	}
}

func (m *socialManager) refresh() {
	m.refreshSocial(true)
}

func (m *socialManager) refreshSocial(forceFull bool) {
	m.refreshMu.Lock()
	defer m.refreshMu.Unlock()
	m.mu.Lock()
	account := m.account
	epoch := m.epoch
	privacyRevision := m.privacyRevision
	guestAtRequest, portAtRequest := m.guest, m.guestPort
	path := identity.SocialStatePath
	if !forceFull && m.state.Room != nil && time.Since(m.lastSocialDirectory) < 28*time.Second {
		path = identity.SocialLobbyStatePath
	} else if time.Since(m.lastSharedInvites) >= 34*time.Second {
		path = identity.SocialStateWithSharedInvitesPath
	}
	m.mu.Unlock()
	var remote socialRemote
	ctx, cancel := context.WithTimeout(m.ctx, 6*time.Second)
	defer cancel()
	if err := m.request(ctx, http.MethodGet, path, nil, &remote); err != nil {
		m.syncFailure(epoch, err)
		return
	}
	if remote.Friends == nil {
		remote.Friends = []socialFriend{}
	}
	if remote.Invites == nil {
		remote.Invites = []socialInvite{}
	}
	m.mu.Lock()
	if m.account != account || m.epoch != epoch {
		m.mu.Unlock()
		return
	}
	if remote.Self != nil && remote.Self.ID == account && remote.Self.Handle != "" && m.client != nil {
		m.client.SetLobbyHandle(remote.Self.Handle)
	}
	for i := range remote.Friends {
		if person := remote.Friends[i].Account; person != nil {
			person.AvatarURL = m.avatarURL(person.ID, person.AvatarDigest)
		}
	}
	for i := range remote.Members {
		member := &remote.Members[i]
		member.AvatarURL = m.avatarURL(member.ID, member.AvatarDigest)
	}
	for i := range remote.Invites {
		invite := &remote.Invites[i]
		if person := invite.Account; person != nil {
			person.AvatarURL = m.avatarURL(person.ID, person.AvatarDigest)
			for _, friend := range remote.Friends {
				if friend.Account != nil && friend.Account.ID == person.ID && friend.Presence != nil && friend.Presence.Activity != nil {
					activity := friend.Presence.Activity
					if invite.Game == "" || invite.Game == activity.Version {
						if invite.Game == "" {
							invite.Game = activity.Version
						}
						if invite.Build == "" {
							invite.Build = activity.Build
						}
						if invite.Loader == "" {
							invite.Loader = activity.Loader
						}
					}
					break
				}
			}
		}
	}
	previousInvites := m.state.Invites
	oldRoom := m.state.Room
	client := m.client
	transferSupported := m.state.LobbyProvider == "sintet"
	hostChanged := remote.Room != nil && oldRoom != nil && oldRoom.Code == remote.Room.Code && oldRoom.HostEpoch < remote.Room.HostEpoch && oldRoom.Host != remote.Room.Host
	if hostChanged {
		m.mu.Unlock()
		m.disconnect()
		m.mu.Lock()
		if m.account != account {
			m.mu.Unlock()
			return
		}
		epoch = m.epoch
	}

	if privacyRevision != m.privacyRevision {
		remote.Privacy = m.state.Privacy
	}
	if remote.LobbyOnly {
		remote.Self = m.state.Self
		remote.Friends = m.state.Friends
		remote.Invites = m.state.Invites
		remote.Privacy = m.state.Privacy
	} else {
		m.lastSocialDirectory = time.Now()
	}
	if remote.SharedInvites == nil {
		remote.SharedInvites = m.state.SharedInvites
	} else {
		m.lastSharedInvites = time.Now()
	}
	remote.LobbyOnly = false
	if remote.Privacy != m.state.Privacy {
		m.sharedMusicCover = ""
	}
	oldMembers := m.state.Members
	if len(oldMembers) != len(remote.Members) {
		m.rosterVersion++
	} else {
		for i, member := range oldMembers {
			if member.ID != remote.Members[i].ID {
				m.rosterVersion++
				break
			}
		}
	}
	m.state.socialRemote = remote
	// The service can still hold our seat after the launcher has restarted.
	if m.guest == "" && remote.Room != nil && remote.Room.Host != account {
		for _, peer := range remote.Peers {
			if peer.Guest == account && peer.ID != "" {
				m.guest = peer.ID
				m.state.NoPack = remote.Room.manual()
				break
			}
		}
	}
	if remote.Room == nil {
		m.voice.stop()
		m.voice.users = nil
		m.voice.flat = false
		m.voice.radius = 0
		m.state.LobbyTURNUsage = nil
	}
	memberIDs := make(map[string]bool, len(remote.Members))
	for _, member := range remote.Members {
		memberIDs[member.ID] = true
	}
	for id := range m.voice.users {
		if !memberIDs[id] && id != m.account {
			delete(m.voice.users, id)
		}
	}
	for id := range m.memberPreparation {
		if !memberIDs[id] {
			delete(m.memberPreparation, id)
		}
	}
	if m.syncFailures >= 3 {
		m.state.Error = ""
	}
	m.state.Reconnecting = false
	m.syncFailures = 0
	m.socialRetryAt = time.Time{}
	port := m.state.LANPort
	known := make(map[string]bool)
	for _, peer := range remote.Peers {
		known[peer.ID] = true
	}
	var removed []*p2p.Peer
	for id, peer := range m.peers {
		if !known[id] && (id != m.guest || id == guestAtRequest && portAtRequest != 0) {
			if id != m.guest {
				delete(m.peers, id)
			}
			if peer != nil {
				removed = append(removed, peer)
			}
		}
	}
	var incoming []socialPeer
	incoming = m.reserveHostOffersLocked(remote.Room, remote.Peers)
	m.mu.Unlock()
	m.notifyNewInvites(previousInvites, remote.Invites)
	for _, peer := range removed {
		peer.Close()
	}
	for _, peer := range incoming {
		go m.answer(peer, port, epoch)
	}
	if transferSupported && remote.Room != nil {
		m.pollWorldTransfer(remote.Room, client, account, hostChanged)
	}
	if hostChanged {
		m.resumeAfterHostChanged(remote.Room, account)
	}
}
func (m *socialManager) answer(remote socialPeer, port int, epoch uint64) {
	ctx, cancel := context.WithTimeout(m.ctx, 45*time.Second)
	defer cancel()
	trace, finishTrace := m.startICETrace("host")
	trace.Stage("offer_received")
	var peer *p2p.Peer
	var err error
	answerSent := false
	defer func() {
		if err == nil || answerSent {
			return
		}
		reason := "connection"
		if errors.Is(err, errTURNLimit) {
			reason = "turn-limit"
		}
		reject, cancel := context.WithTimeout(m.ctx, 4*time.Second)
		defer cancel()
		_ = m.post(reject, map[string]any{"action": "reject-signal", "peer": remote.ID, "reason": reason}, nil)
	}()
	if offerUsesRelay(remote.Offer) {
		trace.Stage("relay")
		peer, err = m.newRelayPeer(ctx, remote.ID, -1, trace)
	} else {
		peer, err = p2p.NewPeerWithICETrace(-1, true, trace)
	}
	if err != nil {
		finishTrace(remote.ID, nil, "peer_init_failed")
		if errors.Is(err, errTURNLimit) {
			m.notifyTURNLimit()
		}
		m.logError(err)
		return
	}
	peer.SetPackHandler(m.hostLobbyHandler(remote.ID, remote.Guest))
	m.mu.Lock()
	if _, exists := m.peers[remote.ID]; !exists || m.epoch != epoch || !m.ownsLobbyHostLocked(m.state.Room) {
		m.mu.Unlock()
		finishTrace(remote.ID, peer, "superseded")
		peer.Close()
		return
	}
	m.peers[remote.ID] = peer
	m.bindLobbyVoice(peer, remote.ID, remote.Guest, epoch)
	if m.mixedPeerLocked(remote) {
		peer.SetHostDialer(func(ctx context.Context, port int) (net.Conn, func(), error) {
			return m.dialMixedLobby(ctx, remote, peer, epoch, port)
		})
	}
	if m.state.WorldReady {
		peer.SetHostPort(m.state.LANPort)
	}
	m.mu.Unlock()
	traceResult := "answer_failed"
	answer, err := peer.Answer(ctx, *remote.Offer)
	if err == nil {
		trace.Stage("answer_created")
		traceResult = "signal_failed"
		err = m.post(ctx, map[string]any{"action": "signal", "peer": remote.ID, "description": answer}, nil)
	}
	if err == nil {
		answerSent = true
		trace.Stage("answer_sent")
		traceResult = "tunnel_failed"
		err = peer.Wait(ctx)
	}
	if err == nil {
		traceResult = "ready"
	}
	finishTrace(remote.ID, peer, traceResult)
	if err != nil {
		peer.Close()
		m.mu.Lock()
		if m.epoch == epoch && m.peers[remote.ID] == peer {
			// A guest retry gets a new ID. Do not answer an expired attempt again.
			m.peers[remote.ID] = nil
		}
		m.mu.Unlock()
		m.logError(fmt.Errorf("P2P хост: %w", err))
		return
	}
	m.mu.Lock()
	if m.epoch != epoch || m.peers[remote.ID] != peer {
		m.mu.Unlock()
		peer.Close()
		return
	}
	m.mu.Unlock()
	<-peer.Closed()
	m.mu.Lock()
	if m.epoch == epoch && m.peers[remote.ID] == peer {
		m.peers[remote.ID] = nil
		delete(m.memberPreparation, remote.Guest)
		m.rosterVersion++
	}
	m.mu.Unlock()
}
func (m *socialManager) disconnect() uint64 {
	m.mu.Lock()
	if m.worldHandoff.cancel != nil {
		m.worldHandoff.cancel()
	}
	m.worldHandoff.lastPollRoom = ""
	m.voice.stop()
	m.voice.users = nil
	m.voice.flat = false
	m.voice.radius = 0
	m.epoch++
	epoch := m.epoch
	peers := m.peers
	m.peers = make(map[string]*p2p.Peer)
	cancel := m.roomCancel
	packCancel := m.packCancel
	m.packCancel = nil
	m.packConsent = ""
	m.packChecking = false
	m.hostPack = nil
	m.hostProfile = ""
	m.hostRoomCode, m.hostRoomEpoch = "", 0
	m.guestPort = 0
	m.guestWorldDigest = ""
	m.guestVersionOnly = false
	m.memberPreparation = nil
	m.rosterVersion, m.guestRosterVersion = 0, 0
	m.state.WorldReady = false
	m.state.worldIssue = ""
	m.state.AutoConnect = false
	m.resetAutoLobbyRetryLocked()
	m.state.InWorld = false
	m.gameCommandPort = 0
	m.gameJoinUntil = time.Time{}
	m.lobbyConnectBusy = false
	m.guestPack = nil
	m.state.Pack = nil
	m.state.NoPack = false
	m.roomCancel = nil
	m.guest = ""
	m.state.LocalPort = 0
	m.state.Ping = 0
	m.state.HostName = ""
	m.state.Status = ""
	m.state.Connected = 0
	m.state.Room = nil
	m.state.LobbyTURNUsage = nil
	m.state.Members = nil
	m.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	if packCancel != nil {
		packCancel()
	}
	for _, peer := range peers {
		if peer != nil {
			peer.Close()
		}
	}
	return epoch
}

func (m *socialManager) host(ctx context.Context, profiles ...string) error {
	state := m.snapshot()
	if state.Leader && !state.HostNeedsPack {
		return nil
	}
	profile := ""
	if len(profiles) > 0 {
		profile = profiles[0]
	}
	if state.HostNeedsPack && state.Room.manual() {
		profile = manualLobbyProfile
	} else {
		profile = lobbyCreationProfile(profile, m.app.service.State())
	}
	if profile != manualLobbyProfile {
		resolved, err := m.lobbyHostProfile(profile)
		if err != nil {
			return err
		}
		profile = resolved
	}
	selection, err := m.prepareLobbyHost(ctx, profile)
	if err != nil {
		return err
	}
	if state.HostNeedsPack &&
		(state.Room.Version != selection.version || state.Room.Loader != "" && state.Room.Loader != selection.loader ||
			state.Room.PackName != "" && state.Room.PackName != selection.name) {
		return errors.New("выбери исходную сборку лобби или закрой комнату и создай новую")
	}
	m.mu.Lock()
	guest := m.guest
	m.mu.Unlock()
	if guest != "" {
		_ = m.post(ctx, map[string]any{"action": "peer-leave", "peer": guest}, nil)
		m.disconnect()
	}
	var result struct {
		Room *socialRoom `json:"room"`
	}
	if err := m.post(ctx, map[string]any{"action": "room-create", "version": selection.version,
		"pack_name": selection.name, "loader": selection.loader, "mixed_login": true}, &result); err != nil {
		return err
	}
	if result.Room == nil || result.Room.manual() != (selection.profile == manualLobbyProfile) {
		return errors.New("закрой текущее лобби и создай новое")
	}
	m.mu.Lock()
	m.state.Room = result.Room
	m.applyLobbyHostLocked(selection)
	m.memberPreparation = make(map[string]lobbyPreparation)
	m.state.Status = "Лобби создано"
	m.mu.Unlock()
	_, _, port := m.game()
	m.updateHostedWorld(port)
	return nil
}

var errDirectTunnel = errors.New("прямое соединение не установлено")

func (m *socialManager) join(ctx context.Context, code string) error {
	return m.joinRoom(ctx, code, false)
}

func (m *socialManager) joinRoom(ctx context.Context, code string, fromInvite bool) error {
	attempts := directLobbyBudgets()
	m.mu.Lock()
	startingPeer := m.guest
	m.mu.Unlock()
	attemptJoin := func(retry, relay bool, signaling, tunnel time.Duration) error {
		target, peer := code, ""
		if retry {
			m.mu.Lock()
			recovery := m.guestRecoveryLocked()
			m.mu.Unlock()
			if recovery.guarded && recovery.code != "" && recovery.peer != startingPeer {
				target, peer = recovery.code, recovery.peer
			}
		}
		return m.joinOnce(ctx, target, peer, retry, fromInvite, relay, signaling, tunnel)
	}
	defer func() {
		m.mu.Lock()
		m.state.JoinAttempt = 0
		m.mu.Unlock()
	}()
	var err error
	for index, budget := range attempts {
		attempt := index + 1
		m.mu.Lock()
		m.state.JoinAttempt = attempt
		m.state.Error = ""
		m.state.Status = "Входим в лобби"
		m.mu.Unlock()
		err = attemptJoin(attempt > 1, false, budget.signaling, budget.tunnel)
		if attempt == len(attempts) || !errors.Is(err, errDirectTunnel) || ctx.Err() != nil ||
			time.Now().Before(identity.ServiceRetryAt(err)) {
			break
		}
		m.mu.Lock()
		relayAvailable := m.state.RelayEnabled
		m.mu.Unlock()
		if relayAvailable {
			break
		}
		m.logError(fmt.Errorf("попытка подключения %d: %w", attempt, err))
	}
	if errors.Is(err, errDirectTunnel) && ctx.Err() == nil && !time.Now().Before(identity.ServiceRetryAt(err)) {
		m.mu.Lock()
		relayEnabled := m.state.RelayEnabled
		m.mu.Unlock()
		if relayEnabled {
			err = runRelayFallback(ctx, err,
				func() error { return attemptJoin(true, true, 40*time.Second, 20*time.Second) },
				func() error {
					m.mu.Lock()
					m.state.JoinAttempt = 2
					m.state.Error = ""
					m.mu.Unlock()
					return attemptJoin(true, false, directRetrySignalBudget, 20*time.Second)
				}, identity.RelayCredentialsUnavailable, m.logError)
		}
	}
	return err
}

func (m *socialManager) joinOnce(ctx context.Context, code, resumePeer string, retry, fromInvite, relay bool, signalBudget, tunnelBudget time.Duration) error {
	var result struct {
		Room socialRoom    `json:"room"`
		Peer socialPeer    `json:"peer"`
		Host socialAccount `json:"host"`
	}
	m.mu.Lock()
	previousGuest := m.guest
	previousRoom := m.state.Room
	account := m.account
	m.mu.Unlock()
	connect, cancel := context.WithTimeout(ctx, signalBudget)
	defer cancel()
	trace, finishTrace := m.startICETrace("guest")
	if retry {
		trace.Stage("retry")
	}
	if fromInvite {
		trace.Stage("invite")
	}
	var peer *p2p.Peer
	var err error
	var waitOffer func(context.Context) (*webrtc.SessionDescription, error)
	if relay {
		trace.Stage("relay")
		m.mu.Lock()
		m.state.JoinAttempt = 3
		m.state.Status = "Подключаемся через ретранслятор"
		m.mu.Unlock()
	}
	var epoch uint64
	var registered, success bool
	traceResult := "offer_failed"
	defer func() {
		finishTrace(result.Peer.ID, peer, traceResult)
		if !success {
			if peer != nil {
				peer.Close()
			}
			if registered {
				// Retain membership for an explicit retry or leave.
				m.finishGuest(epoch, result.Peer.ID, peer)
			}
		}
	}()
	if !relay {
		peer, err = p2p.NewPeerWithICETrace(0, true, trace)
		if err != nil {
			return err
		}
		trace.Stage("offer_gather_started")
		waitOffer, err = peer.StartOffer()
		if err != nil {
			return fmt.Errorf("%w: подготовка WebRTC: %w", errDirectTunnel, err)
		}
	}
	traceResult = "signal_failed"
	join := map[string]any{"action": "room-join", "code": code}
	if resumePeer != "" {
		join["action"] = "room-reconnect"
		join["peer"] = resumePeer
	} else if host, ok := strings.CutPrefix(code, "friend:"); ok {
		join = map[string]any{"action": "friend-lobby-join", "target": host}
	} else if strings.HasPrefix(code, discordInvitePrefix) {
		join = map[string]any{"action": "discord-join", "secret": code}
	}
	if err := m.post(connect, join, &result); err != nil {
		if connect.Err() != nil || identity.TemporaryServiceError(err) {
			return fmt.Errorf("%w: вход в лобби: %w", errDirectTunnel, err)
		}
		return err
	}
	trace.Stage("room_joined")
	answerPoll := 600 * time.Millisecond
	if result.Room.Capacity > 8 {
		cancel()
		var cancelExpanded context.CancelFunc
		connect, cancelExpanded = context.WithTimeout(ctx, max(signalBudget, 65*time.Second))
		defer cancelExpanded()
		answerPoll = time.Second
	}
	// room-join already replaces the guest's previous peer in the same room.
	if previousGuest != "" && previousGuest != result.Peer.ID && (previousRoom == nil || previousRoom.Code != result.Room.Code) {
		leave, cancelLeave := context.WithTimeout(connect, 2*time.Second)
		_ = m.post(leave, map[string]any{"action": "peer-leave", "peer": previousGuest}, nil)
		cancelLeave()
	}
	if room := m.snapshot().Room; room != nil && room.Host == account {
		if err := m.post(connect, map[string]any{"action": "room-close"}, nil); err != nil {
			return err
		}
	}
	epoch = m.disconnect()
	m.mu.Lock()
	if m.epoch != epoch || m.account != account {
		m.mu.Unlock()
		traceResult = "superseded"
		return context.Canceled
	}
	m.peers[result.Peer.ID] = peer
	if peer != nil {
		m.bindLobbyVoice(peer, result.Peer.ID, "", epoch)
	}
	registered = true
	m.guest = result.Peer.ID
	m.state.Status = "Установка P2P соединения"
	if relay {
		m.state.Status = "Подключаемся через ретранслятор"
	} else if retry {
		m.state.Status = "Повторная попытка прямого подключения"
	}
	m.state.HostName = result.Host.Username
	m.state.Room = &result.Room
	m.state.NoPack = result.Room.manual()
	m.mu.Unlock()
	traceResult = "offer_failed"
	if relay {
		relayPeer, relayErr := m.newRelayPeer(connect, result.Peer.ID, 0, trace)
		if relayErr != nil {
			if errors.Is(relayErr, errTURNLimit) {
				m.notifyTURNLimit()
				return relayErr
			}
			return fmt.Errorf("%w: ретранслятор: %w", errDirectTunnel, relayErr)
		}
		m.mu.Lock()
		if m.epoch != epoch || m.guest != result.Peer.ID {
			m.mu.Unlock()
			relayPeer.Close()
			return context.Canceled
		}
		peer = relayPeer
		m.peers[result.Peer.ID] = peer
		m.bindLobbyVoice(peer, result.Peer.ID, "", epoch)
		m.mu.Unlock()
		trace.Stage("offer_gather_started")
		waitOffer, err = peer.StartOffer()
		if err != nil {
			return fmt.Errorf("%w: подготовка WebRTC: %w", errDirectTunnel, err)
		}
	}
	offer, err := waitOffer(connect)
	if err != nil {
		return fmt.Errorf("%w: подготовка WebRTC: %w", errDirectTunnel, err)
	}
	if relay && !offerUsesRelay(offer) {
		return fmt.Errorf("%w: TURN не выдал ICE-кандидата", errDirectTunnel)
	}
	trace.Stage("offer_created")
	traceResult = "signal_failed"
	if err = m.post(connect, map[string]any{"action": "signal", "peer": result.Peer.ID, "description": offer}, nil); err != nil {
		if connect.Err() != nil || identity.TemporaryServiceError(err) {
			return fmt.Errorf("%w: отправка предложения WebRTC: %w", errDirectTunnel, err)
		}
		return err
	}
	trace.Stage("offer_sent")
	traceResult = "answer_wait_failed"
	m.mu.Lock()
	if m.epoch == epoch && !relay {
		m.state.Status = "Ждём ответа лидера"
	}
	m.mu.Unlock()
	for {
		var reply struct {
			Peer socialPeer `json:"peer"`
		}
		if err = m.post(connect, map[string]any{"action": "peer-state", "peer": result.Peer.ID}, &reply); err != nil {
			if connect.Err() != nil || identity.TemporaryServiceError(err) {
				return fmt.Errorf("%w: ожидание ответа хоста: %w", errDirectTunnel, err)
			}
			return err
		}
		if reply.Peer.Answer != nil {
			trace.Stage("answer_received")
			traceResult = "answer_failed"
			if err = peer.SetAnswer(*reply.Peer.Answer); err != nil {
				return err
			}
			trace.Stage("answer_applied")
			break
		}
		switch reply.Peer.Rejection {
		case "turn-limit":
			m.notifyTURNLimit()
			return errTURNLimit
		case "connection":
			return fmt.Errorf("%w: лидер не смог открыть туннель", errDirectTunnel)
		}
		select {
		case <-connect.Done():
			return fmt.Errorf("%w: ожидание ответа хоста: %w", errDirectTunnel, connect.Err())
		case <-time.After(answerPoll):
		}
		answerPoll = min(answerPoll+answerPoll/2, 2*time.Second)
	}
	cancel()
	m.mu.Lock()
	if m.epoch == epoch && !relay {
		m.state.Status = "Открываем P2P-туннель"
	}
	m.mu.Unlock()
	link, cancelLink := context.WithTimeout(ctx, tunnelBudget)
	defer cancelLink()
	traceResult = "tunnel_failed"
	var port int
	provider := m.snapshot().LobbyProvider
	if provider != "" && provider != "sintet" || result.Room.MixedLogin {
		port, err = peer.ListenLocal(link)
	} else {
		port, err = peer.Listen(link)
	}
	if err != nil {
		return fmt.Errorf("%w: открытие P2P-туннеля: %w", errDirectTunnel, err)
	}
	traceResult = "ready"
	finishTrace(result.Peer.ID, peer, traceResult)
	announce, cancelAnnounce := context.WithCancel(m.ctx)
	m.mu.Lock()
	if m.epoch != epoch || m.guest != result.Peer.ID {
		m.mu.Unlock()
		cancelAnnounce()
		return context.Canceled
	}
	m.roomCancel = cancelAnnounce
	m.state.Room = &result.Room
	m.state.NoPack = result.Room.manual()
	m.guestPort = port
	m.state.Status = "Вы в лобби"
	m.mu.Unlock()
	go func() {
		defer cancelAnnounce()
		<-peer.Closed()
		if recovery, ok := m.finishGuest(epoch, result.Peer.ID, peer); ok {
			m.recoverGuestLobby(recovery)
		}
	}()
	success = true
	exchange, cancelExchange := context.WithTimeout(ctx, 3*time.Second)
	_, _ = m.exchangeLobby(exchange, peer, epoch)
	cancelExchange()
	go m.watchGuestLobby(announce, peer, epoch, result.Host)
	m.mu.Lock()
	manual := m.state.NoPack
	m.mu.Unlock()
	if manual {
		return nil
	}
	return m.prepareGuestPack(ctx, peer, epoch, result.Host, fromInvite)
}

// A previous session may finish after a new join. Only its own generation may
// release the advertised endpoint or change the currently visible room status.
func (m *socialManager) finishGuest(epoch uint64, id string, peer *p2p.Peer) (guestLobbyRecovery, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.epoch != epoch || m.guest != id || m.peers[id] != peer {
		return guestLobbyRecovery{}, false
	}
	recovery := m.guestRecoveryLocked()
	limited := peer != nil && peer.Relayed() && (m.state.LobbyTURNUsage.exhausted() || m.state.TURNUsage.exhausted())
	reconnect := !limited && m.guestPort != 0 && recovery.guarded && recovery.code != "" &&
		time.Since(m.lastGuestRecovery) >= 45*time.Second
	if reconnect {
		m.lastGuestRecovery = time.Now()
	}
	delete(m.peers, id)
	m.state.LocalPort = 0
	m.guestPort = 0
	m.guestWorldDigest = ""
	m.guestVersionOnly = false
	m.state.WorldReady = false
	m.state.InWorld = false
	m.state.AutoConnect = recovery.autoConnect
	m.gameCommandPort = 0
	m.gameJoinUntil = time.Time{}
	m.state.Ping = 0
	if m.state.Room == nil {
		m.guest = ""
		m.state.HostName = ""
	}
	m.state.Status = "Связь прервалась. Подключись повторно"
	if limited {
		m.state.Status = turnLimitMessage
		m.state.AutoConnect = false
	}
	if m.packCancel != nil {
		m.packCancel()
		m.packCancel = nil
	}
	m.guestPack = nil
	m.state.Pack = nil
	return recovery, reconnect
}

func (m *socialManager) action(ctx context.Context, action, target string) error {
	if strings.HasPrefix(action, "world-") {
		m.actions.Lock()
		defer m.actions.Unlock()
		worldCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
		return m.worldAction(worldCtx, action, target)
	}

	switch action {
	case "voice-enable", "voice-mic", "voice-mute", "voice-spatial", "voice-range", "voice-volume", "voice-volume-mute":
		if err := ctx.Err(); err != nil {
			return err
		}
		return m.voiceAction(action, target)
	}
	if action == "auto-connect" {
		if err := ctx.Err(); err != nil {
			return err
		}
		m.identity()
		return m.setAutoLobbyConnect(target == "true")
	}
	m.actions.Lock()
	defer m.actions.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	m.identity()
	if !m.snapshot().Enabled {
		return errors.New("выберите профиль для лобби")
	}
	switch action {
	case "host", "join", "request", "friend-accept", "friend-remove", "invite", "invite-accept", "invite-decline", "discord-join", "join-friend", "lobby-friends-open":
		if _, err := m.lobbyClient(ctx); err != nil {
			return err
		}
	}
	m.mu.Lock()
	syncing := m.packCancel != nil
	m.mu.Unlock()
	if syncing && action != "close" && action != "cancel-pack" {
		return errors.New("дождитесь синхронизации сборки или отмените её")
	}
	m.mu.Lock()
	m.state.Busy = true
	m.mu.Unlock()
	defer func() { m.mu.Lock(); m.state.Busy = false; m.mu.Unlock() }()
	switch action {
	case "host", "join", "join-friend", "invite-accept", "discord-join", "reconnect-lobby":
		m.wakeSocialPoll()
	}
	var err error
	switch action {
	case "reconnect-lobby":
		m.mu.Lock()
		recovery := m.guestRecoveryLocked()
		m.mu.Unlock()
		if recovery.code == "" {
			err = errors.New("сначала войди в лобби")
		} else {
			err = m.resumeGuestLobby(ctx, recovery)
		}
	case "launch-host":
		err = m.launchLobbyHost(ctx)
	case "refresh-pack":
		err = m.refreshLobbyPack(ctx)
	case "change-lobby-pack":
		err = m.changeLobbyPack(ctx, target)
	case "lobby-capacity", "lobby-capacity-confirm":
		err = m.resizeLobby(ctx, target, action == "lobby-capacity-confirm")
	case "retry-pack":
		err = m.retryGuestPack(ctx)
	case "connect-game":
		err = m.connectPreparedPackWithLaunch(ctx, true)
	case "auto-join":
		m.mu.Lock()
		wanted := m.state.AutoConnect && m.lobbyConnectBusy && !m.state.InWorld
		m.mu.Unlock()
		if wanted {
			err = m.connectPreparedPack(ctx)
		}
	case "sync-pack":
		err = m.startPackSync(target)
	case "cancel-pack":
		m.mu.Lock()
		m.packConsent = ""
		cancel := m.packCancel
		m.mu.Unlock()
		if cancel != nil {
			cancel()
		}
	case "host":
		err = m.host(ctx, target)
	case "join":
		err = m.join(ctx, target)
	case "join-friend":
		if m.snapshot().Room != nil {
			return errors.New("сначала выйди из текущего лобби")
		}
		err = m.joinRoom(ctx, "friend:"+target, false)
	case "lobby-friends-open":
		state := m.snapshot()
		if !state.Leader || state.Room == nil || target != "true" && target != "false" {
			return errors.New("доступно только лидеру лобби")
		}
		err = m.post(ctx, map[string]any{"action": "room-friends-open", "code": state.Room.Code, "open": target == "true"}, nil)
	case "close":
		m.mu.Lock()
		guest := m.guest
		m.mu.Unlock()
		m.disconnect()
		if guest != "" {
			err = m.post(ctx, map[string]any{"action": "peer-leave", "peer": guest}, nil)
		} else {
			err = m.post(ctx, map[string]any{"action": "room-close"}, nil)
		}
	case "kick":
		state := m.snapshot()
		if !state.Leader || target == state.Room.Host {
			err = errors.New("исключать участников может только лидер лобби")
			break
		}
		err = m.post(ctx, map[string]any{"action": "kick", "target": target, "code": state.Room.Code}, nil)
		if err == nil {
			m.mu.Lock()
			var kicked *p2p.Peer
			for _, entry := range state.Peers {
				if entry.Guest == target {
					kicked = m.peers[entry.ID]
					delete(m.peers, entry.ID)
					break
				}
			}
			m.mu.Unlock()
			if kicked != nil {
				kicked.Close()
			}
		}
	case "invite":
		if _, err := uuid.Parse(target); err != nil {
			return errors.New("профиль друга недоступен")
		}
		state := m.snapshot()
		for _, member := range state.Members {
			if member.ID == target {
				return errors.New("друг уже в лобби")
			}
		}
		if state.Room == nil {
			err = m.host(ctx, manualLobbyProfile)
		} else if !state.Leader {
			return errors.New("приглашать друзей может только лидер лобби")
		}
		if err == nil {
			err = m.post(ctx, map[string]any{"action": "invite", "target": target}, nil)
		}
	case "discord-join":
		if m.app.State().Busy {
			return errors.New("дождитесь завершения текущего запуска или установки")
		}
		if m.snapshot().Room != nil {
			return errors.New("сначала выйди из текущего лобби")
		}
		err = m.joinRoom(ctx, target, true)
	case "invite-accept", "invite-decline":
		if action == "invite-accept" && m.app.State().Busy {
			return errors.New("дождитесь завершения текущего запуска или установки")
		}
		var reply struct {
			Code string `json:"code"`
		}
		err = m.post(ctx, map[string]any{"action": action, "invite": target}, &reply)
		if err == nil && action == "invite-accept" {
			err = m.joinRoom(ctx, reply.Code, true)
		}
	case "request", "friend-accept", "friend-remove":
		err = m.post(ctx, map[string]any{"action": action, "target": target}, nil)
	default:
		err = errors.New("неизвестное действие")
	}
	if err != nil {
		m.mu.Lock()
		if (action == "join" || action == "join-friend" || action == "invite-accept" || action == "discord-join" || action == "reconnect-lobby") && m.guestPort == 0 {
			m.state.Status = "Не удалось подключиться"
		}
		m.mu.Unlock()
	}
	m.error(err)
	if err == nil {
		if action == "host" || action == "join" || action == "close" {
			m.sendDiagnostic(action, nil)
		}
		if action == "invite-accept" || action == "discord-join" {
			m.sendDiagnostic("connected", nil)
		}
	}
	if err == nil {
		if action == "join" || action == "join-friend" || action == "invite-accept" || action == "discord-join" || action == "reconnect-lobby" {
			go m.refresh()
		} else {
			m.refresh()
		}
		return nil
	}
	return errors.New(playerFacingSocialError(err))
}

// SetFriendsPanelOpen refreshes the catalog of friends promptly when the panel opens.
func (a *App) SetFriendsPanelOpen(open bool) {
	m := a.social
	if m == nil {
		return
	}
	m.mu.Lock()
	opening := open && !m.friendsPanelOpen
	m.friendsPanelOpen = open
	m.mu.Unlock()
	if opening {
		m.wakeSocialPoll()
	}
}

func (a *App) FriendsState() socialState {
	if a.social == nil {
		return socialState{}
	}
	state := a.social.snapshot()
	state.GameRunning = a.State().Running
	return state
}

// RefreshProfileBadges refreshes the signed-in social snapshot after a catalog signal.
func (a *App) RefreshProfileBadges() socialState {
	if m := a.social; m != nil {
		m.mu.Lock()
		refresh := m.client != nil && time.Since(m.lastBadgeRefresh) >= time.Second
		if refresh {
			m.lastBadgeRefresh = time.Now()
		}
		m.mu.Unlock()
		if refresh {
			m.refresh()
		}
	}
	return a.FriendsState()
}

func (a *App) FriendsAction(action, target string) error {
	if a.social == nil {
		return errors.New("сервис запускается")
	}
	return a.social.action(a.social.ctx, action, target)
}
func (a *App) FriendsSearch(query string) ([]socialAccount, error) {
	if a.social == nil {
		return nil, errors.New("сервис запускается")
	}
	if _, err := a.social.lobbyClient(a.social.ctx); err != nil {
		return nil, err
	}
	var reply struct {
		Accounts []socialAccount `json:"accounts"`
	}
	err := a.social.request(a.social.ctx, "GET", "/api/social/search?q="+url.QueryEscape(query), nil, &reply)
	if err == nil {
		for i := range reply.Accounts {
			reply.Accounts[i].AvatarURL = a.social.avatarURL(reply.Accounts[i].ID, reply.Accounts[i].AvatarDigest)
		}
	}
	return reply.Accounts, err
}
func (m *socialManager) startIPC() error {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	var secret [32]byte
	if _, err = rand.Read(secret[:]); err != nil {
		listener.Close()
		return err
	}
	m.address = listener.Addr().String()
	m.secret = hex.EncodeToString(secret[:])
	m.server = &http.Server{ReadHeaderTimeout: 2 * time.Second, ReadTimeout: 3 * time.Second, WriteTimeout: 110 * time.Second, IdleTimeout: 10 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if r.Host != m.address || r.Header.Get("Origin") != "" || subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+m.secret)) != 1 {
			http.Error(w, "Forbidden", 403)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if r.Method == "GET" && r.URL.Path == "/spectrum" && m.app != nil {
			json.NewEncoder(w).Encode(map[string]any{"bands": m.app.ProfileAudioSpectrum(true)})
			return
		}
		if r.Method == "GET" && r.URL.Path == "/media-cover" {
			// []byte is base64 in JSON; empty while the download is pending.
			json.NewEncoder(w).Encode(map[string]any{"image": remoteMediaCovers.get(r.URL.Query().Get("url"))})
			return
		}
		if r.Method == "GET" && r.URL.Path == "/badges" {
			json.NewEncoder(w).Encode(m.overlayBadges.read(m.ctx, r.URL.Query().Get("revision")))
			return
		}
		if r.Method == "GET" && r.URL.Path == "/avatar" {
			id := r.URL.Query().Get("id")
			address := ""
			state := m.snapshot()
			for _, f := range state.Friends {
				if f.Account != nil && f.Account.ID == id {
					address = f.Account.AvatarURL
					break
				}
			}
			for _, member := range state.Members {
				if member.ID == id {
					address = member.AvatarURL
					break
				}
			}
			if address == "" {
				http.NotFound(w, r)
				return
			}
			data, _, err := m.app.avatarBytes(address)
			if err != nil {
				http.Error(w, "Avatar unavailable", 503)
				return
			}
			pixels, err := overlayAvatarPNG(data, false)
			if err != nil {
				http.Error(w, "Avatar unavailable", 503)
				return
			}
			json.NewEncoder(w).Encode(map[string]string{"pixels": pixels})
			return
		}
		if r.Method == "GET" && r.URL.Path == "/music-cover" {
			id, digest := r.URL.Query().Get("id"), r.URL.Query().Get("digest")
			for _, friend := range m.snapshot().Friends {
				if friend.Account == nil || friend.Account.ID != id || friend.Status != "accepted" || friend.Presence == nil || friend.Presence.Activity == nil {
					continue
				}
				music := friend.Presence.Activity.Music
				if music == nil || music.Digest == "" || music.Digest != digest {
					break
				}
				ctx, cancel := context.WithTimeout(r.Context(), 2500*time.Millisecond)
				data, err := m.friendMusicCover(ctx, id, digest)
				cancel()
				if err == nil && len(data) > 0 {
					if pixels, err := overlayPNG(data, false, 48); err == nil {
						json.NewEncoder(w).Encode(map[string]string{"pixels": pixels})
						return
					}
				}
				break
			}
			http.NotFound(w, r)
			return
		}
		if r.Method == "GET" && r.URL.Path == "/game/lobby-login" {
			port, _ := strconv.Atoi(r.URL.Query().Get("port"))
			id := m.consumeLobbyAdmission(port, r.URL.Query().Get("name"))
			if id == "" {
				http.Error(w, "denied", http.StatusForbidden)
				return
			}
			w.Header().Set("Content-Type", "text/plain")
			fmt.Fprint(w, id)
			return
		}
		if r.Method == "GET" && (r.URL.Path == "/game/command" || r.URL.Path == "/game/presence") {
			m.observeBridgeActivity(r.Header)
			if r.URL.Path == "/game/presence" {
				fmt.Fprint(w, "ok")
				return
			}
			m.observeLobbyVoicePose(w, r.Header)
			id, port := m.pollGameCommand(r.Header.Get("X-Sintet-Join-Ready") == "1")
			m.mu.Lock()
			m.bridgeMixedSeen = time.Time{}
			if r.Header.Get("X-Sintet-Mixed-Ready") == "1" {
				m.bridgeMixedSeen = time.Now()
			}
			if room := m.state.Room; room != nil && room.Host == m.account && room.Capacity > 8 {
				w.Header().Set("X-Sintet-Lobby-Capacity", strconv.Itoa(room.Capacity))
			}
			m.mu.Unlock()
			m.shaderBridge.poll(w, r.Header.Get("X-Sintet-Bridge-Run"))
			if m.openTransferredWorld(r.Header) {
				w.Header().Set("X-Sintet-World-Open", "1")
			}
			w.Header().Set("Content-Type", "text/plain")
			fmt.Fprintf(w, "%d %d", id, port)
			return
		}
		if r.Method == "POST" && r.URL.Path == "/game/shader-result" {
			var id, result string
			if _, err := fmt.Fscan(http.MaxBytesReader(w, r.Body, 128), &id, &result); err == nil {
				m.shaderBridge.complete(r.Header.Get("X-Sintet-Bridge-Run"), id, result)
			}
			fmt.Fprint(w, "ok")
			return
		}
		if r.Method == "POST" && r.URL.Path == "/game/result" {
			var id uint64
			var result string
			_, err := fmt.Fscan(http.MaxBytesReader(w, r.Body, 128), &id, &result)
			m.mu.Lock()
			if err == nil && id == m.gameCommand && m.gameCommandEpoch == m.epoch && m.gameCommandPort == m.state.LocalPort && m.gameCommandPort != 0 {
				m.gameCommandPort = 0
				if result == "ok" {
					m.gameJoinUntil = time.Now().Add(50 * time.Second)
					m.state.Status = "Minecraft подключается к миру"
					m.state.Error = ""
				} else {
					m.state.Error = "Minecraft не выполнил вход. Выйдите в главное меню и повторите; подробности в журнале игры."
				}
			}
			m.mu.Unlock()
			fmt.Fprint(w, "ok")
			return
		}
		if r.Method == "GET" && r.URL.Path == "/state" {
			json.NewEncoder(w).Encode(m.snapshot())
			return
		}
		if r.Method == "POST" && r.URL.Path == "/action" {
			var body struct {
				Action string `json:"action"`
				Target string `json:"target"`
			}
			if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body) != nil {
				http.Error(w, "Invalid request", 400)
				return
			}
			if body.Action == "request" || body.Action == "friend-accept" {
				json.NewEncoder(w).Encode(map[string]string{"error": "Добавляйте друзей в лаунчере"})
				return
			}
			err := m.action(m.ctx, body.Action, body.Target)
			if err != nil {
				json.NewEncoder(w).Encode(map[string]any{"error": err.Error()})
				return
			}
			json.NewEncoder(w).Encode(map[string]any{"ok": true})
			return
		}
		http.NotFound(w, r)
	})}
	go m.server.Serve(listener)
	go func() { <-m.ctx.Done(); m.server.Close() }()
	return nil
}

// Only the currently established local P2P tunnel can become a game command.
func (m *socialManager) connectGame() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.state.LocalPort <= 0 || m.state.LocalPort > 65535 {
		return errors.New("сначала подключитесь к лобби и дождитесь P2P-соединения")
	}
	if time.Since(m.bridgeSeen) > 3*time.Second {
		return errors.New("игровой мост недоступен: запустите Minecraft из обновлённого Sintet")
	}
	if m.gameJoinPendingLocked() {
		return nil
	}
	m.setGameCommandLocked(m.state.LocalPort, false, 15*time.Second)
	m.state.Status = "Передаём подключение в Minecraft"
	return nil
}

func (m *socialManager) gameJoinPendingLocked() bool {
	if m.gameCommandEpoch != m.epoch || m.state.LocalPort == 0 {
		return false
	}
	now := time.Now()
	return m.gameCommandPort == m.state.LocalPort && now.Before(m.gameCommandUntil) || now.Before(m.gameJoinUntil)
}

func (m *socialManager) setGameCommandLocked(port int, waitForMenu bool, timeout time.Duration) uint64 {
	m.gameCommand++
	m.gameCommandPort = port
	m.gameCommandEpoch = m.epoch
	m.gameJoinUntil = time.Time{}
	m.gameCommandMenu = waitForMenu
	m.gameCommandUntil = time.Now().Add(timeout)
	return m.gameCommand
}

func (m *socialManager) pollGameCommand(menuReady bool) (uint64, int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.bridgeSeen = time.Now()
	id, port := m.gameCommand, m.gameCommandPort
	if m.gameCommandEpoch != m.epoch || port != m.state.LocalPort ||
		!m.bridgeSeen.Before(m.gameCommandUntil) || m.gameCommandMenu && !menuReady {
		port = 0
	}
	return id, port
}

func (m *socialManager) queueColdLobbyJoin(plan *guestPack, port int, useBridge bool) {
	const timeout = 4 * time.Minute
	m.mu.Lock()
	if m.guestPack != plan || m.epoch != plan.epoch || m.state.LocalPort != port || !plan.peer.Connected() {
		m.mu.Unlock()
		return
	}
	if !useBridge {
		m.gameCommandEpoch = m.epoch
		m.gameJoinUntil = time.Now().Add(2 * time.Minute)
		m.state.Status = "Minecraft подключается к миру"
		m.mu.Unlock()
		return
	}
	id := m.setGameCommandLocked(port, true, timeout)
	m.state.Status = "Ждём главное меню Minecraft для подключения"
	m.mu.Unlock()

	time.AfterFunc(timeout, func() {
		running := m.app.State().Running
		m.mu.Lock()
		defer m.mu.Unlock()
		if m.epoch != plan.epoch || m.gameCommand != id || m.gameCommandPort == 0 {
			return
		}
		m.gameCommandPort = 0
		if running && m.state.LocalPort == port {
			m.state.Error = "Minecraft не подтвердил готовность. Повтори вход из оверлея."
		}
	})
}

func (m *socialManager) avatarURL(id, digest string) string {
	if m.app.avatarDB == nil || !avatarAccountID.MatchString(id) || !avatarDigest.MatchString(digest) {
		return ""
	}
	return strings.TrimRight(m.app.avatarDB.ImageOrigin, "/") + "/avatars/" + id + "/" + digest + ".png"
}
