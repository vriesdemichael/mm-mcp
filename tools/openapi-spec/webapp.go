package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// What mm-mcp copies from Mattermost's web app, which the server does not
// publish: the member count above which the web app asks before a message
// alerts a whole channel or group (ADR-031). It is read from the web app's
// constants at the release's tag, and a test holds mm-mcp's own number to it.

// webAppConstants is where the web app defines its constants, in Mattermost's
// repository.
const webAppConstants = "webapp/channels/src/utils/constants.tsx"

// notifyAllMembers is the constant's definition: one property of the Constants
// object, a whole number.
var notifyAllMembers = regexp.MustCompile(`(?m)^\s*NOTIFY_ALL_MEMBERS:\s*(\d+),?\s*$`)

// WebApp is what a release's web app holds, as vendored.
type WebApp struct {
	Release          string   `json:"release"`
	NotifyAllMembers Constant `json:"notify_all_members"`
}

// Constant is a number the web app's source defines, and where.
type Constant struct {
	Value int    `json:"value"`
	File  string `json:"file"`
	Line  int    `json:"line"`
}

// NotifyAllMembers reads NOTIFY_ALL_MEMBERS from the web app's constants, and
// the line that defines it. A source that defines it nowhere, or twice, or as
// anything but a whole number, is refused: the web app has changed shape, and
// a number guessed from it would hold nothing.
func NotifyAllMembers(source string) (value, line int, err error) {
	matches := notifyAllMembers.FindAllStringSubmatchIndex(source, -1)
	if len(matches) != 1 {
		return 0, 0, fmt.Errorf("%s defines NOTIFY_ALL_MEMBERS as a whole number %d times, not once; the web app has changed shape", webAppConstants, len(matches))
	}
	match := matches[0]
	value, err = strconv.Atoi(source[match[2]:match[3]])
	if err != nil {
		return 0, 0, err
	}
	return value, strings.Count(source[:match[2]], "\n") + 1, nil
}

// webAppFrom reads what is vendored of the web app from a checkout of the
// release's tag.
func webAppFrom(checkout, tag string) (WebApp, error) {
	source, err := os.ReadFile(filepath.Join(checkout, filepath.FromSlash(webAppConstants)))
	if err != nil {
		return WebApp{}, err
	}
	value, line, err := NotifyAllMembers(string(source))
	if err != nil {
		return WebApp{}, err
	}
	return WebApp{Release: tag, NotifyAllMembers: Constant{Value: value, File: webAppConstants, Line: line}}, nil
}

func webAppPath(stack string) string {
	return filepath.Join("openapi", "webapp-"+stack+".json")
}

func vendoredWebAppRelease(stack string) string {
	raw, err := os.ReadFile(webAppPath(stack))
	if err != nil {
		return ""
	}
	var webApp WebApp
	if json.Unmarshal(raw, &webApp) != nil {
		return ""
	}
	return webApp.Release
}
