package request

import (
	"context"
	"fmt"

	"github.com/kartFr/Asset-Reuploader/internal/roblox"
	"github.com/kartFr/Asset-Reuploader/internal/roblox/games"
)

type RunHooks struct {
	Context context.Context
	Begin   func(int64) bool
	Fail    func(int64, string)
	Stage   func(string)
}

type RawRequest struct {
	Hooks           *RunHooks `json:"-"`
	ResultCursor    bool      `json:"resultCursor"`
	PlaceID         int64     `json:"placeId"`
	CreatorID       int64     `json:"creatorId"`
	IDs             []int64   `json:"ids"`
	DefaultPlaceIDs []int64   `json:"defaultPlaceIds"`
	PluginVersion   string    `json:"pluginVersion"`
	AssetType       string    `json:"assetType"`
	ExportJSON      bool      `json:"exportJSON"`
	IsGroup         bool      `json:"isGroup"`
}

type Request struct {
	PlaceName       string
	UniverseID      int64
	PlaceID         int64
	CreatorID       int64
	IDs             []int64
	DefaultPlaceIDs []int64
	IsGroup         bool
}

func FromRawRequest(c *roblox.Client, req *RawRequest) (*Request, error) {
	placeID := req.PlaceID

	placesInfo, err := games.MultiGetPlaceDetails(c, []int64{placeID})
	if err != nil {
		return nil, err
	}

	if len(placesInfo) == 0 || placesInfo[0].UniverseID <= 0 {
		return nil, fmt.Errorf("no universe found for place %d", placeID)
	}

	return &Request{
		PlaceName:       placesInfo[0].Name,
		UniverseID:      placesInfo[0].UniverseID,
		PlaceID:         placeID,
		CreatorID:       req.CreatorID,
		IDs:             req.IDs,
		DefaultPlaceIDs: req.DefaultPlaceIDs,
		IsGroup:         req.IsGroup,
	}, nil
}
