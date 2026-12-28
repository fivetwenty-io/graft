// Package ci checks the release workflow and the script that installs its
// tools.
package ci

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/goccy/go-yaml"
)

const installScript = "install-release-tools.sh"

type workflow struct {
	Jobs map[string]struct {
		RunsOn    any `yaml:"runs-on"`
		Container any `yaml:"container"`
		Steps     []struct {
			Uses string `yaml:"uses"`
			Run  string `yaml:"run"`
		} `yaml:"steps"`
	} `yaml:"jobs"`
}

func read(t *testing.T, path string) string {
	t.Helper()

	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	return string(b)
}

// TestReleaseJobsStartClean checks that every release job runs on a fresh
// machine without a container, uses no action but the pinned checkout, and
// installs Go and verifies the modules before it runs anything with them.
func TestReleaseJobsStartClean(t *testing.T) {
	t.Parallel()

	var w workflow
	if err := yaml.Unmarshal([]byte(read(t, "../../.github/workflows/release.yml")), &w); err != nil {
		t.Fatal(err)
	}

	if len(w.Jobs) == 0 {
		t.Fatal("the workflow has no jobs")
	}

	checkout := regexp.MustCompile(`^actions/checkout@[0-9a-f]{40}$`)
	needsModules := regexp.MustCompile(`(?m)^\s*(go (run|build|test|vet|install)|make|goreleaser) `)

	for name, job := range w.Jobs {
		if job.RunsOn != "ubuntu-24.04" || job.Container != nil {
			t.Errorf("job %s doesn't run on ubuntu-24.04 itself", name)
		}

		installed, verified := false, false

		for _, s := range job.Steps {
			if s.Uses != "" && !checkout.MatchString(s.Uses) {
				t.Errorf("job %s uses %s, which isn't the pinned checkout", name, s.Uses)
			}

			if strings.HasPrefix(s.Run, "bash scripts/ci/"+installScript+" ") {
				installed = true
			}

			if installed && strings.TrimSpace(s.Run) == "go mod download\ngo mod verify" {
				verified = true
			}

			if needsModules.MatchString(s.Run) && !verified {
				t.Errorf("job %s runs %q before it verifies the modules", name, s.Run)
			}
		}

		if !verified {
			t.Errorf("job %s never verifies the modules", name)
		}
	}
}

// TestReleaseUsesTheGoVersionOfGoMod keeps the pinned archive and go.mod on
// the same Go version, so a change to one can't leave the other behind.
func TestReleaseUsesTheGoVersionOfGoMod(t *testing.T) {
	t.Parallel()

	mod := regexp.MustCompile(`(?m)^go (\S+)$`).FindStringSubmatch(read(t, "../../go.mod"))
	pin := regexp.MustCompile(`(?m)^go_version=(\S+)$`).FindStringSubmatch(read(t, installScript))

	if mod == nil || pin == nil || mod[1] != pin[1] {
		t.Errorf("go.mod names %q and %s names %q", mod, installScript, pin)
	}
}

// TestInstallChecksEachArchive runs the script with a stand-in for the
// download. A good archive is unpacked and put on the job's path, and one
// with another digest is refused before anything is unpacked.
func TestInstallChecksEachArchive(t *testing.T) {
	t.Parallel()

	if runtime.GOOS == "windows" {
		t.Skip("the script runs on Linux runners only")
	}

	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash isn't installed")
	}

	for _, good := range []bool{true, false} {
		dir := t.TempDir()
		bin := filepath.Join(dir, "bin")
		fake := func(name, body string) {
			//nolint:gosec // the stand-in has to be executable
			if err := os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\n"+body+"\n"), 0o700); err != nil {
				t.Fatal(err)
			}
		}

		if err := os.Mkdir(bin, 0o700); err != nil {
			t.Fatal(err)
		}

		fake("uname", `case "$1" in -s) echo Linux ;; -m) echo x86_64 ;; esac`)
		fake("curl", `echo "$*" >>"$FAKE_DIR/urls"
while [ $# -gt 0 ]; do if [ "$1" = -o ]; then out="$2"; fi; shift; done
mkdir -p "$FAKE_DIR/tree/go/bin"
echo tool >"$FAKE_DIR/tree/go/bin/go"
echo tool >"$FAKE_DIR/tree/goreleaser"
tar -czf "$out" -C "$FAKE_DIR/tree" .`)
		// The stand-in accepts only a digest that the script itself names.
		fake("sha256sum", `read -r digest _
[ "$FAKE_GOOD" = true ] && grep -q "_sha256=$digest\$" `+installScript)

		tools, path := filepath.Join(dir, "tools"), filepath.Join(dir, "path")
		cmd := exec.CommandContext(t.Context(), bash, installScript, tools, "go", "goreleaser")
		cmd.Env = append(os.Environ(),
			"PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"),
			"FAKE_DIR="+dir, "GITHUB_PATH="+path, "FAKE_GOOD=false")

		if good {
			cmd.Env = append(cmd.Env, "FAKE_GOOD=true")
		}

		out, err := cmd.CombinedOutput()
		_, statErr := os.Stat(tools)

		if !good {
			if err == nil || !bytes.Contains(out, []byte("does not have the pinned SHA-256")) || statErr == nil {
				t.Errorf("an archive with another digest: %v, %s, and unpacked: %v", err, out, statErr == nil)
			}

			continue
		}

		if err != nil {
			t.Fatalf("a good archive: %v, %s", err, out)
		}

		want := []string{filepath.Join(tools, "go", "go", "bin"), filepath.Join(tools, "goreleaser") + "/."}
		if got := strings.Fields(read(t, path)); !slices.Equal(got, want) {
			t.Errorf("the job's path gets %q, want %q", got, want)
		}

		for _, f := range []string{"go/go/bin/go", "goreleaser/goreleaser"} {
			if _, err := os.Stat(filepath.Join(tools, f)); err != nil {
				t.Error(err)
			}
		}

		urls := read(t, filepath.Join(dir, "urls"))
		if !strings.Contains(urls, "https://go.dev/dl/go") || !strings.Contains(urls, "/goreleaser_Linux_x86_64.tar.gz") {
			t.Errorf("the script downloaded %s", urls)
		}
	}
}
