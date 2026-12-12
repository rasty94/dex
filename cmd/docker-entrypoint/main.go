// Package main provides a utility program to launch the Dex container process with an optional
// templating step (provided by gomplate).
//
// This was originally written as a shell script, but we rewrote it as a Go program so that it could
// run as a raw binary in a distroless container.
package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// configTemplateEnv carries the path of the template the config was rendered
// from. dex serve reads it on reload; keep the name in sync with cmd/dex.
const configTemplateEnv = "DEX_CONFIG_TEMPLATE"

// healthcheckTimeout bounds the whole probe, body included.
const healthcheckTimeout = 3 * time.Second

func main() {
	// Note that this docker-entrypoint program is args[0], and it is provided with the true process
	// args.
	args := os.Args[1:]
	if isHealthcheck(args) {
		os.Exit(healthcheck(args[1:], os.Stderr))
	}
	if len(args) == 0 {
		fmt.Println("error: no args passed to entrypoint")
		os.Exit(1)
	}

	if err := run(args, realExec, realWhich, realGomplate); err != nil {
		fmt.Println("error:", err.Error())
		os.Exit(1)
	}
}

// isHealthcheck reports whether args invoke the healthcheck subcommand. Only the
// first argument counts, so "dex healthcheck" still goes to dex.
func isHealthcheck(args []string) bool {
	return len(args) > 0 && args[0] == "healthcheck"
}

// healthcheck GETs the single URL in args and returns 0 for a 2xx response and
// 1 otherwise. It is the container probe: the distroless image has no shell,
// wget or curl.
func healthcheck(args []string, stderr io.Writer) int {
	if len(args) != 1 {
		fmt.Fprintln(stderr, "usage: docker-entrypoint healthcheck <url>")
		return 1
	}
	client := &http.Client{Timeout: healthcheckTimeout}
	resp, err := client.Get(args[0])
	if err != nil {
		fmt.Fprintf(stderr, "healthcheck failed: %v\n", err)
		return 1
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		fmt.Fprintf(stderr, "healthcheck failed: %s answered %s\n", args[0], resp.Status)
		return 1
	}
	return 0
}

func realExec(args ...string) error {
	argv0, err := exec.LookPath(args[0])
	if err != nil {
		return fmt.Errorf("cannot lookup path for command %s: %w", args[0], err)
	}

	if err := syscall.Exec(argv0, args, os.Environ()); err != nil {
		return fmt.Errorf("cannot exec command %s (%q): %w", args, argv0, err)
	}

	return nil
}

func realWhich(path string) string {
	fullPath, err := exec.LookPath(path)
	if err != nil {
		return ""
	}
	return fullPath
}

func realGomplate(path string) (string, error) {
	tmpFile, err := os.CreateTemp("/tmp", "dex.config.yaml-*")
	if err != nil {
		return "", fmt.Errorf("cannot create temp file: %w", err)
	}

	cmd := exec.Command("gomplate", "-f", path, "-o", tmpFile.Name())
	// TODO(nabokihms): Workaround to run gomplate from a non-root directory in distroless images
	//   gomplate tries to access CWD on start, see: https://github.com/hairyhenderson/gomplate/pull/2202
	cmd.Dir = "/etc/dex"

	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("error executing gomplate: %w, (output: %q)", err, string(output))
	}

	return tmpFile.Name(), nil
}

func run(args []string, execFunc func(...string) error, whichFunc func(string) string, gomplateFunc func(string) (string, error)) error {
	if !needsTemplating(args, whichFunc) {
		return execFunc(args...)
	}

	newArgs := []string{}
	for _, tplCandidate := range args {
		if hasSuffixes(tplCandidate, ".tpl", ".tmpl", ".yaml") {
			fileName, err := gomplateFunc(tplCandidate)
			if err != nil {
				return err
			}
			// The rendered file is a one-off copy. Tell the process where the
			// template lives so a config reload can render it again instead of
			// re-reading this snapshot.
			src, err := filepath.Abs(tplCandidate)
			if err != nil {
				return fmt.Errorf("cannot resolve config template path %s: %w", tplCandidate, err)
			}
			if err := os.Setenv(configTemplateEnv, src); err != nil {
				return err
			}

			newArgs = append(newArgs, fileName)
		} else {
			newArgs = append(newArgs, tplCandidate)
		}
	}

	return execFunc(newArgs...)
}

// needsTemplating reports whether this command takes a config file worth running
// through gomplate: "dex serve", and the dashboard, whose config carries the
// same kind of secrets and deserves the same environment substitution.
func needsTemplating(args []string, whichFunc func(string) string) bool {
	switch {
	case isCommand(args[0], "dex", whichFunc):
		// Only "serve" takes a config; every other subcommand is passed through.
		// The length check matters: a bare "dex" used to panic here.
		return len(args) > 1 && args[1] == "serve"
	case isCommand(args[0], "dex-dashboard", whichFunc):
		return true
	}
	return false
}

// isCommand matches an argument against a command name or its resolved path.
// An unresolvable name yields "", which must not match anything.
func isCommand(arg, name string, whichFunc func(string) string) bool {
	if arg == name {
		return true
	}
	full := whichFunc(name)
	return full != "" && arg == full
}

func hasSuffixes(s string, suffixes ...string) bool {
	for _, suffix := range suffixes {
		if strings.HasSuffix(s, suffix) {
			return true
		}
	}
	return false
}
