package psutil

import (
	"fmt"
	"os"
	"runtime"

	"github.com/dropbox/godropbox/errors"
	"github.com/pritunl/pritunl-endpoint/errortypes"
)

func GetHostname() (hostname string, err error) {
	hostname, err = os.Hostname()
	if err != nil {
		err = &errortypes.ReadError{
			errors.Wrap(err, "psutil: Failed to read hostname"),
		}
		return
	}

	return
}

func GetUptime() (uptime uint64, err error) {
	uptime, err = hostUptime()
	if err != nil {
		return
	}

	return
}

func GetVirtualization() (virt string, err error) {
	virt, err = hostVirtualization()
	if err != nil {
		return
	}

	return
}

func GetPlatform() (platform string, err error) {
	platformId, platformVersion, err := hostPlatform()
	if err != nil {
		return
	}

	platform = fmt.Sprintf("%s-%s-%s",
		runtime.GOOS, platformId, platformVersion)

	return
}
