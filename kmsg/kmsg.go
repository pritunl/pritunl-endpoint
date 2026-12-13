package kmsg

import (
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/dropbox/godropbox/errors"
	"github.com/pritunl/pritunl-endpoint/errortypes"
	"github.com/pritunl/pritunl-endpoint/input"
	"github.com/pritunl/pritunl-endpoint/stream"
	"github.com/pritunl/tools/logger"
)

var (
	output = make(chan *Kmsg, 4000)
)

type reader struct {
	boottime time.Time
}

func GetOutput(limit int) (entries []*Kmsg) {
	for len(entries) < limit {
		select {
		case entry := <-output:
			entries = append(entries, entry)
		default:
			return
		}
	}

	return
}

func (r *reader) Handle(msgRaw string) (err error) {
	doc := &Kmsg{}

	msgs := strings.SplitN(msgRaw, ";", 2)
	if len(msgs) != 2 {
		return
	}

	meta := msgs[0]

	doc.Message = msgs[1]

	metas := strings.Split(meta, ",")
	if len(metas) < 3 {
		return
	}

	doc.Priortiy, err = strconv.Atoi(metas[0])
	if err != nil {
		err = &errortypes.ParseError{
			errors.Wrap(err, "kmsg: Failed to parse doc priority"),
		}
		return
	}

	doc.Sequence, err = strconv.ParseInt(metas[1], 10, 64)
	if err != nil {
		err = &errortypes.ParseError{
			errors.Wrap(err, "kmsg: Failed to parse doc sequence"),
		}
		return
	}

	timestamp, err := strconv.ParseInt(metas[2], 10, 64)
	if err != nil {
		err = &errortypes.ParseError{
			errors.Wrap(err, "kmsg: Failed to parse doc timestamp"),
		}
		return
	}

	doc.Timestamp = r.boottime.Add(
		time.Duration(timestamp) * time.Microsecond)

	doc.Boot = r.boottime.Unix()

	output <- doc

	return
}

func (r *reader) Read() (err error) {
	file, err := os.Open("/dev/kmsg")
	if err != nil {
		err = &errortypes.ReadError{
			errors.Wrap(err, "kmsg: Failed to open kmsg"),
		}
		return
	}
	defer func() {
		_ = file.Close()
	}()

	n := 0
	skipped := 0
	buffer := make([]byte, 8192)

	for {
		n, err = file.Read(buffer)
		if err != nil {
			if err == io.EOF {
				err = nil
				return
			}

			if pathErr, ok := err.(*os.PathError); ok && skipped < 100 &&
				(pathErr.Err == syscall.EPIPE ||
					pathErr.Err == syscall.EINVAL) {

				skipped += 1
				err = nil
				continue
			}

			err = &errortypes.ReadError{
				errors.Wrap(err, "kmsg: Failed to read kmsg"),
			}
			return
		}
		skipped = 0

		err = r.Handle(string(buffer[:n]))
		if err != nil {
			logger.WithFields(logger.Fields{
				"error": err,
			}).Error("kmsg: Failed to handle kmsg")
			err = nil
		}
	}
}

func (r *reader) Run() {
	var err error

	r.boottime, err = GetBoottime()
	if err != nil {
		panic(err)
	}

	for {
		err = r.Read()
		if err != nil {
			logger.WithFields(logger.Fields{
				"error": err,
			}).Error("kmsg: Input handler error")
		}

		time.Sleep(5 * time.Second)
	}

	return
}

func startup(stream *stream.Stream) (err error) {
	if runtime.GOOS != "linux" {
		return
	}

	readr := &reader{}
	go readr.Run()

	return
}

func Register() {
	in := &input.Input{
		Name:    Type,
		Startup: startup,
	}

	input.Register(in)
}
