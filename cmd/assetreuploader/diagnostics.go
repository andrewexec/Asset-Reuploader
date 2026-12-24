package main

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/kartFr/Asset-Reuploader/internal/app/assets/shared/permissions"
	appcontext "github.com/kartFr/Asset-Reuploader/internal/app/context"
	"github.com/kartFr/Asset-Reuploader/internal/app/request"
	"github.com/kartFr/Asset-Reuploader/internal/roblox"
)

type diagnosticCheck struct {
	Name    string `json:"name"`
	OK      bool   `json:"ok"`
	Message string `json:"message"`
}

func diagnostics(c *roblox.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var raw request.RawRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&raw); err != nil {
			http.Error(w, "Invalid diagnostic request", http.StatusBadRequest)
			return
		}
		versionOK := CompatiblePluginVersion == "" || strings.TrimSpace(raw.PluginVersion) == strings.TrimSpace(CompatiblePluginVersion)
		checks := []diagnosticCheck{
			{"Connection", true, "Companion is reachable on the configured port."},
			{"Version", versionOK, "Plugin and companion versions match."},
			{"Account", c != nil, "A companion account is selected."},
		}
		if !versionOK {
			checks[1].Message = "Install matching plugin and companion versions."
		}
		if c == nil {
			checks[2].Message = "Select an account in the companion."
		}
		if c != nil {
			checks[2].Message = "Selected account: " + c.UserInfo().Username
			if raw.PlaceID > 0 && versionOK {
				req, err := request.FromRawRequest(c, &raw)
				if err == nil {
					err = permissions.CanEditUniverse(appcontext.New(c, nil), req)
				}
				check := diagnosticCheck{"Destination permissions", err == nil, "Account can edit the destination."}
				if err != nil {
					check.Message = err.Error()
				}
				checks = append(checks, check)
			}
		}
		writeJSON(w, checks)
	}
}
