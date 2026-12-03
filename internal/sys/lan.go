package sys

import "net"

// InterfaceIPv4 is one IPv4 address of an up, non-loopback interface.
// Business packages apply the legacy discovery scoring (real NICs first,
// 192.168.* preferred) on top of this port (P6 W1c, ADR-026).
type InterfaceIPv4 struct {
	Name string
	Addr string
}

// LANNetwork is the LAN discovery capability port used by /api/connect.
type LANNetwork interface {
	LocalIPv4s() ([]InterfaceIPv4, error)
}

// LocalIPv4s lists the IPv4 addresses of interfaces that are up and not
// loopback. Interface order and per-interface address order match
// net.Interfaces so the dashboard can preserve the legacy URL ordering.
func (s *System) LocalIPv4s() ([]InterfaceIPv4, error) {
	ifaces, err := netInterfacesFunc()
	if err != nil {
		return nil, err
	}
	var out []InterfaceIPv4
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := interfaceAddrsFunc(iface)
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			ipnet, ok := addr.(*net.IPNet)
			if !ok || ipnet.IP.To4() == nil {
				continue
			}
			out = append(out, InterfaceIPv4{Name: iface.Name, Addr: ipnet.IP.String()})
		}
	}
	return out, nil
}
