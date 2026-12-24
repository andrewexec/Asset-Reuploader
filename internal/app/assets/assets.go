package assets

import (
	"errors"
	"fmt"

	"github.com/kartFr/Asset-Reuploader/internal/app/assets/animation"
	"github.com/kartFr/Asset-Reuploader/internal/app/assets/gamepass"
	"github.com/kartFr/Asset-Reuploader/internal/app/assets/mesh"
	"github.com/kartFr/Asset-Reuploader/internal/app/assets/shared/clientutils"
	"github.com/kartFr/Asset-Reuploader/internal/app/assets/shared/permissions"
	"github.com/kartFr/Asset-Reuploader/internal/app/assets/sound"
	"github.com/kartFr/Asset-Reuploader/internal/app/context"
	"github.com/kartFr/Asset-Reuploader/internal/app/request"
	"github.com/kartFr/Asset-Reuploader/internal/app/response"
	"github.com/kartFr/Asset-Reuploader/internal/console"
	"github.com/kartFr/Asset-Reuploader/internal/roblox"
)

var assetModules = map[string]func(ctx *context.Context, r *request.Request){
	"Animation": animation.Reupload,
	"GamePass":  gamepass.Reupload,
	"Mesh":      mesh.Reupload,
	"Sound":     sound.Reupload,
}

func NewReuploadHandlerWithType(assetType string, c *roblox.Client, r *request.RawRequest, resp *response.Response, onProcessed func(int)) (func() error, error) {
	reupload, exists := assetModules[assetType]
	if !exists {
		return func() error { return nil }, errors.New(assetType + " module does not exist")
	}

	return func() error {
		ctx := context.New(c, resp)
		ctx.OnProcessed = onProcessed
		if r.Hooks != nil {
			ctx.Begin, ctx.Failure, ctx.OnStage = r.Hooks.Begin, r.Hooks.Fail, r.Hooks.Stage
			if r.Hooks.Context != nil {
				ctx.RunContext = r.Hooks.Context
			}
		}

		console.ClearScreen()

		ctx.Stage("Checking destination")
		fmt.Println("Getting current place details...")
		req, err := request.FromRawRequest(c, r)
		console.ClearScreen()
		if err != nil {
			return err
		}

		fmt.Println("Checking if account can edit universe...")
		err = permissions.CanEditUniverse(ctx, req)
		console.ClearScreen()
		if err != nil {
			if !errors.Is(err, permissions.ErrCookieExpired) {
				return err
			}
			if refreshErr := clientutils.GetNewCookie(ctx, req, err.Error()); refreshErr != nil {
				return refreshErr
			}
		}

		ctx.Stage("Reading asset metadata")
		reupload(ctx, req)
		return nil
	}, nil
}

func DoesModuleExist(m string) bool {
	_, exists := assetModules[m]
	return exists
}
