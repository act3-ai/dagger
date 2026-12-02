// Yamllint is a utility that lints YAML files without needing to download locally with pip or homebrew.

// It provides nearly all functionality given by yamllint by accepting a source directory or file.
//  See https://github.com/adrienverge/yamllint for more information.

package main

import (
	"context"
	"dagger/yamllint/internal/dagger"
	wolfi "dagger/yamllint/internal/dagger/clients/wolfi"
	"fmt"
	"slices"
	"strings"

	core "dagger.io/dagger/core"
)

type Yamllint struct {
	// +private
	Base *dagger.Container

	// +private
	Command []string
}

func New(ctx context.Context,
	// The current workspace, auto-populated by Dagger.
	ws *dagger.Workspace,
	// optional src directory to scan. Default scans the Workspace root directory
	// +optional
	src *dagger.Directory,
	// Custom container to use as a base container. Must have 'yamllint' available on PATH.
	// +optional
	base *dagger.Container,

	// Version of yamllint to use, defaults to latest version available to apk.
	// +optional
	// +default="latest"
	version string,

	// Configuration file.
	// +optional
	config *dagger.File,

	// format of yamllint output.
	// +optional
	// +default=auto
	format string,

	// extra args to pass to yamllint
	// +optional
	extraArgs string,
) *Yamllint {
	if base == nil {
		// https://pkgs.alpinelinux.org/package/edge/community/x86_64/yamllint
		pkg := "yamllint"
		if version != "latest" {
			pkg = fmt.Sprintf("%s=%s", pkg, version)
		}
		base = wolfi.New().
			Container(
				wolfi.WolfiContainerOpts{
					Packages: []string{pkg},
				},
			)
	}

	args := []string{"yamllint"}

	if config != nil {
		const cfgPath = "/etc/yamllint/config.yml"
		base = base.WithMountedFile(cfgPath, config)
		args = append(args, "--config-file", cfgPath)
	}

	if format != "auto" {
		args = append(args, "--format", format)
	}

	if extraArgs != "" {
		args = append(args, extraArgs)
	}

	const srcDir = "/work/src"

	if src == nil {
		src = ws.Directory("/", core.WorkspaceDirectoryOpts{Include: []string{"**/*.yaml", "**/*.yml", "**/.yamllint*", "**/.yamlignore*"}, Gitignore: true})
	}

	base = base.
		WithWorkdir(srcDir).
		WithMountedDirectory(srcDir, src)

	return &Yamllint{
		Base:    base,
		Command: args,
	}
}

// Runs yamllint with all previously provided 'with' options. Returns a container.
func (y *Yamllint) Lint() *dagger.Container {
	cmd := y.Command
	cmd = append(cmd, ".")

	return y.Base.
		WithExec(cmd, dagger.ContainerWithExecOpts{Expect: dagger.ReturnTypeAny})

}

// Runs yamllint with all previously provided 'with' options and fails on any errors.
//
// +check
func (y *Yamllint) Check(ctx context.Context) error {
	ctr, err := y.Lint().Sync(ctx)

	if err != nil {
		return err
	}

	exitCode, err := ctr.ExitCode(ctx)
	if err != nil {
		return err
	}

	if exitCode != 0 {
		stdout, _ := ctr.Stdout(ctx)
		stderr, _ := ctr.Stderr(ctx)
		output := strings.TrimSpace(stdout + "\n" + stderr)
		return fmt.Errorf("yamllint failed (exit %d):\n%s", exitCode, output)
	}

	return nil

}

// Runs 'yamllint' with all previously provided 'with' options and returns a report file.
func (y *Yamllint) Report(
	// Output format. Supported values: 'parsable',' standard', 'colored', 'github', or 'auto'.
	// +optional
	// +default="auto"
	format string,

	// Additional arguments to pass to yamllint, without 'yamllint' itself.
	// +optional
	extraArgs []string,
) *dagger.File {
	cmd := y.Command
	cmd = append(cmd, extraArgs...)
	cmd = append(cmd, "--format", format, ".")

	ctr := y.Base.
		WithExec(cmd, dagger.ContainerWithExecOpts{
			Expect:         dagger.ReturnTypeAny,
			RedirectStdout: "yamllint-results.txt"})

	return ctr.File("yamllint-results.txt")

}

// List YAML files that can be linted.
//
// e.g. 'yamllint --list-files'.
func (y *Yamllint) ListFiles(ctx context.Context) ([]string, error) {
	cmd := y.Command
	cmd = append(cmd, "--list-files", ".")
	out, err := y.Base.WithExec(cmd).
		Stdout(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing yaml files: %w", err)
	}

	files := strings.Split(out, "\n")
	return slices.DeleteFunc(files, func(s string) bool {
		return s == ""
	}), nil
}

// Return non-zero exit code on warnings as well as errors.
//
// e.g. 'yamllint --strict'.
func (y *Yamllint) WithStrict() *Yamllint {
	y.Command = append(y.Command, "--strict")
	return y
}

// Output only error level problems.
//
// e.g. 'yamllint --no-warnings'.
func (y *Yamllint) WithNoWarnings() *Yamllint {
	y.Command = append(y.Command, "--no-warnings")
	return y
}
