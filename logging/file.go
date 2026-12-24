package logging

import (
	"fmt"
	"os"
	"sync"

	"github.com/dropbox/godropbox/errors"
	"github.com/pritunl/pritunl-endpoint/errortypes"
	"github.com/pritunl/pritunl-endpoint/utils"
	"github.com/pritunl/tools/logger"
)

var (
	fileLock = sync.Mutex{}
)

func fileSend(msg string) (err error) {
	file, err := os.OpenFile(utils.GetLogPath(),
		os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0666)
	if err != nil {
		err = &errortypes.WriteError{
			errors.Wrap(err, "logging: Failed to open log file"),
		}
		return
	}
	defer func() {
		_ = file.Close()
	}()

	stat, err := file.Stat()
	if err != nil {
		err = &errortypes.ReadError{
			errors.Wrap(err, "logging: Failed to stat log file"),
		}
		return
	}

	if stat.Size() >= 1000000 {
		os.Remove(utils.GetLogPath2())
		err = os.Rename(utils.GetLogPath(), utils.GetLogPath2())
		if err != nil {
			err = &errortypes.WriteError{
				errors.Wrap(err, "logging: Failed to rotate log file"),
			}
			return
		}

		file.Close()
		file, err = os.OpenFile(utils.GetLogPath(),
			os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0666)
		if err != nil {
			err = &errortypes.WriteError{
				errors.Wrap(err, "logging: Failed to open log file"),
			}
			return
		}
	}

	_, err = file.WriteString(msg)
	if err != nil {
		err = &errortypes.WriteError{
			errors.Wrap(err, "logging: Failed to write to log file"),
		}
		return
	}

	return
}

func fileHandler(record *logger.Record) {
	if record.Level > logger.InfoLevel {
		return
	}

	fileLock.Lock()
	defer fileLock.Unlock()

	err := fileSend(record.String())
	if err != nil {
		fmt.Fprintf(os.Stderr, "logging: File send error: %s\n", err)
	}
}
