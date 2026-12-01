package app

import (
	"encoding/base64"
	"github.com/algorandfoundation/nodekit/internal/algod"
	"github.com/algorandfoundation/nodekit/internal/algod/participation"
	"strings"
	"sync/atomic"

	"github.com/algorandfoundation/nodekit/api"
	tea "github.com/charmbracelet/bubbletea"
)

// ShortLinkMsg is the answer to one EmitCreateShortLink request: the link,
// or the error that stopped it. The user can move on while the request is
// in flight, so it says which request, key and action it answers, and the
// overlay drops it when nothing is waiting for it any more.
type ShortLinkMsg struct {
	Request uint64
	KeyID   string
	Offline bool
	Link    participation.ShortLinkResponse
	Err     error
}

// lastShortLinkRequest numbers the short link requests, so a newer request
// can tell the overlay to ignore the answer to an older one.
var lastShortLinkRequest atomic.Uint64

// EmitCreateShortLink returns the number of a new short link request for
// part, and the command that sends it and answers with a ShortLinkMsg. It
// returns 0 and no command when there is nothing to ask for.
func EmitCreateShortLink(offline bool, part *api.ParticipationKey, state *algod.StateModel) (uint64, tea.Cmd) {
	if part == nil || state == nil {
		return 0, nil
	}
	request := lastShortLinkRequest.Add(1)
	keyID := part.Id
	answer := func(link participation.ShortLinkResponse, err error) tea.Msg {
		return ShortLinkMsg{Request: request, KeyID: keyID, Offline: offline, Link: link, Err: err}
	}

	var loraNetwork = strings.Replace(strings.Replace(state.Status.Network, "-v1.0", "", 1), "-v1", "", 1)
	if loraNetwork == "dockernet" || loraNetwork == "tuinet" {
		loraNetwork = "localnet"
	}

	// Build the request bodies here, but send them from the returned command:
	// bubbletea runs commands off the update loop, so a slow short link
	// service doesn't freeze the UI.
	httpPkg := state.HttpPkg
	if offline {
		body := participation.OfflineShortLinkBody{
			Account: part.Address,
			Network: loraNetwork,
		}
		return request, func() tea.Msg {
			return answer(participation.GetOfflineShortLink(httpPkg, body))
		}
	}

	body := participation.OnlineShortLinkBody{
		Account:          part.Address,
		VoteKeyB64:       base64.RawURLEncoding.EncodeToString(part.Key.VoteParticipationKey),
		SelectionKeyB64:  base64.RawURLEncoding.EncodeToString(part.Key.SelectionParticipationKey),
		StateProofKeyB64: base64.RawURLEncoding.EncodeToString(*part.Key.StateProofKey),
		VoteFirstValid:   part.Key.VoteFirstValid,
		VoteLastValid:    part.Key.VoteLastValid,
		KeyDilution:      part.Key.VoteKeyDilution,
		Network:          loraNetwork,
	}
	return request, func() tea.Msg {
		return answer(participation.GetOnlineShortLink(httpPkg, body))
	}
}
