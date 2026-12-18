package scriptedmodel

import (
	"bufio"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

// The script, as a client's messages reach it.

func said(role, content string) message {
	raw, _ := json.Marshal(content)
	return message{Role: role, Content: raw}
}

func TestTheScriptCallsTheToolTheMessageNames(t *testing.T) {
	t.Parallel()
	offered := tools("mattermost__read_post", "mattermost__show", "mcp_mm-mcp_get_me", "mcp_mm-mcp_read_channel")
	for _, c := range []struct {
		messages   []message
		name, args string
		textSays   string
	}{
		{[]message{said("user", `SCRIPT show {"kind":"thread","post_id":"p1"}`)}, "mattermost__show", `{"kind":"thread","post_id":"p1"}`, ""},
		{[]message{said("user", "SCRIPT get_me")}, "mcp_mm-mcp_get_me", "{}", ""},
		{[]message{said("user", `<context>the workspace</context> SCRIPT read_post {"post_id":"p1"} and some trailing text`)}, "mattermost__read_post", `{"post_id":"p1"}`, ""},
		{[]message{said("user", "SCRIPT show {}"), said("assistant", ""), said("tool", "shown")}, "", "", Done},
		{[]message{said("user", "SCRIPT post {}")}, "", "", "no tool offered is post"},
		{[]message{said("user", "SCRIPT channel {}")}, "", "", "no tool offered is channel"},
		{[]message{said("user", "SCRIPT read_channel {}")}, "mcp_mm-mcp_read_channel", "{}", ""},
		{[]message{said("user", "SCRIPT show {not json")}, "", "", "not JSON"},
		{[]message{said("user", "hello")}, "", "", "Say SCRIPT"},
		{nil, "", "", "nothing to answer"},
	} {
		name, args, text := answer(c.messages, offered, nil)
		if c.messages != nil && c.name == "" && c.textSays != Done {
			if _, _, untitled := answer(c.messages, nil, nil); untitled != Untitled {
				t.Errorf("%v with no tool offered answered %q", c.messages, untitled)
			}
		}
		if name != c.name || (c.name != "" && args != c.args) || !strings.Contains(text, c.textSays) {
			t.Errorf("%v answered %q %s %q; want %q %s, saying %q", c.messages, name, args, text, c.name, c.args, c.textSays)
		}
	}
}

func TestAMessageInPartsIsReadAsItsText(t *testing.T) {
	t.Parallel()
	parts, _ := json.Marshal([]map[string]string{{"type": "text", "text": "SCRIPT"}, {"type": "text", "text": "show {}"}})
	if got := text(parts); got != "SCRIPT\nshow {}" {
		t.Errorf("read %q", got)
	}
}

// Through the handler, as a client calls it: once whole, once streamed.
func TestTheModelAnswersAsTheChatCompletionsAPI(t *testing.T) {
	t.Parallel()
	model := &Model{}
	request := func(stream bool) *http.Request {
		body, _ := json.Marshal(map[string]any{
			"model": Name, "stream": stream,
			"messages": []map[string]string{{"role": "user", "content": `SCRIPT show {"post_id":"p1"}`}},
			"tools":    []map[string]any{{"type": "function", "function": map[string]string{"name": "mattermost__show"}}},
		})
		return httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(string(body)))
	}

	whole := httptest.NewRecorder()
	model.Handler().ServeHTTP(whole, request(false))
	var completion struct {
		Choices []struct {
			Message struct {
				ToolCalls []struct {
					Function struct{ Name, Arguments string } `json:"function"`
				} `json:"tool_calls"`
			} `json:"message"`
			FinishReason string `json:"finish_reason"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(whole.Body.Bytes(), &completion); err != nil || len(completion.Choices) != 1 ||
		completion.Choices[0].FinishReason != "tool_calls" || len(completion.Choices[0].Message.ToolCalls) != 1 ||
		completion.Choices[0].Message.ToolCalls[0].Function.Name != "mattermost__show" {
		t.Fatalf("answered %s (%v)", whole.Body, err)
	}

	streamed := httptest.NewRecorder()
	model.Handler().ServeHTTP(streamed, request(true))
	var events []string
	scanner := bufio.NewScanner(streamed.Body)
	for scanner.Scan() {
		if data, ok := strings.CutPrefix(scanner.Text(), "data: "); ok {
			events = append(events, data)
		}
	}
	if len(events) < 3 || events[len(events)-1] != "[DONE]" || !strings.Contains(events[0], `"mattermost__show"`) || !strings.Contains(events[1], `"tool_calls"`) {
		t.Fatalf("streamed %q", events)
	}

	requests := model.Requests()
	if len(requests) != 2 || requests[0].Answer != "mattermost__show" || len(requests[0].Tools) != 1 || !strings.Contains(requests[0].Said, "SCRIPT show") {
		t.Errorf("kept %+v", requests)
	}

	models := httptest.NewRecorder()
	model.Handler().ServeHTTP(models, httptest.NewRequest(http.MethodGet, "/models", nil))
	if !strings.Contains(models.Body.String(), Name) {
		t.Errorf("lists %s", models.Body)
	}
	bad := httptest.NewRecorder()
	model.Handler().ServeHTTP(bad, httptest.NewRequest(http.MethodPost, "/chat/completions", strings.NewReader("{")))
	if bad.Code != http.StatusBadRequest {
		t.Errorf("a broken request answered %d", bad.Code)
	}
}

func TestTheScriptsEdgesAnswerInWords(t *testing.T) {
	t.Parallel()
	if _, _, text := answer([]message{said("user", "SCRIPT ")}, tools("mattermost__show"), nil); !strings.Contains(text, "names no tool") {
		t.Errorf("SCRIPT and nothing: %q", text)
	}
	if _, _, text := answer([]message{said("assistant", "hello")}, tools("mattermost__show"), nil); !strings.Contains(text, "Say SCRIPT") {
		t.Errorf("nothing the person said: %q", text)
	}
	if got := text(json.RawMessage(`42`)); got != "42" {
		t.Errorf("a content that is neither text nor parts: %q", got)
	}
	for name, want := range map[string]string{"show": "show", "mattermost__read_post": "read_post", "mcp_mm-mcp_get_me": "get_me", "mcp_alone": "mcp_alone", "mattermost-show": "show", "mattermost-read_post": "read_post", "other-show": "other-show"} {
		if got := Bare(name); got != want {
			t.Errorf("Bare(%q) = %q; want %q", name, got, want)
		}
	}
}

// A text answer streams as one delta and a finish.
func TestATextAnswerStreams(t *testing.T) {
	t.Parallel()
	body, _ := json.Marshal(map[string]any{"stream": true, "messages": []map[string]string{{"role": "user", "content": "hello"}}})
	streamed := httptest.NewRecorder()
	(&Model{}).Handler().ServeHTTP(streamed, httptest.NewRequest(http.MethodPost, "/chat/completions", strings.NewReader(string(body))))
	if !strings.Contains(streamed.Body.String(), Untitled) || !strings.Contains(streamed.Body.String(), `"stop"`) || !strings.HasSuffix(strings.TrimSpace(streamed.Body.String()), "[DONE]") {
		t.Errorf("streamed %s", streamed.Body)
	}
}

func tools(names ...string) []offeredTool {
	out := make([]offeredTool, len(names))
	for i, name := range names {
		out[i] = offeredTool{Name: name}
	}
	return out
}

// A tool a client offers only inside a group is reached by opening the group
// first, and called once the group's result is in.
func TestAToolInAGroupIsReachedByOpeningTheGroup(t *testing.T) {
	t.Parallel()
	grouped := append(tools("mcp_mm-mcp_read_post"), offeredTool{
		Name:        "activate_fallback_mcp_mm-mcp_save_post_1",
		Description: "Call this tool when you need access to a new category of tools. Contains the tools: mcp_mm-mcp_save_post, mcp_mm-mcp_show, mcp_mm-mcp_typing.",
	})
	asked := []message{said("user", `SCRIPT show {"kind":"unreads"}`)}
	if name, args, _ := answer(asked, grouped, nil); name != "activate_fallback_mcp_mm-mcp_save_post_1" || args != "{}" {
		t.Fatalf("the model opened %q %s", name, args)
	}
	opened := append(grouped, offeredTool{Name: "mcp_mm-mcp_show"})
	afterGroup := append(asked, said("assistant", ""), said("tool", "the tools are open"))
	if name, args, _ := answer(afterGroup, opened, []string{"activate_fallback_mcp_mm-mcp_save_post_1"}); name != "mcp_mm-mcp_show" || args != `{"kind":"unreads"}` {
		t.Errorf("after the group, the model called %q %s", name, args)
	}
	// A group opened already is not opened again.
	if _, _, text := answer(afterGroup, grouped, []string{"activate_fallback_mcp_mm-mcp_save_post_1"}); !strings.Contains(text, "no tool offered is show") {
		t.Errorf("a group that did not offer the tool: %q", text)
	}
	if holds("no list here", "show") || !holds("Contains the tools: mcp_mm-mcp_show.", "show") {
		t.Error("reading a group's description")
	}

	// Through the handler, the group's result is answered with the call.
	model := &Model{}
	post := func(messages []map[string]string, offered []map[string]any) string {
		body, _ := json.Marshal(map[string]any{"messages": messages, "tools": offered})
		recorder := httptest.NewRecorder()
		model.Handler().ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(string(body))))
		return recorder.Body.String()
	}
	group := map[string]any{"type": "function", "function": map[string]string{"name": "activate_group_1", "description": "Contains the tools: mcp_mm-mcp_show"}}
	first := post([]map[string]string{{"role": "user", "content": "SCRIPT show {}"}}, []map[string]any{group})
	second := post([]map[string]string{{"role": "user", "content": "SCRIPT show {}"}, {"role": "tool", "content": "open"}},
		[]map[string]any{group, {"type": "function", "function": map[string]string{"name": "mcp_mm-mcp_show"}}})
	third := post([]map[string]string{{"role": "user", "content": "SCRIPT show {}"}, {"role": "tool", "content": "shown"}}, nil)
	if !strings.Contains(first, "activate_group_1") || !strings.Contains(second, "mcp_mm-mcp_show") || !strings.Contains(third, Done) {
		t.Errorf("answered %s, then %s, then %s", first, second, third)
	}
}

// A tool a client defers is reached by searching for it by its name, and
// called once the client offers it, as VS Code's agent host has it at 1.151:
// its own reminders come after the person's message, in the person's name.
func TestAToolTheClientDefersIsReachedBySearchingForIt(t *testing.T) {
	t.Parallel()
	deferring := tools("view", "grep", searchTool)
	reminder := said("user", "<system_reminder>\nThere are additional deferred tools available to you.\ntool_ids:\n- \"show\"\n</system_reminder>")
	asked := []message{
		said("assistant", "You are an AI assistant."),
		said("user", "<system_reminder>\nYou are not in a sandbox.\n</system_reminder>"),
		said("user", "<current_datetime>2026-12-18T23:46:27+01:00</current_datetime>\n\n"+`SCRIPT show {"kind":"thread"}`),
		reminder,
	}
	if name, args, _ := answer(asked, deferring, nil); name != searchTool || args != `{"query":"show"}` {
		t.Fatalf("the model called %q %s; want the search for show", name, args)
	}
	loaded := slices.Concat(deferring, tools("mattermost-show", "mattermost-diagnose"))
	afterSearch := slices.Concat(asked, []message{said("assistant", ""), said("tool", "Loaded 2 matching tool(s) for the next step"), reminder})
	searched := []string{searchTool + " show"}
	if name, args, _ := answer(afterSearch, loaded, searched); name != "mattermost-show" || args != `{"kind":"thread"}` {
		t.Errorf("after the search, the model called %q %s", name, args)
	}
	// A search run already is not run again.
	if _, _, text := answer(afterSearch, deferring, searched); !strings.Contains(text, "no tool offered is show") {
		t.Errorf("a search that did not offer the tool: %q", text)
	}
	if stepOf(searchTool, `{"query":"show"}`) != searched[0] || stepOf("mattermost-show", "{}") != "mattermost-show" {
		t.Error("a step is kept by its tool, and a search with what it looked for")
	}

	// While the client has not connected mm-mcp, its reminder names a tool
	// that does: the model finds that by its name and calls it, once, then
	// searches for the tool and calls it.
	route := "mcp_route_mattermost_51624bad819bb349"
	unconnected := said("user", "<system_reminder>\nThere are additional deferred tools available to you.\ntool_ids:\n- \"show\"\nother_tool_ids:\n- \""+route+"\"\n- \"readPage\"\n</system_reminder>")
	steps := []message{asked[0], asked[1], asked[2], unconnected}
	var reached []string
	for _, want := range []struct {
		offered    []offeredTool
		name, args string
	}{
		{deferring, searchTool, `{"query":"` + route + `"}`},
		{slices.Concat(deferring, []offeredTool{{Name: route, Description: `Route to the MCP server named "mattermost". This server is not currently available to the model.`}}), route, "{}"},
		{slices.Concat(deferring, tools(route)), searchTool, `{"query":"show"}`},
		{slices.Concat(deferring, tools(route, "mattermost-show")), "mattermost-show", `{"kind":"thread"}`},
	} {
		name, args, text := answer(steps, want.offered, reached)
		if name != want.name || args != want.args {
			t.Fatalf("after %v, the model answered %q %s %q; want %q %s", reached, name, args, text, want.name, want.args)
		}
		reached = append(reached, stepOf(name, args))
		steps = slices.Concat(steps, []message{said("assistant", ""), said("tool", "done"), unconnected})
	}
	// A routing tool that did not come back from its search is not looked for
	// again: the model goes on to the tool.
	if name, args, _ := answer(steps, deferring, []string{searchTool + " " + route}); name != searchTool || args != `{"query":"show"}` {
		t.Errorf("with the routing tool not found, the model called %q %s", name, args)
	}
	// The tool's result is answered with Done, and the next turn's script is
	// the next message's, not the one before it.
	called := slices.Concat(afterSearch, []message{said("assistant", ""), said("tool", "shown")})
	if _, _, text := answer(called, loaded, nil); text != Done {
		t.Errorf("the tool's result answered %q", text)
	}
	next := slices.Concat(called, []message{said("assistant", Done), said("user", "hello"), reminder})
	if got := lastSaid(next); strings.Contains(got, scriptPrefix) {
		t.Errorf("the next turn's message read as the turn before's: %q", got)
	}
	if _, _, text := answer(next, loaded, nil); !strings.Contains(text, "Say SCRIPT") {
		t.Errorf("a turn with no script answered %q", text)
	}

	// Through the handler, the search's result is answered with the call.
	model := &Model{}
	post := func(messages []map[string]string, offered ...string) string {
		listed := make([]map[string]any, len(offered))
		for i, name := range offered {
			listed[i] = map[string]any{"type": "function", "function": map[string]string{"name": name}}
		}
		body, _ := json.Marshal(map[string]any{"messages": messages, "tools": listed})
		recorder := httptest.NewRecorder()
		model.Handler().ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(string(body))))
		return recorder.Body.String()
	}
	script := map[string]string{"role": "user", "content": "SCRIPT show {}"}
	tail := map[string]string{"role": "user", "content": "<system_reminder>deferred tools</system_reminder>"}
	first := post([]map[string]string{script, tail}, searchTool)
	second := post([]map[string]string{script, tail, {"role": "tool", "content": "loaded"}, tail}, searchTool, "mattermost-show")
	third := post([]map[string]string{script, tail, {"role": "tool", "content": "shown"}}, searchTool, "mattermost-show")
	if !strings.Contains(first, `"`+searchTool+`"`) || !strings.Contains(second, `"mattermost-show"`) || !strings.Contains(third, Done) {
		t.Errorf("answered %s, then %s, then %s", first, second, third)
	}
	if requests := model.Requests(); len(requests) != 3 || !strings.Contains(requests[1].Said, "SCRIPT show") {
		t.Errorf("kept %+v; want the person's script as what was said", requests)
	}
}
