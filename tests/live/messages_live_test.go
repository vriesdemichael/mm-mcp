//go:build live

package live

import (
	"context"
	"strconv"
	"strings"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/vriesdemichael/mm-mcp/internal/config"
	"github.com/vriesdemichael/mm-mcp/internal/server"
)

// dm, group_message, and what every tool that takes a message checks first:
// its length, its mentions, and the AI marker it carries (ADR-030, ADR-031).

// slipOf is a username with its last letter changed: a typo of a real name.
func slipOf(username string) string {
	return username[:len(username)-1] + "q"
}

func sendDM(t *testing.T, session *mcp.ClientSession, arguments map[string]any) server.Post {
	t.Helper()
	var posted server.Post
	structured(t, callTool(t, session, &mcp.CallToolParams{Name: "dm", Arguments: arguments}), &posted)
	return posted
}

func TestDMMessagesOnePersonOrTheUserThemselvesWithAFile(t *testing.T) {
	t.Parallel()
	admin := admin(t)
	user, other := seedUser(t, admin), seedUser(t, admin)
	seedTeam(t, admin, user, other)
	session, questions := writingSession(t, admin, user, accept)

	posted := sendDM(t, session, map[string]any{
		"username": "@" + other.Username, "message": "are you free at three?",
		"files": []map[string]any{{"name": "agenda.md", "content": "1. Roadmap\n"}},
	})
	question := questions.only(t)
	mustContain(t, "question", question.Message, "your direct message with @"+other.Username, "agenda.md")
	direct, _, err := clientAs(t, other).CreateDirectChannel(t.Context(), other.Id, user.Id)
	check(t, err)
	if posted.ChannelID != direct.Id || posted.Channel != other.Username || len(posted.Files) != 1 {
		t.Fatalf("posted %+v; want the direct message %s with one file", posted, direct.Id)
	}

	// A note to the user names them, so whoever approves the call sees where
	// it goes; without a username it is refused.
	result := callTool(t, session, &mcp.CallToolParams{Name: "dm", Arguments: map[string]any{"message": "note to self"}})
	if !result.IsError || !strings.Contains(errorText(result), "give username") || !strings.Contains(errorText(result), "@"+user.Username) {
		t.Errorf("a dm without a username: %s", errorText(result))
	}
	toSelf := sendDM(t, session, map[string]any{"username": user.Username, "message": "note to self"})
	self, _, err := clientAs(t, user).CreateDirectChannel(t.Context(), user.Id, user.Id)
	check(t, err)
	if toSelf.ChannelID != self.Id || toSelf.Channel != "yourself" {
		t.Fatalf("a dm to the user's own username went to %+v; want the user's own %s", toSelf, self.Id)
	}
}

func TestDMToANameNobodyHasSuggestsTheClosestAndAsksNothing(t *testing.T) {
	t.Parallel()
	admin := admin(t)
	user, other := seedUser(t, admin), seedUser(t, admin)
	seedTeam(t, admin, user, other)
	session, questions := writingSession(t, admin, user, accept)

	result := callTool(t, session, &mcp.CallToolParams{Name: "dm", Arguments: map[string]any{"username": slipOf(other.Username), "message": "hi"}})
	if !result.IsError || !strings.Contains(errorText(result), `"`+other.Username+`"`) {
		t.Fatalf("got %s; want the closest username, %s", errorText(result), other.Username)
	}
	noQuestions(t, questions)
}

func TestGroupMessageMessagesThePeopleTogetherAndOnlyAGroup(t *testing.T) {
	t.Parallel()
	admin := admin(t)
	user, first, second := seedUser(t, admin), seedUser(t, admin), seedUser(t, admin)
	seedTeam(t, admin, user, first, second)
	session, questions := writingSession(t, admin, user, accept)

	var posted server.Post
	structured(t, callTool(t, session, &mcp.CallToolParams{Name: "group_message", Arguments: map[string]any{
		"usernames": []string{first.Username, "@" + second.Username}, "message": "kickoff at ten",
		"files": []map[string]any{{"name": "plan.txt", "content": "step one\n"}},
	}}), &posted)
	mustContain(t, "question", questions.only(t).Message, "@"+first.Username, "@"+second.Username, "plan.txt")
	group, _, err := clientAs(t, first).CreateGroupChannel(t.Context(), []string{user.Id, first.Id, second.Id})
	check(t, err)
	if posted.ChannelID != group.Id || len(posted.Files) != 1 {
		t.Fatalf("posted %+v; want the group message %s with one file", posted, group.Id)
	}

	for _, names := range [][]string{{first.Username}, {first.Username, slipOf(second.Username)}} {
		if result := callTool(t, session, &mcp.CallToolParams{Name: "group_message", Arguments: map[string]any{
			"usernames": names, "message": "x",
		}}); !result.IsError {
			t.Errorf("a group message with %v was sent", names)
		}
	}
}

func TestAMessageMentioningSomeoneNobodyIsIsRefusedWithTheClosestNames(t *testing.T) {
	t.Parallel()
	admin := admin(t)
	user, other := seedUser(t, admin), seedUser(t, admin)
	team := seedTeam(t, admin, user, other)
	channel := seedChannel(t, admin, team, user, other)
	session, questions := writingSession(t, admin, user, accept)

	result := callTool(t, session, &mcp.CallToolParams{Name: "create_post", Arguments: map[string]any{
		"channel_id": channel.Id, "message": "thanks @" + slipOf(other.Username) + "!",
	}})
	if !result.IsError || !strings.Contains(errorText(result), `"`+other.Username+`"`) {
		t.Fatalf("got %s; want the closest username, %s", errorText(result), other.Username)
	}
	noQuestions(t, questions)
	if posts := messagesIn(t, admin, channel.Id); len(posts) != 0 {
		t.Fatalf("the channel holds %d posts", len(posts))
	}
}

func TestAMessageToEveryoneSaysHowManyItReachesAndADeactivatedMentionIsNoted(t *testing.T) {
	t.Parallel()
	admin := admin(t)
	user, other, gone := seedUser(t, admin), seedUser(t, admin), seedUser(t, admin)
	team := seedTeam(t, admin, user, other, gone)
	channel := seedChannel(t, admin, team, user, other, gone)
	_, err := admin.DeleteUser(t.Context(), gone.Id)
	check(t, err)
	session, questions := writingSession(t, admin, user, accept)

	createPost(t, session, map[string]any{
		"channel_id": channel.Id,
		"message":    "@here the build is green, thanks @" + other.Username + " and @" + gone.Username + ". `@nobody` is code.",
	})
	mustContain(t, "question", questions.only(t).Message,
		"@here notifies everyone else in the channel who is online: up to", "people in ~"+channel.DisplayName,
		"@"+gone.Username+" is deactivated")
}

// longestMessage is the most characters a post on the instance may hold, by
// the MaxPostSize it tells its clients. It follows the instance's posts table,
// not its release: 16383 where the table was made before Mattermost 12.0.2,
// 262144 where it was made since, and an upgrade keeps the limit it had.
func longestMessage(t *testing.T, admin *model.Client4) int {
	t.Helper()
	config, _, err := admin.GetClientConfig(t.Context(), "")
	check(t, err)
	size, err := strconv.Atoi(config["MaxPostSize"])
	if err != nil || size <= 0 {
		t.Fatalf("the instance tells its clients no MaxPostSize: %q", config["MaxPostSize"])
	}
	return size
}

func TestAMessageLongerThanTheServerTakesIsRefusedWithItsLength(t *testing.T) {
	t.Parallel()
	admin := admin(t)
	user := seedUser(t, admin)
	team := seedTeam(t, admin, user)
	channel := seedChannel(t, admin, team, user)
	session, questions := writingSession(t, admin, user, accept)
	longest := longestMessage(t, admin)

	result := callTool(t, session, &mcp.CallToolParams{Name: "create_post", Arguments: map[string]any{
		"channel_id": channel.Id, "message": strings.Repeat("é", longest+1),
	}})
	if !result.IsError || !strings.Contains(errorText(result), strconv.Itoa(longest+1)+" characters") || !strings.Contains(errorText(result), strconv.Itoa(longest)) {
		t.Fatalf("got %s; want the length, %d characters, and the limit, %d", errorText(result), longest+1, longest)
	}
	noQuestions(t, questions)
}

// The checks are mm-mcp's own, not part of the question: a server that leaves
// asking to the client runs them all the same, before anything is posted,
// uploaded or edited (ADR-031).
func TestAMessageIsCheckedWhenNobodyIsAsked(t *testing.T) {
	t.Parallel()
	admin := admin(t)
	user, other, third := seedUser(t, admin), seedUser(t, admin), seedUser(t, admin)
	team := seedTeam(t, admin, user, other)
	channel := seedChannel(t, admin, team, user, other)
	mine := postAs(t, clientAs(t, user), channel.Id, "", "first draft")
	session := mcpWith(t, config.Config{
		URL: liveURL, Token: personalAccessToken(t, admin, user.Id).Token, AllowWrites: true,
	}, nil)
	nobody := "ping @" + uniqueName("nobody")
	longest := longestMessage(t, admin)
	tooLong, itsLength := strings.Repeat("é", longest+1), strconv.Itoa(longest+1)+" characters"

	for _, c := range []struct {
		call *mcp.CallToolParams
		says string
	}{
		{&mcp.CallToolParams{Name: "create_post", Arguments: map[string]any{"channel_id": channel.Id, "message": nobody}}, "nobody is called"},
		{&mcp.CallToolParams{Name: "dm", Arguments: map[string]any{"username": other.Username, "message": nobody}}, "nobody is called"},
		{&mcp.CallToolParams{Name: "group_message", Arguments: map[string]any{"usernames": []string{other.Username, third.Username}, "message": tooLong}}, itsLength},
		{&mcp.CallToolParams{Name: "update_post", Arguments: map[string]any{"post_id": mine.Id, "message": tooLong}}, itsLength},
	} {
		if result := callTool(t, session, c.call); !result.IsError || !strings.Contains(errorText(result), c.says) {
			t.Errorf("%s: got %q; want it refused, saying %q", c.call.Name, errorText(result), c.says)
		}
	}
	if posts := messagesIn(t, admin, channel.Id); len(posts) != 1 || posts[0].Message != "first draft" {
		t.Errorf("the channel holds %d posts; want only the user's own, unedited", len(posts))
	}
	direct, _, err := admin.CreateDirectChannel(t.Context(), user.Id, other.Id)
	check(t, err)
	if posts := messagesIn(t, admin, direct.Id); len(posts) != 0 {
		t.Errorf("the direct message holds %d posts", len(posts))
	}
}

func TestAPostAndAnEditAreMarkedAsWrittenWithAIKeepingOtherProps(t *testing.T) {
	t.Parallel()
	admin := admin(t)
	user, other := seedUser(t, admin), seedUser(t, admin)
	team := seedTeam(t, admin, user, other)
	channel := seedChannel(t, admin, team, user, other)
	session, questions := writingSession(t, admin, user, accept)

	posted := createPost(t, session, map[string]any{"channel_id": channel.Id, "message": "written with help"})
	mustContain(t, "question", questions.only(t).Message, "marked as written with AI")
	stored, _, err := admin.GetPost(t.Context(), posted.ID, "")
	check(t, err)
	if stored.GetProp("ai_generated_by") != user.Id || stored.GetProp("ai_generated_by_username") != user.Username || !posted.AIGenerated {
		t.Fatalf("the post's props are %v; the tool says ai_generated %v", stored.GetProps(), posted.AIGenerated)
	}

	// A post written by hand is marked when edited with help.
	own := postAs(t, clientAs(t, user), channel.Id, "", "by hand")
	editor, edits := writingSession(t, admin, user, accept)
	callTool(t, editor, &mcp.CallToolParams{Name: "update_post", Arguments: map[string]any{"post_id": own.Id, "message": "edited with help", "reaches": members(t, channel.Id), "old_message": "by hand"}})
	mustContain(t, "question", edits.only(t).Message, "An edit notifies nobody", "marked as written with AI")
	edited, _, err := admin.GetPost(t.Context(), own.Id, "")
	check(t, err)
	if edited.GetProp("ai_generated_by") != user.Id {
		t.Fatalf("the edited post's props are %v", edited.GetProps())
	}

	// A post carrying properties of its own keeps them as they are, unmarked:
	// sending them back with an edit would let Mattermost sanitise them.
	carrying := &model.Post{ChannelId: channel.Id, Message: "from a tool"}
	carrying.AddProp("from_integration", "kept")
	integration, _, err := clientAs(t, user).CreatePost(t.Context(), carrying)
	check(t, err)
	// An edit notifies nobody, so a mention in it, even of someone nobody is,
	// is only text.
	other2, asked2 := writingSession(t, admin, user, accept)
	callTool(t, other2, &mcp.CallToolParams{Name: "update_post", Arguments: map[string]any{
		"post_id": integration.Id, "message": "fixed, thanks @" + slipOf(other.Username), "reaches": members(t, channel.Id), "old_message": "from a tool",
	}})
	if strings.Contains(asked2.only(t).Message, "marked as written with AI") {
		t.Error("the question says a post with properties of its own will be marked")
	}
	kept, _, err := admin.GetPost(t.Context(), integration.Id, "")
	check(t, err)
	if kept.GetProp("from_integration") != "kept" || kept.GetProp("ai_generated_by") != nil || kept.Message != "fixed, thanks @"+slipOf(other.Username) {
		t.Fatalf("the edited post reads %q with props %v", kept.Message, kept.GetProps())
	}
}

func TestTheAIMarkerCanBeTurnedOff(t *testing.T) {
	t.Parallel()
	admin := admin(t)
	user := seedUser(t, admin)
	team := seedTeam(t, admin, user)
	channel := seedChannel(t, admin, team, user)
	questions := &asked{}
	session := mcpWith(t, config.Config{
		URL: liveURL, Token: personalAccessToken(t, admin, user.Id).Token, AllowWrites: true, Elicit: true, MarkAIGenerated: false,
	}, &mcp.ClientOptions{ElicitationHandler: func(_ context.Context, request *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
		return questions.answer(accept)(request.Params), nil
	}})

	posted := createPost(t, session, map[string]any{"channel_id": channel.Id, "message": "unmarked"})
	if strings.Contains(questions.only(t).Message, "AI") || posted.AIGenerated {
		t.Fatalf("an unmarked post was marked or said to be: %+v", posted)
	}
}

func TestAddReactionTakesTheEmojiItselfAndRefusesAnUnknownNameWithTheClosest(t *testing.T) {
	t.Parallel()
	admin := admin(t)
	user, other := seedUser(t, admin), seedUser(t, admin)
	team := seedTeam(t, admin, user, other)
	channel := seedChannel(t, admin, team, user, other)
	post := postAs(t, clientAs(t, other), channel.Id, "", "shipped")
	session, questions := writingSession(t, admin, user, accept)

	var reaction server.Reaction
	structured(t, callTool(t, session, &mcp.CallToolParams{Name: "add_reaction", Arguments: map[string]any{"post_id": post.Id, "emoji": "\U0001F44D"}}), &reaction)
	if reaction.EmojiName != "+1" {
		t.Fatalf("the emoji itself was stored as %q", reaction.EmojiName)
	}
	result := callTool(t, session, &mcp.CallToolParams{Name: "add_reaction", Arguments: map[string]any{"post_id": post.Id, "emoji": "thumbsupp"}})
	if !result.IsError || !strings.Contains(errorText(result), `"thumbsup"`) {
		t.Fatalf("an unknown name got %s; want thumbsup suggested", errorText(result))
	}
	questions.only(t)
}

func TestAddReactionJoinsTheReactionOthersGaveUnderAnotherNameOfTheEmoji(t *testing.T) {
	t.Parallel()
	admin := admin(t)
	user, other := seedUser(t, admin), seedUser(t, admin)
	team := seedTeam(t, admin, user, other)
	channel := seedChannel(t, admin, team, user, other)
	post := postAs(t, clientAs(t, other), channel.Id, "", "shipped")
	_, _, err := clientAs(t, other).SaveReaction(t.Context(), &model.Reaction{UserId: other.Id, PostId: post.Id, EmojiName: "+1"})
	check(t, err)
	session, questions := writingSession(t, admin, user, accept)

	var reaction server.Reaction
	structured(t, callTool(t, session, &mcp.CallToolParams{Name: "add_reaction", Arguments: map[string]any{"post_id": post.Id, "emoji": "thumbsup"}}), &reaction)

	if reaction.EmojiName != "+1" {
		t.Fatalf("thumbsup was stored as %q beside the +1 already there", reaction.EmojiName)
	}
	if label := label(t, questions.only(t)); !strings.Contains(label, ":+1:") {
		t.Errorf("the question asked to add %q", label)
	}
}

// TestAMentionOfNobodyIsRefusedInEveryMessage: on Team Edition no mention is a
// user group, which Mattermost answers needs a licence, so a mention that
// names no user is refused before anyone is asked.
func TestAMentionOfNobodyIsRefusedInEveryMessage(t *testing.T) {
	t.Parallel()
	admin := admin(t)
	user, other, third := seedUser(t, admin), seedUser(t, admin), seedUser(t, admin)
	session, questions := writingSession(t, admin, user, accept)
	message := "ping @" + uniqueName("nobody")

	for _, call := range []*mcp.CallToolParams{
		{Name: "dm", Arguments: map[string]any{"username": other.Username, "message": message}},
		{Name: "group_message", Arguments: map[string]any{"usernames": []string{other.Username, third.Username}, "message": message}},
	} {
		if result := callTool(t, session, call); !result.IsError || !strings.Contains(errorText(result), "nobody is called") {
			t.Errorf("%s: %s", call.Name, errorText(result))
		}
	}
	if n := questions.count(); n != 0 {
		t.Errorf("asked %d questions about a message that mentions nobody", n)
	}
}
