package workspaceui

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// pipelineOf starts a pipeline of one stage with the given steps, in a box
// wide enough for it.
func pipelineOf(t *testing.T, p Pipeline) *nsgotest.App {
	t.Helper()
	return themed(t, false, 900, func(*core.Scope) core.Node { return p })
}

// TestPipelineStepShowsItsStateInWords checks each of the seven states: its
// word is visible, its mark is its own, and Running shows NSGo's spinner
// instead of a still mark.
func TestPipelineStepShowsItsStateInWords(t *testing.T) {
	states := []PipelineState{
		PipelineReady, PipelineQueued, PipelineRunning, PipelineDone, PipelineFailed, PipelineHeld, PipelineSkipped,
	}
	marks := map[string]bool{}
	for _, state := range states {
		t.Run(state.Words(), func(t *testing.T) {
			app := pipelineOf(t, Pipeline{Stages: []PipelineStage{{Title: "Packages", Steps: []PipelineStep{
				{Title: "maild", State: state},
			}}}})
			if !app.Exists("id:pipeline-step >> text:" + state.Words()) {
				t.Errorf("the step does not show %q", state.Words())
			}
			if state == PipelineRunning {
				app.Find("id:pipeline-spinner")
				if app.Exists("id:" + state.testID()) {
					t.Errorf("the running step shows a still mark as well as the spinner")
				}
				return
			}
			if !app.Exists("id:" + state.testID()) {
				t.Errorf("the step has no mark of its own for %q", state.Words())
			}
			if app.Exists("id:pipeline-spinner") {
				t.Errorf("a step that is %q shows the running spinner", state.Words())
			}
			marks[state.testID()] = true
		})
	}
	if len(marks) != len(states)-1 {
		t.Errorf("the still states share marks: %v", marks)
	}
}

// TestPipelineIsNamedPipeline checks the run's accessible name: "Pipeline"
// unless the caller names it, and a stage's list named by the stage.
func TestPipelineIsNamedPipeline(t *testing.T) {
	for _, tc := range []struct {
		name  string
		label string
		want  string
	}{
		{"default", "", "Pipeline"},
		{"named", "Update run", "Update run"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := pipelineOf(t, Pipeline{Label: tc.label, Stages: []PipelineStage{{Title: "Packages", Steps: []PipelineStep{
				{Title: "maild", State: PipelineDone},
			}}}})
			if !app.Exists("role:group " + tc.want) {
				t.Fatalf("no group named %q", tc.want)
			}
			if !app.Exists("label:Packages") {
				t.Errorf("the stage's list is not named by the stage")
			}
		})
	}
}

// TestPipelineShowsTheFailedStepsError checks a failed step's error text,
// with the detail too when the caller supplies both.
func TestPipelineShowsTheFailedStepsError(t *testing.T) {
	app := pipelineOf(t, Pipeline{Stages: []PipelineStage{{Title: "Packages", Steps: []PipelineStep{
		{Title: "maild", Detail: "0.12.0", Error: "exit status 1", State: PipelineFailed},
	}}}})
	if !app.Exists("id:pipeline-step >> text:exit status 1") || !app.Exists("id:pipeline-step >> text:0.12.0") {
		t.Error("the failed step does not show its error and detail")
	}
}

// TestPipelineOverallProgressIsOptional checks the bar: none when no
// fraction is given, a native one at half for 0.5, and a bar at its start
// for an explicit zero, which is not the same as absent.
func TestPipelineOverallProgressIsOptional(t *testing.T) {
	pipeline := func(p *float32) *nsgotest.App {
		return pipelineOf(t, Pipeline{Progress: p, Stages: []PipelineStage{{Title: "Packages", Steps: []PipelineStep{
			{Title: "maild", State: PipelineRunning},
		}}}})
	}
	if app := pipeline(nil); app.Exists("id:pipeline-progress") {
		t.Error("a pipeline without a fraction shows a bar")
	}
	half := float32(0.5)
	app := pipeline(&half)
	bar := app.Find("id:pipeline-progress")
	if bar.Props.Role != core.RoleProgressBar {
		t.Fatalf("the bar is not native progress: role %v", bar.Props.Role)
	}
	if got := bar.Props.Value.Now; got != 50 {
		t.Errorf("the bar is at %v, want 50", got)
	}
	zero := float32(0)
	if app := pipeline(&zero); !app.Exists("id:pipeline-progress") {
		t.Error("an explicit zero shows no bar, which is not the same as absent")
	}
}
