package pet

import "testing"

func TestNeedStatuses(t *testing.T) {
	statuses := AllNeedStatuses()
	if len(statuses) != 4 {
		t.Fatalf("expected 4 need statuses, got %d", len(statuses))
	}
	for _, status := range statuses {
		if !status.IsNeed() {
			t.Errorf("expected %q to be a need status", status)
		}
	}
	for _, status := range []Status{StatusAlive, StatusSleeping, StatusDead, "UNKNOWN"} {
		if status.IsNeed() {
			t.Errorf("%q must not be a need status", status)
		}
	}
}
