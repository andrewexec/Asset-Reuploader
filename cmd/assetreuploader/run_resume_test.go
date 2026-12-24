package main

import (
	"reflect"
	"testing"
)

func TestEligibleIDsExcludeUncertainCompletedAndReserved(t *testing.T) {
	source := savedRun{ID: "parent", State: "cancelled", Items: []assetOutcome{
		{OldID: 1, State: "success"}, {OldID: 2, State: "unknown"}, {OldID: 3, State: "pending"},
		{OldID: 4, State: "failed"}, {OldID: 5, State: "pending"}, {OldID: 6, State: "failed"},
	}}
	children := []savedRun{{Parent: "parent"}}
	children[0].Request.IDs = []int64{3, 6}
	if got := eligibleIDs(source, children, "resume"); !reflect.DeepEqual(got, []int64{5}) {
		t.Fatal(got)
	}
	if got := eligibleIDs(source, children, "retry"); !reflect.DeepEqual(got, []int64{4}) {
		t.Fatal(got)
	}
	source.State = "finished"
	if got := eligibleIDs(source, children, "resume"); len(got) != 0 {
		t.Fatal(got)
	}
}
