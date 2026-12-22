package vo

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestSubmittedByNameSerializesOnlyWhenSet(t *testing.T) {
	for name, value := range map[string]any{
		"lifecycle": VersionLifecycleVO{SubmittedBy: "u-1"},
		"volume":    VolumeVersionVO{SubmittedBy: "u-1"},
	} {
		raw, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(raw), "submittedByName") {
			t.Errorf("%s: submittedByName present without a name: %s", name, raw)
		}
	}
	raw, err := json.Marshal(VersionLifecycleVO{SubmittedBy: "u-1", SubmittedByName: "Ada"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"submittedByName":"Ada"`) {
		t.Errorf("lifecycle json = %s, want submittedByName Ada", raw)
	}
	raw, err = json.Marshal(VolumeVersionVO{SubmittedBy: "u-1", SubmittedByName: "Ada"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"submittedByName":"Ada"`) {
		t.Errorf("volume json = %s, want submittedByName Ada", raw)
	}
}
