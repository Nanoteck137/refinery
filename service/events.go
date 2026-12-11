package service

import "github.com/nanoteck137/refinery/tools/broker"

const (
	DataScopeProjects   = "projects"
	DataScopeBuilds     = "builds"
	DataScopeRegistries = "registries"
)

type DataChangedEvent struct {
	Scope  string `json:"scope"`
	Id     string `json:"id,omitempty"`
	Reason string `json:"reason,omitempty"`
}

func (e DataChangedEvent) GetEventType() string {
	return "data-changed"
}

func EmitDataChanged(
	emitter broker.EventEmitter,
	scope, id, reason string,
) {
	if emitter == nil {
		return
	}

	emitter.EmitEvent(DataChangedEvent{
		Scope:  scope,
		Id:     id,
		Reason: reason,
	})
}
