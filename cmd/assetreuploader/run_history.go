package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/kartFr/Asset-Reuploader/internal/app/request"
	"github.com/kartFr/Asset-Reuploader/internal/roblox"
)

const runsDirectory = "runs"

var runIDPattern = regexp.MustCompile(`^[0-9a-f]{32}$`)

type runEvent struct {
	Type      string              `json:"type"`
	Time      time.Time           `json:"time"`
	AccountID int64               `json:"accountId,omitempty"`
	Request   *request.RawRequest `json:"request,omitempty"`
	Parent    string              `json:"parent,omitempty"`
	Item      *assetOutcome       `json:"item,omitempty"`
	Stopped   bool                `json:"stopped,omitempty"`
}

type runJournal struct{ file *os.File }

func newRunJournal(dir, id string, accountID int64, req request.RawRequest, parent string) (*runJournal, error) {
	if !runIDPattern.MatchString(id) {
		return nil, errors.New("invalid run ID")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(filepath.Join(dir, id+".jsonl"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return nil, err
	}
	j := &runJournal{file: f}
	req.Hooks = nil
	if err = j.append(runEvent{Type: "start", Time: time.Now().UTC(), AccountID: accountID, Request: &req, Parent: parent}); err != nil {
		_ = f.Close()
		_ = os.Remove(f.Name())
		return nil, err
	}
	return j, nil
}

func (j *runJournal) append(event runEvent) error {
	if j == nil {
		return nil
	}
	event.Time = time.Now().UTC()
	if err := json.NewEncoder(j.file).Encode(event); err != nil {
		return err
	}
	return j.file.Sync()
}

type savedRun struct {
	ID        string             `json:"id"`
	AccountID int64              `json:"accountId"`
	Request   request.RawRequest `json:"request"`
	Parent    string             `json:"parent,omitempty"`
	Started   time.Time          `json:"started"`
	Ended     time.Time          `json:"ended,omitempty"`
	State     string             `json:"state"`
	Items     []assetOutcome     `json:"items"`
}

func readRun(dir, id string) (savedRun, error) {
	var run savedRun
	if !runIDPattern.MatchString(id) {
		return run, os.ErrNotExist
	}
	f, err := os.Open(filepath.Join(dir, id+".jsonl"))
	if err != nil {
		return run, err
	}
	defer f.Close()
	dec := json.NewDecoder(f)
	var header runEvent
	if err = dec.Decode(&header); err != nil || header.Type != "start" || header.Request == nil {
		return run, errors.New("invalid run journal")
	}
	run = savedRun{ID: id, AccountID: header.AccountID, Request: *header.Request, Parent: header.Parent, Started: header.Time, State: "interrupted"}
	items := newOutcomes(run.Request.IDs)
	for {
		var event runEvent
		err = dec.Decode(&event)
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			break
		}
		if err != nil {
			return run, err
		}
		if event.Type == "item" && event.Item != nil {
			if _, ok := items.items[event.Item.OldID]; ok {
				items.items[event.Item.OldID] = *event.Item
			}
		}
		if event.Type == "finish" {
			run.Ended = event.Time
			run.State = "finished"
			if event.Stopped {
				run.State = "cancelled"
			}
		}
	}
	for id, item := range items.items {
		if item.State == "processing" {
			item.State, item.Reason = "unknown", "Creation may have started. Check Creator Hub before retrying."
		} else if item.State == "pending" && run.State == "finished" {
			item.State, item.Reason = "skipped", "No replacement was produced."
		}
		items.items[id] = item
	}
	run.Items = items.snapshot()
	return run, nil
}

func historyList(dir string) ([]savedRun, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return []savedRun{}, nil
	}
	if err != nil {
		return nil, err
	}
	var runs []savedRun
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || len(name) != 38 || name[32:] != ".jsonl" {
			continue
		}
		run, err := readRun(dir, name[:32])
		if err != nil {
			return nil, fmt.Errorf("cannot read run %s: %w", name, err)
		}
		runs = append(runs, run)
	}
	sort.Slice(runs, func(i, j int) bool { return runs[i].Started.After(runs[j].Started) })
	return runs, nil
}

func historyRoutes(mux *http.ServeMux, dir string) {
	mux.HandleFunc("GET /history", func(w http.ResponseWriter, r *http.Request) {
		runs, err := historyList(dir)
		if err != nil {
			http.Error(w, "Cannot read history", 500)
			return
		}
		type summary struct {
			ID          string         `json:"id"`
			AccountID   int64          `json:"accountId"`
			AssetType   string         `json:"assetType"`
			PlaceID     int64          `json:"placeId"`
			Started     time.Time      `json:"started"`
			State       string         `json:"state"`
			Parent      string         `json:"parent,omitempty"`
			Counts      map[string]int `json:"counts"`
			ResumeCount int            `json:"resumeCount"`
			RetryCount  int            `json:"retryCount"`
		}
		list := make([]summary, 0, len(runs))
		children := make(map[string][]savedRun)
		for _, child := range runs {
			if child.Parent != "" {
				children[child.Parent] = append(children[child.Parent], child)
			}
		}
		query := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
		for _, run := range runs {
			if query != "" {
				match := strings.Contains(strings.ToLower(run.ID+" "+run.Request.AssetType+" "+run.State+" "+strconv.FormatInt(run.Request.PlaceID, 10)+" "+strconv.FormatInt(run.AccountID, 10)), query)
				if !match {
					for _, item := range run.Items {
						if strings.Contains(strings.ToLower(strconv.FormatInt(item.OldID, 10)+" "+strconv.FormatInt(item.NewID, 10)+" "+item.State+" "+item.Reason), query) {
							match = true
							break
						}
					}
				}
				if !match {
					continue
				}
			}
			counts := map[string]int{}
			for _, item := range run.Items {
				counts[item.State]++
			}
			list = append(list, summary{run.ID, run.AccountID, run.Request.AssetType, run.Request.PlaceID, run.Started, run.State, run.Parent, counts, len(eligibleIDs(run, children[run.ID], "resume")), len(eligibleIDs(run, children[run.ID], "retry"))})
		}
		writeJSON(w, list)
	})
	mux.HandleFunc("GET /history/{id}", func(w http.ResponseWriter, r *http.Request) {
		run, err := readRun(dir, r.PathValue("id"))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		writeJSON(w, run)
	})
	mux.HandleFunc("GET /history/{id}/mappings", func(w http.ResponseWriter, r *http.Request) {
		run, err := readRun(dir, r.PathValue("id"))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		type mapping struct {
			OldID int64 `json:"oldId"`
			NewID int64 `json:"newId"`
		}
		all, err := historyList(dir)
		if err != nil {
			http.Error(w, "Cannot read history", 500)
			return
		}
		children := make(map[string][]savedRun)
		for _, child := range all {
			children[child.Parent] = append(children[child.Parent], child)
		}
		mappings := make([]mapping, 0)
		seenRuns := make(map[string]bool)
		seenIDs := make(map[int64]bool)
		var collect func(savedRun)
		collect = func(current savedRun) {
			if seenRuns[current.ID] {
				return
			}
			seenRuns[current.ID] = true
			for _, item := range current.Items {
				if item.State == "success" && !seenIDs[item.OldID] {
					mappings = append(mappings, mapping{item.OldID, item.NewID})
					seenIDs[item.OldID] = true
				}
			}
			for _, child := range children[current.ID] {
				collect(child)
			}
		}
		collect(run)
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=results-%s.json", run.ID))
		writeJSON(w, mappings)
	})
}

func accountID(c *roblox.Client) int64 {
	if c == nil {
		return 0
	}
	return c.UserInfo().ID
}
