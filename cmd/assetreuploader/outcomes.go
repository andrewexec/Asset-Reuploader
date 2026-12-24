package main

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"sync"

	"github.com/kartFr/Asset-Reuploader/internal/app/response"
)

type assetOutcome struct {
	OldID  int64  `json:"oldId"`
	NewID  int64  `json:"newId,omitempty"`
	State  string `json:"state"`
	Reason string `json:"reason,omitempty"`
}

type outcomes struct {
	mu         sync.Mutex
	items      map[int64]assetOutcome
	stopped    bool
	journal    *runJournal
	storageErr error
}

func newOutcomes(ids []int64) *outcomes {
	o := &outcomes{items: make(map[int64]assetOutcome, len(ids))}
	for _, id := range ids {
		if id > 0 {
			o.items[id] = assetOutcome{OldID: id, State: "pending"}
		}
	}
	return o
}

// record must be called with o.mu held. A failed journal write prevents new creations.
func (o *outcomes) record(event runEvent) bool {
	if o.storageErr != nil {
		return false
	}
	if err := o.journal.append(event); err != nil {
		o.storageErr = fmt.Errorf("cannot persist run history: %w", err)
		o.stopped = true
		return false
	}
	return true
}

func (o *outcomes) recordItem(item assetOutcome) bool {
	return o.record(runEvent{Type: "item", Item: &item})
}

func (o *outcomes) begin(id int64) bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	item, ok := o.items[id]
	if o.stopped || !ok || item.State != "pending" {
		return false
	}
	item.State = "processing"
	if !o.recordItem(item) {
		return false
	}
	o.items[id] = item
	return true
}

func (o *outcomes) fail(id int64, reason string) {
	o.mu.Lock()
	defer o.mu.Unlock()
	item, ok := o.items[id]
	if !ok || item.State == "success" || item.State == "unknown" || item.State == "failed" {
		return
	}
	if item.State == "processing" {
		item.State = "unknown"
		item.Reason = reason + ". Creation may have started. Check Creator Hub before retrying."
	} else {
		item.State = "failed"
		item.Reason = reason
	}
	o.recordItem(item)
	o.items[id] = item
}

func (o *outcomes) success(r response.ResponseItem) {
	o.mu.Lock()
	defer o.mu.Unlock()
	item, ok := o.items[r.OldID]
	if !ok {
		return
	}
	item.State, item.NewID, item.Reason = "success", r.NewID, ""
	o.recordItem(item)
	o.items[r.OldID] = item
}

func (o *outcomes) finish() {
	o.mu.Lock()
	defer o.mu.Unlock()
	for id, item := range o.items {
		switch item.State {
		case "processing":
			item.State, item.Reason = "unknown", "Creation may have started. Check Creator Hub before retrying."
		case "pending":
			if !o.stopped {
				item.State, item.Reason = "skipped", "No replacement was produced; the ID may have been filtered or unavailable."
			}
		}
		o.items[id] = item
	}
	o.record(runEvent{Type: "finish", Stopped: o.stopped})
	if o.journal != nil {
		_ = o.journal.file.Close()
	}
}

func (o *outcomes) snapshot() []assetOutcome {
	o.mu.Lock()
	defer o.mu.Unlock()
	items := make([]assetOutcome, 0, len(o.items))
	for _, item := range o.items {
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].OldID < items[j].OldID })
	return items
}

func (o *outcomes) stop() {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.stopped = true
}

// writeMappings streams successful replacements without building a second JSON buffer.
func (o *outcomes) writeMappings(w io.Writer) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	if _, err := io.WriteString(w, "["); err != nil {
		return err
	}
	encoder := json.NewEncoder(w)
	first := true
	for _, item := range o.items {
		if item.State != "success" {
			continue
		}
		if !first {
			if _, err := io.WriteString(w, ","); err != nil {
				return err
			}
		}
		first = false
		if err := encoder.Encode(response.ResponseItem{OldID: item.OldID, NewID: item.NewID}); err != nil {
			return err
		}
	}
	_, err := io.WriteString(w, "]")
	return err
}
