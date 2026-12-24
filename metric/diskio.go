package metric

import (
	"time"
)

type DiskIo struct {
	Timestamp time.Time `json:"t"`

	Disks []*DiskIoDisk `json:"d"`
}

type DiskIoDisk struct {
	Node       string `json:"n"`
	BytesRead  uint64 `json:"br"`
	BytesWrite uint64 `json:"bw"`
	CountRead  uint64 `json:"cr"`
	CountWrite uint64 `json:"cw"`
	TimeRead   uint64 `json:"tr"`
	TimeWrite  uint64 `json:"tw"`
	TimeIo     uint64 `json:"ti"`
}
