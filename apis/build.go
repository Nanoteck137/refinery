package apis

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/nanoteck137/pyrin"
	"github.com/nanoteck137/refinery/app"
	"github.com/nanoteck137/refinery/database"
	"github.com/nanoteck137/refinery/service"
)

type BuildData struct {
	Id        string `json:"id"`
	ProjectId string `json:"projectId"`

	TriggerType string `json:"triggerType"`
	RefType     string `json:"refType"`
	RefName     string `json:"refName"`
	CommitSha   string `json:"commitSha"`
	Version     string `json:"version"`
	ImageTag    string `json:"imageTag"`

	Status string `json:"status"`
	Error  string `json:"error"`

	ImageRef       string `json:"imageRef"`
	ImageDigest    string `json:"imageDigest"`
	PromotedLatest bool   `json:"promotedLatest"`

	StartedAt  string `json:"startedAt"`
	FinishedAt string `json:"finishedAt"`
	Created    string `json:"created"`
	Updated    string `json:"updated"`
}

func ConvertDBBuild(item database.Build) BuildData {
	startedAt := ""
	if item.StartedAt > 0 {
		startedAt = formatTime(item.StartedAt)
	}

	finishedAt := ""
	if item.FinishedAt > 0 {
		finishedAt = formatTime(item.FinishedAt)
	}

	return BuildData{
		Id:        item.Id,
		ProjectId: item.ProjectId,

		TriggerType: item.TriggerType,
		RefType:     item.RefType,
		RefName:     item.RefName,
		CommitSha:   item.CommitSha,
		Version:     item.Version,
		ImageTag:    item.ImageTag,

		Status: item.Status,
		Error:  item.Error,

		ImageRef:       item.ImageRef,
		ImageDigest:    item.ImageDigest,
		PromotedLatest: item.PromotedLatest,

		StartedAt:  startedAt,
		FinishedAt: finishedAt,
		Created:    formatTime(item.Created),
		Updated:    formatTime(item.Updated),
	}
}

type GetBuilds struct {
	Builds []BuildData `json:"builds"`
}

type GetBuild struct {
	Build BuildData `json:"build"`
}

type BuildLogChunk struct {
	BuildId string `json:"buildId"`
	Data    string `json:"data"`
}

type BuildStreamEnd struct {
	BuildId string `json:"buildId"`
	Status  string `json:"status"`
}

func isFinalBuildStatus(status string) bool {
	switch status {
	case database.BuildStatusSuccess,
		database.BuildStatusFailed,
		database.BuildStatusCanceled:
		return true
	default:
		return false
	}
}

type CreateBuildBody struct {
	RefType string `json:"refType"`
	RefName string `json:"refName"`
}

func handleBuildServiceErrors(err error) error {
	switch {
	case errors.Is(err, service.ErrBuildServiceNotFound):
		return BuildNotFound()
	case errors.Is(err, service.ErrProjectServiceNotFound):
		return ProjectNotFound()
	case errors.Is(err, service.ErrBuildServiceInvalidRef):
		return BuildInvalidRef()
	case errors.Is(err, service.ErrBuildServiceAlreadyActive):
		return BuildAlreadyActive()
	case errors.Is(err, service.ErrBuildServiceForgejo):
		return ForgejoError(err)
	}

	return err
}

func InstallBuildHandlers(app *app.App, group pyrin.Group) {
	group.Register(
		pyrin.ApiHandler{
			Name:         "GetBuilds",
			Method:       http.MethodGet,
			Path:         "/builds",
			ResponseType: GetBuilds{},
			HandlerFunc: func(c pyrin.Context) (any, error) {
				_, err := User(app, c)
				if err != nil {
					return nil, err
				}

				limit := parseIntQuery(
					c.Request().URL.Query(), "limit", 50,
				)

				builds, err := app.BuildService().GetBuilds(
					c.Request().Context(), limit,
				)
				if err != nil {
					return nil, handleBuildServiceErrors(err)
				}

				res := GetBuilds{
					Builds: make([]BuildData, len(builds)),
				}

				for i, item := range builds {
					res.Builds[i] = ConvertDBBuild(item)
				}

				return res, nil
			},
		},

		pyrin.ApiHandler{
			Name:         "GetProjectBuilds",
			Method:       http.MethodGet,
			Path:         "/projects/:projectId/builds",
			ResponseType: GetBuilds{},
			HandlerFunc: func(c pyrin.Context) (any, error) {
				_, err := User(app, c)
				if err != nil {
					return nil, err
				}

				limit := parseIntQuery(
					c.Request().URL.Query(), "limit", 50,
				)

				builds, err := app.BuildService().GetBuildsForProject(
					c.Request().Context(),
					c.Param("projectId"),
					limit,
				)
				if err != nil {
					return nil, handleBuildServiceErrors(err)
				}

				res := GetBuilds{
					Builds: make([]BuildData, len(builds)),
				}

				for i, item := range builds {
					res.Builds[i] = ConvertDBBuild(item)
				}

				return res, nil
			},
		},

		pyrin.ApiHandler{
			Name:         "CreateBuild",
			Method:       http.MethodPost,
			Path:         "/projects/:projectId/builds",
			ResponseType: GetBuild{},
			BodyType:     CreateBuildBody{},
			HandlerFunc: func(c pyrin.Context) (any, error) {
				_, err := User(app, c, RequireAdmin)
				if err != nil {
					return nil, err
				}

				body, err := pyrin.Body[CreateBuildBody](c)
				if err != nil {
					return nil, err
				}

				item, err := app.BuildService().CreateBuild(
					c.Request().Context(),
					service.CreateBuildParams{
						ProjectId:   c.Param("projectId"),
						TriggerType: database.BuildTriggerManual,
						RefType:     body.RefType,
						RefName:     body.RefName,
					},
				)
				if err != nil {
					return nil, handleBuildServiceErrors(err)
				}

				return GetBuild{Build: ConvertDBBuild(item)}, nil
			},
		},

		pyrin.ApiHandler{
			Name:         "GetBuild",
			Method:       http.MethodGet,
			Path:         "/builds/:buildId",
			ResponseType: GetBuild{},
			HandlerFunc: func(c pyrin.Context) (any, error) {
				_, err := User(app, c)
				if err != nil {
					return nil, err
				}

				item, err := app.BuildService().GetBuild(
					c.Request().Context(),
					c.Param("buildId"),
				)
				if err != nil {
					return nil, handleBuildServiceErrors(err)
				}

				return GetBuild{Build: ConvertDBBuild(item)}, nil
			},
		},

		pyrin.ApiHandler{
			Name:         "RetryBuild",
			Method:       http.MethodPost,
			Path:         "/builds/:buildId/retry",
			ResponseType: GetBuild{},
			HandlerFunc: func(c pyrin.Context) (any, error) {
				_, err := User(app, c, RequireAdmin)
				if err != nil {
					return nil, err
				}

				item, err := app.BuildService().RetryBuild(
					c.Request().Context(),
					c.Param("buildId"),
				)
				if err != nil {
					return nil, handleBuildServiceErrors(err)
				}

				return GetBuild{Build: ConvertDBBuild(item)}, nil
			},
		},

		pyrin.NormalHandler{
			Name:   "GetBuildLog",
			Method: http.MethodGet,
			Path:   "/builds/:buildId/log",
			HandlerFunc: func(c pyrin.Context) error {
				_, err := User(app, c)
				if err != nil {
					return err
				}

				item, err := app.BuildService().GetBuild(
					c.Request().Context(),
					c.Param("buildId"),
				)
				if err != nil {
					return err
				}

				logPath := app.BuildService().LogPath(item)

				file, err := os.Open(logPath)
				if err != nil {
					if os.IsNotExist(err) {
						c.Response().WriteHeader(http.StatusNotFound)
						fmt.Fprint(c.Response(), "build log not found")
						return nil
					}

					return err
				}
				defer file.Close()

				info, err := file.Stat()
				if err != nil {
					return err
				}

				c.Response().Header().Set(
					"Content-Type", "text/plain; charset=utf-8",
				)

				http.ServeContent(
					c.Response(),
					c.Request(),
					"build.log",
					info.ModTime(),
					file,
				)

				return nil
			},
		},
		pyrin.NormalHandler{
			Name:   "StreamBuildLog",
			Method: http.MethodGet,
			Path:   "/builds/:buildId/log/stream",
			HandlerFunc: func(c pyrin.Context) error {
				request := c.Request()
				w := c.Response()

				token := request.URL.Query().Get("token")
				if token == "" {
					w.WriteHeader(http.StatusUnauthorized)
					return nil
				}

				_, err := app.AuthService().ValidateSSEToken(token)
				if err != nil {
					w.WriteHeader(http.StatusUnauthorized)
					return nil
				}

				buildId := c.Param("buildId")

				item, err := app.BuildService().GetBuild(
					request.Context(), buildId,
				)
				if err != nil {
					if errors.Is(err, service.ErrBuildServiceNotFound) {
						w.WriteHeader(http.StatusNotFound)
						return nil
					}

					return err
				}

				w.Header().Set("Content-Type", "text/event-stream")
				w.Header().Set("Cache-Control", "no-cache")
				w.Header().Set("Connection", "keep-alive")
				w.Header().Set("X-Accel-Buffering", "no")

				rc := http.NewResponseController(w)

				send := func(event string, value any) bool {
					data, err := json.Marshal(value)
					if err != nil {
						return false
					}

					_, err = fmt.Fprintf(
						w,
						"event: %s\ndata: %s\n\n",
						event,
						data,
					)
					if err != nil {
						return false
					}

					return rc.Flush() == nil
				}

				if !send("build-status", ConvertDBBuild(item)) {
					return nil
				}

				ticker := time.NewTicker(250 * time.Millisecond)
				defer ticker.Stop()

				lastStatus := item.Status
				lastHeartbeat := time.Now()

				var logFile *os.File
				defer func() {
					if logFile != nil {
						_ = logFile.Close()
					}
				}()

				var offset int64

				for {
					select {
					case <-request.Context().Done():
						return nil
					case <-ticker.C:
					}

					current, err := app.BuildService().GetBuild(
						request.Context(), buildId,
					)
					if err != nil {
						return nil
					}

					if current.Status != lastStatus {
						lastStatus = current.Status

						if !send("build-status", ConvertDBBuild(current)) {
							return nil
						}
					}

					if logFile == nil {
						file, err := os.Open(
							app.BuildService().LogPath(current),
						)
						if err == nil {
							logFile = file
						} else if !os.IsNotExist(err) {
							return nil
						}
					}

					if logFile != nil {
						info, err := logFile.Stat()
						if err != nil {
							return nil
						}

						size := info.Size()

						for offset < size {
							remaining := size - offset
							if remaining > 64*1024 {
								remaining = 64 * 1024
							}

							buf := make([]byte, remaining)

							n, readErr := logFile.ReadAt(buf, offset)
							if n > 0 {
								offset += int64(n)

								if !send("build-log", BuildLogChunk{
									BuildId: buildId,
									Data:    string(buf[:n]),
								}) {
									return nil
								}
							}

							if readErr != nil {
								break
							}
						}
					}

					if isFinalBuildStatus(current.Status) {
						drained := logFile == nil

						if logFile != nil {
							info, err := logFile.Stat()
							if err == nil && offset >= info.Size() {
								drained = true
							}
						}

						if drained {
							send("build-log-end", BuildStreamEnd{
								BuildId: buildId,
								Status:  current.Status,
							})
							return nil
						}
					}

					if time.Since(lastHeartbeat) >= 15*time.Second {
						if _, err := fmt.Fprint(w, ": keepalive\n\n"); err != nil {
							return nil
						}

						if err := rc.Flush(); err != nil {
							return nil
						}

						lastHeartbeat = time.Now()
					}
				}
			},
		},
	)
}
