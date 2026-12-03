package repocheck

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestCrossTargetsAreListedEverywhere keeps the three lists of targets
// equal: this test's, the Makefile's CROSS_TARGETS and the matrix of the
// cross-build job in .github/workflows/ci.yml.
func TestCrossTargetsAreListedEverywhere(t *testing.T) {
	var makeTargets string
	for _, line := range strings.Split(readRepoFile(t, "Makefile"), "\n") {
		if rest, ok := strings.CutPrefix(line, "CROSS_TARGETS ?="); ok {
			makeTargets = strings.Join(strings.Fields(rest), " ")
		}
	}
	if want := strings.Join(crossTargets, " "); makeTargets != want {
		t.Errorf("Makefile CROSS_TARGETS = %q, want %q", makeTargets, want)
	}
	workflow := readRepoFile(t, ".github/workflows/ci.yml")
	for _, target := range crossTargets {
		if !strings.Contains(workflow, "- "+target+"\n") {
			t.Errorf(".github/workflows/ci.yml has no matrix entry %q", "- "+target)
		}
	}
}

// pinnedUses matches an external action pinned to a full commit SHA with
// its version in a trailing comment.
var pinnedUses = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_./-]+@[0-9a-f]{40} # \S.*$`)

// TestWorkflowActionsArePinned keeps every external uses: of every
// workflow on a full 40-character commit SHA with the version in a
// trailing comment (core ADR-0021). Local actions (./) are exempt.
func TestWorkflowActionsArePinned(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join(repoRoot(t), ".github", "workflows", "*.y*ml"))
	if err != nil {
		t.Fatal(err)
	}
	seen := 0
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(data), "\n") {
			trimmed := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "- "))
			value, ok := strings.CutPrefix(trimmed, "uses:")
			if !ok {
				continue
			}
			value = strings.TrimSpace(value)
			if strings.HasPrefix(value, "./") {
				continue
			}
			seen++
			if !pinnedUses.MatchString(value) {
				t.Errorf("%s:%d: uses: %s is not pinned to a 40-character SHA with a # version comment", filepath.Base(path), i+1, value)
			}
		}
	}
	if seen < 5 {
		t.Fatalf("saw %d external uses: lines in .github/workflows, too few", seen)
	}
}

func TestPinnedUsesFixtures(t *testing.T) {
	for value, want := range map[string]bool{
		"actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1":                                  true,
		"frostyard/core/.github/workflows/pr-triage.yml@c996ea3fb54bcf1a3c621113522213702a7673e2 # core main": true,
		"actions/checkout@v7": false,
		"actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1": false,
		"actions/checkout@3d3c42e5 # v7.0.1":                        false,
	} {
		if got := pinnedUses.MatchString(value); got != want {
			t.Errorf("pinnedUses(%q) = %v, want %v", value, got, want)
		}
	}
}

// makeCIParts returns the targets make ci runs: the prerequisites on its
// rule, which are the two halves of the gate.
func makeCIParts(makefile string) []string {
	for _, line := range strings.Split(makefile, "\n") {
		if rest, ok := strings.CutPrefix(line, "ci:"); ok {
			return strings.Fields(rest)
		}
	}
	return nil
}

// workflowJob matches a job id in ci.yml: 2 spaces, the name, a colon.
var workflowJob = regexp.MustCompile(`^  ([A-Za-z0-9_-]+):\s*$`)

// workflowJobsRunning returns, for each part of make ci, the ids of the
// ci.yml jobs whose body runs it.
func workflowJobsRunning(workflow string, parts []string) map[string][]string {
	running := map[string][]string{}
	inJobs, name := false, ""
	var body strings.Builder
	flush := func() {
		if name == "" {
			return
		}
		for _, part := range parts {
			if regexp.MustCompile(`(?m)\bmake\s+` + regexp.QuoteMeta(part) + `\b`).MatchString(body.String()) {
				running[part] = append(running[part], name)
			}
		}
		body.Reset()
	}
	for _, line := range strings.Split(workflow, "\n") {
		if line == "jobs:" {
			inJobs = true
			continue
		}
		if !inJobs {
			continue
		}
		if m := workflowJob.FindStringSubmatch(line); m != nil {
			flush()
			name = m[1]
			continue
		}
		if name != "" {
			body.WriteString(line)
			body.WriteString("\n")
		}
	}
	flush()
	return running
}

// TestCIJobsRunEveryMakeCIPart keeps each half of make ci in exactly 1 job
// of ci.yml, so no job runs a check it has not prepared (core baseline B12,
// docs/design/suite.md, Versions and gates). A target with no job fails it.
func TestCIJobsRunEveryMakeCIPart(t *testing.T) {
	parts := makeCIParts(readRepoFile(t, "Makefile"))
	if len(parts) < 2 {
		t.Fatalf("make ci has %d parts %q, want at least 2", len(parts), parts)
	}
	running := workflowJobsRunning(readRepoFile(t, ".github/workflows/ci.yml"), parts)
	for _, part := range parts {
		if got := running[part]; len(got) != 1 {
			t.Errorf("make ci runs %s, but %d ci.yml jobs run it: %q", part, len(got), got)
		}
	}
}

func TestCIJobsRunEveryMakeCIPartFixture(t *testing.T) {
	parts := makeCIParts("ci: ci-legacy suite-ci\n\t@echo done\n")
	if strings.Join(parts, ",") != "ci-legacy,suite-ci" {
		t.Fatalf("makeCIParts = %q", parts)
	}
	running := workflowJobsRunning("jobs:\n  verify:\n    steps:\n      - run: make ci-legacy\n", parts)
	if got := running["ci-legacy"]; len(got) != 1 || got[0] != "verify" {
		t.Errorf("jobs running ci-legacy = %q, want [verify]", got)
	}
	if got := running["suite-ci"]; len(got) != 0 {
		t.Errorf("jobs running suite-ci = %q, want none: a part no job runs must fail the check", got)
	}
}
