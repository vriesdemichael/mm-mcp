package login

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// A DevTools command, which the view page's browser tests send through the
// window, goes to the window's page. A stand-in answers for the browser's
// DevTools socket: it has one page, and refuses the method it is told to.

type fakeDevTools struct {
	refuse   string
	mu       sync.Mutex
	received []map[string]any
}

// window is a Chromium window whose DevTools socket is the stand-in's.
func (f *fakeDevTools) window(t *testing.T) *chromiumWindow {
	t.Helper()
	upgrader := websocket.Upgrader{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		for {
			var command map[string]any
			if err := conn.ReadJSON(&command); err != nil {
				return
			}
			f.mu.Lock()
			f.received = append(f.received, command)
			f.mu.Unlock()
			reply := map[string]any{"id": command["id"]}
			switch method := command["method"]; {
			case method == f.refuse:
				reply["error"] = map[string]any{"message": "refused"}
			case method == "Target.getTargets":
				reply["result"] = map[string]any{"targetInfos": []any{map[string]any{"targetId": "t1", "type": "page"}}}
			case method == "Target.attachToTarget":
				reply["result"] = map[string]any{"sessionId": "s1"}
			default:
				reply["result"] = map[string]any{}
			}
			if err := conn.WriteJSON(reply); err != nil {
				return
			}
		}
	}))
	t.Cleanup(server.Close)
	conn, response, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http"), nil)
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	t.Cleanup(func() { _ = conn.Close() })
	w := &chromiumWindow{browser: Browser{Name: "Chromium"}, conn: conn, patience: time.Second, waiting: map[int]chan cdpReply{}, closed: make(chan struct{}), exited: make(chan struct{})}
	go w.read()
	return w
}

func TestACommandGoesToTheWindowsPage(t *testing.T) {
	t.Parallel()
	devTools := &fakeDevTools{}
	if err := devTools.window(t).Command(t.Context(), "Security.setIgnoreCertificateErrors", map[string]any{"ignore": true}); err != nil {
		t.Fatal(err)
	}
	devTools.mu.Lock()
	defer devTools.mu.Unlock()
	last := devTools.received[len(devTools.received)-1]
	params, _ := last["params"].(map[string]any)
	if last["method"] != "Security.setIgnoreCertificateErrors" || last["sessionId"] != "s1" || params["ignore"] != true {
		t.Errorf("the browser was sent %v", last)
	}
}

func TestACommandTheBrowserRefusesSaysSo(t *testing.T) {
	t.Parallel()
	for _, refused := range []string{"Target.getTargets", "Security.setIgnoreCertificateErrors"} {
		devTools := &fakeDevTools{refuse: refused}
		err := devTools.window(t).Command(t.Context(), "Security.setIgnoreCertificateErrors", map[string]any{"ignore": true})
		if err == nil || !strings.Contains(err.Error(), refused) {
			t.Errorf("with %s refused, the command answered %v", refused, err)
		}
	}
}
