package overlay

import (
	"errors"
	"testing"

	"github.com/algorandfoundation/nodekit/internal/algod/participation"
	"github.com/algorandfoundation/nodekit/internal/test/mock"
	"github.com/algorandfoundation/nodekit/ui/app"
	"github.com/algorandfoundation/nodekit/ui/internal/test"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// waitingOverlay is an overlay open on key 0's info modal, waiting on short
// link request 7 for registering the key online.
func waitingOverlay() ViewModel {
	m := New(lipgloss.NewStyle().Width(80).Height(80).Render(""), true, test.GetState(nil))
	m.SetKey(&mock.Keys[0])
	m.Open = true
	m.SetType(app.InfoModal)
	m.infoModal.PendingLink = 7
	return m
}

// answer is the answer to request 7.
func answer() app.ShortLinkMsg {
	return app.ShortLinkMsg{
		Request: 7,
		KeyID:   mock.Keys[0].Id,
		Link:    participation.ShortLinkResponse{Id: "ABCD1234"},
	}
}

func Test_ShortLinkAnswerShown(t *testing.T) {
	m, cmd := waitingOverlay().HandleMessage(answer())
	if m.transactionModal.Link == nil || m.transactionModal.Link.Id != "ABCD1234" {
		t.Fatalf("want the link on the transaction modal, got %v", m.transactionModal.Link)
	}
	if !m.Open || m.Type != app.TransactionModal {
		t.Errorf("want the transaction modal showing, got open=%v type=%s", m.Open, m.Type)
	}
	if m.transactionModal.ATxn == nil || m.transactionModal.ATxn.Sender != mock.Keys[0].Address {
		t.Error("want the transaction modal's state updated for the key")
	}
	if m.infoModal.PendingLink != 0 {
		t.Error("the answered request should no longer be pending")
	}
	// The switch happens in this update. A show-modal command would land
	// later, and could reopen the overlay after the user closed it.
	if cmd != nil {
		t.Errorf("want no follow-up command, got %v", cmd())
	}
	m, _ = m.HandleMessage(app.OverlayEventClose)
	if m.Open {
		t.Error("the overlay should stay closed after the answer")
	}
}

func Test_ShortLinkErrorShown(t *testing.T) {
	msg := answer()
	msg.Err = errors.New("short link service answered 500")
	m, cmd := waitingOverlay().HandleMessage(msg)
	if m.exceptionModal.Message != msg.Err.Error() {
		t.Errorf("want the error on the exception modal, got %q", m.exceptionModal.Message)
	}
	if !m.Open || m.Type != app.ExceptionModal {
		t.Errorf("want the exception modal showing, got open=%v type=%s", m.Open, m.Type)
	}
	if cmd != nil {
		t.Errorf("want no follow-up command, got %v", cmd())
	}
	m, _ = m.HandleMessage(app.OverlayEventClose)
	if m.Open {
		t.Error("the overlay should stay closed after the error")
	}
}

func Test_ShortLinkStaleAnswersDropped(t *testing.T) {
	cases := map[string]func(m *ViewModel, msg *app.ShortLinkMsg){
		"overlay closed": func(m *ViewModel, _ *app.ShortLinkMsg) {
			*m, _ = m.HandleMessage(app.OverlayEventClose)
		},
		"closed and reopened on the same key": func(m *ViewModel, _ *app.ShortLinkMsg) {
			*m, _ = m.HandleMessage(app.OverlayEventClose)
			*m, _ = m.HandleMessage(app.KeySelectedEvent{Key: &mock.Keys[0]})
		},
		"another key selected": func(m *ViewModel, _ *app.ShortLinkMsg) {
			*m, _ = m.HandleMessage(app.KeySelectedEvent{Key: &mock.Keys[1]})
		},
		"answer for another key": func(_ *ViewModel, msg *app.ShortLinkMsg) {
			msg.KeyID = mock.Keys[1].Id
		},
		"answer for the other action": func(_ *ViewModel, msg *app.ShortLinkMsg) {
			msg.Offline = true
		},
		"newer request sent": func(m *ViewModel, _ *app.ShortLinkMsg) {
			m.infoModal.PendingLink = 8
		},
		"another modal showing": func(m *ViewModel, _ *app.ShortLinkMsg) {
			m.SetType(app.ConfirmModal)
		},
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			for _, failed := range []bool{false, true} {
				m, msg := waitingOverlay(), answer()
				if failed {
					msg.Err = errors.New("timeout")
				}
				change(&m, &msg)
				before := m.Type
				m, cmd := m.HandleMessage(msg)
				if cmd != nil || m.transactionModal.Link != nil || m.exceptionModal.Message != "" || m.Type != before {
					t.Errorf("failed=%v: want the answer dropped, got cmd=%v link=%v error=%q type=%s",
						failed, cmd != nil, m.transactionModal.Link, m.exceptionModal.Message, m.Type)
				}
			}
		})
	}
}

func Test_InfoModalTracksNewestRequest(t *testing.T) {
	m := waitingOverlay()
	m.infoModal.PendingLink = 0
	press := func() uint64 {
		m.infoModal, _ = m.infoModal.HandleMessage(keyPress("r"))
		return m.infoModal.PendingLink
	}
	first := press()
	second := press()
	if first == 0 || second <= first {
		t.Errorf("want each press to wait on a newer request, got %d then %d", first, second)
	}
}

func keyPress(key string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)}
}
