package state

import (
	"runtime/debug"
	"time"

	"github.com/dropbox/godropbox/container/set"
	"github.com/pritunl/pritunl-endpoint/config"
	"github.com/pritunl/pritunl-endpoint/input"
	"github.com/pritunl/pritunl-endpoint/kmsg"
	"github.com/pritunl/pritunl-endpoint/metric"
	"github.com/pritunl/pritunl-endpoint/stream"
	"github.com/pritunl/pritunl-endpoint/telemetry"
	"github.com/pritunl/tools/logger"
)

const (
	kmsgLimit   = 1000
	kmsgBacklog = 30
)

var (
	ignoreTypesDefault = []string{
		"devtmpfs",
		"devfs",
		"overlay",
		"aufs",
		"squashfs",
	}
)

func filterMounts(samples []*metric.Sample) {
	ignoreTypes := ignoreTypesDefault
	confIgnoreTypes := config.Config.Disk.IgnoreTypes
	if confIgnoreTypes != nil {
		ignoreTypes = confIgnoreTypes
	}

	ignoreTypesSet := set.NewSet()
	for _, ignoreType := range ignoreTypes {
		ignoreTypesSet.Add(ignoreType)
	}

	ignorePaths := []string{}
	confIgnorePaths := config.Config.Disk.IgnorePaths
	if confIgnorePaths != nil {
		ignorePaths = confIgnorePaths
	}

	ignorePathsSet := set.NewSet()
	for _, ignorePath := range ignorePaths {
		ignorePathsSet.Add(ignorePath)
	}

	for _, sample := range samples {
		if sample == nil || sample.Disk == nil {
			continue
		}

		mounts := []*metric.Mount{}
		for _, mount := range sample.Disk.Mounts {
			if ignoreTypesSet.Contains(mount.Format) ||
				ignorePathsSet.Contains(mount.Mount) {

				continue
			}

			mounts = append(mounts, mount)
		}

		if len(mounts) == 0 {
			sample.Disk = nil
			continue
		}

		sample.Disk.Mounts = mounts
	}
}

func Startup(strm *stream.Stream) (err error) {
	go func() {
		defer func() {
			panc := recover()
			if panc != nil {
				logger.WithFields(logger.Fields{
					"trace": string(debug.Stack()),
					"panic": panc,
				}).Error("state: Panic in telemetry")
			}
		}()

		for {
			telemetry.Refresh()
			time.Sleep(1 * time.Minute)
		}
	}()

	return
}

func Handler(strm *stream.Stream) (err error) {
	ste := &State{}

	ste.Metrics = telemetry.Metrics.GetAll()

	ste.Updates, ste.Components = telemetry.GetUpdates()

	if strm.Len() < kmsgBacklog {
		ste.Kmsg = kmsg.GetOutput(kmsgLimit)
	}

	if len(ste.Metrics) == 0 && ste.Updates == nil &&
		ste.Components == nil && len(ste.Kmsg) == 0 {

		return
	}

	filterMounts(ste.Metrics)

	strm.Append(ste)

	return
}

func Register() {
	in := &input.Input{
		Name:    Type,
		Rate:    1 * time.Second,
		Startup: Startup,
		Handler: Handler,
	}

	input.Register(in)
}
