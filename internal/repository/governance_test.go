package repository_test

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/vriesdemichael/mm-mcp/internal/adr"
	"github.com/vriesdemichael/mm-mcp/internal/config"
	"github.com/vriesdemichael/mm-mcp/internal/mattermost"
	"github.com/vriesdemichael/mm-mcp/internal/testsupport"
)

func TestMain(m *testing.M) { testsupport.SealedMain(m) }

var root = func() string {
	path, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		panic(err)
	}
	return path
}()

var recordsDir = filepath.Join(root, "docs", "site", "adr")

func records(t *testing.T) []adr.Record {
	t.Helper()
	loaded, err := adr.LoadAll(recordsDir)
	if err != nil {
		t.Fatal(err)
	}
	return loaded
}

// walk visits every file in the tree but dot directories, where agent worktrees
// and caches keep files that are not this checkout's, and build output.
func walk(t *testing.T, visit func(path string)) int {
	t.Helper()
	visited := 0
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		if entry.IsDir() {
			name := entry.Name()
			if rel != "." && ((strings.HasPrefix(name, ".") && name != ".github") || (filepath.Dir(rel) == "." && (name == "site" || name == "dist"))) {
				return filepath.SkipDir
			}
			return nil
		}
		visited++
		visit(path)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return visited
}

func read(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path) //nolint:gosec // a path in the repository
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestTheRepositorysRecordsLoad(t *testing.T) {
	t.Parallel()
	if got := records(t); len(got) < 20 {
		t.Fatalf("found %d records; the scan has stopped matching", len(got))
	}
}

func TestTheRecordIndexIsCurrent(t *testing.T) {
	t.Parallel()
	if read(t, filepath.Join(recordsDir, adr.IndexName)) != adr.RenderIndex(records(t)) {
		t.Fatal("docs/site/adr/index.md is stale; run `task docs:adr-index`")
	}
}

var adrMention = regexp.MustCompile(`\bADR-(\d{3})\b`)

func TestEveryADRMentionHasARecord(t *testing.T) {
	t.Parallel()
	numbers := map[string]bool{}
	for _, record := range records(t) {
		numbers[record.Label()[4:]] = true
	}
	textual := map[string]bool{".md": true, ".go": true, ".yml": true, ".yaml": true, ".json": true, ".env": true, "": true}
	var dangling []string
	visited := walk(t, func(path string) {
		if !textual[filepath.Ext(path)] || strings.HasPrefix(filepath.Base(path), "mattermost-") {
			return
		}
		for _, match := range adrMention.FindAllStringSubmatch(read(t, path), -1) {
			if !numbers[match[1]] {
				rel, _ := filepath.Rel(root, path)
				dangling = append(dangling, rel+" names ADR-"+match[1])
			}
		}
	})
	if visited < 30 {
		t.Fatalf("visited %d files; the walk has stopped matching", visited)
	}
	if len(dangling) > 0 {
		t.Fatal(strings.Join(dangling, "\n"))
	}
}

var mattermostRelease = regexp.MustCompile(`Mattermost(?: Server)? v?\d+\.\d+`)

func TestNoRecordNamesAMattermostVersion(t *testing.T) {
	t.Parallel()
	for _, record := range records(t) {
		if match := mattermostRelease.FindString(read(t, filepath.Join(recordsDir, record.File))); match != "" {
			t.Errorf("%s names %q; the supported releases live in the compose files under docker/ and the versions page (ADR-025)", record.File, match)
		}
	}
}

var listedTest = regexp.MustCompile("(?m)^- `(Test\\w+)`")

// governanceTests are the test functions in files whose names end in
// governance_test.go, which is where every governance test lives.
func governanceTests(t *testing.T) []string {
	t.Helper()
	var names []string
	walk(t, func(path string) {
		if !strings.HasSuffix(filepath.Base(path), "governance_test.go") {
			return
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && strings.HasPrefix(fn.Name.Name, "Test") && fn.Name.Name != "TestMain" {
				names = append(names, fn.Name.Name)
			}
		}
	})
	slices.Sort(names)
	return names
}

func TestTheGovernanceRecordListsExactlyTheGovernanceTests(t *testing.T) {
	t.Parallel()
	matches, err := filepath.Glob(filepath.Join(recordsDir, "015-*.md"))
	if err != nil || len(matches) != 1 {
		t.Fatalf("found %v, %v; want ADR-015", matches, err)
	}
	var listed []string
	for _, match := range listedTest.FindAllStringSubmatch(read(t, matches[0]), -1) {
		listed = append(listed, match[1])
	}
	slices.Sort(listed)
	defined := governanceTests(t)
	if len(defined) == 0 {
		t.Fatal("found no governance tests; the scan has stopped matching")
	}
	if !slices.Equal(listed, defined) {
		t.Fatalf("ADR-015 lists:\n  %s\nthe governance_test.go files define:\n  %s",
			strings.Join(listed, "\n  "), strings.Join(defined, "\n  "))
	}
}

var pinnedAction = regexp.MustCompile(`^[\w.-]+/[\w./-]+@[0-9a-f]{40} # v\d+(\.\d+)*$`)

func TestEveryActionIsPinnedToACommit(t *testing.T) {
	t.Parallel()
	workflows, err := filepath.Glob(filepath.Join(root, ".github", "workflows", "*.yml"))
	if err != nil {
		t.Fatal(err)
	}
	found := 0
	for _, workflow := range workflows {
		for _, line := range strings.Split(read(t, workflow), "\n") {
			target, ok := strings.CutPrefix(strings.TrimPrefix(strings.TrimSpace(line), "- "), "uses:")
			if !ok {
				continue
			}
			target = strings.TrimSpace(target)
			if strings.HasPrefix(target, "./") {
				continue
			}
			found++
			if !pinnedAction.MatchString(target) {
				t.Errorf("%s: %s is not pinned to a release's commit with the release named beside it", filepath.Base(workflow), target)
			}
		}
	}
	if found == 0 {
		t.Fatal("found no actions in the workflows; the scan has stopped matching")
	}
}

var environmentName = regexp.MustCompile(`^MM_[A-Z0-9_]+$`)

// TestEveryVariableTheSourceNamesIsListed holds the seal to what mm-mcp reads:
// a variable the shipped code names and EnvironmentVariables leaves out would
// reach a unit test from the developer's shell (ADR-006).
func TestEveryVariableTheSourceNamesIsListed(t *testing.T) {
	t.Parallel()
	named := map[string]bool{}
	for _, dir := range []string{"cmd", "internal"} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
			if err != nil {
				return err
			}
			ast.Inspect(file, func(node ast.Node) bool {
				if literal, ok := node.(*ast.BasicLit); ok && literal.Kind == token.STRING {
					if value, err := strconv.Unquote(literal.Value); err == nil && environmentName.MatchString(value) {
						named[value] = true
					}
				}
				return true
			})
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	listed := slices.Sorted(slices.Values(config.EnvironmentVariables))
	found := slices.Sorted(func(yield func(string) bool) {
		for name := range named {
			if !yield(name) {
				return
			}
		}
	})
	if !slices.Equal(found, listed) {
		t.Fatalf("the source names %v; config.EnvironmentVariables lists %v", found, listed)
	}
}

var documentedVariable = regexp.MustCompile("`(MM_[A-Z0-9_]+)`")

func TestTheConfigurationPageNamesEveryVariableAndOnlyThose(t *testing.T) {
	t.Parallel()
	documented := map[string]bool{}
	for _, match := range documentedVariable.FindAllStringSubmatch(read(t, filepath.Join(root, "docs", "site", "configuration.md")), -1) {
		documented[match[1]] = true
	}
	var names []string
	for name := range documented {
		names = append(names, name)
	}
	slices.Sort(names)
	if want := slices.Sorted(slices.Values(config.EnvironmentVariables)); !slices.Equal(names, want) {
		t.Fatalf("the configuration page documents %v; mm-mcp reads %v", names, want)
	}
}

// TestTheBundleSetsEveryVariableAPersonConfigures holds the .mcpb manifest to
// what mm-mcp reads: a variable missing from it is a setting a bundle's user
// cannot reach. server.json's variables are written from the manifest by
// tools/mcpb, so this holds them too (ADR-023). The network block is for
// mm-mcp's own tests and is never a person's to set.
func TestTheBundleSetsEveryVariableAPersonConfigures(t *testing.T) {
	t.Parallel()
	var manifest struct {
		Server struct {
			MCPConfig struct {
				Env map[string]string `json:"env"`
			} `json:"mcp_config"`
		} `json:"server"`
	}
	if err := json.Unmarshal([]byte(read(t, filepath.Join(root, "mcpb", "manifest.json"))), &manifest); err != nil {
		t.Fatal(err)
	}
	set := slices.Sorted(maps.Keys(manifest.Server.MCPConfig.Env))
	if len(set) == 0 {
		t.Fatal("the manifest sets no variables; the read has stopped matching")
	}
	var want []string
	for _, name := range config.EnvironmentVariables {
		// One is for mm-mcp's own tests; the other is read only to stop a
		// server started with it.
		if name != config.EnvBlockExternalNetwork && name != config.EnvAskBeforeWrites {
			want = append(want, name)
		}
	}
	slices.Sort(want)
	if !slices.Equal(set, want) {
		t.Fatalf("mcpb/manifest.json sets %v; mm-mcp reads %v", set, want)
	}
}

var (
	toolVersionKey = regexp.MustCompile(`(?m)^([A-Z][A-Z0-9_]*_VERSION)=(\S+)$`)
	// A version written out: a module or package at one, or an input or
	// variable naming one, rather than reading it from the pinned file.
	literalVersion = regexp.MustCompile(`@v?\d+\.\d+|^\s*(?:[a-z]+-version|[A-Z][A-Z0-9_]*_VERSION):\s*['"]?[^\s'"$]`)
	versionUse     = regexp.MustCompile(`(?:env\.|\$\{?)([A-Z][A-Z0-9_]*_VERSION)\b`)
	taskInstall    = regexp.MustCompile(`go-task/task/v3/cmd/task@(\S+)`)
)

// TestEveryToolVersionIsPinnedInOnePlace holds ADR-002: a tool's version is
// written in .github/tool-versions.env and read from there by the workflows
// and the Taskfile, never stated in one of them alone, and the Task a
// contributor is told to install is the one CI runs.
func TestEveryToolVersionIsPinnedInOnePlace(t *testing.T) {
	t.Parallel()
	pinned := map[string]string{}
	for _, match := range toolVersionKey.FindAllStringSubmatch(read(t, filepath.Join(root, ".github", "tool-versions.env")), -1) {
		pinned[match[1]] = match[2]
	}
	if pinned["GO_TASK_VERSION"] == "" {
		t.Fatalf("found %v in .github/tool-versions.env; the read has stopped matching", pinned)
	}
	files, err := filepath.Glob(filepath.Join(root, ".github", "workflows", "*.yml"))
	if err != nil {
		t.Fatal(err)
	}
	files = append(files, filepath.Join(root, "Taskfile.yml"))
	used := 0
	for _, file := range files {
		for number, line := range strings.Split(read(t, file), "\n") {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "#") || strings.Contains(trimmed, "uses:") {
				continue
			}
			where := filepath.Base(file) + ":" + strconv.Itoa(number+1)
			if literalVersion.MatchString(line) {
				t.Errorf("%s states a version; pin it in .github/tool-versions.env and read it from there: %s", where, trimmed)
			}
			for _, use := range versionUse.FindAllStringSubmatch(line, -1) {
				used++
				if _, ok := pinned[use[1]]; !ok {
					t.Errorf("%s reads %s, which .github/tool-versions.env does not pin", where, use[1])
				}
			}
		}
	}
	if used == 0 {
		t.Fatal("no workflow or task reads a pinned version; the scan has stopped matching")
	}
	installs := taskInstall.FindAllStringSubmatch(read(t, filepath.Join(root, "CONTRIBUTING.md")), -1)
	if len(installs) == 0 {
		t.Fatal("CONTRIBUTING.md no longer says how to install Task; the scan has stopped matching")
	}
	for _, install := range installs {
		if install[1] != pinned["GO_TASK_VERSION"] {
			t.Errorf("CONTRIBUTING.md installs Task %s; CI installs %s", install[1], pinned["GO_TASK_VERSION"])
		}
	}
}

// TestEveryTestPackageIsSealed fails a package under cmd/ or internal/ whose
// tests run without testsupport.SealedMain (ADR-006).
func TestEveryTestPackageIsSealed(t *testing.T) {
	t.Parallel()
	packages := map[string]bool{}
	sealed := map[string]bool{}
	for _, dir := range []string{"cmd", "internal"} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() || !strings.HasSuffix(path, "_test.go") {
				return err
			}
			packages[filepath.Dir(path)] = true
			if strings.Contains(read(t, path), "testsupport.SealedMain(m)") {
				sealed[filepath.Dir(path)] = true
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if len(packages) < 5 {
		t.Fatalf("found %d test packages; the scan has stopped matching", len(packages))
	}
	for dir := range packages {
		if !sealed[dir] {
			rel, _ := filepath.Rel(root, dir)
			t.Errorf("%s has tests and no TestMain calling testsupport.SealedMain", rel)
		}
	}
}

func TestTheOldestSupportedReleaseIsTheESRStacks(t *testing.T) {
	t.Parallel()
	compose := read(t, filepath.Join(root, "docker", "esr", "compose.yml"))
	match := regexp.MustCompile(`mattermost/mattermost-team-edition:(\d+\.\d+)\.\d+`).FindStringSubmatch(compose)
	if match == nil {
		t.Fatal("docker/esr/compose.yml names no Mattermost Team Edition image")
	}
	if match[1] != mattermost.OldestSupported {
		t.Fatalf("mattermost.OldestSupported is %s; the ESR stack runs %s (ADR-025)", mattermost.OldestSupported, match[1])
	}
}

// hiddenCharacter is a character the eye cannot see, or that turns the
// text's direction: soft hyphens, zero-width spaces and joiners, direction
// marks, embeddings, overrides and isolates, invisible operators, fillers,
// variation selectors and tag characters. In a source file one makes the
// code a reviewer reads differ from the code that runs.
func hiddenCharacter(r rune) bool {
	switch {
	case r == 0x00ad, r == 0x034f, r == 0x061c, r == 0x115f, r == 0x1160, r == 0x17b4, r == 0x17b5, r == 0x180e, r == 0x3164, r == 0xffa0, r == 0xfeff:
		return true
	case r >= 0x200b && r <= 0x200f, r >= 0x202a && r <= 0x202e, r >= 0x2060 && r <= 0x206f:
		return true
	case r >= 0xfe00 && r <= 0xfe0f, r >= 0xe0000 && r <= 0xe007f:
		return true
	}
	return false
}

// textFile is a file the repository holds as text, by its name.
var textFile = regexp.MustCompile(`\.(go|js|mjs|md|json|ya?ml|css|html|txt|toml|sh|ps1|env)$|(^|/)(Taskfile\.yml|Dockerfile|\.gitignore)$`)

// TestNoFileHidesACharacter refuses a character the eye cannot see, or that
// turns the text's direction, in any file of the repository: a page or a test
// that needs one writes it as an escape. Third-party packages a test installs,
// and what a task generates into the docs, are not the repository's.
func TestNoFileHidesACharacter(t *testing.T) {
	t.Parallel()
	generated := []string{filepath.Join("docs", "site", "assets", "views", "page.html"), filepath.Join("docs", "site", "assets", "views", "host.js")}
	checked := 0
	walk(t, func(path string) {
		rel, _ := filepath.Rel(root, path)
		if !textFile.MatchString(filepath.ToSlash(rel)) || strings.Contains(rel, "node_modules") || slices.Contains(generated, rel) {
			return
		}
		checked++
		for line, text := range strings.Split(read(t, path), "\n") {
			for _, r := range text {
				if hiddenCharacter(r) {
					t.Errorf("%s:%d holds U+%04X; write it as an escape", rel, line+1, r)
					break
				}
			}
		}
	})
	if checked < 100 {
		t.Fatalf("only %d files were checked; the walk has stopped matching", checked)
	}
}

// namedTest is a test the security page names, as code.
var namedTest = regexp.MustCompile("`(Test[A-Za-z0-9_]+)`")

// TestEveryTestTheSecurityPageNamesExists holds the security page's threat
// table to the tests it says hold each mitigation (#39): a test renamed or
// removed would leave the page vouching for a guard nothing checks.
func TestEveryTestTheSecurityPageNamesExists(t *testing.T) {
	t.Parallel()
	page := read(t, filepath.Join(root, "docs", "site", "security.md"))
	named := namedTest.FindAllStringSubmatch(page, -1)
	if len(named) < 10 {
		t.Fatalf("the security page names %d tests; the scan has stopped matching", len(named))
	}
	defined := map[string]bool{}
	walk(t, func(path string) {
		if !strings.HasSuffix(path, "_test.go") {
			return
		}
		for _, match := range regexp.MustCompile(`(?m)^func (Test[A-Za-z0-9_]+)\(`).FindAllStringSubmatch(read(t, path), -1) {
			defined[match[1]] = true
		}
	})
	for _, name := range named {
		if !defined[name[1]] {
			t.Errorf("the security page names %s, which no test file defines", name[1])
		}
	}
}

// siteLink is an address on the published site, up to where its text ends.
var siteLink = regexp.MustCompile(`https://vriesdemichael\.github\.io/mm-mcp(/[A-Za-z0-9._~/#-]*)?`)

// TestEveryLinkToTheSiteNamesAPageItPublishes holds every address on the
// published site that the repository writes out to what the site serves (#90).
// mike publishes each release under its line, with latest following the newest,
// and only a redirect and llms.txt at the root: a page's address without latest
// in it is a 404. llms.txt is served at the root as well as under latest, so its
// links are these whole addresses, never relative ones.
func TestEveryLinkToTheSiteNamesAPageItPublishes(t *testing.T) {
	t.Parallel()
	pages := filepath.Join(root, "docs", "site")
	found := 0
	walk(t, func(path string) {
		rel, _ := filepath.Rel(root, path)
		if !textFile.MatchString(filepath.ToSlash(rel)) || strings.Contains(rel, "node_modules") || strings.HasSuffix(path, "_test.go") {
			return
		}
		for _, match := range siteLink.FindAllStringSubmatch(read(t, path), -1) {
			found++
			address, _, _ := strings.Cut(strings.TrimRight(match[1], "."), "#")
			if address == "" || address == "/" || address == "/llms.txt" {
				continue
			}
			page, ok := strings.CutPrefix(address, "/latest/")
			if !ok {
				t.Errorf("%s links %s, which the site does not serve: a page's address starts with /latest/", filepath.ToSlash(rel), match[0])
				continue
			}
			if page == "" || page == "llms.txt" {
				continue
			}
			name, ok := strings.CutSuffix(page, "/")
			if _, err := os.Stat(filepath.Join(pages, filepath.FromSlash(name)+".md")); !ok || err != nil {
				t.Errorf("%s links %s, and docs/site has no page %s.md", filepath.ToSlash(rel), match[0], name)
			}
		}
	})
	if found < 10 {
		t.Fatalf("found %d links to the site; the scan has stopped matching", found)
	}
	llms := read(t, filepath.Join(pages, "llms.txt"))
	links := regexp.MustCompile(`\]\(([^)]*)\)`).FindAllStringSubmatch(llms, -1)
	if len(links) < 5 {
		t.Fatalf("llms.txt has %d links; the scan has stopped matching", len(links))
	}
	for _, link := range links {
		if !strings.HasPrefix(link[1], "https://") {
			t.Errorf("llms.txt links %s; it is served at two addresses, so a link in it is a whole address", link[1])
		}
	}
}
