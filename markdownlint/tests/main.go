// A generated module for Tests functions
//
// This module has been generated via dagger init and serves as a reference to
// basic module structure as you get started with Dagger.
//
// Two functions have been pre-created. You can modify, delete, or add to them,
// as needed. They demonstrate usage of arguments and return types using simple
// echo and grep commands. The functions can be called from the dagger CLI or
// from one of the SDKs.
//
// The first line in this comment block is a short description line and the
// rest is a long description with more detail on the module's purpose or usage,
// if appropriate. All modules should have a short description.

package main

import (
	"context"
	"dagger/tests/internal/dagger"

	markdownlint "dagger/tests/internal/dagger/clients/markdownlint"

	"dagger.io/dagger/core"
)

type Tests struct{}

// helper
func (t *Tests) srcDir() *dagger.Directory {
	src := core.NewCurrentModule().
		Source().
		Directory("testdata").
		Filter(dagger.DirectoryFilterOpts{Exclude: []string{"err.md"}})

	return src
}

// +check
// run markdownlint
func (t *Tests) Lint(ctx context.Context, ws *dagger.Workspace,
) error {

	_, err := markdownlint.New(ws, markdownlint.MarkdownlintOpts{Src: t.srcDir()}).Lint().Sync(ctx)

	return err

}

// +check
// Run markdownlint autofix
func (t *Tests) AutoFix(ctx context.Context, ws *dagger.Workspace) error {
	empty, err := markdownlint.New(ws, markdownlint.MarkdownlintOpts{Src: t.srcDir()}).Fix().IsEmpty(ctx)

	if !empty {
		return err
	}
	return nil
}
