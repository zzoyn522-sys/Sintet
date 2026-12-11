package serverdirectory

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const javaEndpoint = "https://minecraft-java-servers.com/api/v1/servers?online=true&min_players=1&per_page=500"
const fallbackEndpoint = "https://minecraftservers.gg/api/v1/servers?edition=java&limit=500"
const workerEndpoint = "https://sintet-server-directory.zzoyn522.workers.dev/servers"

type Server struct {
	Name        string   `json:"name"`
	Address     string   `json:"address"`
	Online      bool     `json:"online"`
	Players     int      `json:"players"`
	PlayersMax  int      `json:"players_max"`
	GameModes   []string `json:"gamemodes"`
	Languages   []string `json:"languages"`
	Version     string   `json:"version"`
	URL         string   `json:"url"`
	Description string   `json:"description,omitempty"`
	Region      string   `json:"region,omitempty"`
	Cracked     *bool    `json:"cracked"`
}

type Listing struct {
	Cite        string    `json:"cite"`
	GeneratedAt time.Time `json:"generated_at"`
	Servers     []Server  `json:"servers"`
}

type javaServer struct {
	Name        string   `json:"name"`
	Host        string   `json:"host"`
	Port        int      `json:"port"`
	Status      string   `json:"status"`
	Players     int      `json:"players_online"`
	Capacity    int      `json:"players_total"`
	Types       []string `json:"types"`
	Language    string   `json:"language"`
	Version     string   `json:"version"`
	URL         string   `json:"url"`
	Description string   `json:"short_description"`
}

func Fetch(ctx context.Context) (Listing, error) {
	var edge Listing
	if err := read(ctx, workerEndpoint, &edge); err == nil && !edge.GeneratedAt.IsZero() && len(edge.Servers) > 0 {
		return edge, nil
	}
	listing, primaryErr := fetchJavaDirectory(ctx)
	if primaryErr == nil {
		return listing, nil
	}
	if err := read(ctx, fallbackEndpoint, &listing); err != nil {
		return Listing{}, errors.Join(primaryErr, err)
	}
	if listing.GeneratedAt.IsZero() || listing.Servers == nil {
		return Listing{}, errors.New("fallback server directory: incomplete response")
	}
	listing.Cite = "https://minecraftservers.gg/"
	return listing, nil
}

func fetchJavaDirectory(ctx context.Context) (Listing, error) {
	var payload struct {
		Data []javaServer `json:"data"`
	}
	if err := read(ctx, javaEndpoint, &payload); err != nil {
		return Listing{}, err
	}
	if len(payload.Data) == 0 {
		return Listing{}, errors.New("server directory: empty response")
	}
	listing := Listing{
		Cite:        "https://minecraft-java-servers.com/",
		GeneratedAt: time.Now(),
		Servers:     make([]Server, 0, len(payload.Data)),
	}
	for _, row := range payload.Data {
		address := row.Host
		if address == "" {
			continue
		}
		if row.Port > 0 && row.Port != 25565 {
			address = net.JoinHostPort(address, strconv.Itoa(row.Port))
		}
		listing.Servers = append(listing.Servers, Server{
			Name: row.Name, Address: address, Online: row.Status == "online",
			Players: row.Players, PlayersMax: row.Capacity, GameModes: row.Types,
			Languages: []string{row.Language}, Version: row.Version, URL: row.URL,
			Description: strings.TrimSpace(row.Description),
		})
	}
	return listing, nil
}

func read(ctx context.Context, url string, target any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Sintet Launcher (https://sintet.xyz)")
	client := &http.Client{
		Timeout: 8 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	response, err := client.Do(req)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("server directory: HTTP %d", response.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(response.Body, 4<<20)).Decode(target)
}
