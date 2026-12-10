package workshop

import (
	"context"
	"errors"
	"time"
)

// ReleaseRecord carries the catalog's display version and publication metadata.
type ReleaseRecord struct {
	Number    string    `json:"number"`
	Published time.Time `json:"published"`
	Channel   string    `json:"channel"`
	Games     []string  `json:"games"`
}

func (c *Client) ReleaseHistory(ctx context.Context, provider, id string) ([]ReleaseRecord, error) {
	if !safeID.MatchString(id) {
		return nil, errors.New("неверный ID мода")
	}
	switch provider {
	case "modrinth":
		var response []struct {
			Number    string    `json:"version_number"`
			Published time.Time `json:"date_published"`
			Channel   string    `json:"version_type"`
			Games     []string  `json:"game_versions"`
		}
		if err := c.get(ctx, provider, "/project/"+id+"/version", &response); err != nil {
			return nil, err
		}
		records := make([]ReleaseRecord, 0, len(response))
		for _, row := range response {
			records = append(records, ReleaseRecord{Number: row.Number, Published: row.Published, Channel: row.Channel, Games: row.Games})
		}
		return records, nil
	case "curseforge":
		var response struct {
			Data []cfFile
		}
		if err := c.get(ctx, provider, "/mods/"+id+"/files?pageSize=50&index=0", &response); err != nil {
			return nil, err
		}
		records := make([]ReleaseRecord, 0, len(response.Data))
		for _, file := range response.Data {
			if file.ReleaseType == 1 {
				records = append(records, ReleaseRecord{Number: file.DisplayName, Published: file.FileDate, Channel: "release", Games: Games(file.GameVersions)})
			}
		}
		return records, nil
	default:
		return nil, errors.New("неизвестный источник обновлений")
	}
}
