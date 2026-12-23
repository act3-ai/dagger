// A CI/Release module for releasing modules in this repo.
// This module is internal use only and not for use outside of that.

package main

import (
	"context"
	"dagger/ci/internal/dagger"
	"dagger/ci/internal/dagger/clients/release"
	"fmt"

	core "dagger.io/dagger/core"
)

type Ci struct {
	GithubToken *dagger.Secret
	Module      string
}

func New(
	githubToken *dagger.Secret,
	module string,
) *Ci {

	return &Ci{
		GithubToken: githubToken,
		Module:      module,
	}
}

const (
	repo = "act3-ai/dagger"
)

func (m *Ci) PrepareRelease(ctx context.Context, ws *core.Workspace,
) (*dagger.Changeset, error) {

	version, err := release.New(ws).
		Version(ctx, release.ReleaseVersionOpts{WorkingDir: m.Module, GitHubToken: m.GithubToken})
	if err != nil {
		return nil, fmt.Errorf("%s", err)
	}

	fmt.Printf("Version bump found: %s", version)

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

	r, err := release.New(ws).
		CreateGitHub(ctx,
			repo,
			m.GithubToken,
			tag,
			notesFile,
			release.ReleaseCreateGitHubOpts{Title: tag})

	if err != nil {
		return "", fmt.Errorf("%s", err)
	}

	return r, nil
}

func (m *Ci) Overlay() *core.Directory {
	return core.NewDirectory().
		WithNewFile("kubeconform/testdata/kustomize/secret.private", "bogus")
}

// func (m *Ci) UpgradeDagger() *dagger.Changeset {
// 	src := m.GitRef.Tree()
// 	after := dag.Container().From("registry.dagger.io/engine:latest").
// 		WithDirectory("/src", src).
// 		WithWorkdir(filepath.Join("/src", m.Module)).
// 		WithExec([]string{"dagger", "develop"}, dagger.ContainerWithExecOpts{ExperimentalPrivilegedNesting: true}).
// 		WithExec([]string{"dagger", "develop", "-m=tests"}, dagger.ContainerWithExecOpts{ExperimentalPrivilegedNesting: true}).
// 		Directory("/src").Filter(dagger.DirectoryFilterOpts{Gitignore: true})

// 	return after.Changes(src)
// }
