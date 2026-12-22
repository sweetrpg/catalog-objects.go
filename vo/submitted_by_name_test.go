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
		raw, _ := json.Marshal(value)
		if strings.Contains(string(raw), "submittedByName") {
			t.Errorf("%s: submittedByName present without a name: %s", name, raw)
		}
	}
	raw, _ := json.Marshal(VersionLifecycleVO{SubmittedBy: "u-1", SubmittedByName: "Ada"})
	if !strings.Contains(string(raw), `"submittedByName":"Ada"`) {
		t.Errorf("lifecycle json = %s, want submittedByName Ada", raw)
	}
	raw, _ = json.Marshal(VolumeVersionVO{SubmittedBy: "u-1", SubmittedByName: "Ada"})
	if !strings.Contains(string(raw), `"submittedByName":"Ada"`) {
		t.Errorf("volume json = %s, want submittedByName Ada", raw)
	}
}
