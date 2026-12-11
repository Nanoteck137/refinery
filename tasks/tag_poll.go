package tasks

import (
	"context"
	"strings"

	"github.com/nanoteck137/refinery/jobs"
	"github.com/nanoteck137/refinery/service"
)

var _ service.Task = (*TagPollTask)(nil)

const TagPoll = "tag-poll"

type TagPollTask struct {
	jobService *service.JobService
	interval   string
}

func NewTagPollTask(
	jobService *service.JobService,
	interval string,
) *TagPollTask {
	interval = strings.TrimSpace(interval)
	if interval == "" {
		interval = "15m"
	}

	return &TagPollTask{
		jobService: jobService,
		interval:   interval,
	}
}

func (t *TagPollTask) Info() service.TaskInfo {
	return service.TaskInfo{
		Name:        TagPoll,
		DisplayName: "Tag Poll",
		Schedule:    "@every " + t.interval,
	}
}

func (t *TagPollTask) Run(ctx context.Context) error {
	return t.jobService.PushJob(
		ctx,
		jobs.TagPoll,
		nil,
		service.WithUniqueKey(jobs.TagPoll),
	)
}
