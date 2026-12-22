package models

import (
	"testing"

	"go.mongodb.org/mongo-driver/bson"
)

func TestSubmittedByNameIsStoredWhenSetAndOmittedWhenEmpty(t *testing.T) {
	for name, version := range map[string]any{
		"lifecycle": VersionLifecycle{SubmittedBy: "u-1", SubmittedByName: "Ada"},
		"volume":    VolumeVersion{SubmittedBy: "u-1", SubmittedByName: "Ada"},
	} {
		t.Run(name, func(t *testing.T) {
			raw, err := bson.Marshal(version)
			if err != nil {
				t.Fatal(err)
			}
			var doc bson.M
			if err := bson.Unmarshal(raw, &doc); err != nil {
				t.Fatal(err)
			}
			if doc["submitted_by_name"] != "Ada" {
				t.Errorf("submitted_by_name = %v, want Ada", doc["submitted_by_name"])
			}
		})
	}
	for name, version := range map[string]any{
		"lifecycle": VersionLifecycle{SubmittedBy: "u-1"},
		"volume":    VolumeVersion{SubmittedBy: "u-1"},
	} {
		t.Run(name+" without a name", func(t *testing.T) {
			raw, _ := bson.Marshal(version)
			var doc bson.M
			_ = bson.Unmarshal(raw, &doc)
			if _, present := doc["submitted_by_name"]; present {
				t.Error("submitted_by_name is written for a version with no name")
			}
		})
	}
}
