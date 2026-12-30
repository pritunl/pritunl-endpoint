package psutil

import (
	"os"
	"strings"

	"github.com/dropbox/godropbox/errors"
	"github.com/pritunl/pritunl-endpoint/errortypes"
	"golang.org/x/sys/unix"
)

const hostClockPath = "/sys/devices/system/clocksource/clocksource0/" +
	"available_clocksource"

type hostDmiVirt struct {
	Prefix string
	Virt   string
}

var hostDmiPaths = []string{
	"/sys/class/dmi/id/product_name",
	"/sys/class/dmi/id/sys_vendor",
	"/sys/class/dmi/id/board_vendor",
	"/sys/class/dmi/id/bios_vendor",
}

var hostDmiVirts = []hostDmiVirt{
	{"KVM", "kvm"},
	{"OpenStack", "kvm"},
	{"KubeVirt", "kvm"},
	{"VMware", "vmware"},
	{"VMW", "vmware"},
	{"innotek GmbH", "vbox"},
	{"VirtualBox", "vbox"},
	{"Xen", "xen"},
	{"BHYVE", "bhyve"},
	{"Parallels", "parallels"},
}

var hostDmiEmulators = []hostDmiVirt{
	{"QEMU", "qemu"},
	{"Bochs", "bochs"},
}

func hostReadFile(pth string) string {
	data, err := os.ReadFile(pth)
	if err != nil {
		return ""
	}

	return strings.TrimSpace(string(data))
}

func hostDmiMatch(values []string, virts []hostDmiVirt) string {
	for _, value := range values {
		for _, dmiVirt := range virts {
			if strings.HasPrefix(value, dmiVirt.Prefix) {
				return dmiVirt.Virt
			}
		}
	}

	return ""
}

func hostUptime() (uptime uint64, err error) {
	info := &unix.Sysinfo_t{}

	err = unix.Sysinfo(info)
	if err != nil {
		err = &errortypes.ReadError{
			errors.Wrap(err, "psutil: Failed to read sysinfo"),
		}
		return
	}

	uptime = uint64(info.Uptime)

	return
}

func hostVirtualization() (virt string, err error) {
	if hostReadFile("/sys/hypervisor/type") == "xen" {
		if strings.Contains(
			hostReadFile("/proc/xen/capabilities"), "control_d") {

			return
		}

		virt = "xen"
		return
	}

	values := []string{}
	for _, pth := range hostDmiPaths {
		values = append(values, hostReadFile(pth))
	}

	virt = hostDmiMatch(values, hostDmiVirts)
	if virt != "" {
		return
	}

	clock := hostReadFile(hostClockPath)
	if strings.Contains(clock, "kvm-clock") {
		virt = "kvm"
		return
	}
	if strings.Contains(clock, "hyperv_clocksource") {
		virt = "hyperv"
		return
	}

	virt = hostDmiMatch(values, hostDmiEmulators)

	return
}

func hostPlatform() (platformId, platformVersion string, err error) {
	data, err := os.ReadFile("/etc/os-release")
	if err != nil {
		data, err = os.ReadFile("/usr/lib/os-release")
		if err != nil {
			err = &errortypes.ReadError{
				errors.Wrap(err, "psutil: Failed to read os release"),
			}
			return
		}
	}

	for _, line := range strings.Split(string(data), "\n") {
		key, val, ok := strings.Cut(strings.TrimSpace(line), "=")
		if !ok {
			continue
		}

		val = strings.Trim(val, "\"'")

		switch key {
		case "ID":
			platformId = val
		case "VERSION_ID":
			platformVersion = val
		}
	}

	return
}
