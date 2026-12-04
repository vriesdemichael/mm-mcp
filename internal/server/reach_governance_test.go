package server

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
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

// statedThreshold is the number as prose states it: a channel "of more than
// 5 members", a group's members "above 5".
var statedThreshold = regexp.MustCompile(`(?:more than|above) (\d+)`)

// TestEveryStatementOfTheConfirmationThresholdIsTheNumber holds each place
// that writes the number out to notifyAllMembers: the notifies argument's
// description and the refusal's account of it, which the model reads, the
// tools page and ADR-031. A sentence cannot be built from a constant where it
// is a struct tag or a page, so the number moves in one place and this names
// the others.
func TestEveryStatementOfTheConfirmationThresholdIsTheNumber(t *testing.T) {
	t.Parallel()
	field, _ := reflect.TypeFor[notifyField]().FieldByName("Notifies")
	stated := map[string]string{
		"the notifies argument's description": field.Tag.Get("jsonschema"),
		"notifyCheck":                         notifyCheck,
	}
	for _, page := range []string{"tools.md", filepath.Join("adr", "031-a-message-is-checked-before-it-is-posted.md")} {
		raw, err := os.ReadFile(filepath.Join("..", "..", "docs", "site", page))
		if err != nil {
			t.Fatal(err)
		}
		stated["docs/site/"+filepath.ToSlash(page)] = string(raw)
	}
	for where, text := range stated {
		numbers := statedThreshold.FindAllStringSubmatch(text, -1)
		if len(numbers) == 0 {
			t.Errorf("%s no longer states the number as \"more than N\" or \"above N\"; this test has stopped reading it", where)
		}
		for _, number := range numbers {
			if number[1] != strconv.Itoa(notifyAllMembers) {
				t.Errorf("%s says %q; notifyAllMembers is %d", where, number[0], notifyAllMembers)
			}
		}
	}
}
