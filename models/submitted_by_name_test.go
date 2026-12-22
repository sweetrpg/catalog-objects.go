package models

import (
	"encoding/json"
	"strings"
	"testing"

	"go.mongodb.org/mongo-driver/bson"
)

func mustBSON(t *testing.T, v any) bson.M {
	t.Helper()
	raw, err := bson.Marshal(v)
	if err != nil {
		t.Fatalf("bson.Marshal: %v", err)
	}
	var doc bson.M
	if err := bson.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("bson.Unmarshal: %v", err)
	}
	return doc
}

func TestSubmittedByNameIsStoredWhenSetAndOmittedWhenEmpty(t *testing.T) {
	cases := map[string][2]any{
		"lifecycle": {VersionLifecycle{SubmittedBy: "u-1", SubmittedByName: "Ada"}, VersionLifecycle{SubmittedBy: "u-1"}},
		"volume":    {VolumeVersion{SubmittedBy: "u-1", SubmittedByName: "Ada"}, VolumeVersion{SubmittedBy: "u-1"}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if got := mustBSON(t, c[0])["submitted_by_name"]; got != "Ada" {
				t.Errorf("with a name: submitted_by_name = %v, want Ada", got)
			}
			if _, present := mustBSON(t, c[1])["submitted_by_name"]; present {
				t.Error("without a name: submitted_by_name is written")
			}
		})
	}
}

func TestSubmittedByNameRoundTripsAndAnOldDocumentDecodesToEmpty(t *testing.T) {
	raw, err := bson.Marshal(VolumeVersion{SubmittedBy: "u-1", SubmittedByName: "Ada"})
	if err != nil {
		t.Fatal(err)
	}
	var back VolumeVersion
	if err := bson.Unmarshal(raw, &back); err != nil || back.SubmittedByName != "Ada" {
		t.Fatalf("round trip = %q, %v; want Ada", back.SubmittedByName, err)
	}

	old, err := bson.Marshal(bson.M{"submitted_by": "u-1", "state": "live"})
	if err != nil {
		t.Fatal(err)
	}
	var lifecycle VersionLifecycle
	var volume VolumeVersion
	if err := bson.Unmarshal(old, &lifecycle); err != nil || lifecycle.SubmittedByName != "" {
		t.Errorf("old lifecycle document = %q, %v; want empty", lifecycle.SubmittedByName, err)
	}
	if err := bson.Unmarshal(old, &volume); err != nil || volume.SubmittedByName != "" {
		t.Errorf("old volume document = %q, %v; want empty", volume.SubmittedByName, err)
	}
}

func TestSubmittedByNameJSONOmitsAnEmptyName(t *testing.T) {
	for name, v := range map[string]any{
		"lifecycle": VersionLifecycle{SubmittedBy: "u-1"},
		"volume":    VolumeVersion{SubmittedBy: "u-1"},
	} {
		raw, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(raw), "submitted_by_name") {
			t.Errorf("%s: json carries an empty name: %s", name, raw)
		}
	}
	raw, _ := json.Marshal(VersionLifecycle{SubmittedBy: "u-1", SubmittedByName: "Ada"})
	if !strings.Contains(string(raw), `"submitted_by_name":"Ada"`) {
		t.Errorf("json = %s, want the name", raw)
	}
}
