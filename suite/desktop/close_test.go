package desktop

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

func closeRequestAt(t *testing.T, w *fakeWindow, index int, kind closeKind) closeRequest {
	t.Helper()
	if len(w.scripts) <= index {
		t.Fatalf("no %s close request at index %d; scripts=%v", kind, index, w.scripts)
	}
	_, data, ok := strings.Cut(w.scripts[index], `new CustomEvent("frostui:close-request",{detail:`)
	var request closeRequest
	if !ok || json.Unmarshal([]byte(strings.TrimSuffix(data, `}))`)), &request) != nil ||
		request.ID == 0 || request.Kind != kind {
		t.Fatalf("wrong %s request: %s", kind, w.scripts[index])
	}
	return request
}

func closeCaller(t *testing.T, w *fakeWindow) context.Context {
	t.Helper()
	return context.WithValue(t.Context(), application.WindowKey, w)
}

func submitCloseAnswer(t *testing.T, d *Desktop, w *fakeWindow, id uint64, kind string) {
	t.Helper()
	if err := newPageDesktop(d).AnswerClose(closeCaller(t, w), closeAnswer{ID: id, Kind: kind}); err != nil {
		t.Fatal(err)
	}
}

func quitFixture(t *testing.T) (*Desktop, *fakeWindow, *fakeWindow) {
	t.Helper()
	d := fixtureDesktop(t, Options{Roles: []Role{{Name: "editor", Many: true, MayRefuseClose: true}}})
	first, second := openFixture(t, d, "editor", "one", nil), openFixture(t, d, "editor", "two", nil)
	d.quit = func() {
		if !d.wailsConfiguration().ShouldQuit() {
			t.Error("Wails did not allow the agreed quit")
			return
		}
		first.Close()
		second.Close()
	}
	return d, first, second
}

func beginQuit(t *testing.T, d *Desktop) {
	t.Helper()
	hook := d.wailsConfiguration().ShouldQuit
	if hook == nil || hook() {
		t.Fatal("Wails quit bypassed close negotiation")
	}
	synctest.Wait()
}

func TestQuitClosesNoneUntilAllAgree(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d, first, second := quitFixture(t)
		beginQuit(t, d)
		a, b := closeRequestAt(t, first, 0, closeAppQuit), closeRequestAt(t, second, 0, closeAppQuit)
		submitCloseAnswer(t, d, second, a.ID, "allow")
		submitCloseAnswer(t, d, first, a.ID, "allow")
		second.Close() // Another attempt cannot close a window mid-quit.
		if first.closes != 0 || second.closes != 0 {
			t.Fatal("quit closed a window before all agreed")
		}
		submitCloseAnswer(t, d, second, b.ID, "allow")
		if first.closes != 1 || second.closes != 1 {
			t.Fatal("all windows agreed but the app did not quit")
		}
	})
}

func TestRefusalAfterAnotherAgreedClosesNone(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d, first, second := quitFixture(t)
		beginQuit(t, d)
		a, b := closeRequestAt(t, first, 0, closeAppQuit), closeRequestAt(t, second, 0, closeAppQuit)
		submitCloseAnswer(t, d, first, a.ID, "allow")
		submitCloseAnswer(t, d, second, b.ID, "refuse")
		if first.closes != 0 || second.closes != 0 {
			t.Fatal("refusal left a partially closed app")
		}
		beginQuit(t, d)
		closeRequestAt(t, first, 1, closeAppQuit)
	})
}

func TestQuitAsksAllEvenWhenTheFirstAnswerRefuses(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d, first, second := quitFixture(t)
		for _, w := range []*fakeWindow{first, second} {
			w.onScript = func() {
				submitCloseAnswer(t, d, w, closeRequestAt(t, w, 0, closeAppQuit).ID, "refuse")
			}
		}
		beginQuit(t, d)
		if len(first.scripts) != 1 || len(second.scripts) != 1 || first.closes != 0 || second.closes != 0 {
			t.Fatal("an immediate refusal skipped a participant or closed a window")
		}
	})
}

func TestQuitWaitsForWindowBeingCreated(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d, first, second := quitFixture(t)
		beginQuit(t, d)
		submitCloseAnswer(t, d, first, closeRequestAt(t, first, 0, closeAppQuit).ID, "allow")
		secondID := closeRequestAt(t, second, 0, closeAppQuit).ID
		var third *fakeWindow
		quits := 0
		d.quit = func() {
			quits++
			first.Close()
			second.Close()
			third.Close()
		}
		restore := afterFixtureCreation(d, func(w *fakeWindow) {
			third = w
			submitCloseAnswer(t, d, second, secondID, "allow")
			if quits != 0 || first.closes != 0 || second.closes != 0 || third.closes != 0 {
				t.Fatal("quit closed a window while the third window was still being created")
			}
		})
		defer restore()
		openFixture(t, d, "editor", "three", nil)
		if len(third.scripts) == 0 {
			t.Fatal("newly created window was not asked to join the pending quit")
		}
		request := closeRequestAt(t, third, 0, closeAppQuit)
		if quits != 0 || first.closes != 0 || second.closes != 0 || third.closes != 0 {
			t.Fatal("quit closed a window before the third window agreed")
		}
		submitCloseAnswer(t, d, third, request.ID, "allow")
		if quits != 1 || first.closes != 1 || second.closes != 1 || third.closes != 1 {
			t.Fatalf("all windows agreed: quits=%d closes=%d/%d/%d, want 1 each",
				quits, first.closes, second.closes, third.closes)
		}
	})
}

func TestQuitAnswerMustComeFromItsWindow(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d, first, second := quitFixture(t)
		beginQuit(t, d)
		a, b := closeRequestAt(t, first, 0, closeAppQuit), closeRequestAt(t, second, 0, closeAppQuit)
		submitCloseAnswer(t, d, second, a.ID, "allow")
		submitCloseAnswer(t, d, second, b.ID, "allow")
		if first.closes != 0 || second.closes != 0 {
			t.Fatal("foreign answer satisfied another window's quit vote")
		}
		submitCloseAnswer(t, d, first, a.ID, "allow")
		if first.closes != 1 || second.closes != 1 {
			t.Fatal("both calling windows agreed but quit did not close them")
		}
	})
}

func TestTimeoutIsRefusal(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d, first, second := quitFixture(t)
		d.options.QuitTimeout = 2 * time.Second
		var expire func()
		d.closeTimer = func(delay time.Duration, run func()) func() bool {
			if delay != d.options.QuitTimeout {
				t.Errorf("timeout = %v, want %v", delay, d.options.QuitTimeout)
			}
			expire = run
			return func() bool { return true }
		}
		beginQuit(t, d)
		a, b := closeRequestAt(t, first, 0, closeAppQuit), closeRequestAt(t, second, 0, closeAppQuit)
		submitCloseAnswer(t, d, first, a.ID, "allow")
		expire()
		submitCloseAnswer(t, d, second, b.ID, "allow")
		if first.closes != 0 || second.closes != 0 {
			t.Fatal("timeout let the app quit")
		}
		beginQuit(t, d)
		closeRequestAt(t, second, 1, closeAppQuit)
	})
}

func TestStandaloneCloseTimeoutRefusesAndExpiresTheAnswer(t *testing.T) {
	const timeout = 2 * time.Second
	d := fixtureDesktop(t, Options{QuitTimeout: timeout, Roles: []Role{{Name: "editor", MayRefuseClose: true}}})
	var expire func()
	d.closeTimer = func(delay time.Duration, run func()) func() bool {
		if delay != timeout {
			t.Errorf("standalone close timeout = %v, want %v", delay, timeout)
		}
		expire = run
		return func() bool { return true }
	}
	w := openFixture(t, d, "editor", "", nil)
	w.Close()
	first := closeRequestAt(t, w, 0, closeCompositor)
	if expire == nil {
		t.Fatal("standalone close did not schedule its timeout")
	}
	expire()
	if w.closes != 0 {
		t.Fatal("standalone close timeout let the window close")
	}
	submitCloseAnswer(t, d, w, first.ID, "allow")
	if w.closes != 0 {
		t.Fatal("late answer approved an expired standalone close")
	}
	w.Close()
	fresh := closeRequestAt(t, w, 1, closeCompositor)
	if fresh.ID <= first.ID {
		t.Fatalf("fresh standalone close ID = %d, want greater than %d", fresh.ID, first.ID)
	}
	submitCloseAnswer(t, d, w, first.ID, "allow")
	if w.closes != 0 {
		t.Fatal("expired answer approved the fresh standalone close")
	}
	submitCloseAnswer(t, d, w, fresh.ID, "allow")
	if w.closes != 1 {
		t.Fatal("fresh standalone close was not approved by its own answer")
	}
}

func TestStaleAnswerIgnored(t *testing.T) {
	d := fixtureDesktop(t, Options{Roles: []Role{{Name: "editor", MayRefuseClose: true}}})
	w := openFixture(t, d, "editor", "", nil)
	w.Close()
	a := closeRequestAt(t, w, 0, closeCompositor)
	submitCloseAnswer(t, d, w, a.ID, "refuse")
	w.Close()
	b := closeRequestAt(t, w, 1, closeCompositor)
	submitCloseAnswer(t, d, w, a.ID, "allow")
	if b.ID <= a.ID || w.closes != 0 {
		t.Fatal("stale answer approved a different close or IDs did not increase")
	}
	submitCloseAnswer(t, d, w, b.ID, "allow")
	if w.closes != 1 || len(w.scripts) != 2 {
		t.Fatal("correct answer did not close the window exactly once")
	}
}

func TestRoleThatMayNotRefuseIsNotAsked(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := fixtureDesktop(t, Options{Roles: []Role{{Name: "plain", Many: true}, {Name: "editor", MayRefuseClose: true}}})
		direct := openFixture(t, d, "plain", "", nil)
		direct.Close()
		if direct.closes != 1 || len(direct.scripts) != 0 {
			t.Fatal("non-refusing role was asked or held open on direct close")
		}
		plain, editor := openFixture(t, d, "plain", "", nil), openFixture(t, d, "editor", "", nil)
		d.quit = func() { plain.Close() }
		beginQuit(t, d)
		if len(plain.scripts) != 0 || plain.closes != 0 {
			t.Fatal("non-refusing role was asked or closed before the quit agreed")
		}
		submitCloseAnswer(t, d, editor, closeRequestAt(t, editor, 0, closeAppQuit).ID, "allow")
		if plain.closes != 1 {
			t.Fatal("non-refusing role held up quit")
		}
	})
}

func TestDependentCloseAsksTheDependent(t *testing.T) {
	d := fixtureDesktop(t, Options{Roles: []Role{{Name: "owner"}, {Name: "child", ClosesWith: "owner", MayRefuseClose: true}}})
	owner, child := openFixture(t, d, "owner", "", nil), openFixture(t, d, "child", "", nil)
	owner.Close()
	request := closeRequestAt(t, child, 0, closeDependent)
	if len(owner.scripts) != 0 || owner.closes != 1 || child.closes != 0 {
		t.Fatal("dependent close asked the wrong window or closed before an answer")
	}
	submitCloseAnswer(t, d, child, request.ID, "refuse")
	if child.closes != 0 {
		t.Fatal("refusing dependent closed")
	}
	owner = openFixture(t, d, "owner", "", nil)
	owner.Close()
	submitCloseAnswer(t, d, child, closeRequestAt(t, child, 1, closeDependent).ID, "allow")
	if child.closes != 1 {
		t.Fatal("agreeing dependent stayed open")
	}
}

func TestCompositorCloseCarriesItsKind(t *testing.T) {
	d := fixtureDesktop(t, Options{Roles: []Role{{Name: "editor", MayRefuseClose: true}}})
	w := openFixture(t, d, "editor", "", nil)
	w.Close()
	submitCloseAnswer(t, d, w, closeRequestAt(t, w, 0, closeCompositor).ID, "refuse")
	service := newPageDesktop(d)
	if err := service.Window(closeCaller(t, w), windowCommand{Kind: "close"}); err != nil {
		t.Fatal(err)
	}
	submitCloseAnswer(t, d, w, closeRequestAt(t, w, 1, closeTitleBar).ID, "allow")
	if w.closes != 1 {
		t.Fatal("title-bar allow did not close exactly once")
	}
}

func TestTrayHideAsksNothing(t *testing.T) {
	d := fixtureDesktop(t, Options{Roles: []Role{{Name: "main", CloseToTray: true, MayRefuseClose: true}, {Name: "editor", MayRefuseClose: true}}})
	main, editor := openFixture(t, d, "main", "", nil), openFixture(t, d, "editor", "", nil)
	d.trayHosted = func() bool { return true }
	quits := 0
	d.quit = func() { quits++ }
	main.Close()
	if len(main.scripts) != 0 || len(editor.scripts) != 0 || main.closes != 0 ||
		strings.Join(main.raised, ",") != "hide" || quits != 0 {
		t.Fatal("hosted close did not simply hide the window")
	}
	d.trayHosted = func() bool { return false }
	main.Close()
	submitCloseAnswer(t, d, main, closeRequestAt(t, main, 0, closeCompositor).ID, "allow")
	if main.closes != 0 || quits != 0 {
		t.Fatal("unhosted close committed before the other role agreed")
	}
	submitCloseAnswer(t, d, editor, closeRequestAt(t, editor, 0, closeAppQuit).ID, "refuse")
	if main.closes != 0 || editor.closes != 0 || quits != 0 {
		t.Fatal("unhosted close ignored the other role's refusal")
	}
}

func TestGoneWindowAgreesToQuit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d, first, second := quitFixture(t)
		d.quit = first.Close
		beginQuit(t, d)
		submitCloseAnswer(t, d, first, closeRequestAt(t, first, 0, closeAppQuit).ID, "allow")
		second.emit(events.Common.WindowClosing)
		if first.closes != 1 {
			t.Fatal("gone window held up quit")
		}
	})
}
