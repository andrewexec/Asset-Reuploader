package main

import (
	"encoding/json"
	"net/http"

	"github.com/kartFr/Asset-Reuploader/internal/app/assets/shared/permissions"
	appcontext "github.com/kartFr/Asset-Reuploader/internal/app/context"
	"github.com/kartFr/Asset-Reuploader/internal/app/request"
	"github.com/kartFr/Asset-Reuploader/internal/roblox"
)

type preflightResult struct {
	AccountID  int64  `json:"accountId"`
	Username   string `json:"username"`
	PlaceID    int64  `json:"placeId"`
	PlaceName  string `json:"placeName"`
	UniverseID int64  `json:"universeId"`
	Error      string `json:"error,omitempty"`
}

func preflight(c *roblox.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if c == nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			_ = json.NewEncoder(w).Encode(preflightResult{Error: "No account selected"})
			return
		}
		var raw request.RawRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&raw); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(preflightResult{Error: "Invalid request"})
			return
		}
		user := c.UserInfo()
		result := preflightResult{AccountID: user.ID, Username: user.Username, PlaceID: raw.PlaceID}
		req, err := request.FromRawRequest(c, &raw)
		if err == nil {
			result.UniverseID, result.PlaceName = req.UniverseID, req.PlaceName
			err = permissions.CanEditUniverse(appcontext.New(c, nil), req)
		}
		if err != nil {
			result.Error = err.Error()
			w.WriteHeader(http.StatusForbidden)
		}
		_ = json.NewEncoder(w).Encode(result)
	}
}
