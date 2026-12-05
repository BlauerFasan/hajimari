package handlers

import "testing"

// plan.md block 5, counter-check: the empty ID cannot reach the check through
// the router (GET /startpage/ is a route of its own, see
// TestGetDefaultStartpage_ReturnsConfigValuesAndGlobalBookmarks), so it is tested here directly.
func TestIsValidStartpageID_Empty_IsRejected(t *testing.T) {
	if isValidStartpageID("") {
		t.Errorf(`isValidStartpageID("") = true, want false`)
	}
}
