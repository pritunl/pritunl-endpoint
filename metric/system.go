package metric

import (
	"time"

	"github.com/pritunl/pritunl-endpoint/utils"
)

type System struct {
	Timestamp time.Time `json:"t"`

	Version        string              `json:"ev"`
	Hostname       string              `json:"h"`
	Uptime         uint64              `json:"u"`
	Virtualization string              `json:"v"`
	Platform       string              `json:"p"`
	Kernel         string              `json:"kr"`
	Processes      uint64              `json:"pc"`
	CpuCores       int                 `json:"cc"`
	CpuUsage       float64             `json:"cu"`
	MemTotal       int                 `json:"mt"`
	MemUsage       float64             `json:"mu"`
	HugeTotal      int                 `json:"ht"`
	HugeUsage      float64             `json:"hu"`
	SwapTotal      int                 `json:"st"`
	SwapUsage      float64             `json:"su"`
	Mdadm          []*utils.MdadmState `json:"ra"`
}
