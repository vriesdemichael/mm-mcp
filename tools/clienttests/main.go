// Command clienttests is mm-mcp's side of mcp-client-tests
// (vriesdemichael/mcp-client-tests), the harness that runs mm-mcp's views in
// real AI clients in containers, with a scripted model and no account
// (ADR-041). The harness reads the consumer folder tests/clients; this
// command gives it what it needs from this checkout.
//
//	go run ./tools/clienttests prepare             # the scene, mm-mcp's build and the folder's files
//	go run ./tools/clienttests image               # the harness image of the release the workflow uses
//	go run ./tools/clienttests check               # read the folder as a run would, and start nothing
//	go run ./tools/clienttests run [client...]     # prepare, then run each client, one after another
//	go run ./tools/clienttests accept client...    # write the expected files from each client's run
//
// prepare seeds a scene of its own on this checkout's Mattermost, which `task
// stack:up` starts: the team Acme, its people, a thread in Release planning
// and a question in Design that Riley has not read. It makes the scene once
// and puts it back as it was on every later run: what Riley has read, and
// the reaction a scenario adds. It then builds mm-mcp for the server's
// container into tests/clients/bin, and writes the files a run reads and the
// repository never holds: server.env, with Riley's token; clienttests.env,
// with the addresses of the scene's posts; and .env, with the network of the
// stack, which the server's container joins to reach Mattermost as
// http://mattermost:8065.
//
// The harness's release is the one .github/workflows/mcp-client-tests.yml
// names beside the action's pinned commit, which Dependabot moves with it, so
// a local run and CI run the same release.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/mattermost/mattermost/server/public/model"

	"github.com/vriesdemichael/mm-mcp/internal/teststack"
)

// The consumer folder, the workflow that names the harness's release, and
// where a run keeps what it downloads.
const (
	folder   = "tests/clients"
	workflow = ".github/workflows/mcp-client-tests.yml"
	work     = ".tmp/clienttests"
)

// clients are the clients the harness runs, in the order a run takes them.
var clients = []string{"vscode", "codex", "claude-desktop", "claude-code", "goose"}

// serverURL is Mattermost as the server's container reaches it: the stack's
// own service, on the stack's network. It is the same in every checkout and
// in CI, so the links and addresses a run records are too.
const serverURL = "http://mattermost:8065"

// tokenDescription marks the tokens prepare makes, so the next run revokes them.
const tokenDescription = "mcp-client-tests" //nolint:gosec // names the tokens prepare makes; holds none

// scenePassword is the scene's people's password, on a disposable instance
// that listens on the loopback address only.
const scenePassword = "Client-tests-password-1!" //nolint:gosec // a disposable test instance

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	command := os.Args[1]
	flags := flag.NewFlagSet("clienttests "+command, flag.ExitOnError)
	stack := flags.String("stack", "latest", "the pinned stack whose instance the scene is seeded on: latest or esr")
	_ = flags.Parse(os.Args[2:])

	root, err := checkoutRoot()
	if err != nil {
		fail(err)
	}
	if err := os.Chdir(root); err != nil {
		fail(err)
	}
	ctx := context.Background()
	switch command {
	case "prepare":
		err = prepare(ctx, *stack)
	case "image":
		var image string
		if image, err = harnessImage(ctx); err == nil {
			fmt.Println(image)
		}
	case "check":
		err = check(ctx)
	case "run":
		err = run(ctx, *stack, flags.Args())
	case "accept":
		err = accept(ctx, flags.Args())
	default:
		usage()
	}
	fail(err)
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: clienttests prepare|image|check|run [client...]|accept client... [-stack latest|esr]")
	os.Exit(2)
}

func fail(err error) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "clienttests: %v\n", err)
		os.Exit(1)
	}
}

func git(args ...string) (string, error) {
	out, err := exec.Command("git", args...).Output()
	return strings.TrimSpace(string(out)), err
}

func checkoutRoot() (string, error) {
	root, err := git("rev-parse", "--show-toplevel")
	if err != nil {
		return "", fmt.Errorf("not inside a git checkout: %w", err)
	}
	return filepath.FromSlash(root), nil
}

// instance is this checkout's Mattermost for a stack: its compose project,
// whose network the server's container joins, and its address on this
// machine, which `task stack:up` wrote.
func instance(stack string) (teststack.Instance, string, error) {
	root, err := checkoutRoot()
	if err != nil {
		return teststack.Instance{}, "", err
	}
	gitDir, err := git("rev-parse", "--path-format=absolute", "--git-dir")
	if err != nil {
		return teststack.Instance{}, "", err
	}
	commonDir, err := git("rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return teststack.Instance{}, "", err
	}
	checkout := teststack.Checkout{Root: root, Linked: filepath.Clean(gitDir) != filepath.Clean(commonDir)}
	found, err := teststack.Resolve(checkout, stack, "")
	if err != nil {
		return teststack.Instance{}, "", err
	}
	address, err := teststack.ReadState(found.StateFile)
	if err != nil {
		return teststack.Instance{}, "", fmt.Errorf("this checkout's %s instance is not running, or `task stack:up` has not written its address: %w", stack, err)
	}
	return found, address, nil
}

// prepare makes the scene, builds mm-mcp and writes the folder's files.
func prepare(ctx context.Context, stack string) error {
	found, address, err := instance(stack)
	if err != nil {
		return err
	}
	admin := model.NewAPIv4Client(address)
	if _, _, err := admin.Login(ctx, teststack.AdminUsername, teststack.AdminPassword); err != nil {
		return fmt.Errorf("logging in as the stack's administrator at %s: %w", address, err)
	}
	made, err := seed(ctx, admin, address)
	if err != nil {
		return fmt.Errorf("seeding the scene: %w", err)
	}
	token, err := freshToken(ctx, admin, made.person.Id)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(folder, "bin"), 0o750); err != nil {
		return err
	}
	build := exec.CommandContext(ctx, "go", "build", "-o", filepath.Join(folder, "bin", "mm-mcp"), "./cmd/mm-mcp")
	build.Env = append(os.Environ(), "GOOS=linux", "GOARCH=amd64", "CGO_ENABLED=0")
	build.Stdout, build.Stderr = os.Stdout, os.Stderr
	if err := build.Run(); err != nil {
		return fmt.Errorf("building mm-mcp for the server's container: %w", err)
	}
	files := map[string]string{
		// The credential, for the server's container alone.
		"server.env": "MM_TOKEN=" + token + "\n",
		// The posts the scenarios name, by their addresses, which hold ids
		// Mattermost gave them when the scene was made.
		"clienttests.env": "CLIENTTESTS_VAR_THREAD=" + made.thread + "\nCLIENTTESTS_VAR_QUESTION=" + made.question + "\n",
		// The network the server's container joins, which compose.yaml names.
		".env": "MM_STACK_NETWORK=" + found.Project + "_default\n",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(folder, name), []byte(content), 0o600); err != nil {
			return err
		}
	}
	fmt.Printf("The scene is on %s, and mm-mcp, server.env, clienttests.env and .env are in %s.\n", address, folder)
	return nil
}

// person is someone in the scene.
type person struct{ username, first, last string }

// The scene's people: Riley, whom mm-mcp acts as, first.
var (
	riley  = person{"riley", "Riley", "Chen"}
	sam    = person{"sam", "Sam", "Okafor"}
	alex   = person{"alex", "Alex", "Rivera"}
	jordan = person{"jordan", "Jordan", "Lee"}
	priya  = person{"priya", "Priya", "Natarajan"}
)

// sceneTeam is the scene's team.
const sceneTeam = "acme"

// The scene's posts, as their authors wrote them.
const (
	threadRoot    = "The **2.4 release** moves to Thursday. Anything blocking, say so here."
	questionText  = "Should the 2.4 banner still say beta?"
	questionEmoji = "eyes"
)

var threadReplies = []struct {
	by      person
	message string
}{
	{alex, "Last night's load test: p95 stayed under 200 ms."},
	{jordan, "Looks good to me. @riley, is the migration done?"},
	{priya, "Docs for 2.4 are merged, and ~design has the new screenshots."},
}

// scene is what a run needs of what seed made.
type scene struct {
	person *model.User
	// thread and question are the addresses of the thread's first post and
	// of the question in Design.
	thread, question string
}

// seed makes the scene unless it is there, and puts back what a run changes:
// Riley's reaction to the question, which the confirmation scenario adds, and
// what Riley has read.
func seed(ctx context.Context, admin *model.Client4, address string) (scene, error) {
	people := map[string]*model.User{}
	for _, p := range []person{riley, sam, alex, jordan, priya} {
		user, err := ensureUser(ctx, admin, p)
		if err != nil {
			return scene{}, err
		}
		people[p.username] = user
	}
	team, err := ensureTeam(ctx, admin, people)
	if err != nil {
		return scene{}, err
	}
	planning, err := ensureChannel(ctx, admin, team, "release-planning", "Release planning", people, riley, sam, alex, jordan, priya)
	if err != nil {
		return scene{}, err
	}
	design, err := ensureChannel(ctx, admin, team, "design", "Design", people, riley, priya)
	if err != nil {
		return scene{}, err
	}

	as := func(p person) (*model.Client4, error) {
		client := model.NewAPIv4Client(address)
		_, _, err := client.Login(ctx, p.username, scenePassword)
		return client, err
	}
	root, err := ensurePost(ctx, admin, planning.Id, "", sam, threadRoot, as)
	if err != nil {
		return scene{}, err
	}
	for _, reply := range threadReplies {
		if _, err := ensurePost(ctx, admin, planning.Id, root.Id, reply.by, reply.message, as); err != nil {
			return scene{}, err
		}
	}
	question, err := ensurePost(ctx, admin, design.Id, "", priya, questionText, as)
	if err != nil {
		return scene{}, err
	}

	person := people[riley.username]
	reactions, _, err := admin.GetReactions(ctx, question.Id)
	if err != nil {
		return scene{}, err
	}
	for _, reaction := range reactions {
		if reaction.UserId == person.Id {
			if _, err := admin.DeleteReaction(ctx, reaction); err != nil {
				return scene{}, fmt.Errorf("taking back Riley's :%s: on the question: %w", reaction.EmojiName, err)
			}
		}
	}
	// Riley has read neither channel: each is unread from its first post.
	for _, first := range []*model.Post{root, question} {
		if _, err := admin.SetPostUnread(ctx, person.Id, first.Id, true); err != nil {
			return scene{}, fmt.Errorf("marking the scene unread for Riley: %w", err)
		}
	}

	channelAddress := func(channel *model.Channel) string {
		return "mattermost://" + strings.TrimPrefix(serverURL, "http://") + "/" + team.Name + "/channels/" + channel.Name
	}
	return scene{
		person:   person,
		thread:   channelAddress(planning) + "/" + root.Id,
		question: channelAddress(design) + "/" + question.Id,
	}, nil
}

func notFound(response *model.Response) bool {
	return response != nil && response.StatusCode == http.StatusNotFound
}

func ensureUser(ctx context.Context, admin *model.Client4, p person) (*model.User, error) {
	user, response, err := admin.GetUserByUsername(ctx, p.username, "")
	if err == nil {
		return user, nil
	}
	if !notFound(response) {
		return nil, fmt.Errorf("looking up @%s: %w", p.username, err)
	}
	user, _, err = admin.CreateUser(ctx, &model.User{
		Username:  p.username,
		Password:  scenePassword,
		Email:     p.username + "@example.com",
		FirstName: p.first,
		LastName:  p.last,
	})
	if err != nil {
		return nil, fmt.Errorf("creating @%s: %w", p.username, err)
	}
	if p == riley {
		if _, err := admin.UpdateUserRoles(ctx, user.Id, model.SystemUserRoleId+" "+model.SystemUserAccessTokenRoleId); err != nil {
			return nil, fmt.Errorf("letting @%s hold access tokens: %w", p.username, err)
		}
	}
	return user, nil
}

func ensureTeam(ctx context.Context, admin *model.Client4, people map[string]*model.User) (*model.Team, error) {
	team, response, err := admin.GetTeamByName(ctx, sceneTeam, "")
	if err != nil {
		if !notFound(response) {
			return nil, fmt.Errorf("looking up the team %s: %w", sceneTeam, err)
		}
		team, _, err = admin.CreateTeam(ctx, &model.Team{Name: sceneTeam, DisplayName: "Acme", Type: model.TeamOpen})
		if err != nil {
			return nil, fmt.Errorf("creating the team %s: %w", sceneTeam, err)
		}
	}
	for _, user := range people {
		if _, _, err := admin.AddTeamMember(ctx, team.Id, user.Id); err != nil {
			return nil, fmt.Errorf("adding @%s to %s: %w", user.Username, sceneTeam, err)
		}
	}
	return team, nil
}

// ensureChannel makes a public channel with these members, without the
// messages that adding them leaves, which would name the stack's administrator.
func ensureChannel(ctx context.Context, admin *model.Client4, team *model.Team, name, display string, people map[string]*model.User, members ...person) (*model.Channel, error) {
	channel, response, err := admin.GetChannelByName(ctx, name, team.Id, "")
	if err == nil {
		return channel, nil
	}
	if !notFound(response) {
		return nil, fmt.Errorf("looking up ~%s: %w", name, err)
	}
	channel, _, err = admin.CreateChannel(ctx, &model.Channel{TeamId: team.Id, Name: name, DisplayName: display, Type: model.ChannelTypeOpen})
	if err != nil {
		return nil, fmt.Errorf("creating ~%s: %w", name, err)
	}
	for _, member := range members {
		if _, _, err := admin.AddChannelMember(ctx, channel.Id, people[member.username].Id); err != nil {
			return nil, fmt.Errorf("adding @%s to ~%s: %w", member.username, name, err)
		}
	}
	list, _, err := admin.GetPostsForChannel(ctx, channel.Id, 0, 200, "", false, false)
	if err != nil {
		return nil, err
	}
	for _, post := range list.Posts {
		if post.Type != "" {
			if _, err := admin.DeletePost(ctx, post.Id); err != nil {
				return nil, err
			}
		}
	}
	return channel, nil
}

// ensurePost finds the post by its author and words in the channel, or has
// the author write it.
func ensurePost(ctx context.Context, admin *model.Client4, channelID, rootID string, by person, message string, as func(person) (*model.Client4, error)) (*model.Post, error) {
	list, _, err := admin.GetPostsForChannel(ctx, channelID, 0, 200, "", false, false)
	if err != nil {
		return nil, err
	}
	author, _, err := admin.GetUserByUsername(ctx, by.username, "")
	if err != nil {
		return nil, err
	}
	for _, post := range list.Posts {
		if post.UserId == author.Id && post.Message == message && post.RootId == rootID {
			return post, nil
		}
	}
	client, err := as(by)
	if err != nil {
		return nil, fmt.Errorf("logging in as @%s: %w", by.username, err)
	}
	post, _, err := client.CreatePost(ctx, &model.Post{ChannelId: channelID, RootId: rootID, Message: message})
	if err != nil {
		return nil, fmt.Errorf("posting as @%s: %w", by.username, err)
	}
	return post, nil
}

// freshToken revokes the tokens an earlier run made for Riley and makes one.
func freshToken(ctx context.Context, admin *model.Client4, userID string) (string, error) {
	tokens, _, err := admin.GetUserAccessTokensForUser(ctx, userID, 0, 200)
	if err != nil {
		return "", fmt.Errorf("listing Riley's tokens: %w", err)
	}
	for _, token := range tokens {
		if token.Description == tokenDescription {
			if _, err := admin.RevokeUserAccessToken(ctx, token.Id); err != nil {
				return "", fmt.Errorf("revoking an earlier run's token: %w", err)
			}
		}
	}
	token, _, err := admin.CreateUserAccessToken(ctx, userID, tokenDescription, 0)
	if err != nil {
		return "", fmt.Errorf("making Riley's token: %w", err)
	}
	return token.Token, nil
}

var pinnedHarness = regexp.MustCompile(`uses: vriesdemichael/mcp-client-tests@[0-9a-f]{40} # (v\d+\.\d+\.\d+)`)

// release is the harness's release the workflow pins, from the comment beside
// the action's commit.
func release() (string, error) {
	return releaseIn(workflow)
}

func releaseIn(file string) (string, error) {
	content, err := os.ReadFile(file) //nolint:gosec // the repository's own workflow
	if err != nil {
		return "", err
	}
	match := pinnedHarness.FindSubmatch(content)
	if match == nil {
		return "", fmt.Errorf("%s names no release of vriesdemichael/mcp-client-tests beside a pinned commit", file)
	}
	return string(match[1]), nil
}

// composeFile is the release's compose.yaml, downloaded once.
func composeFile(ctx context.Context) (string, error) {
	tag, err := release()
	if err != nil {
		return "", err
	}
	file := filepath.Join(work, "compose-"+tag+".yaml")
	if info, err := os.Stat(file); err == nil && info.Size() > 0 {
		return file, nil
	}
	if err := os.MkdirAll(work, 0o750); err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://github.com/vriesdemichael/mcp-client-tests/releases/download/"+tag+"/compose.yaml", nil)
	if err != nil {
		return "", err
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return "", fmt.Errorf("downloading the compose.yaml of mcp-client-tests %s: %w", tag, err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("downloading the compose.yaml of mcp-client-tests %s: %s", tag, response.Status)
	}
	content, err := io.ReadAll(response.Body)
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(file, content, 0o600); err != nil {
		return "", err
	}
	return file, nil
}

var releasedImage = regexp.MustCompile(`\$\{CLIENTTESTS_IMAGE:-([^}]+)\}`)

// harnessImage is the image the release's compose.yaml names, by its digest.
func harnessImage(ctx context.Context) (string, error) {
	file, err := composeFile(ctx)
	if err != nil {
		return "", err
	}
	content, err := os.ReadFile(file) //nolint:gosec // the file composeFile wrote
	if err != nil {
		return "", err
	}
	image, ok := imageIn(content)
	if !ok {
		return "", fmt.Errorf("%s names no image", file)
	}
	return image, nil
}

// imageIn is the image a release's compose.yaml names as the default of
// CLIENTTESTS_IMAGE.
func imageIn(compose []byte) (string, bool) {
	match := releasedImage.FindSubmatch(compose)
	if match == nil {
		return "", false
	}
	return string(match[1]), true
}

func picked(names []string) ([]string, error) {
	if len(names) == 0 {
		return clients, nil
	}
	for _, name := range names {
		if !slices.Contains(clients, name) {
			return nil, fmt.Errorf("no client named %q; the clients are %s", name, strings.Join(clients, ", "))
		}
	}
	return names, nil
}

// run prepares, then runs each client in a compose project of its own, one
// after another, with the release the workflow uses. Each client's run is
// left in tests/clients/out/<client>. The projects are named after the
// client alone, so every checkout shares each client's download, and two
// checkouts cannot run the same client at once.
func run(ctx context.Context, stack string, names []string) error {
	names, err := picked(names)
	if err != nil {
		return err
	}
	file, err := composeFile(ctx)
	if err != nil {
		return err
	}
	if err := prepare(ctx, stack); err != nil {
		return err
	}
	tag, _ := release()
	var failed []string
	for _, client := range names {
		fmt.Printf("== %s, with mcp-client-tests %s\n", client, tag)
		compose := func(args ...string) *exec.Cmd {
			base := []string{"compose", "--project-directory", folder, "-p", "mm-mcp-clienttests-" + client, "-f", file, "-f", filepath.Join(folder, "compose.yaml")}
			// picked held the client to the five, and the file is the release's own.
			command := exec.CommandContext(ctx, "docker", append(base, args...)...) //nolint:gosec // see above
			command.Stdout, command.Stderr = os.Stdout, os.Stderr
			return command
		}
		if err := compose("up", "--force-recreate", "--exit-code-from", client, client).Run(); err != nil {
			failed = append(failed, client)
		}
		_ = compose("down").Run()
	}
	if len(failed) > 0 {
		return fmt.Errorf("the verdict failed for %s; each run is in %s/out/<client>", strings.Join(failed, ", "), folder)
	}
	return nil
}

// check reads the consumer folder as a run would, with the release's image,
// and starts nothing: the scenarios, mcp.json, compose.yaml and the expected
// files. It names each problem with the scenario and step it is in, in
// seconds, where a run in CI takes many minutes to say the same. The Action
// runs the same check before any client; it needs no prepare.
func check(ctx context.Context) error {
	image, err := harnessImage(ctx)
	if err != nil {
		return err
	}
	consumer, err := filepath.Abs(folder)
	if err != nil {
		return err
	}
	// The image is the release's own, and the folder this checkout's.
	command := exec.CommandContext(ctx, "docker", "run", "--rm", "-v", consumer+":/consumer:ro", "-w", "/consumer", "--entrypoint", "clienttests", image, "check") //nolint:gosec // see above
	command.Stdout, command.Stderr = os.Stdout, os.Stderr
	if err := command.Run(); err != nil {
		return fmt.Errorf("%s is not ready to run, as listed above: %w", folder, err)
	}
	return nil
}

// accept writes the expected files from each client's run in out/, with the
// release's image. Accept from a CI run: a run here reached another instance,
// whose scene's posts have other ids.
func accept(ctx context.Context, names []string) error {
	if len(names) == 0 {
		return errors.New("name the clients whose runs to accept")
	}
	if _, err := picked(names); err != nil {
		return err
	}
	image, err := harnessImage(ctx)
	if err != nil {
		return err
	}
	consumer, err := filepath.Abs(folder)
	if err != nil {
		return err
	}
	args := []string{"run", "--rm", "-v", consumer + ":/consumer", "-w", "/consumer"}
	if runtime.GOOS != "windows" {
		// The expected files are written as whoever runs this, not as root.
		args = append(args, "--user", fmt.Sprintf("%d:%d", os.Getuid(), os.Getgid()))
	}
	for _, client := range names {
		// picked held the client to the five, and the image is the release's own.
		command := exec.CommandContext(ctx, "docker", append(args, "--entrypoint", "clienttests", image, "verify", "-accept", "-expected", "expected", "out/"+client)...) //nolint:gosec // see above
		command.Stdout, command.Stderr = os.Stdout, os.Stderr
		if err := command.Run(); err != nil {
			return fmt.Errorf("accepting %s's run: %w", client, err)
		}
	}
	return nil
}
