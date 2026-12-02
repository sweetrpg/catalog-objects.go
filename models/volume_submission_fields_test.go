package models

import (
	"reflect"
	"testing"

	"go.mongodb.org/mongo-driver/bson"
)

func TestVolumeVersionSubmissionFieldsRoundTrip(t *testing.T) {
	want := VolumeVersion{
		State:        VersionStateReturned,
		SubmissionID: "sub-1",
		PendingCredits: []Credit{
			{PersonID: "p1", Role: "author"},
		},
		BaseCredits: []Credit{
			{PersonID: "p2", Role: "editor"},
		},
		AcceptRecord: &AcceptRecord{Decisions: []AcceptDecision{
			{EntryType: "publisher", EntryID: "pub1", Decision: AcceptDecisionLeaveOut, Comment: "duplicate"},
		}},
	}

	raw, err := bson.Marshal(want)
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}
	var got VolumeVersion
	if err := bson.Unmarshal(raw, &got); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}

	if got.State != VersionStateReturned || got.SubmissionID != "sub-1" {
		t.Errorf("state/submission = %q/%q", got.State, got.SubmissionID)
	}
	if !reflect.DeepEqual(got.PendingCredits, want.PendingCredits) {
		t.Errorf("PendingCredits = %v, want %v", got.PendingCredits, want.PendingCredits)
	}
	if !reflect.DeepEqual(got.BaseCredits, want.BaseCredits) {
		t.Errorf("BaseCredits = %v, want %v", got.BaseCredits, want.BaseCredits)
	}
	if !reflect.DeepEqual(got.AcceptRecord, want.AcceptRecord) {
		t.Errorf("AcceptRecord = %v, want %v", got.AcceptRecord, want.AcceptRecord)
	}
}

func TestVolumeVersionWithoutSubmissionFieldsStoresNoFields(t *testing.T) {
	raw, err := bson.Marshal(VolumeVersion{})
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}
	for _, key := range []string{"submission_id", "pending_credits", "base_credits", "accept_record"} {
		if _, err := bson.Raw(raw).LookupErr(key); err == nil {
			t.Errorf("%s stored for a version without it", key)
		}
	}
}

func TestVersionLifecycleSubmissionFieldsRoundTrip(t *testing.T) {
	want := VersionLifecycle{
		State:        VersionStateReturned,
		SubmissionID: "sub-2",
		AcceptRecord: &AcceptRecord{Decisions: []AcceptDecision{
			{EntryType: "license", EntryID: "l1", Decision: AcceptDecisionRejectReturn},
		}},
	}
	raw, err := bson.Marshal(want)
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}
	var got VersionLifecycle
	if err := bson.Unmarshal(raw, &got); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	if got.SubmissionID != "sub-2" || !reflect.DeepEqual(got.AcceptRecord, want.AcceptRecord) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}
