// Command viewsdocs writes the view page for the documentation site, which
// shows mm-mcp's views live (mm-mcp#38): the page the binary embeds, as a
// server whose writes are allowed serves it, for the Mattermost at
// chat.example.com the recorded data names. `task docs:views` runs it, with
// the host it runs in, before the site is built. The file is never
// committed, so every version of the docs shows its own release's page.
//
// Beside it, it writes the client check's page with what a host needs to
// answer it, which `task docs:check-pictures` draws in each of its states, and `task docs:view-pictures` in the ones the documentation shows.
//
//	go run ./tools/viewsdocs [-out docs/site/assets/views/page.html] [-check docs/site/assets/views/check.json]
package main

import (
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/vriesdemichael/mm-mcp/internal/views"
)

func main() {
	out := flag.String("out", filepath.Join("docs", "site", "assets", "views", "page.html"), "where the page is written")
	check := flag.String("check", filepath.Join("docs", "site", "assets", "views", "check.json"), "where the client check's page is written, with its fixtures")
	flag.Parse()
	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		fail(err)
	}
	if err := os.WriteFile(*out, []byte(views.DocsPage()), 0o644); err != nil {
		fail(err)
	}
	if err := os.MkdirAll(filepath.Dir(*check), 0o755); err != nil {
		fail(err)
	}
	if err := os.WriteFile(*check, checkFile(), 0o644); err != nil {
		fail(err)
	}
}

// checkFile is the client check's page for the documentation's Mattermost,
// with the stamp its result carries and every resource it reads, as a host
// that passes reads on answers them.
func checkFile() []byte {
	resources := map[string]any{views.CheckURI: map[string]any{"mimeType": views.MIMEType, "text": "<!doctype html><html></html>"}}
	for _, fixture := range views.CheckFixtures() {
		if fixture.Text != "" {
			resources[fixture.URI] = map[string]any{"mimeType": fixture.MIMEType, "text": fixture.Text}
			continue
		}
		resources[fixture.URI] = map[string]any{"mimeType": fixture.MIMEType, "blob": base64.StdEncoding.EncodeToString(fixture.Blob)}
	}
	out, err := json.Marshal(map[string]any{
		"page":      views.DocsCheckPage(),
		"page_uri":  views.CheckURI,
		"stamp":     views.Stamp(),
		"resources": resources,
	})
	if err != nil {
		fail(err)
	}
	return out
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "viewsdocs:", err)
	os.Exit(1)
}
