package utils

import (
	"runtime/debug"

	"github.com/pritunl/tools/logger"
)

func RecoverLog(msg string) {
	panc := recover()
	if panc != nil {
		logger.WithFields(logger.Fields{
			"trace": string(debug.Stack()),
			"panic": panc,
		}).Error("sync: Panic in goroutine")
	}
}
