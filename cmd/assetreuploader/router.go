package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/kartFr/Asset-Reuploader/internal/app/assets"
	"github.com/kartFr/Asset-Reuploader/internal/app/request"
	"github.com/kartFr/Asset-Reuploader/internal/app/response"
	"github.com/kartFr/Asset-Reuploader/internal/color"
	"github.com/kartFr/Asset-Reuploader/internal/files"
	"github.com/kartFr/Asset-Reuploader/internal/roblox"
)

var CompatiblePluginVersion = ""

const resultPageSize = 8000

type handlerFactory func(string, *roblox.Client, *request.RawRequest, *response.Response, func(int)) (func() error, error)

type progressStatus struct {
	JobID     string   `json:"jobId,omitempty"`
	State     string   `json:"state"`
	AssetType string   `json:"assetType"`
	Total     int      `json:"total"`
	Processed int      `json:"processed"`
	Uploaded  int      `json:"uploaded"`
	ElapsedMs int64    `json:"elapsedMs"`
	Stage     string   `json:"stage,omitempty"`
	Throttles int      `json:"throttles"`
	EtaMs     int64    `json:"etaMs,omitempty"`
	Events    []string `json:"events"`
}

type uploadRun struct {
	token          string
	cursorMode     bool
	cursor         int
	pageSize       int
	finished       bool
	busy           bool
	failed         bool
	cancelled      bool
	cancel         context.CancelFunc
	detached       bool
	started, ended time.Time
	status         progressStatus
}

func (run *uploadRun) event(message string) {
	run.status.Events = append(run.status.Events, message)
	if len(run.status.Events) > 30 {
		run.status.Events = run.status.Events[1:]
	}
}

func getOutputFileName(reuploadType string) string {
	return fmt.Sprintf("Output_%s_%s.json", reuploadType, time.Now().Format("2006-01-02_15-04-05.000000000"))
}

func serve(c *roblox.Client, profile string) error {
	fmt.Printf("Upload dashboard: http://localhost:%s/ui\n", port)
	server := &http.Server{
		Addr: net.JoinHostPort("127.0.0.1", port), Handler: localOnly(newSessionServer(c, profile)),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 45 * time.Second, WriteTimeout: 60 * time.Second, IdleTimeout: 60 * time.Second,
	}
	return server.ListenAndServe()
}

// The plugin and dashboard only use localhost. Reject other hostnames and
// browser-initiated cross-origin writes before they reach the companion.
func localOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if name, _, err := net.SplitHostPort(host); err == nil {
			host = name
		}
		switch host {
		case "localhost", "127.0.0.1", "::1", "[::1]":
		default:
			w.WriteHeader(http.StatusForbidden)
			return
		}
		if r.Method == http.MethodPost && (r.Header.Get("Origin") != "" || r.Header.Get("Sec-Fetch-Site") != "") && !(r.Header.Get("X-Asset-Reuploader") == "1" && r.Header.Get("Origin") == "http://"+r.Host && r.Header.Get("Sec-Fetch-Site") == "same-origin") {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func newRouter(c *roblox.Client) http.Handler {
	return newMux(c, assets.NewReuploadHandlerWithType)
}

func newMux(c *roblox.Client, handler handlerFactory) *managedMux {
	var mu sync.Mutex
	run := uploadRun{finished: true, status: progressStatus{State: "idle"}}
	var exportName string
	var current *outcomes

	resp := response.New(func(item response.ResponseItem) {
		mu.Lock()
		defer mu.Unlock()
		run.status.Uploaded++
		if current != nil {
			current.success(item)
		}
	})
	mux := http.NewServeMux()
	historyRoutes(mux, runsDirectory)
	mux.HandleFunc("POST /preflight", preflight(c))
	mux.HandleFunc("POST /diagnostics", diagnostics(c))
	mux.HandleFunc("GET /ui", dashboardPage)
	mux.HandleFunc("GET /ui/view.css", dashboardAsset("text/css; charset=utf-8", dashboardCSS))
	mux.HandleFunc("GET /ui/view.js", dashboardAsset("text/javascript; charset=utf-8", dashboardJS))
	mux.HandleFunc("GET /outcomes", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		if current == nil || r.URL.Query().Get("job") != run.token {
			mu.Unlock()
			w.WriteHeader(http.StatusNotFound)
			return
		}
		items := current.snapshot()
		mu.Unlock()
		writeJSON(w, items)
	})
	mux.HandleFunc("GET /status", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		status := run.status
		status.Events = append([]string(nil), status.Events...)
		if !run.started.IsZero() {
			end := run.ended
			if end.IsZero() {
				end = time.Now()
			}
			status.ElapsedMs = end.Sub(run.started).Milliseconds()
			if run.busy && status.Processed > 0 && status.Processed < status.Total {
				status.EtaMs = status.ElapsedMs * int64(status.Total-status.Processed) / int64(status.Processed)
			}
		}
		mu.Unlock()
		writeJSON(w, status)
	})
	finish := func() string {
		run.finished = true
		if run.cancelled {
			run.status.State = "cancelled"
			return "cancelled"
		}
		if run.failed {
			return "failed"
		}
		run.status.State = "finished"
		return "done"
	}
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.Header.Get("Accept"), "text/html") {
			http.Redirect(w, r, "/ui", http.StatusFound)
			return
		}
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		if run.cursorMode || run.finished {
			return
		}
		if resp.Len() == 0 && !run.busy {
			fmt.Fprint(w, finish())
			return
		}
		if err := resp.EncodeChunk(json.NewEncoder(w), resultPageSize); err != nil {
			color.Error.Println(err)
		}
	})
	mux.HandleFunc("GET /results", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		mu.Lock()
		if !run.cursorMode || r.URL.Query().Get("job") != run.token {
			mu.Unlock()
			w.WriteHeader(http.StatusNotFound)
			return
		}
		cursor, err := strconv.Atoi(r.URL.Query().Get("cursor"))
		if err != nil || (cursor != run.cursor && cursor != run.cursor+run.pageSize) {
			mu.Unlock()
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if cursor != run.cursor {
			resp.Discard(run.pageSize)
			run.cursor, run.pageSize = cursor, 0
		}
		items := resp.PeekChunk(resultPageSize)
		if run.pageSize == 0 {
			run.pageSize = len(items)
		}
		state := ""
		if run.pageSize == 0 && !run.busy {
			state = finish()
		}
		page := struct {
			Items  []response.ResponseItem `json:"items"`
			Cursor int                     `json:"cursor"`
			State  string                  `json:"state"`
		}{items[:run.pageSize], run.cursor + run.pageSize, state}
		mu.Unlock()
		writeJSON(w, page)
	})
	startReuploadRequest := func(w http.ResponseWriter, r *http.Request) {
		var req request.RawRequest
		data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxUploadSize))
		if err != nil {
			w.WriteHeader(http.StatusRequestEntityTooLarge)
			return
		}
		if err = json.Unmarshal(data, &req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if CompatiblePluginVersion != "" && strings.TrimSpace(req.PluginVersion) != strings.TrimSpace(CompatiblePluginVersion) {
			w.WriteHeader(http.StatusConflict)
			return
		}
		if !assets.DoesModuleExist(req.AssetType) {
			w.WriteHeader(http.StatusNotFound)
			return
		}

		mu.Lock()
		defer mu.Unlock()
		// A new request cannot replace an active run or unacknowledged results.
		if run.busy || (!run.finished && time.Since(run.ended) < 2*time.Minute) {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}

		runCtx, cancel := context.WithCancel(context.Background())
		current = newOutcomes(req.IDs)
		req.Hooks = &request.RunHooks{Context: runCtx, Begin: current.begin, Fail: current.fail, Stage: func(stage string) {
			mu.Lock()
			defer mu.Unlock()
			if stage == "throttled" {
				run.status.Throttles++
				run.status.Stage = "Waiting for Roblox rate limits"
			} else {
				run.status.Stage = stage
			}
		}}
		start, err := handler(req.AssetType, c, &req, resp, func(count int) {
			mu.Lock()
			defer mu.Unlock()
			run.status.Processed = min(run.status.Total, run.status.Processed+count)
		})
		if err != nil {
			cancel()
			color.Error.Println(err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		token := make([]byte, 16)
		if _, err := rand.Read(token); err != nil {
			cancel()
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		parent, _ := r.Context().Value(parentRunKey{}).(string)
		if c != nil {
			journal, err := newRunJournal(runsDirectory, hex.EncodeToString(token), accountID(c), req, parent)
			if err != nil {
				cancel()
				color.Error.Println("Cannot create run history:", err)
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			current.journal = journal
		}
		run = uploadRun{
			detached: parent != "", cancel: cancel, token: hex.EncodeToString(token), cursorMode: req.ResultCursor, busy: true, started: time.Now(),
			status: progressStatus{JobID: hex.EncodeToString(token), State: "uploading", AssetType: req.AssetType, Total: len(req.IDs)},
		}
		run.event("Request accepted.")
		resp.Clear()
		exportName = ""
		if req.ExportJSON {
			exportName = getOutputFileName(req.AssetType)
		}

		go func() {
			err := start()
			var exportErr error
			if exportName != "" {
				exportErr = files.WriteStream(exportName, current.writeMappings)
			}
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				current.stop()
			}
			current.finish()
			if current.storageErr != nil && err == nil {
				err = current.storageErr
			}
			if exportErr != nil {
				color.Error.Println(exportErr)
				run.event("Could not write the JSON export.")
			}
			run.busy, run.ended = false, time.Now()
			if run.detached {
				run.finished = true
			}
			if runCtx.Err() != nil {
				run.cancelled = true
				run.status.State = "cancelled"
				run.event("Cancelled. Completed replacements are preserved.")
				cancel()
				return
			}
			cancel()
			if err != nil {
				run.failed = true
				run.status.State = "failed"
				run.event("The upload could not start. See the companion console for details.")
				color.Error.Println("Failed to start reuploading: ", err)
				return
			}
			run.status.Processed = run.status.Total
			if run.detached {
				run.status.State = "finished"
			} else {
				run.status.State = "delivering"
			}
			run.event(fmt.Sprintf("Upload finished: %d of %d IDs produced replacements.", run.status.Uploaded, run.status.Total))
		}()

		if req.ResultCursor {
			fmt.Fprint(w, run.token)
			return
		}
		w.WriteHeader(http.StatusOK)
	}
	mux.HandleFunc("POST /cancel", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Asset-Reuploader") != "1" {
			http.Error(w, "Missing control header", 403)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		if !run.busy || r.URL.Query().Get("job") != run.token {
			http.Error(w, "No matching active run", 409)
			return
		}
		current.stop()
		run.cancel()
		run.status.State = "cancelling"
		run.event("Cancellation requested. In-flight uploads will finish.")
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /history/{id}/{mode}", resumeRoute(c, startReuploadRequest, func(id string) bool {
		mu.Lock()
		defer mu.Unlock()
		return run.busy && run.token == id
	}))
	mux.HandleFunc("POST /reupload", startReuploadRequest)
	uploads := &chunkUploads{startReupload: startReuploadRequest}
	mux.HandleFunc("POST /reupload/chunks/start", uploads.start)
	mux.HandleFunc("POST /reupload/chunks/part", uploads.part)
	mux.HandleFunc("POST /reupload/chunks/commit", uploads.commit)
	mux.HandleFunc("POST /reupload/chunks/abort", uploads.abort)

	return &managedMux{Handler: mux, canSwitch: func() bool {
		mu.Lock()
		defer mu.Unlock()
		return !run.busy && (run.finished || time.Since(run.ended) >= 2*time.Minute)
	}}
}
