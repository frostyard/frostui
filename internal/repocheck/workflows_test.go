package repocheck

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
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

const ciPrerequisites = "ci-legacy suite-check suite-cross suite-live"
const suiteCIPrerequisites = "suite-check suite-cross suite-live"

// checkMakeCIParts maps each literal make ci prerequisite to its one hosted
// job. The suite-ci aggregate remains available for local runs.
func checkMakeCIParts(makefile, workflow string) error {
	parts, _ := makeCIRule(makefile)
	if strings.Join(parts, " ") != ciPrerequisites {
		return fmt.Errorf("make ci must directly list %s, got %q", ciPrerequisites, parts)
	}
	if suiteParts := makeRuleParts(makefile, "suite-ci"); strings.Join(suiteParts, " ") != suiteCIPrerequisites {
		return fmt.Errorf("make suite-ci must list %s, got %q", suiteCIPrerequisites, suiteParts)
	}
	running, err := workflowMakeTargets(workflow)
	if err != nil {
		return err
	}
	owners := map[string]string{"ci-legacy": "verify", "suite-check": "suite", "suite-cross": "suite", "suite-live": "suite-live"}
	executions := make(map[string][]string)
	for job, targets := range running {
		for _, target := range targets {
			if target == "ci" || target == "suite-ci" {
				return fmt.Errorf("job %s runs aggregate %s; use individually owned targets", job, target)
			}
			executions[target] = append(executions[target], job)
		}
	}
	for _, part := range parts {
		jobs := executions[part]
		if len(jobs) != 1 {
			return fmt.Errorf("make ci runs %s, but ci.yml runs it %d times: %q", part, len(jobs), jobs)
		}
		if jobs[0] != owners[part] {
			return fmt.Errorf("make %s belongs to ci.yml job %s, got %s", part, owners[part], jobs[0])
		}
	}
	return nil
}

// TestCIJobsRunEveryMakeCIPart keeps each prerequisite of make ci in exactly 1 job
// of ci.yml, so no job runs a check it has not prepared (core baseline B12,
// docs/design/suite.md, Versions and gates). Only an executable make
// command counts; an echo, a comment or a longer target name does not.
func TestCIJobsRunEveryMakeCIPart(t *testing.T) {
	if err := checkMakeCIParts(readRepoFile(t, "Makefile"), readRepoFile(t, ".github/workflows/ci.yml")); err != nil {
		t.Fatal(err)
	}
}

func TestSuiteWorkflowOwnershipFixture(t *testing.T) {
	const makefile = "ci: " + ciPrerequisites + "\nsuite-ci: " + suiteCIPrerequisites + "\n"
	const valid = "jobs:\n  verify:\n    steps:\n      - run: make ci-legacy\n" +
		"  suite:\n    steps:\n      - run: make suite-check\n      - run: make suite-cross\n" +
		"  suite-live:\n    steps:\n      - run: make suite-live\n"
	if err := checkMakeCIParts(makefile, valid); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, makefile, workflow, want string }{
		{"old aggregate", "ci: ci-legacy suite-ci\nsuite-ci: " + suiteCIPrerequisites + "\n", valid, "must directly list"},
		{"omitted prerequisite", strings.Replace(makefile, " suite-live", "", 1), valid, "must directly list"},
		{"duplicate prerequisite", strings.Replace(makefile, " suite-live", " suite-live suite-live", 1), valid, "must directly list"},
		{"incomplete local aggregate", strings.ReplaceAll(makefile, "suite-ci: "+suiteCIPrerequisites, "suite-ci: suite-check suite-cross"), valid, "make suite-ci must list"},
		{"missing job", makefile, strings.Split(valid, "  suite-live:")[0], "runs suite-live, but ci.yml runs it 0 times"},
		{"echo", makefile, strings.Replace(valid, "run: make suite-live", "run: echo 'make suite-live'", 1), "runs it 0 times"},
		{"comment", makefile, strings.Replace(valid, "run: make suite-live", "run: |\n          # make suite-live", 1), "runs it 0 times"},
		{"target prefix", makefile, strings.Replace(valid, "run: make suite-live", "run: make suite-live-extra", 1), "runs it 0 times"},
		{"duplicate job", makefile, valid + "  other:\n    steps:\n      - run: make suite-live\n", "runs it 2 times"},
		{"duplicate step", makefile, valid + "      - run: make suite-live\n", "runs it 2 times"},
		{"wrong owner", makefile, strings.Replace(valid, "  suite-live:", "  other:", 1), "belongs to ci.yml job suite-live"},
		{"hosted aggregate", makefile, strings.Replace(valid, "make suite-check", "make suite-ci", 1), "runs aggregate suite-ci"},
		{"indirect command", makefile, strings.Replace(valid, "run: make suite-live", "run: bash -c 'make suite-live'", 1), "unsupported way to run make"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := checkMakeCIParts(tc.makefile, tc.workflow); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("checkMakeCIParts gave %v, want %q", err, tc.want)
			}
		})
	}
}

const suiteNativeCommand = `bash suite/gallery/native.sh "$RUNNER_TEMP"`

// nativeJob is the runner image and target a native job must prove. The
// image fixes the operating system and architecture GitHub hosts.
type nativeJob struct {
	runner, goos, goarch, cgo string
}

var nativeJobs = map[string]nativeJob{
	"suite-windows": {runner: "windows-2025-vs2026", goos: "windows", goarch: "amd64", cgo: "0"},
	"suite-macos":   {runner: "macos-26", goos: "darwin", goarch: "arm64", cgo: "1"},
}

// jobField returns a job-level scalar below a job id body.
func jobField(body, key string) (string, bool) {
	prefix := "    " + key + ":"
	for _, line := range strings.Split(body, "\n") {
		if strings.HasPrefix(line, prefix) {
			return strings.TrimSpace(strings.TrimPrefix(line, prefix)), true
		}
	}
	return "", false
}

// jobEnv returns a job's literal env map. A step's env is deeper than the
// job body's keys and is not read.
func jobEnv(body string) map[string]string {
	env := map[string]string{}
	inEnv := false
	for _, line := range strings.Split(body, "\n") {
		indent := len(line) - len(strings.TrimLeft(line, " "))
		if !inEnv {
			if indent == 4 && strings.TrimSpace(line) == "env:" {
				inEnv = true
			}
			continue
		}
		if strings.TrimSpace(line) == "" {
			continue
		}
		if indent <= 4 {
			break
		}
		key, value, ok := strings.Cut(strings.TrimSpace(line), ":")
		if !ok {
			continue
		}
		env[strings.TrimSpace(key)] = strings.Trim(strings.TrimSpace(value), `"'`)
	}
	return env
}

// workflowSteps splits a job body into its step blocks.
func workflowSteps(body string) []string {
	var steps []string
	var current []string
	inSteps := false
	for _, line := range strings.Split(body, "\n") {
		indent := len(line) - len(strings.TrimLeft(line, " "))
		if !inSteps {
			if indent == 4 && strings.TrimSpace(line) == "steps:" {
				inSteps = true
			}
			continue
		}
		if strings.HasPrefix(line, "      - ") {
			if current != nil {
				steps = append(steps, strings.Join(current, "\n"))
			}
			current = []string{line}
			continue
		}
		if current != nil {
			current = append(current, line)
		}
	}
	if current != nil {
		steps = append(steps, strings.Join(current, "\n"))
	}
	return steps
}

// stepValue returns a literal key of one step block.
func stepValue(step, key string) (string, bool) {
	for _, line := range strings.Split(step, "\n") {
		name, value, ok := strings.Cut(strings.TrimPrefix(strings.TrimSpace(line), "- "), ":")
		if ok && strings.TrimSpace(name) == key {
			return strings.TrimSpace(value), true
		}
	}
	return "", false
}

// makeTargetRecipe joins a target's recipe lines.
func makeTargetRecipe(makefile, target string) string {
	var recipe []string
	inRule := false
	for _, line := range strings.Split(makefile, "\n") {
		if !inRule {
			if strings.HasPrefix(line, target+":") {
				inRule = true
			}
			continue
		}
		if strings.HasPrefix(line, "\t") {
			recipe = append(recipe, line)
			continue
		}
		if strings.TrimSpace(line) == "" || strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}
		break
	}
	return strings.Join(recipe, "\n")
}

// checkSuiteCrossVetLoop keeps the gallery in suite-cross through
// SUITE_MODULES, so the local Windows vet loop cannot silently drop it.
func checkSuiteCrossVetLoop(makefile string) error {
	var modules []string
	for _, line := range strings.Split(makefile, "\n") {
		if value, ok := strings.CutPrefix(line, "SUITE_MODULES := "); ok {
			modules = strings.Fields(value)
			break
		}
	}
	if !slices.Contains(modules, "suite") || !slices.Contains(modules, "suite/gallery") {
		return fmt.Errorf("SUITE_MODULES must include suite and suite/gallery, got %q", modules)
	}
	recipe := makeTargetRecipe(makefile, "suite-cross")
	if !strings.Contains(recipe, "for module in $(SUITE_MODULES); do") {
		return fmt.Errorf("suite-cross must loop over $(SUITE_MODULES), got %q", recipe)
	}
	if !strings.Contains(recipe, "vet ./...") {
		return fmt.Errorf("suite-cross must vet every SUITE_MODULES module, got %q", recipe)
	}
	return nil
}

func checkSuiteNativeJobs(makefile, workflow string) error {
	if err := checkSuiteCrossVetLoop(makefile); err != nil {
		return err
	}
	jobs := workflowJobs(workflow)
	for job, want := range nativeJobs {
		body, ok := jobs[job]
		if !ok {
			return fmt.Errorf("%s job is missing", job)
		}
		if condition, ok := jobField(body, "if"); ok {
			return fmt.Errorf("%s must not have a job condition, got %q", job, condition)
		}
		if _, ok := jobField(body, "continue-on-error"); ok {
			return fmt.Errorf("%s must not mask a failure with continue-on-error", job)
		}
		runner, ok := jobField(body, "runs-on")
		if !ok || runner != want.runner {
			return fmt.Errorf("%s must run on %s, got %q", job, want.runner, runner)
		}
		env := jobEnv(body)
		for key, value := range map[string]string{
			"CGO_ENABLED": want.cgo, "SUITE_NATIVE_GOOS": want.goos, "SUITE_NATIVE_GOARCH": want.goarch,
		} {
			if env[key] != value {
				return fmt.Errorf("%s %s = %q, want %q", job, key, env[key], value)
			}
		}
		count := 0
		for _, step := range workflowSteps(body) {
			run, ok := stepValue(step, "run")
			if !ok || strings.TrimSpace(run) != suiteNativeCommand {
				continue
			}
			count++
			if shell, ok := stepValue(step, "shell"); !ok || shell != "bash" {
				return fmt.Errorf("%s must run the native gate in bash, got %q", job, shell)
			}
			if condition, ok := stepValue(step, "if"); ok {
				return fmt.Errorf("%s must not have a step condition on the native gate, got %q", job, condition)
			}
			if _, ok := stepValue(step, "continue-on-error"); ok {
				return fmt.Errorf("%s must not mask the native gate with continue-on-error", job)
			}
		}
		if count != 1 {
			return fmt.Errorf("%s must run the native suite gate once, got %d", job, count)
		}
	}
	return nil
}

func TestSuiteNativeJobs(t *testing.T) {
	if err := checkSuiteNativeJobs(readRepoFile(t, "Makefile"), readRepoFile(t, ".github/workflows/ci.yml")); err != nil {
		t.Fatal(err)
	}
}

func nativeJobText(id, runner, goos, goarch, cgo string) string {
	return "  " + id + ":\n" +
		"    runs-on: " + runner + "\n" +
		"    permissions: {}\n" +
		"    env:\n" +
		"      CGO_ENABLED: \"" + cgo + "\"\n" +
		"      SUITE_NATIVE_GOOS: " + goos + "\n" +
		"      SUITE_NATIVE_GOARCH: " + goarch + "\n" +
		"    steps:\n" +
		"      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1\n" +
		"      - name: Check suite modules and build the gallery\n" +
		"        shell: bash\n" +
		"        run: " + suiteNativeCommand + "\n"
}

func TestSuiteNativeJobsFixtures(t *testing.T) {
	const modules = "SUITE_MODULES := suite suite/gallery\n"
	makefile := modules + `
suite-cross:
	@for module in $(SUITE_MODULES); do \
		(cd $$module && go vet ./...) || exit 1; \
	done
`
	valid := "jobs:\n" +
		nativeJobText("suite-windows", "windows-2025-vs2026", "windows", "amd64", "0") +
		nativeJobText("suite-macos", "macos-26", "darwin", "arm64", "1")
	if err := checkSuiteNativeJobs(makefile, valid); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, makefile, workflow, want string }{
		{"missing gallery module", "SUITE_MODULES := suite\n" + makefile[len(modules):], valid, "SUITE_MODULES"},
		{"no-op Windows", makefile, strings.Replace(valid, "        run: "+suiteNativeCommand, "        run: echo "+suiteNativeCommand, 1), "suite-windows must run the native suite gate once"},
		{"missing macOS build", makefile, strings.Replace(valid, "  suite-macos:", "  other:", 1), "suite-macos job is missing"},
		{"duplicate macOS build", makefile, valid + "      - name: Again\n        shell: bash\n        run: " + suiteNativeCommand + "\n", "suite-macos must run the native suite gate once, got 2"},
		{"missing runner image", makefile, strings.Replace(valid, "runs-on: windows-2025-vs2026", "runs-on: windows-latest", 1), "suite-windows must run on windows-2025-vs2026"},
		{"unsupported runner expression", makefile, strings.Replace(valid, "runs-on: windows-2025-vs2026", "runs-on: ${{ matrix.os }}", 1), "suite-windows must run on windows-2025-vs2026"},
		{"wrong CGO value", makefile, strings.Replace(valid, `CGO_ENABLED: "0"`, `CGO_ENABLED: "1"`, 1), "suite-windows CGO_ENABLED"},
		{"wrong architecture", makefile, strings.Replace(valid, "SUITE_NATIVE_GOARCH: amd64", "SUITE_NATIVE_GOARCH: arm64", 1), "suite-windows SUITE_NATIVE_GOARCH"},
		{"job condition", makefile, strings.Replace(valid, "    runs-on: windows-2025-vs2026\n", "    runs-on: windows-2025-vs2026\n    if: false\n", 1), "suite-windows must not have a job condition"},
		{"step condition", makefile, strings.Replace(valid, "        shell: bash", "        if: false\n        shell: bash", 1), "suite-windows must not have a step condition"},
		{"masked step failure", makefile, strings.Replace(valid, "        shell: bash", "        continue-on-error: true\n        shell: bash", 1), "suite-windows must not mask the native gate"},
		{"wrong step shell", makefile, strings.Replace(valid, "        shell: bash", "        shell: sh", 1), "suite-windows must run the native gate in bash"},
		{"suite-cross exclusion", strings.Replace(makefile, "for module in $(SUITE_MODULES); do", "for module in suite; do", 1), valid, "suite-cross must loop over $(SUITE_MODULES)"},
		{"suite-cross without vet", strings.Replace(makefile, "go vet ./...", "go build ./...", 1), valid, "suite-cross must vet every SUITE_MODULES module"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := checkSuiteNativeJobs(tc.makefile, tc.workflow); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("checkSuiteNativeJobs gave %v, want an error containing %q", err, tc.want)
			}
		})
	}
}

// suiteJobPermissions matches the job-level workflow key and any literal
// permission entries beneath it.
var suiteJobPermissions = regexp.MustCompile(`(?m)^    (permissions: \{\}|permissions:(?:\n      [^\n]+)+)$`)

// Check only the suite gate map and its four job-level permission blocks.
func checkSuiteGatePermissions(design, workflow string) error {
	_, gateMap, ok := strings.Cut(design, "**The gate map.**")
	if !ok {
		return fmt.Errorf("suite design has no gate map")
	}
	gateMap, _, _ = strings.Cut(gateMap, "- **Required checks:**")
	const native = "The `suite-windows` and `suite-macos` jobs use `permissions: {}`."
	const linux = "The `suite` and `suite-live` jobs grant only `contents: read`."
	paragraph := strings.Join(strings.Fields(gateMap), " ")
	for _, statement := range []string{native, linux} {
		if !strings.Contains(paragraph, statement) {
			return fmt.Errorf("suite gate map must state %q", statement)
		}
	}
	jobs := workflowJobs(workflow)
	for _, tc := range []struct{ job, permissions string }{
		{"suite-windows", "permissions: {}"},
		{"suite-macos", "permissions: {}"},
		{"suite", "permissions:\n      contents: read"},
		{"suite-live", "permissions:\n      contents: read"},
	} {
		match := suiteJobPermissions.FindStringSubmatch(jobs[tc.job])
		if len(match) != 2 || match[1] != tc.permissions {
			return fmt.Errorf("%s job permissions = %q, want %q", tc.job, match, tc.permissions)
		}
	}
	return nil
}

func TestSuiteGatePermissions(t *testing.T) {
	design := readRepoFile(t, "docs/design/suite.md")
	workflow := readRepoFile(t, ".github/workflows/ci.yml")
	if err := checkSuiteGatePermissions(design, workflow); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ design, workflow, want string }{
		{strings.Replace(design, "jobs grant only `contents: read`", "jobs use `permissions: {}`", 1), workflow, "suite gate map must state"},
		{design, strings.Replace(workflow, "  suite-live:\n    runs-on: ubuntu-26.04\n    timeout-minutes: 20\n    permissions:\n      contents: read", "  suite-live:\n    runs-on: ubuntu-26.04\n    timeout-minutes: 20\n    permissions:\n      contents: write", 1), "suite-live job permissions"},
	} {
		if err := checkSuiteGatePermissions(tc.design, tc.workflow); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("checkSuiteGatePermissions gave %v, want %q", err, tc.want)
		}
	}
}
