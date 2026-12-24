package main

import (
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
	mu      sync.Mutex
	items   map[int64]assetOutcome
	stopped bool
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

func (o *outcomes) begin(id int64) bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	item, ok := o.items[id]
	if o.stopped || !ok || item.State != "pending" {
		return false
	}
	item.State = "processing"
	o.items[id] = item
	return true
}

func (o *outcomes) fail(id int64, reason string) {
	o.mu.Lock()
	defer o.mu.Unlock()
	item, ok := o.items[id]
	if !ok || item.State == "success" {
		return
	}
	if item.State == "processing" {
		item.State = "unknown"
		item.Reason = reason + ". Creation may have started. Check Creator Hub before retrying."
	} else {
		item.State = "failed"
		item.Reason = reason
	}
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
