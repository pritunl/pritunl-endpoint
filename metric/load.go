package metric

import (
	"time"
)

type Load struct {
	Timestamp time.Time `json:"t"`

	Load1  float64 `json:"lx"`
	Load5  float64 `json:"ly"`
	Load15 float64 `json:"lz"`
}
