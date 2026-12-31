package psutil

import (
	"encoding/binary"
	"net"
	"strings"
	"syscall"
	"unsafe"

	"github.com/dropbox/godropbox/container/set"
	"github.com/dropbox/godropbox/errors"
	"github.com/pritunl/pritunl-endpoint/errortypes"
	"golang.org/x/sys/unix"
)

type freebsdIfData struct {
	Type       uint8
	Physical   uint8
	Addrlen    uint8
	Hdrlen     uint8
	LinkState  uint8
	Vhid       uint8
	Datalen    uint16
	Mtu        uint32
	Metric     uint32
	Baudrate   uint64
	Ipackets   uint64
	Ierrors    uint64
	Opackets   uint64
	Oerrors    uint64
	Collisions uint64
	Ibytes     uint64
	Obytes     uint64
	Imcasts    uint64
	Omcasts    uint64
	Iqdrops    uint64
	Oqdrops    uint64
	Noproto    uint64
	Hwassist   uint64
	Epoch      int64
	Lastchange [16]byte
}

const (
	ifFlagsOff = int(unsafe.Offsetof(unix.IfMsghdr{}.Flags))
	ifIndexOff = int(unsafe.Offsetof(unix.IfMsghdr{}.Index))
	ifDataOff  = int(unsafe.Offsetof(unix.IfMsghdr{}.Data))
	ifMinLen   = ifDataOff + int(unsafe.Sizeof(freebsdIfData{}))

	ifIpktsOff   = ifDataOff + int(unsafe.Offsetof(freebsdIfData{}.Ipackets))
	ifIerrOff    = ifDataOff + int(unsafe.Offsetof(freebsdIfData{}.Ierrors))
	ifOpktsOff   = ifDataOff + int(unsafe.Offsetof(freebsdIfData{}.Opackets))
	ifOerrOff    = ifDataOff + int(unsafe.Offsetof(freebsdIfData{}.Oerrors))
	ifIbytesOff  = ifDataOff + int(unsafe.Offsetof(freebsdIfData{}.Ibytes))
	ifObytesOff  = ifDataOff + int(unsafe.Offsetof(freebsdIfData{}.Obytes))
	ifIqdropsOff = ifDataOff + int(unsafe.Offsetof(freebsdIfData{}.Iqdrops))
	ifOqdropsOff = ifDataOff + int(unsafe.Offsetof(freebsdIfData{}.Oqdrops))
)

var networkIgnorePrefixes = []string{
	"lo",
	"bridge",
	"epair",
	"tap",
	"vm-",
	"pflog",
	"pfsync",
}

func networkIgnore(name string, flags int) bool {
	if flags&unix.IFF_LOOPBACK != 0 {
		return true
	}
	for _, prefix := range networkIgnorePrefixes {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

func networkFetchRib() (rib []byte, err error) {
	for i := 0; i < 3; i++ {
		rib, err = syscall.RouteRIB(syscall.NET_RT_IFLIST, 0)
		if err != syscall.ENOMEM {
			break
		}
	}

	return
}

func networkList(filter set.Set, skipVirt bool) (
	stats []*networkStat, err error) {

	rib, err := networkFetchRib()
	if err != nil {
		err = &errortypes.ReadError{
			errors.Wrap(err, "psutil: Failed to fetch interface list"),
		}
		return
	}

	ifaces, err := net.Interfaces()
	if err != nil {
		err = &errortypes.ReadError{
			errors.Wrap(err, "psutil: Failed to parse interface list"),
		}
		return
	}

	names := map[int]string{}
	for _, iface := range ifaces {
		names[iface.Index] = iface.Name
	}

	for off := 0; off+4 <= len(rib); {
		msgLen := int(binary.NativeEndian.Uint16(rib[off : off+2]))
		if msgLen < 4 || off+msgLen > len(rib) {
			break
		}

		if rib[off+3] == unix.RTM_IFINFO && msgLen >= ifMinLen {
			idx := int(binary.NativeEndian.Uint16(
				rib[off+ifIndexOff : off+ifIndexOff+2]))
			flags := int(binary.NativeEndian.Uint32(
				rib[off+ifFlagsOff : off+ifFlagsOff+4]))
			name := names[idx]

			if name != "" && !networkIgnore(name, flags) &&
				!(skipVirt && len(name) == 14) &&
				!(filter != nil && !filter.Contains(name)) {

				u64 := func(rel int) uint64 {
					o := off + rel
					return binary.NativeEndian.Uint64(rib[o : o+8])
				}

				stats = append(stats, &networkStat{
					Name:        name,
					BytesRecv:   u64(ifIbytesOff),
					BytesSent:   u64(ifObytesOff),
					PacketsRecv: u64(ifIpktsOff),
					PacketsSent: u64(ifOpktsOff),
					ErrorsRecv:  u64(ifIerrOff),
					ErrorsSent:  u64(ifOerrOff),
					DropsRecv:   u64(ifIqdropsOff),
					DropsSent:   u64(ifOqdropsOff),
				})
			}
		}

		off += msgLen
	}

	return
}
