package repocheck

import (
	"fmt"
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

// makeRuleParts returns the literal prerequisites of a gate rule.
func makeRuleParts(makefile, target string) []string {
	for _, line := range strings.Split(makefile, "\n") {
		if rest, ok := strings.CutPrefix(line, target+":"); ok {
			return strings.Fields(rest)
		}
	}
	return nil
}

// workflowJob matches a job id in ci.yml: 2 spaces, the name, a colon.
var workflowJob = regexp.MustCompile(`^  ([A-Za-z0-9_-]+):\s*$`)

// runKey matches a step's run: key, with or without the list marker.
var runKey = regexp.MustCompile(`^\s*(?:-\s+)?run:\s*(.*)$`)

// makeTargetName is a target the guard accepts: a plain make target word.
var makeTargetName = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)

// workflowJobs returns the body of every job in ci.yml by job id.
func workflowJobs(workflow string) map[string]string {
	jobs := map[string]string{}
	inJobs, name := false, ""
	var body strings.Builder
	flush := func() {
		if name != "" {
			jobs[name] = body.String()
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
	return jobs
}

// runScripts returns the shell text of every run: step in a job body. A
// block scalar (run: |) is returned as its lines, without the block's
// indentation.
func runScripts(body string) []string {
	lines := strings.Split(body, "\n")
	var scripts []string
	for i := 0; i < len(lines); i++ {
		m := runKey.FindStringSubmatch(lines[i])
		if m == nil {
			continue
		}
		indent := len(lines[i]) - len(strings.TrimLeft(lines[i], " "))
		value := strings.TrimSpace(m[1])
		switch value {
		case "", "|", ">", "|-", ">-", "|+", ">+":
			if value == "" {
				continue
			}
		default:
			scripts = append(scripts, value)
			continue
		}
		var block []string
		for j := i + 1; j < len(lines); j++ {
			line := lines[j]
			if strings.TrimSpace(line) == "" {
				block = append(block, "")
				i = j
				continue
			}
			if len(line)-len(strings.TrimLeft(line, " ")) <= indent {
				break
			}
			block = append(block, line)
			i = j
		}
		scripts = append(scripts, strings.Join(block, "\n"))
	}
	return scripts
}

// shellWords splits one simple shell command into words, keeping quoted
// text together. It fails on shell syntax the guard does not parse: a
// metacharacter outside quotes, or an unclosed quote.
func shellWords(line string) ([]string, bool) {
	var words []string
	var current strings.Builder
	var quote byte
	inWord := false
	for i := 0; i < len(line); i++ {
		c := line[i]
		if quote != 0 {
			if c == quote {
				quote = 0
			} else {
				current.WriteByte(c)
			}
			inWord = true
			continue
		}
		switch c {
		case '\'', '"':
			quote = c
			inWord = true
		case ' ', '\t':
			if inWord {
				words = append(words, current.String())
				current.Reset()
				inWord = false
			}
		case ';', '|', '&', '<', '>', '`', '(', ')':
			return nil, false
		default:
			current.WriteByte(c)
			inWord = true
		}
	}
	if quote != 0 {
		return nil, false
	}
	if inWord {
		words = append(words, current.String())
	}
	return words, true
}

// jobMakeTargets returns the targets a job actually runs with make. Only a
// simple command whose first word is make counts; echo and comments do not.
// A make flag, an odd target word, or another way to start make is an error,
// so the guard fails closed instead of missing a check.
func jobMakeTargets(body string) ([]string, error) {
	var targets []string
	for _, script := range runScripts(body) {
		for _, line := range strings.Split(script, "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			words, ok := shellWords(line)
			if !ok {
				if strings.Contains(line, "make") {
					return nil, fmt.Errorf("unsupported shell syntax in run command %q", line)
				}
				continue
			}
			if len(words) == 0 {
				continue
			}
			switch words[0] {
			case "make":
				for _, arg := range words[1:] {
					switch {
					case strings.HasPrefix(arg, "-"):
						return nil, fmt.Errorf("unsupported make flag %q in %q", arg, line)
					case strings.Contains(arg, "="):
						continue
					case !makeTargetName.MatchString(arg):
						return nil, fmt.Errorf("unsupported make target %q in %q", arg, line)
					}
					targets = append(targets, arg)
				}
			case "echo", "printf", "true", ":":
				// Reporters and no-ops do not run make.
			default:
				for _, word := range words[1:] {
					if word == "make" || strings.Contains(word, "make ") {
						return nil, fmt.Errorf("unsupported way to run make in %q", line)
					}
				}
			}
		}
	}
	return targets, nil
}

// workflowMakeTargets returns, per job id, the targets that job executes
// with make.
func workflowMakeTargets(workflow string) (map[string][]string, error) {
	running := map[string][]string{}
	for job, body := range workflowJobs(workflow) {
		targets, err := jobMakeTargets(body)
		if err != nil {
			return nil, fmt.Errorf("job %s: %w", job, err)
		}
		running[job] = targets
	}
	return running, nil
}

// checkMakeCIParts is the rule the guard and its fixtures share: every
// target make ci runs must be run by exactly 1 ci.yml job, and no job may
// contain a run command the parser does not support.
func checkMakeCIParts(makefile, workflow string) error {
	parts := makeRuleParts(makefile, "ci")
	if len(parts) < 2 {
		return fmt.Errorf("make ci has %d parts %q, want at least 2", len(parts), parts)
	}
	running, err := workflowMakeTargets(workflow)
	if err != nil {
		return err
	}
	suiteParts := makeRuleParts(makefile, "suite-ci")
	suiteOwners := map[string]string{"suite-check": "suite", "suite-cross": "suite", "suite-live": "suite-live"}
	if len(suiteParts) > 0 {
		seen := make(map[string]bool)
		for _, part := range suiteParts {
			if suiteOwners[part] == "" || seen[part] {
				return fmt.Errorf("unexpected or repeated suite-ci prerequisite %q", part)
			}
			seen[part] = true
		}
		if len(seen) != len(suiteOwners) {
			return fmt.Errorf("suite-ci prerequisites %q must cover suite-check, suite-cross and suite-live", suiteParts)
		}
		for job, targets := range running {
			for _, target := range targets {
				if target == "suite-ci" {
					return fmt.Errorf("job %s runs suite-ci; use individually owned suite targets", job)
				}
			}
		}
		var expanded []string
		for _, part := range parts {
			if part == "suite-ci" {
				expanded = append(expanded, suiteParts...)
			} else {
				expanded = append(expanded, part)
			}
		}
		parts = expanded
	}
	for _, part := range parts {
		var jobs []string
		for job, targets := range running {
			for _, target := range targets {
				if target == part {
					jobs = append(jobs, job)
				}
			}
		}
		if len(jobs) != 1 {
			return fmt.Errorf("make ci runs %s, but %d ci.yml jobs run it: %q", part, len(jobs), jobs)
		}
		if owner := suiteOwners[part]; owner != "" && jobs[0] != owner {
			return fmt.Errorf("make %s belongs to ci.yml job %s, got %s", part, owner, jobs[0])
		}
	}
	return nil
}

// TestCIJobsRunEveryMakeCIPart keeps each half of make ci in exactly 1 job
// of ci.yml, so no job runs a check it has not prepared (core baseline B12,
// docs/design/suite.md, Versions and gates). Only an executable make
// command counts; an echo, a comment or a longer target name does not.
func TestCIJobsRunEveryMakeCIPart(t *testing.T) {
	if err := checkMakeCIParts(readRepoFile(t, "Makefile"), readRepoFile(t, ".github/workflows/ci.yml")); err != nil {
		t.Fatal(err)
	}
}

// TestCIJobsRunEveryMakeCIPartFixture checks the same rule on fixtures: an
// echoed, commented or longer target leaves a part unrun, a missing part
// and a duplicate part fail, and an indirect make is rejected.
func TestCIJobsRunEveryMakeCIPartFixture(t *testing.T) {
	const makefile = "ci: ci-legacy suite-ci\n\t@echo done\n"
	for _, tc := range []struct {
		name, workflow, want string
	}{
		{
			name: "echo",
			workflow: "jobs:\n  verify:\n    steps:\n      - run: make ci-legacy\n" +
				"  suite:\n    steps:\n      - run: echo 'make suite-ci'\n",
			want: "make ci runs suite-ci, but 0 ci.yml jobs run it",
		},
		{
			name: "comment",
			workflow: "jobs:\n  verify:\n    steps:\n      - run: make ci-legacy\n" +
				"  suite:\n    steps:\n      - run: |\n          # make suite-ci\n",
			want: "make ci runs suite-ci, but 0 ci.yml jobs run it",
		},
		{
			name: "target prefix",
			workflow: "jobs:\n  verify:\n    steps:\n      - run: make ci-legacy\n" +
				"  suite:\n    steps:\n      - run: make suite-ci-extra\n",
			want: "make ci runs suite-ci, but 0 ci.yml jobs run it",
		},
		{
			name:     "missing job",
			workflow: "jobs:\n  verify:\n    steps:\n      - run: make ci-legacy\n",
			want:     "make ci runs suite-ci, but 0 ci.yml jobs run it",
		},
		{
			name: "duplicate job",
			workflow: "jobs:\n  verify:\n    steps:\n      - run: make ci-legacy\n" +
				"  suite:\n    steps:\n      - run: make ci-legacy\n      - run: make suite-ci\n",
			want: "make ci runs ci-legacy, but 2 ci.yml jobs run it",
		},
		{
			name:     "indirect make",
			workflow: "jobs:\n  suite:\n    steps:\n      - run: bash -c 'make suite-ci'\n",
			want:     "unsupported way to run make",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := checkMakeCIParts(makefile, tc.workflow)
			if err == nil {
				t.Fatalf("checkMakeCIParts passed; want an error containing %q", tc.want)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("checkMakeCIParts error %q does not contain %q", err, tc.want)
			}
		})
	}
}

func TestSuiteWorkflowOwnershipFixture(t *testing.T) {
	const root = "ci: ci-legacy suite-ci\n"
	const makefile = root + "suite-ci: suite-check suite-cross suite-live\n"
	const valid = "jobs:\n  verify:\n    steps:\n      - run: make ci-legacy\n" +
		"  suite:\n    steps:\n      - run: make suite-check\n      - run: make suite-cross\n" +
		"  suite-live:\n    steps:\n      - run: make suite-live\n"
	if err := checkMakeCIParts(makefile, valid); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ makefile, workflow, want string }{
		{makefile, strings.ReplaceAll(valid, "make suite-live", "echo skipped"), "0 ci.yml jobs"},
		{makefile, valid + "  other:\n    steps:\n      - run: make suite-live\n", "2 ci.yml jobs"},
		{makefile, strings.ReplaceAll(valid, "  suite-live:", "  other:"), "belongs to ci.yml job suite-live"},
		{makefile, strings.ReplaceAll(valid, "make suite-check", "make suite-ci"), "use individually owned suite targets"},
		{root + "suite-ci: suite-check suite-cross\n", valid, "must cover"},
	} {
		if err := checkMakeCIParts(tc.makefile, tc.workflow); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("checkMakeCIParts gave %v, want %q", err, tc.want)
		}
	}
}
