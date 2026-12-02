package main

import (
	"github.com/frostyard/frostui/workspaceui"
	"github.com/nsgo-dev/nsgo/core"
)

// pipelinePage draws two runs, an update and an install, between them holding
// every state, a step detail, a failure with its error, and the overall bar
// with a fraction and at its start.
func pipelinePage(cx *core.Scope) core.Node {
	half := float32(0.5)
	zero := float32(0)
	return workspaceui.Stack(
		section("An update run: packages, then hosts, then publish",
			workspaceui.Pipeline{Label: "Update run", Progress: &half, Stages: []workspaceui.PipelineStage{
				{Title: "Packages", Steps: []workspaceui.PipelineStep{
					{Title: "maild", Detail: "0.12.0", State: workspaceui.PipelineDone},
					{Title: "web client", Detail: "0.12.0", State: workspaceui.PipelineRunning},
					{Title: "docs", State: workspaceui.PipelineQueued},
				}},
				{Title: "Hosts", Steps: []workspaceui.PipelineStep{
					{Title: "linux-amd64", State: workspaceui.PipelineQueued},
					{Title: "linux-arm64", State: workspaceui.PipelineReady},
				}},
				{Title: "Publish", Steps: []workspaceui.PipelineStep{
					{Title: "signatures", Error: "gpg: signing failed: No secret key", State: workspaceui.PipelineFailed},
					{Title: "appstream", Detail: "waits for your approval", State: workspaceui.PipelineHeld},
					{Title: "Windows installer", Detail: "not in this run", State: workspaceui.PipelineSkipped},
				}},
			}}),
		section("An install run: the bar at its start",
			workspaceui.Pipeline{Progress: &zero, Stages: []workspaceui.PipelineStage{
				{Title: "This computer", Steps: []workspaceui.PipelineStep{
					{Title: "org.frostyard.Frostmail", Detail: "18.9 MB", State: workspaceui.PipelineDone},
					{Title: "maild", Detail: "starts with the first window", State: workspaceui.PipelineRunning},
				}},
				{Title: "Remote", Steps: []workspaceui.PipelineStep{
					{Title: "frostyard", Detail: "candidate v0.12.0-rc.2", State: workspaceui.PipelineQueued},
				}},
			}}),
	)
}
