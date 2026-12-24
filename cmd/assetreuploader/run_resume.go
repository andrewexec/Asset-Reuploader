package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"sync"

	"github.com/kartFr/Asset-Reuploader/internal/roblox"
)

type parentRunKey struct{}

// A child reserves its requested IDs as soon as its journal is created. Subsequent
// attempts must use that child, so a parent cannot create the same asset twice.
func eligibleIDs(source savedRun, runs []savedRun, mode string) []int64 {
	reserved := make(map[int64]bool)
	for _, child := range runs {
		if child.Parent == source.ID {
			for _, id := range child.Request.IDs {
				reserved[id] = true
			}
		}
	}
	ids := make([]int64, 0)
	for _, item := range source.Items {
		eligible := mode == "resume" && (source.State == "interrupted" || source.State == "cancelled") && item.State == "pending" ||
			mode == "retry" && item.State == "failed"
		if eligible && !reserved[item.OldID] {
			ids = append(ids, item.OldID)
		}
	}
	return ids
}

func resumeRoute(c *roblox.Client, start http.HandlerFunc, active func(string) bool) http.HandlerFunc {
	var resumeMu sync.Mutex
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Asset-Reuploader") != "1" {
			http.Error(w, "Missing control header", http.StatusForbidden)
			return
		}
		if c == nil {
			http.Error(w, "No account selected", http.StatusServiceUnavailable)
			return
		}
		resumeMu.Lock()
		defer resumeMu.Unlock()
		if active(r.PathValue("id")) {
			http.Error(w, "Run is still active", http.StatusConflict)
			return
		}
		mode := r.PathValue("mode")
		if mode != "resume" && mode != "retry" {
			http.NotFound(w, r)
			return
		}
		source, err := readRun(runsDirectory, r.PathValue("id"))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		if source.AccountID != accountID(c) {
			http.Error(w, "Select the account that started this run", http.StatusForbidden)
			return
		}
		runs, err := historyList(runsDirectory)
		if err != nil {
			http.Error(w, "Cannot read history", http.StatusInternalServerError)
			return
		}
		ids := eligibleIDs(source, runs, mode)
		if len(ids) == 0 {
			http.Error(w, "No eligible IDs remain. Check the latest child run.", http.StatusConflict)
			return
		}
		req := source.Request
		req.IDs, req.ResultCursor, req.ExportJSON, req.PluginVersion, req.Hooks = ids, true, false, CompatiblePluginVersion, nil
		data, err := json.Marshal(req)
		if err != nil {
			http.Error(w, "Cannot prepare run", http.StatusInternalServerError)
			return
		}
		next := r.Clone(context.WithValue(r.Context(), parentRunKey{}, source.ID))
		next.Body = io.NopCloser(bytes.NewReader(data))
		start(w, next)
	}
}
