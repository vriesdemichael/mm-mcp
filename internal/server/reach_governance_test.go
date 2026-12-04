package server

import (
	"path/filepath"
	"testing"

	"github.com/vriesdemichael/mm-mcp/internal/apisurface"
)

// The number mm-mcp copies from Mattermost's web app, held to the web app's
// own source at each supported release's tag (ADR-026, ADR-031).

// TestTheConfirmationThresholdIsEachSupportedReleasesWebApps holds
// notifyAllMembers to NOTIFY_ALL_MEMBERS as `task openapi:refresh` read it
// from each supported release. mm-mcp holds one number for every release, so
// a release whose web app holds another fails here, when the release is
// adopted: loudnessOf then has to decide by the release it is talking to.
func TestTheConfirmationThresholdIsEachSupportedReleasesWebApps(t *testing.T) {
	t.Parallel()
	for _, stack := range []string{"latest", "esr"} {
		webApp, err := apisurface.LoadWebApp(filepath.Join("..", "..", "openapi", "webapp-"+stack+".json"))
		if err != nil {
			t.Fatal(err)
		}
		if webApp.NotifyAllMembers != notifyAllMembers {
			t.Errorf("notifyAllMembers is %d; the web app of Mattermost %s, the %s stack's release, asks above %d members (%s)",
				notifyAllMembers, webApp.Release, stack, webApp.NotifyAllMembers, webApp.Source)
		}
	}
}
