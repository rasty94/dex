package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type execArgs struct {
	gomplate    bool
	argPrefixes []string
}

func TestRun(t *testing.T) {
	tests := []struct {
		name         string
		args         []string
		execReturns  error
		whichReturns string
		wantExecArgs execArgs
		wantErr      error
	}{
		{
			name:         "executable not dex",
			args:         []string{"tuna", "fish"},
			wantExecArgs: execArgs{gomplate: false, argPrefixes: []string{"tuna", "fish"}},
		},
		{
			name:         "executable is full path to dex",
			args:         []string{"/usr/local/bin/dex", "marshmallow", "zelda"},
			whichReturns: "/usr/local/bin/dex",
			wantExecArgs: execArgs{gomplate: false, argPrefixes: []string{"/usr/local/bin/dex", "marshmallow", "zelda"}},
		},
		{
			name:         "command is not serve",
			args:         []string{"dex", "marshmallow", "zelda"},
			wantExecArgs: execArgs{gomplate: false, argPrefixes: []string{"dex", "marshmallow", "zelda"}},
		},
		{
			name:         "no templates",
			args:         []string{"dex", "serve", "config.yaml.not-a-template"},
			wantExecArgs: execArgs{gomplate: false, argPrefixes: []string{"dex", "serve", "config.yaml.not-a-template"}},
		},
		{
			name:         "no templates",
			args:         []string{"dex", "serve", "config.yaml.not-a-template"},
			wantExecArgs: execArgs{gomplate: false, argPrefixes: []string{"dex", "serve", "config.yaml.not-a-template"}},
		},
		{
			name:         ".tpl template",
			args:         []string{"dex", "serve", "config.tpl"},
			wantExecArgs: execArgs{gomplate: true, argPrefixes: []string{"dex", "serve", "/tmp/dex.config.yaml-"}},
		},
		{
			name:         ".tmpl template",
			args:         []string{"dex", "serve", "config.tmpl"},
			wantExecArgs: execArgs{gomplate: true, argPrefixes: []string{"dex", "serve", "/tmp/dex.config.yaml-"}},
		},
		{
			name:         ".yaml template",
			args:         []string{"dex", "serve", "some/path/config.yaml"},
			wantExecArgs: execArgs{gomplate: true, argPrefixes: []string{"dex", "serve", "/tmp/dex.config.yaml-"}},
		},
		{
			// A bare "dex" used to index args[1] and panic.
			name:         "dex with no subcommand",
			args:         []string{"dex"},
			wantExecArgs: execArgs{gomplate: false, argPrefixes: []string{"dex"}},
		},
		{
			// The dashboard config carries the same kind of secrets as dex's, so
			// it gets the same environment substitution.
			name:         "dashboard config is templated",
			args:         []string{"dex-dashboard", "--config", "/etc/dex/config.dashboard.docker.yaml"},
			wantExecArgs: execArgs{gomplate: true, argPrefixes: []string{"dex-dashboard", "--config", "/tmp/dex.config.yaml-"}},
		},
		{
			name:         "dashboard by full path",
			args:         []string{"/usr/local/bin/dex-dashboard", "--config", "/etc/dex/config.dashboard.docker.yaml"},
			whichReturns: "/usr/local/bin/dex-dashboard",
			wantExecArgs: execArgs{gomplate: true, argPrefixes: []string{"/usr/local/bin/dex-dashboard", "--config", "/tmp/dex.config.yaml-"}},
		},
		{
			// which() returning "" for an unknown command must not match an empty
			// argument into a templating path.
			name:         "unknown command with empty which",
			args:         []string{"", "serve", "config.yaml"},
			whichReturns: "",
			wantExecArgs: execArgs{gomplate: false, argPrefixes: []string{"", "serve", "config.yaml"}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var gotExecArgs []string
			var runsGomplate bool

			fakeExec := func(args ...string) error {
				gotExecArgs = append(args, gotExecArgs...)
				return test.execReturns
			}

			// Real which() resolves each name separately: asking for "dex" cannot
			// hand back the dashboard's path. A fake that answers the same for
			// every name would let one command match another's branch.
			fakeWhich := func(name string) string {
				if test.whichReturns != "" && strings.HasSuffix(test.whichReturns, "/"+name) {
					return test.whichReturns
				}
				return ""
			}

			fakeGomplate := func(file string) (string, error) {
				runsGomplate = true
				return "/tmp/dex.config.yaml-", nil
			}

			gotErr := run(test.args, fakeExec, fakeWhich, fakeGomplate)
			if (test.wantErr == nil) != (gotErr == nil) {
				t.Errorf("wanted error %s, got %s", test.wantErr, gotErr)
			}

			if !execArgsMatch(test.wantExecArgs, runsGomplate, gotExecArgs) {
				t.Errorf("wanted exec args %+v (running gomplate: %+v), got %+v (running gomplate: %+v)",
					test.wantExecArgs.argPrefixes, test.wantExecArgs.gomplate, gotExecArgs, runsGomplate)
			}
		})
	}
}

func execArgsMatch(wantExecArgs execArgs, gomplate bool, gotExecArgs []string) bool {
	if wantExecArgs.gomplate != gomplate {
		return false
	}
	for i := range wantExecArgs.argPrefixes {
		if !strings.HasPrefix(gotExecArgs[i], wantExecArgs.argPrefixes[i]) {
			return false
		}
	}
	return true
}

// The rendered config is a snapshot; dex needs the template's path to render
// it again on reload. A relative path would break once gomplate runs elsewhere.
func TestRunExportsTemplatePath(t *testing.T) {
	t.Setenv(configTemplateEnv, "")
	noop := func(...string) error { return nil }
	noWhich := func(string) string { return "" }
	gomplate := func(string) (string, error) { return "/tmp/dex.config.yaml-1", nil }

	require := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	require(run([]string{"dex", "serve", "some/path/config.yaml"}, noop, noWhich, gomplate))
	want, err := filepath.Abs("some/path/config.yaml")
	require(err)
	if got := os.Getenv(configTemplateEnv); got != want {
		t.Errorf("%s = %q, want %q", configTemplateEnv, got, want)
	}

	t.Setenv(configTemplateEnv, "")
	require(run([]string{"dex", "version"}, noop, noWhich, gomplate))
	if got := os.Getenv(configTemplateEnv); got != "" {
		t.Errorf("%s set without templating: %q", configTemplateEnv, got)
	}
}

func TestHealthcheck(t *testing.T) {
	serve := func(status int) *httptest.Server {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(status)
		}))
		t.Cleanup(s.Close)
		return s
	}
	ok := serve(http.StatusOK)
	broken := serve(http.StatusInternalServerError)
	gone := serve(http.StatusOK)
	gone.Close()

	tests := []struct {
		name     string
		args     []string
		wantCode int
	}{
		{name: "2xx", args: []string{ok.URL + "/healthz"}, wantCode: 0},
		{name: "500", args: []string{broken.URL + "/healthz"}, wantCode: 1},
		{name: "unreachable", args: []string{gone.URL + "/healthz"}, wantCode: 1},
		{name: "no url", args: nil, wantCode: 1},
		{name: "extra argument", args: []string{ok.URL + "/healthz", "extra"}, wantCode: 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var stderr bytes.Buffer
			if got := healthcheck(test.args, &stderr); got != test.wantCode {
				t.Errorf("healthcheck(%q) = %d, want %d (stderr: %q)", test.args, got, test.wantCode, stderr.String())
			}
			if test.wantCode != 0 && strings.Count(stderr.String(), "\n") != 1 {
				t.Errorf("failure should print one stderr line, got %q", stderr.String())
			}
		})
	}
}

// Anything but a leading "healthcheck" must keep the old path: templating and exec.
func TestNormalArgsSkipHealthcheck(t *testing.T) {
	t.Setenv(configTemplateEnv, "")
	args := []string{"dex", "serve", "config.yaml"}
	if isHealthcheck(args) {
		t.Fatalf("isHealthcheck(%q) = true, want false", args)
	}

	var gotExecArgs []string
	fakeExec := func(args ...string) error {
		gotExecArgs = args
		return nil
	}
	noWhich := func(string) string { return "" }
	gomplateRan := false
	fakeGomplate := func(string) (string, error) {
		gomplateRan = true
		return "rendered.yaml", nil
	}

	if err := run(args, fakeExec, noWhich, fakeGomplate); err != nil {
		t.Fatal(err)
	}
	if !gomplateRan {
		t.Error("dex serve config.yaml was not templated")
	}
	if want := []string{"dex", "serve", "rendered.yaml"}; strings.Join(gotExecArgs, " ") != strings.Join(want, " ") {
		t.Errorf("exec args = %q, want %q", gotExecArgs, want)
	}
}
