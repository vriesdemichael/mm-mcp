package main

import (
	"path/filepath"
	"regexp"
	"testing"

	"github.com/vriesdemichael/mm-mcp/internal/testsupport"
)

func TestMain(m *testing.M) { testsupport.SealedMain(m) }

// The workflow and this command read the harness's release from the same
// line, so a change to how the workflow pins the action fails here, not in
// the step of a CI run that looks for the image.
func TestTheWorkflowNamesTheHarnessReleaseBesideItsCommit(t *testing.T) {
	t.Parallel()
	tag, err := releaseIn(filepath.Join("..", "..", workflow))
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^v\d+\.\d+\.\d+$`).MatchString(tag) {
		t.Errorf("read %q as the release", tag)
	}
}

func TestTheImageIsTheDefaultTheReleasesComposeFileGives(t *testing.T) {
	t.Parallel()
	compose := []byte("services:\n  server:\n    image: ${CLIENTTESTS_IMAGE:-ghcr.io/vriesdemichael/mcp-client-tests:v0.3.0@sha256:525f40ae}\n")
	image, ok := imageIn(compose)
	if !ok || image != "ghcr.io/vriesdemichael/mcp-client-tests:v0.3.0@sha256:525f40ae" {
		t.Errorf("got %q, %v", image, ok)
	}
	if _, ok := imageIn([]byte("services: {}\n")); ok {
		t.Error("found an image in a file that names none")
	}
}
