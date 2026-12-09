package kmsg

import (
	"time"
)

const (
	Type = "kmsg"
)

type Kmsg struct {
	Timestamp time.Time `json:"t"`

	Boot     int64  `json:"b"`
	Priortiy int    `json:"p"`
	Sequence int64  `json:"s"`
	Message  string `json:"m"`
}
