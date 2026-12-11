package jobs

import (
	"context"

	"github.com/nanoteck137/refinery/service"
)

var _ service.Job = (*TagPollJob)(nil)

const TagPoll = "tag-poll"

type TagPollJob struct {
	buildService *service.BuildService
}

func NewTagPollJob(buildService *service.BuildService) *TagPollJob {
	return &TagPollJob{
		buildService: buildService,
	}
}

func (j *TagPollJob) Info() service.JobInfo {
	return service.JobInfo{
		Name:        TagPoll,
		DisplayName: "Tag Poll",
	}
}

func (j *TagPollJob) Run(ctx context.Context, data string) error {
	return j.buildService.PollAllProjects(ctx)
}
