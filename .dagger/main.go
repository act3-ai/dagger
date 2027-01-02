// A CI/Release module for releasing modules in this repo.
// This module is internal use only and not for use outside of that.

package main

import (
	"context"
	"dagger/ci/internal/dagger/clients/release"

	"dagger.io/dagger/core"
)

type Ci struct {
	GithubToken *core.Secret
	Module      string
}

func New(
	githubToken *core.Secret,
	module string,
) *Ci {

	return &Ci{
		GithubToken: githubToken,
		Module:      module,
	}
}

func (m *Ci) TestCrds(ws *core.Workspace) *core.Directory {
	return ws.Directory("/.dagger/testdata/crds")
}

func (m *Ci) PrepareRelease(ctx context.Context, ws *core.Workspace,
) (*core.Changeset, error) {

	version, err := release.New(ws).
		Version(ctx, release.ReleaseVersionOpts{WorkingDir: m.Module, GitHubToken: m.GithubToken})
	if err != nil {
		return nil, err
	}

	release := release.New(ws).
		Prepare(version, release.ReleasePrepareOpts{WorkingDir: m.Module, GitHubToken: m.GithubToken})
	return release, nil
}

func (m *Ci) PublishRelease(ctx context.Context, ws *core.Workspace,
	version string,
) (string, error) {
	tag := m.Module + "/v" + version
	notesPath := m.Module + "/releases/v" + version + ".md"
	notesFile := ws.Git().Head().Tree().File(notesPath)

	return release.New(ws).
		CreateGitHub(ctx,
			"act3-ai/dagger",
			m.GithubToken,
			tag,
			notesFile,
			release.ReleaseCreateGitHubOpts{Title: tag})
}

func (m *Ci) Overlay() *core.Directory {
	return core.NewDirectory().
		WithNewFile("kubeconform/testdata/kustomize/secret.private", "bogus")
}

// func (m *Ci) UpgradeDagger() *core.Changeset {
// 	src := m.GitRef.Tree()
// 	after := dag.Container().From("registry.dagger.io/engine:latest").
// 		WithDirectory("/src", src).
// 		WithWorkdir(filepath.Join("/src", m.Module)).
// 		WithExec([]string{"dagger", "develop"}, core.ContainerWithExecOpts{ExperimentalPrivilegedNesting: true}).
// 		WithExec([]string{"dagger", "develop", "-m=tests"}, core.ContainerWithExecOpts{ExperimentalPrivilegedNesting: true}).
// 		Directory("/src").Filter(core.DirectoryFilterOpts{Gitignore: true})

// 	return after.Changes(src)
// }
