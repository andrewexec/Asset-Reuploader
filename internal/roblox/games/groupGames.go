package games

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"github.com/kartFr/Asset-Reuploader/internal/retry"
	"github.com/kartFr/Asset-Reuploader/internal/roblox"
)

func NewGroupGamesHandler(c *roblox.Client, groupID int64, cursor ...string) (func() (*GamesResponse, error), error) {
	address := fmt.Sprintf("https://games.roblox.com/v2/groups/%d/gamesV2?limit=100", groupID)
	if len(cursor) > 0 {
		address += "&cursor=" + url.QueryEscape(cursor[0])
	}
	req, err := http.NewRequest("GET", address, http.NoBody)
	if err != nil {
		return func() (*GamesResponse, error) { return nil, nil }, err
	}

	return func() (*GamesResponse, error) {
		c.AttachCookie(req)

		resp, err := c.DoRequest(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return nil, errors.New(resp.Status)
		}

		var gamesResponse GamesResponse
		json.NewDecoder(resp.Body).Decode(&gamesResponse)
		return &gamesResponse, nil
	}, nil
}

func GroupGames(c *roblox.Client, groupID int64) (*GamesResponse, error) {
	var all GamesResponse
	cursor := ""
	seen := map[string]bool{}
	for {
		handler, err := NewGroupGamesHandler(c, groupID, cursor)
		if err != nil {
			return nil, err
		}
		page, err := retry.Do(retry.NewOptions(retry.Tries(3)), func(_ int) (*GamesResponse, error) {
			gamePagePacer.Wait()
			page, err := handler()
			if err != nil {
				return nil, &retry.ContinueRetry{Err: err}
			}
			return page, nil
		})
		if err != nil {
			return nil, err
		}
		all.Data = append(all.Data, page.Data...)
		cursor = page.NextPageCursor
		if cursor == "" {
			return &all, nil
		}
		if seen[cursor] {
			return nil, fmt.Errorf("repeated games cursor")
		}
		seen[cursor] = true
	}
}
