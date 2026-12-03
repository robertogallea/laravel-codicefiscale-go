package laravelcf_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The release gates are shell scripts under .github/scripts. These tests run
// them against a stub `go` placed first on PATH, so they are deterministic and
// need no network, module proxy or toolchain download. The stub records every
// invocation (with the GOWORK it saw) and answers from environment variables.

const core = "github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"

const stubGo = `#!/usr/bin/env bash
echo "GOWORK=${GOWORK-unset} $*" >> "$STUB_LOG"
fail() { [ "${STUB_FAIL:-}" = "$1" ] && exit 1; exit 0; }
case "$1" in
  mod)
    case "$2" in
      edit) printf '%s' "$STUB_GOMOD_JSON" ;;
      tidy) fail tidy ;;
    esac ;;
  list)
    case "$2" in
      -m) [ "${STUB_PUBLISHED:-1}" = 1 ] || exit 1 ;;
      -deps) printf '%s\n' "$STUB_DEPS" ;;
    esac ;;
  build) fail build ;;
  vet) fail vet ;;
  test) fail test ;;
esac
`

type result struct {
	out   string
	calls []string
	code  int
}

// runScript runs .github/scripts/<name> in an empty directory with the stub go.
func runScript(t *testing.T, name string, env ...string) result {
	t.Helper()
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash is not available")
	}
	if _, err := exec.LookPath("jq"); err != nil {
		t.Skip("jq is not available")
	}
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	bin, work := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "go"), []byte(stubGo), 0o755); err != nil {
		t.Fatal(err)
	}
	logFile := filepath.Join(work, "calls.log")
	cmd := exec.Command("bash", filepath.Join(root, ".github", "scripts", name))
	cmd.Dir = work
	cmd.Env = append(os.Environ(),
		"PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"),
		"STUB_LOG="+logFile,
		"GOWORK=/ambient/go.work",
		"REQUIRE_PUBLISHED_CORE=",
	)
	cmd.Env = append(cmd.Env, env...)
	out, err := cmd.CombinedOutput()
	res := result{out: string(out)}
	if err != nil {
		ee, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatal(err)
		}
		res.code = ee.ExitCode()
	}
	if b, err := os.ReadFile(logFile); err == nil {
		res.calls = strings.Split(strings.TrimSpace(string(b)), "\n")
	}
	return res
}

func requireJSON(version string) string {
	return `{"Module":{"Path":"example.com/adapter"},"Require":[{"Path":"go.laravel.com","Version":"v0.1.1"},{"Path":"` + core + `","Version":"` + version + `"}]}`
}

func (r result) ran(prefix string) bool {
	for _, c := range r.calls {
		if strings.Contains(c, " "+prefix) {
			return true
		}
	}
	return false
}

func TestGoworkOffPublishedCoreRunsEveryStepWithGOWORKOff(t *testing.T) {
	r := runScript(t, "adapter-gowork-off.sh", "STUB_GOMOD_JSON="+requireJSON("v9.9.9"))
	if r.code != 0 {
		t.Fatalf("exit %d, output:\n%s", r.code, r.out)
	}
	// The core version is the one go.mod requires, not a hard-coded one.
	if !r.ran("list -m " + core + "@v9.9.9") {
		t.Errorf("did not look up the required core version; calls: %q", r.calls)
	}
	for _, step := range []string{"mod tidy -diff", "build ./...", "vet ./...", "test -race ./..."} {
		if !r.ran(step) {
			t.Errorf("step %q did not run; calls: %q", step, r.calls)
		}
	}
	for _, c := range r.calls {
		if !strings.HasPrefix(c, "GOWORK=off ") {
			t.Errorf("call ran without GOWORK=off (an ambient go.work leaked in): %q", c)
		}
	}
}

func TestGoworkOffSkipsWithNoticeWhileCoreIsUnpublished(t *testing.T) {
	for _, require := range []string{"", "0"} {
		r := runScript(t, "adapter-gowork-off.sh",
			"STUB_GOMOD_JSON="+requireJSON("v0.1.0"), "STUB_PUBLISHED=0", "REQUIRE_PUBLISHED_CORE="+require)
		if r.code != 0 {
			t.Errorf("REQUIRE_PUBLISHED_CORE=%q: exit %d, want a skip with exit 0:\n%s", require, r.code, r.out)
		}
		if !strings.Contains(r.out, "::notice::") {
			t.Errorf("REQUIRE_PUBLISHED_CORE=%q: no notice in output:\n%s", require, r.out)
		}
		for _, step := range []string{"mod tidy", "build", "vet", "test"} {
			if r.ran(step) {
				t.Errorf("REQUIRE_PUBLISHED_CORE=%q: %q ran against an unpublished core", require, step)
			}
		}
	}
}

func TestGoworkOffFailsOnTagPushWhileCoreIsUnpublished(t *testing.T) {
	r := runScript(t, "adapter-gowork-off.sh",
		"STUB_GOMOD_JSON="+requireJSON("v0.1.0"), "STUB_PUBLISHED=0", "REQUIRE_PUBLISHED_CORE=1")
	if r.code == 0 {
		t.Fatalf("exit 0: the adapter could be tagged before its core is public:\n%s", r.out)
	}
	if !strings.Contains(r.out, "::error::") || !strings.Contains(r.out, "codicefiscale@v0.1.0") {
		t.Errorf("error does not name the missing core version:\n%s", r.out)
	}
	if strings.Contains(r.out, "skipping") {
		t.Errorf("a failing gate says it is skipping:\n%s", r.out)
	}
	if r.ran("build") || r.ran("test") {
		t.Errorf("ran build or tests despite the missing core: %q", r.calls)
	}
}

func TestGoworkOffFailsWhenGoModDoesNotRequireTheCore(t *testing.T) {
	r := runScript(t, "adapter-gowork-off.sh",
		"STUB_GOMOD_JSON="+`{"Module":{"Path":"example.com/adapter"},"Require":[{"Path":"go.laravel.com","Version":"v0.1.1"}]}`)
	if r.code == 0 {
		t.Fatalf("exit 0 with no require of the core:\n%s", r.out)
	}
	if !strings.Contains(r.out, "no require of") {
		t.Errorf("unexpected message:\n%s", r.out)
	}
	if r.ran("build") || r.ran("test") {
		t.Errorf("ran build or tests with no core requirement: %q", r.calls)
	}
}

func TestGoworkOffFailsWhenAnyCheckStepFails(t *testing.T) {
	for _, step := range []string{"tidy", "build", "vet", "test"} {
		r := runScript(t, "adapter-gowork-off.sh", "STUB_GOMOD_JSON="+requireJSON("v0.1.0"), "STUB_FAIL="+step)
		if r.code == 0 {
			t.Errorf("a failing %q left the script green:\n%s", step, r.out)
		}
	}
}

var drivers = []string{
	"github.com/jackc/pgx",
	"modernc.org/sqlite",
	"github.com/go-sql-driver/mysql",
	"github.com/mattn/go-sqlite3",
	"github.com/lib/pq",
}

func TestNoDriverPassesOnACleanImportGraph(t *testing.T) {
	r := runScript(t, "no-db-driver.sh", "STUB_DEPS=go.laravel.com\ngo.laravel.com/db\nstrings\n"+core)
	if r.code != 0 {
		t.Fatalf("exit %d on a clean graph:\n%s", r.code, r.out)
	}
	// Only the non-test graph of the whole module counts.
	if len(r.calls) != 1 || r.calls[0] != "GOWORK=/ambient/go.work list -deps ./..." {
		t.Errorf("unexpected go invocations: %q", r.calls)
	}
}

func TestNoDriverFailsOnEachKnownDriver(t *testing.T) {
	for _, d := range drivers {
		// The driver package itself, and a subpackage of it.
		for _, dep := range []string{d, d + "/v5/stdlib"} {
			r := runScript(t, "no-db-driver.sh", "STUB_DEPS=go.laravel.com\n"+dep+"\nstrings")
			if r.code == 0 {
				t.Errorf("%s in the import graph did not fail the script", dep)
			}
			if !strings.Contains(r.out, d) {
				t.Errorf("%s: output does not name the driver:\n%s", dep, r.out)
			}
		}
	}
}

func TestNoDriverReportsEveryDriverFound(t *testing.T) {
	r := runScript(t, "no-db-driver.sh", "STUB_DEPS=github.com/lib/pq\nmodernc.org/sqlite/lib")
	if r.code == 0 {
		t.Fatal("exit 0 with two drivers present")
	}
	if !strings.Contains(r.out, "github.com/lib/pq") || !strings.Contains(r.out, "modernc.org/sqlite") {
		t.Errorf("not every driver is reported:\n%s", r.out)
	}
}

func TestNoDriverMatchesWholePathElementsOnly(t *testing.T) {
	// Lookalike paths are not drivers, and a driver path buried in the middle of
	// another path is not an import of the driver.
	r := runScript(t, "no-db-driver.sh",
		"STUB_DEPS=github.com/jackc/pgxother\nmodernc.org/sqlite3x\nexample.com/github.com/lib/pq\ngithub.com/lib/pqx")
	if r.code != 0 {
		t.Errorf("false positive on lookalike paths (exit %d):\n%s", r.code, r.out)
	}
}

// The scripts against the real repository: the committed state must pass the
// driver gate, and the CI wiring and module files must match the release order.
func TestNoDriverGateOnTheRealAdapter(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go is not on PATH")
	}
	root, _ := os.Getwd()
	cmd := exec.Command("bash", filepath.Join(root, ".github", "scripts", "no-db-driver.sh"))
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("the adapter imports a database driver: %v\n%s", err, out)
	}
}

func readRepoFile(t *testing.T, parts ...string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(parts...))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestCIRunsBothReleaseGates(t *testing.T) {
	ci := readRepoFile(t, ".github", "workflows", "ci.yml")

	job := func(name string) string {
		m := regexp.MustCompile(`(?ms)^  ` + name + `:\n(.*?)(?:^  \S|\z)`).FindStringSubmatch(ci)
		if m == nil {
			t.Fatalf("ci.yml has no job %q", name)
		}
		return m[1]
	}
	if !strings.Contains(job("adapter-no-driver"), ".github/scripts/no-db-driver.sh") {
		t.Error("job adapter-no-driver does not run no-db-driver.sh")
	}
	gw := job("adapter-gowork-off")
	if !strings.Contains(gw, ".github/scripts/adapter-gowork-off.sh") {
		t.Error("job adapter-gowork-off does not run adapter-gowork-off.sh")
	}
	// Tag pushes must demand a published core; branch pushes must not.
	if !strings.Contains(gw, "REQUIRE_PUBLISHED_CORE: ${{ startsWith(github.ref, 'refs/tags/v') && '1' || '0' }}") {
		t.Error("adapter-gowork-off does not set REQUIRE_PUBLISHED_CORE from a v* tag push")
	}
	if strings.Contains(gw, "working-directory") {
		t.Error("adapter-gowork-off must run from the repository root")
	}
}

func TestAdapterGoModHasNoReplaceAndWorkspaceReplaceMatchesTheRequire(t *testing.T) {
	gomod := readRepoFile(t, "go.mod")
	if regexp.MustCompile(`(?m)^\s*replace\b`).MatchString(gomod) {
		t.Error("go.mod has a replace directive")
	}
	req := regexp.MustCompile(`(?m)^\s*` + regexp.QuoteMeta(core) + ` (v\S+)`).FindStringSubmatch(gomod)
	if req == nil {
		t.Fatal("go.mod does not require the core")
	}
	// While the version is unpublished go.work needs a replace for it; once
	// published, go.work may drop it, but a replace must never name another version.
	gowork := readRepoFile(t, "go.work")
	for _, m := range regexp.MustCompile(`(?m)^replace\s+`+regexp.QuoteMeta(core)+` (v\S+) =>`).FindAllStringSubmatch(gowork, -1) {
		if m[1] != req[1] {
			t.Errorf("go.work replaces core %s but go.mod requires %s", m[1], req[1])
		}
	}
}

func TestReadmeCompatibilityTableNamesTheParityCommit(t *testing.T) {
	readme := readRepoFile(t, "README.md")
	want := regexp.MustCompile("(?m)^\\| `v0\\.1\\.x` \\| `codicefiscale/v0\\.1\\.x` \\| `v0\\.1\\.x` \\| 3\\.3\\.0 \\| `a66afc919befbb6b8e5a038d39ee76759959687c` \\|$")
	if !want.MatchString(readme) {
		t.Error("README compatibility table does not show 0.1.x <-> go.laravel.com v0.1.x <-> PHP 3.3.0 @ a66afc9")
	}
}
