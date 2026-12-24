package metric

import (
	"time"
)

type Sample struct {
	Timestamp time.Time `json:"t"`
	System    *System   `json:"sy,omitempty"`
	Load      *Load     `json:"lo,omitempty"`
	Disk      *Disk     `json:"dk,omitempty"`
	DiskIo    *DiskIo   `json:"di,omitempty"`
	Network   *Network  `json:"nw,omitempty"`
}
