package jobs

import (
	"context"
	"encoding/json"

	"github.com/nanoteck137/refinery/service"
)

var _ service.Job = (*BuildRunJob)(nil)

const BuildRun = service.BuildRunJob

type buildRunData struct {
	BuildId string `json:"buildId"`
}

type BuildRunJob struct {
	buildService *service.BuildService
}

func NewBuildRunJob(buildService *service.BuildService) *BuildRunJob {
	return &BuildRunJob{
		buildService: buildService,
	}
}

func (j *BuildRunJob) Info() service.JobInfo {
	return service.JobInfo{
		Name:                        BuildRun,
		DisplayName:                 "Build",
		NoTimeout:                   true,
		SuppressFailureNotification: true,
	}
}

func (j *BuildRunJob) Run(ctx context.Context, data string) error {
	var params buildRunData
	err := json.Unmarshal([]byte(data), &params)
	if err != nil {
		return err
	}

	return j.buildService.RunBuild(ctx, params.BuildId)
}
