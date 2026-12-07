package desktop

import (
	"encoding/json"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type closeKind string

const (
	closeTitleBar   closeKind = "titleBar"
	closeCompositor closeKind = "compositor"
	closeDependent  closeKind = "dependent"
	closeAppQuit    closeKind = "appQuit"
	closeSystemQuit closeKind = "systemQuit"
)

type closeRequest struct {
	ID   uint64    `json:"id"`
	Kind closeKind `json:"kind"`
}

type closeAnswer struct {
	ID     uint64 `json:"id"`
	Kind   string `json:"kind"`
	Reason string `json:"reason,omitempty"`
}

type closeVote struct {
	closeRequest
	window application.Window
	round  *quitRound
	stop   func() bool
}

type quitRound struct {
	kind        closeKind
	source      *roleWindow
	sourceKind  closeKind
	asked       map[*roleWindow]bool
	stop        func() bool
	dispatching bool
	agreed      bool
	refused     bool
	reason      string
	system      func(allow bool, reason string) // Runs with d.mu held.
}

func (d *Desktop) afterCloseTimeout(run func()) func() bool {
	timeout := d.options.QuitTimeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	if d.closeTimer != nil {
		return d.closeTimer(timeout, run)
	}
	return time.AfterFunc(timeout, run).Stop
}

// closeWindow returns true only when the current native close can proceed.
// Programmatic closes go through the same gate, then replay an approved close.
func (d *Desktop) closeWindow(entry *roleWindow, window application.Window, kind closeKind, native bool) bool {
	d.mu.Lock()
	if entry.window != window {
		defer d.mu.Unlock()
		candidate := entry.creating[window]
		if candidate == nil || !native {
			return false
		}
		if entry.role.MayRefuseClose || entry.role.CloseToTray || d.quitRound != nil || d.quitCommitted {
			candidate.closePending = kind
			return false
		}
		return true
	}
	if entry.lifetime.closeApproved || d.quitCommitted && d.quitRound == nil {
		d.mu.Unlock()
		return native
	}
	if entry.lifetime.closed || d.quitRound != nil || d.closeVotes[entry] != nil {
		d.mu.Unlock()
		return false
	}
	toTray := entry.role.CloseToTray && kind != closeDependent
	if toTray {
		d.mu.Unlock()
		hosted := d.trayHosted != nil && d.trayHosted()
		d.mu.Lock()
		if entry.lifetime.closed || entry.lifetime.closeApproved || d.quitRound != nil || d.quitCommitted || d.closeVotes[entry] != nil {
			d.mu.Unlock()
			return false
		}
		if hosted {
			d.mu.Unlock()
			window.Hide()
			return false
		}
		d.startQuitLocked(closeAppQuit, entry, kind)
		d.mu.Unlock()
		d.advanceQuit()
		return false
	}
	if entry.role.MayRefuseClose {
		vote := d.newCloseVote(entry, kind, nil)
		vote.stop = d.afterCloseTimeout(func() {
			d.finishCloseVote(entry, vote, false, "window did not answer before the close timeout")
		})
		d.mu.Unlock()
		d.sendCloseVote(entry, vote)
		return false
	}
	entry.lifetime.closeApproved = true
	d.mu.Unlock()
	if !native {
		window.Close()
	}
	return native
}

// newCloseVote and removeCloseVote run with d.mu held.
func (d *Desktop) newCloseVote(entry *roleWindow, kind closeKind, round *quitRound) *closeVote {
	d.closeID++
	vote := &closeVote{closeRequest: closeRequest{ID: d.closeID, Kind: kind}, window: entry.window, round: round}
	if d.closeVotes == nil {
		d.closeVotes = make(map[*roleWindow]*closeVote)
	}
	d.closeVotes[entry] = vote
	return vote
}

func (d *Desktop) removeCloseVote(entry *roleWindow, vote *closeVote) {
	delete(d.closeVotes, entry)
	if vote.stop != nil {
		vote.stop()
	}
}

func (d *Desktop) sendCloseVote(entry *roleWindow, vote *closeVote) {
	d.mu.Lock()
	current := d.closeVotes[entry] == vote
	d.mu.Unlock()
	if current {
		payload, _ := json.Marshal(vote.closeRequest)
		vote.window.ExecJS(`window.dispatchEvent(new CustomEvent("frostui:close-request",{detail:` + string(payload) + `}))`)
	}
}

func (d *Desktop) answerClose(window application.Window, answer closeAnswer) {
	name := window.Name()
	d.mu.Lock()
	entry := d.opened[name]
	vote := d.closeVotes[entry]
	d.mu.Unlock()
	if vote != nil && vote.window == window && vote.ID == answer.ID {
		d.finishCloseVote(entry, vote, answer.Kind == "allow", answer.Reason)
	}
}

func (d *Desktop) finishCloseVote(entry *roleWindow, vote *closeVote, allow bool, reason string) {
	d.mu.Lock()
	if d.closeVotes[entry] != vote {
		d.mu.Unlock()
		return
	}
	d.removeCloseVote(entry, vote)
	if vote.round != nil {
		if allow {
			vote.round.asked[entry] = true
		} else if vote.round.dispatching {
			if !vote.round.refused {
				vote.round.refused, vote.round.reason = true, reason
			}
		} else {
			d.finishQuitLocked(vote.round, false, reason)
		}
	} else if allow {
		entry.lifetime.closeApproved = true
	}
	d.mu.Unlock()
	if !allow {
		d.logCloseRefusal(entry.role.Name, reason)
	} else if vote.round != nil {
		d.advanceQuit()
	} else {
		vote.window.Close()
	}
}

func (d *Desktop) logCloseRefusal(role, reason string) {
	if d.app != nil {
		d.app.Logger.Warn("desktop close refused", "role", role, "reason", reason)
	}
}

func (d *Desktop) shouldQuit() bool {
	d.mu.Lock()
	if d.quitCommitted {
		ready := d.quitRound == nil
		d.mu.Unlock()
		return ready
	}
	started := d.startQuitLocked(closeAppQuit, nil, "")
	d.mu.Unlock()
	if started {
		// Wails calls ShouldQuit on the UI thread; do not reenter App.Quit.
		go d.advanceQuit()
	}
	return false
}

func (d *Desktop) startQuitLocked(kind closeKind, source *roleWindow, sourceKind closeKind) bool {
	if d.quitRound != nil || d.quitCommitted || d.lifetime.Err() != nil {
		return false
	}
	for entry, vote := range d.closeVotes {
		d.removeCloseVote(entry, vote)
	}
	round := &quitRound{kind: kind, source: source, sourceKind: sourceKind, asked: make(map[*roleWindow]bool)}
	d.quitRound = round
	round.stop = d.afterCloseTimeout(func() {
		d.mu.Lock()
		if d.quitRound != round || round.agreed {
			d.mu.Unlock()
			return
		}
		const reason = "window did not answer before the quit timeout"
		d.finishQuitLocked(round, false, reason)
		d.mu.Unlock()
		d.logCloseRefusal("", reason)
	})
	return true
}

func (d *Desktop) cancelQuitLocked(round *quitRound) {
	round.stop()
	d.quitRound = nil
	for entry, vote := range d.closeVotes {
		if vote.round == round {
			d.removeCloseVote(entry, vote)
		}
	}
}

func (d *Desktop) finishQuitLocked(round *quitRound, allow bool, reason string) {
	d.quitCommitted = allow
	if allow && round.system != nil {
		round.stop()
		round.agreed = true
		round.system(true, "")
		return
	}
	d.cancelQuitLocked(round)
	if round.system != nil {
		round.system(allow, reason)
	}
}

func (d *Desktop) advanceQuit() {
	d.mu.Lock()
	round := d.quitRound
	if round == nil || round.dispatching || round.agreed {
		d.mu.Unlock()
		return
	}
	if round.refused {
		d.finishQuitLocked(round, false, round.reason)
		d.mu.Unlock()
		return
	}
	ready := true
	votes := make(map[*roleWindow]*closeVote)
	for _, entry := range d.opened {
		if entry.window == nil {
			ready = false
		} else if entry.role.MayRefuseClose && !entry.lifetime.closed && !entry.lifetime.closeApproved {
			agreed, asked := round.asked[entry]
			ready = ready && agreed
			if !asked {
				kind := round.kind
				if entry == round.source {
					kind = round.sourceKind
				}
				round.asked[entry] = false
				votes[entry] = d.newCloseVote(entry, kind, round)
			}
		}
	}
	if ready {
		d.finishQuitLocked(round, true, "")
	}
	round.dispatching = len(votes) != 0
	d.mu.Unlock()
	for entry, vote := range votes {
		d.sendCloseVote(entry, vote)
	}
	if ready && round.system == nil {
		d.quit()
	} else if len(votes) != 0 {
		// Record answers immediately, but finish sending this batch before
		// committing a decision, even if a page refused during dispatch.
		d.mu.Lock()
		round.dispatching = false
		d.mu.Unlock()
		d.advanceQuit()
	}
}
