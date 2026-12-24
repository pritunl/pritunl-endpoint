package metric

import (
	"time"
)

type Disk struct {
	Timestamp time.Time `json:"t"`

	Mounts []*Mount `json:"m"`
}

type Mount struct {
	Mount  string  `json:"p"`
	Used   float64 `json:"u"`
	Size   uint64  `json:"s"`
	Format string  `json:"f"`
}
