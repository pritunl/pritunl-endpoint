package logging

import (
	"fmt"
	"sync"

	"github.com/pritunl/tools/logger"
)

func Init() {
	logLock := sync.Mutex{}
	logger.AddHandler(func(record *logger.Record) {
		logLock.Lock()
		fmt.Print(record.StringColor())
		logLock.Unlock()
	})

	logger.AddHandler(fileHandler)
}
