package main

import (
	"context"
	"fmt"
	"path"
	"strings"

	"dagger/kubeconform/helpers"

	"dagger.io/dagger/core"
)

type Kubeconform struct {
	// +private
	Paths []string
	// +private
	Crds *core.Directory
	// +private
	VerboseOutput bool
	// +private
	Overlay *core.Directory
	// +private
	EnableHelm bool
}

func New(
	// Kustomization directories to validate. Bare patterns include, "!"-prefixed patterns exclude (excludes win regardless of order).
	// A name or "name/**" matches that directory and anything below it; "*" and "**" match all; "!**" matches none.
	// A list of only exclusions starts from all discovered roots.
	//
	// +optional
	paths []string,
	// Directory containing CRD definitions (.yaml) to validate with.
	//
	// +optional
	crds *core.Directory,
	// Directory to overlay over the workspace source.
	//
	// +optional
	overlay *core.Directory,
	// Enables kustomize to use helmChartGenerator with `kubectl --enable-helm`
	//
	// +optional
	enableHelm bool,
	// Enable verbose logging.
	//
	// +optional
	verboseOutput bool,

) *Kubeconform {
	return &Kubeconform{
		Paths:         paths,
		Crds:          crds,
		VerboseOutput: verboseOutput,
		Overlay:       overlay,
		EnableHelm:    enableHelm,
	}
}

// finds all kustomizations in the workspace and excludes any kustomize components from the list
func (m *Kubeconform) Kustomizations(ctx context.Context, ws *core.Workspace) (*Kustomizations, error) {
	// Build src first (Gitignore: true + overlays applied)
	src := ws.Directory("/", core.WorkspaceDirectoryOpts{Gitignore: true})
	if m.Overlay != nil {
		src = src.WithDirectory(".", m.Overlay)
	}

	// Find any kustomize components to exclude
	componentMatches, err := ws.Search(ctx, "kind: Component", core.WorkspaceSearchOpts{
		Literal:     true,
		FilesOnly:   true,
		Globs:       []string{"**/kustomization.yaml", "kustomization.yaml"},
		SkipIgnored: true,
		SkipHidden:  true,
	})
	if err != nil {
		return nil, err
	}
	excludeSet := make(map[string]bool, len(componentMatches))
	for _, match := range componentMatches {
		filePath, err := match.FilePath(ctx)
		if err != nil {
			return nil, err
		}
		dir := path.Clean(path.Dir(strings.TrimPrefix(filePath, "/")))
		excludeSet[dir] = true
	}
	// This is a workaround to a dagger bug with ws.Search where SkipIgnore does not work
	// Single Glob against src guarantees exact agreement with Gitignore: true
	matches, err := src.Glob(ctx, "**/kustomization.yaml")
	if err != nil {
		return nil, err
	}

	roots := make([]string, 0, len(matches))
	seen := make(map[string]bool, len(matches))
	for _, match := range matches {
		dir := path.Clean(path.Dir(strings.TrimPrefix(match, "/")))
		if !excludeSet[dir] && !seen[dir] {
			seen[dir] = true
			roots = append(roots, dir)
		}
	}

	// Apply user scoping patterns from dagger.toml
	roots = helpers.FilterByScope(roots, m.Paths)

	return &Kustomizations{
		Paths:         roots,
		Source:        src,
		Crds:          m.Crds,
		VerboseOutput: m.VerboseOutput,
		EnableHelm:    m.EnableHelm,
	}, nil
}

// Kustomizations, keyed by directory path.
//
// +collection
type Kustomizations struct {
	// kustomization paths, relative to the workspace root.
	//
	// +keys
	Paths []string

	// +private
	Source *core.Directory

	// +private
	Crds *core.Directory

	// +private
	EnableHelm bool

	// +private
	VerboseOutput bool
}

// Renders all kustomizations in this collection into a single Directory of YAML files.
func (k *Kustomizations) Build() *core.Directory {
	return kustomizeBuild(k.Source, k.Paths, k.EnableHelm)
}

// Builds and validates every kustomization in this collection.
func (k *Kustomizations) ValidateAll(
	ctx context.Context,
) error {
	manifests := k.Build()
	return validateManifests(ctx, manifests, k.Crds, k.VerboseOutput)
}

// A kustomization
type Kustomization struct {
	// kustomization path, relative to the workspace root.
	Path string

	// +private
	Source *core.Directory

	// +private
	Crds *core.Directory

	// +private
	EnableHelm bool

	// +private
	VerboseOutput bool
}

// The kustomization target by its directory path.
//
// +get
func (k *Kustomizations) Kustomization(path string) *Kustomization {
	return &Kustomization{Path: path, Source: k.Source, Crds: k.Crds, EnableHelm: k.EnableHelm, VerboseOutput: k.VerboseOutput}
}

// Build renders this single kustomization into a Directory containing its YAML output.
func (k *Kustomization) Build() *core.Directory {
	return kustomizeBuild(k.Source, []string{k.Path}, k.EnableHelm)
}

// Builds and validates a single kustomization.
//
// +check
func (k *Kustomization) Validate(
	ctx context.Context,
) error {
	manifests := k.Build()
	return validateManifests(ctx, manifests, k.Crds, k.VerboseOutput)
}

// validates a directory of Kubernetes manifests against standard and CRD schemas.
func validateManifests(
	ctx context.Context,
	// directory of kubernetes manifests to validate
	manifests *core.Directory,
	// Directory containing CRD definitions to validate with.
	// Must be in .yaml format
	crds *core.Directory,
	// enable verbose logging
	verboseOutput bool,
) error {
	validateCtr := bashCtr().
		WithDirectory("/manifests", manifests)

	args := []string{
		"/kubeconform",
		"-strict",
		"-skip", "CustomResourceDefinition",
		"-summary",
		"-schema-location", "default",
	}

	if verboseOutput {
		args = append(args, "-verbose")
	}

	// convert crds to openapi2 schemas and validate with them if provided
	if crds != nil {
		schemasDir := convertCrdsToSchemas(crds)
		validateCtr = validateCtr.WithDirectory("/schemas", schemasDir)
		args = append(args, "-schema-location", "/schemas/{{ .ResourceKind }}-{{ .Group }}-{{ .ResourceAPIVersion }}.json")
	}

	args = append(args,
		"-schema-location",
		"https://raw.githubusercontent.com/datreeio/CRDs-catalog/main/{{.Group}}/{{.ResourceKind}}_{{.ResourceAPIVersion}}.json",
		"/manifests/.",
	)

	_, err := validateCtr.
		WithExec(args).Sync(ctx)

	return err
}

// builds rendered Kubernetes manifests for specified paths using `kubectl kustomize`.
// Returns a directory containing the rendered .yaml files.
func kustomizeBuild(
	src *core.Directory,
	// Relative paths in src containing kustomization files to build and validate
	// ex. --paths="overlays/dev,overlays/prod"
	paths []string,
	enableHelm bool) *core.Directory {

	ctr := core.NewContainer().
		From("bitnami/kubectl").
		WithDirectory("/src", src, core.ContainerWithDirectoryOpts{Owner: "1001"}).
		WithWorkdir("/src").
		WithDirectory("/out", core.NewDirectory())

	baseArgs := []string{"kubectl", "kustomize"}

	if enableHelm {
		helm := core.NewContainer().
			From("alpine/helm:latest").
			File("/usr/bin/helm")

		ctr = ctr.WithFile("/usr/local/bin/helm", helm)
		baseArgs = append(baseArgs, "--enable-helm")
	}

	for _, p := range paths {
		name := strings.ReplaceAll(p, "/", "_")
		if name == "." {
			name = "root"
		}
		outFile := fmt.Sprintf("/out/%s.yaml", name)
		ctr = ctr.WithExec(append(baseArgs, p), core.ContainerWithExecOpts{
			RedirectStdout: outFile,
		})
	}

	return ctr.Directory("/out")

}

// helper container so that bash is accessible
func bashCtr() *core.Container {

	kcCtr := core.NewContainer().
		From("ghcr.io/yannh/kubeconform:latest")

	return core.NewContainer().From("cgr.dev/chainguard/bash").
		WithFile("/kubeconform", kcCtr.File("/kubeconform")).
		WithFile("/openapi2jsonschema", kcCtr.File("/openapi2jsonschema")).
		WithEnvVariable("FILENAME_FORMAT", "{kind}-{fullgroup}-{version}")

}

// helper to generate openapi2jsonschemas from a crd
func convertCrdsToSchemas(crds *core.Directory) *core.Directory {
	return bashCtr().
		WithWorkdir("/schemas").
		WithDirectory("/crds/", crds).
		// converts all crds to openapi2jsonschema
		WithExec([]string{"/bin/bash", "-c", "/openapi2jsonschema /crds/*.yaml"}).
		// return the generated JSON schemas
		Directory("/schemas")
}
