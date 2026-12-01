package vo

import "testing"

func TestVersionStateReturnedValue(t *testing.T) {
	if VersionStateReturned != "returned" {
		t.Errorf("VersionStateReturned = %q", VersionStateReturned)
	}
}
