package app

import (
	"encoding/base64"
	"github.com/algorandfoundation/nodekit/internal/algod"
	"github.com/algorandfoundation/nodekit/internal/algod/participation"
	"strings"

	"github.com/algorandfoundation/nodekit/api"
	tea "github.com/charmbracelet/bubbletea"
)

func EmitCreateShortLink(offline bool, part *api.ParticipationKey, state *algod.StateModel) tea.Cmd {
	if part == nil || state == nil {
		return nil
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
		return func() tea.Msg {
			res, err := participation.GetOfflineShortLink(httpPkg, body)
			if err != nil {
				return err
			}
			return res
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
	return func() tea.Msg {
		res, err := participation.GetOnlineShortLink(httpPkg, body)
		if err != nil {
			return err
		}
		return res
	}
}
