package psutil

type Listener struct {
	Protocol string
	Address  string
	Port     uint16
	Pid      int
	Name     string
}

func GetListeners() (listeners []*Listener, err error) {
	items, err := listenerList()
	if err != nil {
		return
	}

	// UDP has no listen state so unconnected client sockets on
	// ephemeral ports are indistinguishable from listeners
	low, high := localPortRange()

	listeners = []*Listener{}
	for _, item := range items {
		if item.Protocol == "udp" && item.Port >= low && item.Port <= high {
			continue
		}

		listeners = append(listeners, item)
	}

	return
}
