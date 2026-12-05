//go:build views

package views_test

import (
	"testing"
)

// The fallbacks no other file holds (ADR-038): a view whose result brings no
// structured output, one whose host takes no word for the model, and one in a
// frame its host holds to a height. Buttons, pictures, links and the full
// screen are held where each is tested.

// A client that hands a view the result's text alone gets that text, and one
// that hands it nothing is told so: the view never stays empty.
func TestAResultWithoutStructuredOutputIsShownAsItsText(t *testing.T) {
	h := openHost(t)
	text := h.mount(map[string]any{
		"input":  map[string]any{"kind": "thread", "post_id": "p1"},
		"result": map[string]any{"content": []any{map[string]any{"type": "text", "text": "Alice: the release moved to Thursday."}}},
	})
	if got := h.text(text, ".error"); got != "Alice: the release moved to Thursday." {
		t.Errorf("a result of text alone is shown as %q", got)
	}
	nothing := h.mount(map[string]any{
		"input":  map[string]any{"kind": "thread", "post_id": "p1"},
		"result": map[string]any{"content": []any{}},
	})
	if got := h.text(nothing, ".error"); got != "There is nothing to show." {
		t.Errorf("a result of nothing is shown as %q", got)
	}
}

// A host that does not say it takes a view's word for the model is sent none,
// and the press still does what it says: the model reads the post from
// Mattermost.
func TestAHostThatTakesNoWordForTheModelIsSentNone(t *testing.T) {
	h := openHost(t)
	posted := post("p9", "alice", "Alice Example", "u1", "2026-10-09T09:30:00+02:00", "The notes are ready.",
		map[string]any{"channel": "Town Square", "channel_url": "https://chat.example.com/team/channels/town-square", "team": "Team", "ai_generated": true})
	i := h.mount(showProposal(proposal("The notes are ready.", nil), map[string]any{
		"without": []string{"updateModelContext"},
		"tools":   map[string]any{"view_change": []any{answered(map[string]any{"status": "posted", "post": posted})}},
	}))
	h.press(i, "Post")
	h.untilIn(i, "d.querySelector('.posted-label') && d.querySelector('.posted-label').textContent === 'Posted'")
	var told struct{ Contexts, Messages int }
	h.in(i, "return { Contexts: f.contexts.length, Messages: f.messages.length };", &told)
	if told.Contexts != 0 || told.Messages != 0 {
		t.Errorf("a host that takes no word for the model was sent %+v", told)
	}
}

// A host that holds a view to a height gets a view that scrolls inside its
// frame, so what lies under the fold can still be reached.
func TestAViewHeldToAHeightScrollsInsideItsFrame(t *testing.T) {
	h := openHost(t)
	i := h.mount(showThread(map[string]any{"maxHeight": 120}))
	h.untilIn(i, "f.iframe.style.height === '120px' && d.documentElement.scrollHeight > d.defaultView.innerHeight")
	var reached struct {
		Scrolled float64 `json:"scrolled"`
		Last     bool    `json:"last"`
		Overflow string  `json:"overflow"`
	}
	h.in(i, "const last = [...d.querySelectorAll('.post')].pop(); last.scrollIntoView();"+
		" const box = last.getBoundingClientRect();"+
		" return {scrolled: w.scrollY, last: box.top >= 0 && box.top < w.innerHeight, overflow: w.getComputedStyle(d.documentElement).overflowY};", &reached)
	if reached.Scrolled <= 0 || !reached.Last {
		t.Errorf("held to 120 pixels, the view scrolled %v and its last post is in sight: %v", reached.Scrolled, reached.Last)
	}
	// A person scrolls it too: nothing clips what does not fit.
	if reached.Overflow != "visible" && reached.Overflow != "auto" {
		t.Errorf("held to a height, the view's overflow is %q", reached.Overflow)
	}
}
