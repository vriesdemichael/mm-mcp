package views_test

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/vriesdemichael/mm-mcp/internal/views"
)

// The README shows pictures of the views, since GitHub runs no script
// (mm-mcp#38). `task docs:view-pictures` takes them from the documentation's
// page and recordings, and stamps them with what they were made from. A
// change to the page or to a recording leaves the pictures showing what the
// views no longer draw, until they are taken again.

var assets = filepath.Join("..", "..", "docs", "site", "assets", "views")

func TestTheREADMEsPicturesOfTheViewsAreCurrent(t *testing.T) {
	sum := func(data []byte) string {
		digest := sha256.Sum256(data)
		return hex.EncodeToString(digest[:])
	}
	want := []string{"page " + sum([]byte(views.DocsPage()))}
	recordings, err := filepath.Glob(filepath.Join(assets, "recordings", "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(recordings)
	for _, file := range recordings {
		data, err := os.ReadFile(file) //nolint:gosec // a recording of the repository's
		if err != nil {
			t.Fatal(err)
		}
		want = append(want, "recording "+filepath.Base(file)+" "+sum(data))
	}
	raw, err := os.ReadFile(filepath.Join(assets, "pictures", "stamp.txt"))
	if err != nil {
		t.Fatalf("the README's pictures of the views have no stamp; task docs:view-pictures takes them: %v", err)
	}
	got := strings.Split(strings.TrimSpace(string(raw)), "\n")
	for i, line := range want {
		if i >= len(got) || got[i] != line {
			t.Errorf("the README's pictures of the views were taken from another %s; task docs:view-pictures takes them again", strings.Fields(line)[0])
			return
		}
	}
	if len(got) != len(want) {
		t.Errorf("the README's pictures were taken from %d recordings; there are %d; task docs:view-pictures takes them again", len(got)-1, len(want)-1)
	}
}

// The Views page shows pictures of the client check, which runs only in an
// app and so cannot be shown live there as the views are. The same task takes
// them, from the check's page as the documentation builds it, and stamps them
// with that page and their names. A change to the check leaves them showing
// what it no longer draws, and a picture the page shows that was never taken
// is a hole in it.
func TestTheDocumentationsPicturesOfTheCheckAreCurrent(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(assets, "pictures", "check-stamp.txt"))
	if err != nil {
		t.Fatalf("the documentation's pictures of the check have no stamp; task docs:view-pictures takes them: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	digest := sha256.Sum256([]byte(views.DocsCheckPage()))
	if lines[0] != "check "+hex.EncodeToString(digest[:]) {
		t.Fatal("the documentation's pictures of the check were taken from another page; task docs:view-pictures takes them again")
	}
	taken := map[string]bool{}
	for _, line := range lines[1:] {
		name, found := strings.CutPrefix(line, "picture ")
		if !found {
			t.Fatalf("the stamp holds %q", line)
		}
		if _, err := os.Stat(filepath.Join(assets, "pictures", name)); err != nil {
			t.Errorf("the stamp names %s, which is not there: %v", name, err)
		}
		taken[name] = true
	}
	page, err := os.ReadFile(filepath.Join("..", "..", "docs", "site", "views.md"))
	if err != nil {
		t.Fatal(err)
	}
	shown := regexp.MustCompile(`assets/views/pictures/(check-[a-z-]+\.png)`).FindAllStringSubmatch(string(page), -1)
	if len(shown) < 2 {
		t.Fatalf("the Views page shows %d pictures of the check; the scan has stopped matching", len(shown))
	}
	for _, match := range shown {
		if !taken[match[1]] {
			t.Errorf("the Views page shows %s, which task docs:view-pictures does not take", match[1])
		}
		delete(taken, match[1])
	}
	// A picture taken and shown nowhere is one nobody looks at when it changes.
	for name, left := range taken {
		if left {
			t.Errorf("task docs:view-pictures takes %s, which the Views page does not show", name)
		}
	}
}
