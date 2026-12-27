package state

import (
	"time"

	"github.com/pritunl/pritunl-endpoint/kmsg"
	"github.com/pritunl/pritunl-endpoint/metric"
	"github.com/pritunl/pritunl-endpoint/telemetry"
)

const (
	Type = "state"
)

type State struct {
	Timestamp  time.Time                `json:"timestamp"`
	Updates    []*telemetry.Update      `json:"updates"`
	Components *telemetry.ComponentData `json:"components"`
	Metrics    []*metric.Sample         `json:"metrics,omitempty"`
	Kmsg       []*kmsg.Kmsg             `json:"kmsg,omitempty"`
}

func (d *State) GetTimestamp() time.Time {
	return d.Timestamp
}

func (d *State) SetTimestamp(timestamp time.Time) {
	d.Timestamp = timestamp
}

func (d *State) GetType() string {
	return Type
}
