package psutil

import (
	"strings"
	"time"

	"github.com/dropbox/godropbox/errors"
	"github.com/pritunl/pritunl-endpoint/errortypes"
	"golang.org/x/sys/unix"
)

func hostUptime() (uptime uint64, err error) {
	boottime, err := unix.SysctlTimeval("kern.boottime")
	if err != nil {
		err = &errortypes.ReadError{
			errors.Wrap(err, "psutil: Failed to read boottime"),
		}
		return
	}

	elapsed := time.Now().Unix() - int64(boottime.Sec)
	if elapsed > 0 {
		uptime = uint64(elapsed)
	}

	return
}

func hostVirtualization() (virt string, err error) {
	guest, err := unix.Sysctl("kern.vm_guest")
	if err != nil {
		err = &errortypes.ReadError{
			errors.Wrap(err, "psutil: Failed to read vm guest"),
		}
		return
	}

	guest = strings.TrimSpace(guest)

	switch guest {
	case "none":
		virt = ""
	case "hv":
		virt = "hyperv"
	default:
		virt = guest
	}

	return
}

func hostPlatform() (platformId, platformVersion string, err error) {
	ostype, err := unix.Sysctl("kern.ostype")
	if err != nil {
		err = &errortypes.ReadError{
			errors.Wrap(err, "psutil: Failed to read os type"),
		}
		return
	}

	release, err := kernelRelease()
	if err != nil {
		return
	}

	platformId = strings.ToLower(strings.TrimSpace(ostype))
	platformVersion = release

	return
}
