package build

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"strings"

	"github.com/nanoteck137/refinery/database"
)

type Request struct {
	Project database.Project

	// CloneURL may contain credentials. It must never be written to the log.
	CloneURL string

	RefType   string
	RefName   string
	CommitSha string
	ImageTag  string
	ImageName string

	RegistryUsername string
	RegistryPassword string

	// PromoteLatest is decided by the build service. It is only true when this
	// build is the newest tag and newer than the currently promoted version.
	PromoteLatest bool

	// WorkDir is the parent directory for the temporary workspace. Empty uses
	// the operating system temp directory.
	WorkDir string

	Log io.Writer
}

type Result struct {
	ImageRef       string
	ImageDigest    string
	PromotedLatest bool
}

type Runner interface {
	Run(ctx context.Context, req Request) (Result, error)
}

type HostRunner struct {
	logger *slog.Logger
}

func NewHostRunner(logger *slog.Logger) *HostRunner {
	return &HostRunner{
		logger: logger,
	}
}

func gitEnv() []string {
	env := os.Environ()

	return append(env,
		"GIT_CONFIG_SYSTEM=/dev/null",
		"GIT_CONFIG_GLOBAL=/dev/null",
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_TERMINAL_PROMPT=0",
	)
}

func (r *HostRunner) run(
	ctx context.Context,
	log io.Writer,
	dir string,
	name string,
	args ...string,
) error {
	cmd := exec.CommandContext(ctx, name, args...)
	if dir != "" {
		cmd.Dir = dir
	}
	cmd.Stdout = log
	cmd.Stderr = log

	return cmd.Run()
}

func (r *HostRunner) runCapture(
	ctx context.Context,
	log io.Writer,
	dir string,
	name string,
	args ...string,
) (string, error) {
	var stdout bytes.Buffer

	cmd := exec.CommandContext(ctx, name, args...)
	if dir != "" {
		cmd.Dir = dir
	}
	cmd.Stdout = io.MultiWriter(log, &stdout)
	cmd.Stderr = log

	err := cmd.Run()
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(stdout.String()), nil
}

func (r *HostRunner) Run(
	ctx context.Context,
	req Request,
) (Result, error) {
	workspace, err := os.MkdirTemp(req.WorkDir, "refinery-build-*")
	if err != nil {
		return Result{}, fmt.Errorf("create workspace: %w", err)
	}
	defer func() {
		if err := os.RemoveAll(workspace); err != nil {
			r.logger.Warn("remove workspace", "dir", workspace, "err", err)
		}
	}()

	logf := func(format string, args ...any) {
		fmt.Fprintf(req.Log, format+"\n", args...)
	}

	logf("==> Project: %s", req.Project.Name)
	logf("==> Repository: %s/%s", req.Project.RepoOwner, req.Project.RepoName)
	logf("==> Ref: %s %s", req.RefType, req.RefName)
	logf("==> Commit: %s", req.CommitSha)
	logf("==> Workspace: %s", workspace)
	logf("")

	cloneArgs := []string{"clone", "--depth", "1"}
	switch req.RefType {
	case database.BuildRefTag, database.BuildRefBranch:
		cloneArgs = append(cloneArgs, "--branch", req.RefName)
	}
	cloneArgs = append(cloneArgs, req.CloneURL, workspace)

	logf("==> Cloning repository")
	cloneCmd := exec.CommandContext(ctx, "git", cloneArgs...)
	cloneCmd.Env = gitEnv()
	cloneCmd.Stdout = req.Log
	cloneCmd.Stderr = req.Log
	if err := cloneCmd.Run(); err != nil {
		return Result{}, fmt.Errorf("git clone: %w", err)
	}

	if req.RefType == database.BuildRefCommit {
		logf("==> Fetching commit %s", req.CommitSha)

		fetchCmd := exec.CommandContext(
			ctx, "git", "fetch", "--depth", "1", "origin", req.CommitSha,
		)
		fetchCmd.Dir = workspace
		fetchCmd.Env = gitEnv()
		fetchCmd.Stdout = req.Log
		fetchCmd.Stderr = req.Log
		if err := fetchCmd.Run(); err != nil {
			return Result{}, fmt.Errorf("git fetch commit: %w", err)
		}

		checkoutCmd := exec.CommandContext(
			ctx, "git", "checkout", req.CommitSha,
		)
		checkoutCmd.Dir = workspace
		checkoutCmd.Env = gitEnv()
		checkoutCmd.Stdout = req.Log
		checkoutCmd.Stderr = req.Log
		if err := checkoutCmd.Run(); err != nil {
			return Result{}, fmt.Errorf("git checkout commit: %w", err)
		}
	}

	logf("")
	logf("==> Building %s", req.Project.NixTarget)

	nixOutput, err := r.runCapture(
		ctx,
		req.Log,
		workspace,
		"nix",
		"build",
		"--no-link",
		"--print-out-paths",
		"--log-format",
		"raw",
		req.Project.NixTarget,
	)
	if err != nil {
		return Result{}, fmt.Errorf("nix build: %w", err)
	}

	if nixOutput == "" {
		return Result{}, fmt.Errorf("nix build returned no output path")
	}

	fmt.Fprintln(req.Log)
	logf("==> Image archive: %s", nixOutput)
	logf("")

	imageRef := req.ImageName + ":" + req.ImageTag

	logf("==> Pushing %s", imageRef)

	err = r.copyImage(
		ctx,
		req,
		"docker-archive:"+nixOutput,
		"docker://"+imageRef,
	)
	if err != nil {
		return Result{}, fmt.Errorf("push image: %w", err)
	}

	result := Result{
		ImageRef: imageRef,
	}

	digest, err := r.inspectDigest(ctx, req, imageRef)
	if err != nil {
		logf("==> Could not read image digest: %v", err)
	} else {
		result.ImageDigest = digest
		logf("==> Digest: %s", digest)
	}

	if req.PromoteLatest {
		latestRef := req.ImageName + ":latest"

		logf("==> Promoting %s", latestRef)

		err = r.copyImage(
			ctx,
			req,
			"docker://"+imageRef,
			"docker://"+latestRef,
		)
		if err != nil {
			return Result{}, fmt.Errorf("promote latest: %w", err)
		}

		result.PromotedLatest = true
	}

	logf("")
	logf("==> Build finished successfully")

	return result, nil
}

func (r *HostRunner) copyImage(
	ctx context.Context,
	req Request,
	source, destination string,
) error {
	args := []string{
		"--insecure-policy",
		"copy",
		source,
		destination,
	}

	if req.RegistryUsername != "" {
		args = append(args, "--dest-username", req.RegistryUsername)
	}
	if req.RegistryPassword != "" {
		args = append(args, "--dest-password", req.RegistryPassword)
	}

	cmd := exec.CommandContext(ctx, "skopeo", args...)
	cmd.Stdout = req.Log
	cmd.Stderr = req.Log

	return cmd.Run()
}

func (r *HostRunner) inspectDigest(
	ctx context.Context,
	req Request,
	imageRef string,
) (string, error) {
	args := []string{
		"--insecure-policy",
		"inspect",
		"--format",
		"{{.Digest}}",
		"docker://" + imageRef,
	}

	if req.RegistryUsername != "" && req.RegistryPassword != "" {
		args = append(
			args,
			"--creds",
			req.RegistryUsername+":"+req.RegistryPassword,
		)
	}

	cmd := exec.CommandContext(ctx, "skopeo", args...)
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = req.Log

	err := cmd.Run()
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(stdout.String()), nil
}
