package app

import (
	"bytes"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/algorandfoundation/nodekit/api"
	"github.com/algorandfoundation/nodekit/internal/algod"
	"github.com/algorandfoundation/nodekit/internal/test/mock"
)

// recordingShortner records the URLs it is asked to POST to and answers
// each one with a fixed short link id.
type recordingShortner struct {
	api.HttpPkgInterface
	urls []string
}

func (r *recordingShortner) Post(url string, bodyType string, body io.Reader) (*http.Response, error) {
	r.urls = append(r.urls, url)
	return &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(bytes.NewReader([]byte(`{"id":"ABCD1234"}`))),
	}, nil
}

func Test_EmitCreateShortLink(t *testing.T) {
	for _, offline := range []bool{false, true} {
		shortner := new(recordingShortner)
		state := &algod.StateModel{HttpPkg: shortner, Status: algod.Status{Network: "testnet-v1.0"}}
		key := mock.Keys[0]

		request, cmd := EmitCreateShortLink(offline, &key, state)
		if cmd == nil || request == 0 {
			t.Fatalf("offline=%v: want a numbered request and a command, got %d and command=%v", offline, request, cmd != nil)
		}
		// The request must wait for the command: sending it here would block
		// the UI's update loop.
		if len(shortner.urls) != 0 {
			t.Fatalf("offline=%v: request sent before the command ran: %v", offline, shortner.urls)
		}

		msg, ok := cmd().(ShortLinkMsg)
		if !ok {
			t.Fatalf("offline=%v: want a ShortLinkMsg, got %T", offline, msg)
		}
		want := ShortLinkMsg{Request: request, KeyID: key.Id, Offline: offline}
		want.Link.Id = "ABCD1234"
		if msg != want {
			t.Errorf("offline=%v: got %+v, want %+v", offline, msg, want)
		}
		if len(shortner.urls) != 1 || !strings.HasPrefix(shortner.urls[0], "https://b.nodekit.run/") {
			t.Errorf("offline=%v: want one https request to b.nodekit.run, got %v", offline, shortner.urls)
		}

		if next, _ := EmitCreateShortLink(offline, &key, state); next <= request {
			t.Errorf("offline=%v: a newer request got number %d, not above %d", offline, next, request)
		}
	}

	if request, cmd := EmitCreateShortLink(false, nil, &algod.StateModel{}); request != 0 || cmd != nil {
		t.Errorf("without a key: want 0 and no command, got %d and command=%v", request, cmd != nil)
	}
}
