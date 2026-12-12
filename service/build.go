package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path"
	"regexp"
	"strings"
	"time"

	"github.com/nanoteck137/refinery/build"
	"github.com/nanoteck137/refinery/database"
	"github.com/nanoteck137/refinery/forgejo"
	"github.com/nanoteck137/refinery/tools/broker"
	"github.com/nanoteck137/refinery/types"
	"github.com/nanoteck137/refinery/utils"
)

const BuildRunJob = "build-run"

var buildErr = NewServiceErrCreator("build")

var (
	ErrBuildServiceNotFound      = buildErr.New("build not found")
	ErrBuildServiceInvalidRef    = buildErr.New("invalid ref")
	ErrBuildServiceAlreadyActive = buildErr.New("a build for this ref is already active")
	ErrBuildServiceForgejo       = buildErr.New("forgejo request failed")
)

var (
	invalidImageTagChars = regexp.MustCompile(`[^A-Za-z0-9_.-]`)
	validCommitSha       = regexp.MustCompile(`^[0-9a-fA-F]{7,40}$`)
)

type BuildService struct {
	logger *slog.Logger

	db             *database.Database
	projectService *ProjectService
	forgejo        *forgejo.Client
	jobs           *JobService
	runner         build.Runner
	filesystem     *FilesystemService

	notifications      *NotificationService
	notificationCenter *NotificationCenterService
	webhooks           *WebhookDeliveryService

	emitter broker.EventEmitter
}

func NewBuildService(
	logger *slog.Logger,
	db *database.Database,
	projectService *ProjectService,
	forgejoClient *forgejo.Client,
	jobs *JobService,
	runner build.Runner,
	filesystem *FilesystemService,
	emitter broker.EventEmitter,
	notifications *NotificationService,
	notificationCenter *NotificationCenterService,
	webhooks *WebhookDeliveryService,
) *BuildService {
	return &BuildService{
		logger:             logger,
		db:                 db,
		projectService:     projectService,
		forgejo:            forgejoClient,
		jobs:               jobs,
		runner:             runner,
		filesystem:         filesystem,
		emitter:            emitter,
		notifications:      notifications,
		notificationCenter: notificationCenter,
		webhooks:           webhooks,
	}
}

func sanitizeImageTag(value string) string {
	tag := invalidImageTagChars.ReplaceAllString(value, "-")
	tag = strings.Trim(tag, ".-_")

	if len(tag) > 128 {
		tag = tag[:128]
	}

	if tag == "" {
		return "unknown"
	}

	return tag
}

func sanitizeBranchTag(branch string) string {
	return "branch-" + sanitizeImageTag(branch)
}

func shortCommit(sha string) string {
	if len(sha) <= 7 {
		return sha
	}

	return sha[:7]
}

type CreateBuildParams struct {
	ProjectId string

	TriggerType string
	RefType     string
	RefName     string

	// CommitSha skips the Forgejo ref lookup when a trigger already knows the
	// exact commit (for example a push webhook).
	CommitSha string
}

func (s *BuildService) resolveRef(
	ctx context.Context,
	project database.Project,
	refType, refName string,
) (string, error) {
	if s.forgejo == nil || !s.forgejo.Enabled() {
		return "", buildErr.Wrap("resolve ref", ErrBuildServiceForgejo)
	}

	switch refType {
	case database.BuildRefTag:
		if refName == "" {
			return "", ErrBuildServiceInvalidRef
		}

		tags, err := s.forgejo.ListTags(
			ctx, project.RepoOwner, project.RepoName,
		)
		if err != nil {
			return "", buildErr.Wrap("list tags: "+err.Error(), ErrBuildServiceForgejo)
		}

		for _, tag := range tags {
			if tag.Name == refName {
				sha := tag.Commit.SHA()
				if sha == "" {
					return "", ErrBuildServiceInvalidRef
				}

				return sha, nil
			}
		}

		return "", ErrBuildServiceInvalidRef

	case database.BuildRefBranch:
		if refName == "" {
			return "", ErrBuildServiceInvalidRef
		}

		branches, err := s.forgejo.ListBranches(
			ctx, project.RepoOwner, project.RepoName,
		)
		if err != nil {
			return "", buildErr.Wrap("list branches: "+err.Error(), ErrBuildServiceForgejo)
		}

		for _, branch := range branches {
			if branch.Name == refName {
				sha := branch.Commit.SHA()
				if sha == "" {
					return "", ErrBuildServiceInvalidRef
				}

				return sha, nil
			}
		}

		return "", ErrBuildServiceInvalidRef

	case database.BuildRefCommit:
		if !validCommitSha.MatchString(refName) {
			return "", ErrBuildServiceInvalidRef
		}

		return strings.ToLower(refName), nil

	default:
		return "", ErrBuildServiceInvalidRef
	}
}

func (s *BuildService) CreateBuild(
	ctx context.Context,
	params CreateBuildParams,
) (database.Build, error) {
	project, err := s.projectService.GetProject(ctx, GetProjectParams{
		ProjectId: params.ProjectId,
	})
	if err != nil {
		return database.Build{}, err
	}

	refType := params.RefType
	if refType == "" {
		refType = database.BuildRefBranch
	}

	refName := strings.TrimSpace(params.RefName)
	if refName == "" && refType == database.BuildRefBranch {
		refName = project.DefaultBranch
	}

	commitSha := strings.TrimSpace(params.CommitSha)
	if commitSha != "" {
		if !validCommitSha.MatchString(commitSha) {
			return database.Build{}, ErrBuildServiceInvalidRef
		}

		commitSha = strings.ToLower(commitSha)
	} else {
		commitSha, err = s.resolveRef(ctx, project, refType, refName)
		if err != nil {
			return database.Build{}, err
		}
	}

	var version string
	var imageTag string

	switch refType {
	case database.BuildRefTag:
		if parsed, ok := utils.ParseSemver(refName); ok {
			version = parsed.String()
		} else {
			version = strings.TrimPrefix(refName, "v")
		}
		imageTag = sanitizeImageTag(refName)
	case database.BuildRefBranch:
		version = refName
		imageTag = sanitizeBranchTag(refName)
	case database.BuildRefCommit:
		version = shortCommit(commitSha)
		imageTag = "commit-" + sanitizeImageTag(shortCommit(commitSha))
	}

	triggerType := params.TriggerType
	if triggerType == "" {
		triggerType = database.BuildTriggerManual
	}

	id, err := s.db.CreateBuild(ctx, database.CreateBuildParams{
		ProjectId: project.Id,

		TriggerType: triggerType,
		RefType:     refType,
		RefName:     refName,
		CommitSha:   commitSha,
		Version:     version,
		ImageTag:    imageTag,
	})
	if err != nil {
		if errors.Is(err, database.ErrItemAlreadyExists) {
			return database.Build{}, ErrBuildServiceAlreadyActive
		}

		return database.Build{}, buildErr.Wrap("create build", err)
	}

	err = s.jobs.PushJob(
		ctx,
		BuildRunJob,
		map[string]string{"buildId": id},
		WithMaxAttempts(1),
		WithUniqueKey("build:"+id),
	)
	if err != nil {
		_ = s.db.FailBuild(ctx, id, "queue build: "+err.Error())
		s.emitBuildUpdate(id, "failed")
		return database.Build{}, buildErr.Wrap("queue build", err)
	}

	if refType == database.BuildRefTag {
		s.markTagSeen(ctx, project, refName)
	}

	s.emitBuildUpdate(id, "queued")

	return s.GetBuild(ctx, id)
}

// markTagSeen advances the project's poll baseline when a tag build is queued
// from another source (webhook, manual or retry). Without this, the next tag
// poll can see the same tag as new and queue a duplicate build after the first
// one has finished.
func (s *BuildService) markTagSeen(
	ctx context.Context,
	project database.Project,
	tagName string,
) {
	version, ok := utils.ParseSemver(tagName)
	if !ok {
		return
	}

	if current, ok := utils.ParseSemver(project.LastSeenTag); ok {
		if utils.CompareSemver(current, version) >= 0 {
			return
		}
	}

	err := s.db.UpdateProject(ctx, project.Id, database.ProjectChanges{
		LastSeenTag: database.Change[string]{
			Value:   tagName,
			Changed: true,
		},
	})
	if err != nil {
		s.logger.Warn(
			"update project last seen tag",
			"project", project.Slug,
			"tag", tagName,
			"err", err,
		)
	}
}

func (s *BuildService) GetBuild(
	ctx context.Context,
	buildId string,
) (database.Build, error) {
	item, err := s.db.GetBuildById(ctx, buildId)
	if err != nil {
		if errors.Is(err, database.ErrItemNotFound) {
			return database.Build{}, ErrBuildServiceNotFound
		}

		return database.Build{}, buildErr.Wrap("get build", err)
	}

	return item, nil
}

func (s *BuildService) GetBuilds(
	ctx context.Context,
	limit int,
) ([]database.Build, error) {
	builds, err := s.db.GetBuilds(ctx, limit)
	if err != nil {
		return nil, buildErr.Wrap("get builds", err)
	}

	return builds, nil
}

func (s *BuildService) GetBuildsForProject(
	ctx context.Context,
	projectId string,
	limit int,
) ([]database.Build, error) {
	builds, err := s.db.GetBuildsForProject(ctx, projectId, limit)
	if err != nil {
		return nil, buildErr.Wrap("get project builds", err)
	}

	return builds, nil
}

func MatchTagPattern(pattern, tag string) bool {
	pattern = strings.TrimSpace(pattern)
	if pattern == "" {
		return true
	}

	re, err := regexp.Compile(pattern)
	if err != nil {
		return false
	}

	return re.MatchString(tag)
}

// shouldPromoteLatest reports whether this tag build should be copied to
// :latest. Promotion only happens for tag builds, only when the build is the
// newest available semver tag, and never for a version older than the one
// already promoted.
func (s *BuildService) shouldPromoteLatest(
	ctx context.Context,
	project database.Project,
	item database.Build,
) bool {
	if !project.PromoteLatest || item.RefType != database.BuildRefTag {
		return false
	}

	buildVersion, ok := utils.ParseSemver(item.Version)
	if !ok {
		return false
	}

	hasPromoted := false
	if project.LatestVersion != "" {
		current, ok := utils.ParseSemver(project.LatestVersion)
		if ok {
			hasPromoted = true
			if utils.CompareSemver(buildVersion, current) <= 0 {
				return false
			}
		}
	}

	if s.forgejo == nil || !s.forgejo.Enabled() {
		return hasPromoted
	}

	tags, err := s.forgejo.ListTags(
		ctx, project.RepoOwner, project.RepoName,
	)
	if err != nil {
		s.logger.Warn(
			"promote latest: list tags failed, using promoted version as fallback",
			"project", project.Slug,
			"err", err,
		)

		// The build is already known to be newer than LatestVersion, so it is
		// safe to promote when a previous latest exists. Without either source
		// of truth, skip promotion rather than risk moving latest backwards.
		return hasPromoted
	}

	var highest utils.Semver
	found := false

	for _, tag := range tags {
		if !MatchTagPattern(project.TagPattern, tag.Name) {
			continue
		}

		version, ok := utils.ParseSemver(tag.Name)
		if !ok {
			continue
		}

		if !found || utils.CompareSemver(version, highest) > 0 {
			highest = version
			found = true
		}
	}

	if !found {
		return false
	}

	return utils.CompareSemver(buildVersion, highest) >= 0
}

func (s *BuildService) updateProjectLatestVersion(
	ctx context.Context,
	project database.Project,
	item database.Build,
) {
	if item.Version == "" || item.Version == project.LatestVersion {
		return
	}

	err := s.db.UpdateProject(ctx, project.Id, database.ProjectChanges{
		LatestVersion: database.Change[string]{
			Value:   item.Version,
			Changed: true,
		},
	})
	if err != nil {
		s.logger.Error(
			"update project latest version",
			"project", project.Slug,
			"version", item.Version,
			"err", err,
		)
		return
	}

	EmitDataChanged(s.emitter, DataScopeProjects, project.Id, "latest")
}

func (s *BuildService) updateProjectPollState(
	ctx context.Context,
	project database.Project,
	lastSeenTag string,
	polledAt int64,
) error {
	changes := database.ProjectChanges{
		LastPolledAt: database.Change[int64]{
			Value:   polledAt,
			Changed: true,
		},
	}

	if lastSeenTag != "" && lastSeenTag != project.LastSeenTag {
		changes.LastSeenTag = database.Change[string]{
			Value:   lastSeenTag,
			Changed: true,
		}
	}

	err := s.db.UpdateProject(ctx, project.Id, changes)
	if err != nil {
		return buildErr.Wrap("update project poll state", err)
	}

	return nil
}

func (s *BuildService) PollAllProjects(ctx context.Context) error {
	if s.forgejo == nil || !s.forgejo.Enabled() {
		return nil
	}

	projects, err := s.projectService.GetAllProjects(ctx)
	if err != nil {
		return err
	}

	var errs []error

	for _, project := range projects {
		if !project.Enabled || !project.BuildTags {
			continue
		}

		err := s.PollProject(ctx, project)
		if err != nil {
			errs = append(errs, fmt.Errorf("project %s: %w", project.Slug, err))
		}
	}

	return errors.Join(errs...)
}

func (s *BuildService) PollProject(
	ctx context.Context,
	project database.Project,
) error {
	if s.forgejo == nil || !s.forgejo.Enabled() {
		return nil
	}

	tags, err := s.forgejo.ListTags(
		ctx, project.RepoOwner, project.RepoName,
	)
	if err != nil {
		_ = s.updateProjectPollState(
			ctx, project, project.LastSeenTag, time.Now().UnixMilli(),
		)
		return buildErr.Wrap("poll tags: "+err.Error(), ErrBuildServiceForgejo)
	}

	forgejo.SortTags(tags)

	matching := make([]forgejo.Tag, 0, len(tags))
	for _, tag := range tags {
		if !MatchTagPattern(project.TagPattern, tag.Name) {
			continue
		}

		if _, ok := utils.ParseSemver(tag.Name); !ok {
			continue
		}

		matching = append(matching, tag)
	}

	now := time.Now().UnixMilli()

	if len(matching) == 0 {
		return s.updateProjectPollState(
			ctx, project, project.LastSeenTag, now,
		)
	}

	latest := matching[0].Name

	// On the first poll, record the current newest tag as a baseline instead
	// of queuing a build for every historic version.
	if project.LastSeenTag == "" {
		s.logger.Info(
			"tag poll baseline",
			"project", project.Slug,
			"tag", latest,
		)

		return s.updateProjectPollState(ctx, project, latest, now)
	}

	lastSeen, ok := utils.ParseSemver(project.LastSeenTag)
	if !ok {
		s.logger.Warn(
			"tag poll baseline from invalid last_seen_tag",
			"project", project.Slug,
			"lastSeenTag", project.LastSeenTag,
			"tag", latest,
		)

		return s.updateProjectPollState(ctx, project, latest, now)
	}

	newer := make([]forgejo.Tag, 0)
	for _, tag := range matching {
		version, _ := utils.ParseSemver(tag.Name)
		if utils.CompareSemver(version, lastSeen) > 0 {
			newer = append(newer, tag)
		}
	}

	if len(newer) == 0 {
		return s.updateProjectPollState(
			ctx, project, project.LastSeenTag, now,
		)
	}

	highestQueued := ""
	var firstErr error

	// matching is newest-first; queue in ascending order so the highest
	// successful tag can be persisted as the new baseline.
	for i := len(newer) - 1; i >= 0; i-- {
		tag := newer[i]

		_, err := s.CreateBuild(ctx, CreateBuildParams{
			ProjectId:   project.Id,
			TriggerType: database.BuildTriggerPoll,
			RefType:     database.BuildRefTag,
			RefName:     tag.Name,
			CommitSha:   tag.Commit.SHA(),
		})
		if err != nil {
			if errors.Is(err, ErrBuildServiceAlreadyActive) {
				highestQueued = tag.Name
				continue
			}

			firstErr = buildErr.Wrap("queue polled tag "+tag.Name, err)
			break
		}

		highestQueued = tag.Name
	}

	lastSeenTag := project.LastSeenTag
	if highestQueued != "" {
		lastSeenTag = highestQueued
	}

	updateErr := s.updateProjectPollState(
		ctx, project, lastSeenTag, time.Now().UnixMilli(),
	)
	if updateErr != nil {
		if firstErr != nil {
			return errors.Join(firstErr, updateErr)
		}

		return updateErr
	}

	return firstErr
}

func (s *BuildService) RetryBuild(
	ctx context.Context,
	buildId string,
) (database.Build, error) {
	item, err := s.GetBuild(ctx, buildId)
	if err != nil {
		return database.Build{}, err
	}

	return s.CreateBuild(ctx, CreateBuildParams{
		ProjectId:   item.ProjectId,
		TriggerType: database.BuildTriggerRetry,
		RefType:     item.RefType,
		RefName:     item.RefName,
	})
}

func (s *BuildService) RunBuild(
	ctx context.Context,
	buildId string,
) error {
	item, err := s.GetBuild(ctx, buildId)
	if err != nil {
		return err
	}

	project, err := s.projectService.GetProject(ctx, GetProjectParams{
		ProjectId: item.ProjectId,
	})
	if err != nil {
		return err
	}

	if s.forgejo == nil || !s.forgejo.Enabled() {
		_ = s.db.FailBuild(ctx, item.Id, "forgejo is not configured")
		s.notifyBuild(ctx, project, item, false, "forgejo is not configured", build.Result{})
		return buildErr.Wrap("run build", ErrBuildServiceForgejo)
	}

	logDir := path.Join(s.filesystem.DataDir().String(), "builds")
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		_ = s.db.FailBuild(ctx, item.Id, "create log directory: "+err.Error())
		s.notifyBuild(ctx, project, item, false, err.Error(), build.Result{})
		return buildErr.Wrap("create log directory", err)
	}

	logPath := path.Join(logDir, item.Id+".log")
	logFile, err := os.Create(logPath)
	if err != nil {
		_ = s.db.FailBuild(ctx, item.Id, "create log file: "+err.Error())
		s.notifyBuild(ctx, project, item, false, err.Error(), build.Result{})
		return buildErr.Wrap("create log file", err)
	}
	defer logFile.Close()

	err = s.db.MarkBuildRunning(ctx, item.Id, logPath)
	if err != nil {
		return buildErr.Wrap("mark build running", err)
	}

	s.emitBuildUpdate(item.Id, "started")

	imageName, registryUsername, registryPassword, resolveErr := s.resolveImage(
		ctx, project,
	)
	if resolveErr != nil {
		fmt.Fprintf(logFile, "==> Resolve registry: %v\n", resolveErr)
		_ = s.db.FailBuild(ctx, item.Id, resolveErr.Error())
		s.notifyBuild(ctx, project, item, false, resolveErr.Error(), build.Result{})
		s.emitBuildUpdate(item.Id, "failed")
		return resolveErr
	}

	promoteLatest := s.shouldPromoteLatest(ctx, project, item)

	result, runErr := s.runner.Run(ctx, build.Request{
		Project:          project,
		CloneURL:         s.forgejo.CloneURL(project.RepoOwner, project.RepoName),
		RefType:          item.RefType,
		RefName:          item.RefName,
		CommitSha:        item.CommitSha,
		ImageTag:         item.ImageTag,
		ImageName:        imageName,
		RegistryUsername: registryUsername,
		RegistryPassword: registryPassword,
		PromoteLatest:    promoteLatest,
		WorkDir:          s.filesystem.WorkDir(),
		Log:              logFile,
	})
	if runErr != nil {
		if errors.Is(runErr, context.Canceled) {
			_ = s.db.CancelBuild(ctx, item.Id)
			s.emitBuildUpdate(item.Id, "canceled")
			return runErr
		}

		_ = s.db.FailBuild(ctx, item.Id, runErr.Error())
		s.notifyBuild(ctx, project, item, false, runErr.Error(), build.Result{})
		s.emitBuildUpdate(item.Id, "failed")
		return runErr
	}

	err = s.db.CompleteBuild(
		ctx,
		item.Id,
		result.ImageRef,
		result.ImageDigest,
		result.PromotedLatest,
	)
	if err != nil {
		return buildErr.Wrap("complete build", err)
	}

	if result.PromotedLatest {
		s.updateProjectLatestVersion(ctx, project, item)
	}

	if s.webhooks != nil {
		_ = s.webhooks.NotifyBuildSuccess(ctx, project, result.ImageRef)
	}

	s.notifyBuild(ctx, project, item, true, "", result)
	s.emitBuildUpdate(item.Id, "success")

	return nil
}

func truncateNotificationText(value string, max int) string {
	if len(value) <= max {
		return value
	}

	return value[:max] + "..."
}

func (s *BuildService) notifyBuild(
	ctx context.Context,
	project database.Project,
	item database.Build,
	success bool,
	detail string,
	result build.Result,
) {
	status := "failed"
	notificationType := types.NotificationTypeBuildFailed
	title := "Build failed"
	priority := NotifyPriorityHigh
	tags := []string{NotifyTagRotatingLight}
	dedupeKey := fmt.Sprintf("build:%s:failed", item.Id)

	message := fmt.Sprintf(
		"%s: %s failed",
		project.Name,
		item.RefName,
	)
	if detail != "" {
		message += ": " + truncateNotificationText(detail, 300)
	}

	if success {
		status = "success"
		notificationType = types.NotificationTypeBuildSuccess
		title = "Build succeeded"
		priority = NotifyPriorityNormal
		tags = []string{"white_check_mark"}
		dedupeKey = fmt.Sprintf("build:%s:success", item.Id)

		imageRef := result.ImageRef
		if imageRef == "" {
			imageRef = item.ImageRef
		}

		message = fmt.Sprintf(
			"%s: %s was built and pushed",
			project.Name,
			item.ImageTag,
		)
		if imageRef != "" {
			message += " (" + imageRef + ")"
		}
	}

	imageRef := result.ImageRef
	if imageRef == "" {
		imageRef = item.ImageRef
	}

	if s.notificationCenter != nil {
		_, err := s.notificationCenter.CreateForAdmins(
			ctx,
			NotificationParams{
				Type:    notificationType,
				Title:   title,
				Message: message,
				Data: map[string]any{
					"buildId":     item.Id,
					"projectId":   project.Id,
					"projectName": project.Name,
					"refType":     item.RefType,
					"refName":     item.RefName,
					"imageRef":    imageRef,
					"status":      status,
				},
				DedupeKey: dedupeKey,
			},
		)
		if err != nil {
			s.logger.Error(
				"create build notification",
				"buildId", item.Id,
				"err", err,
			)
		}
	}

	if s.notifications != nil {
		err := s.notifications.SendSimple(SendSimpleParams{
			Title:    title,
			Message:  message,
			Tags:     tags,
			Priority: priority,
		})
		if err != nil {
			s.logger.Error(
				"send build ntfy notification",
				"buildId", item.Id,
				"err", err,
			)
		}
	}
}

func (s *BuildService) emitBuildUpdate(buildId, reason string) {
	EmitDataChanged(s.emitter, DataScopeBuilds, buildId, reason)
}

func (s *BuildService) LogPath(item database.Build) string {
	if item.LogPath != "" {
		return item.LogPath
	}

	return path.Join(
		s.filesystem.DataDir().String(),
		"builds",
		item.Id+".log",
	)
}

func (s *BuildService) resolveImage(
	ctx context.Context,
	project database.Project,
) (string, string, string, error) {
	if !project.RegistryId.Valid {
		return project.Image, "", "", nil
	}

	registry, err := s.db.GetRegistryById(
		ctx, project.RegistryId.String,
	)
	if err != nil {
		return "", "", "", buildErr.Wrap("get registry", err)
	}

	image := strings.TrimRight(registry.BasePath, "/") + "/" +
		strings.TrimLeft(project.Image, "/")

	return image, registry.Username, registry.Password, nil
}
