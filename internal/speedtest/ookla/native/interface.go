package native

import (
	"fmt"
	"net"

	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/results"
	"github.com/showwin/speedtest-go/speedtest"
)

func populateInterface(info *speedtest.User, result *results.SpeedtestOutput) {
	result.Isp = &info.Isp
	result.Interface = &results.Interface{
		ExternalIP: info.IP,
	}

	if iface, ip, err := defaultInterface(); err == nil {
		result.Interface.Name = iface.Name
		result.Interface.MacAddr = iface.HardwareAddr.String()
		result.Interface.InternalIP = ip.String()
	}
}

// defaultInterface determines the default network interface
// without sending any packets
func defaultInterface() (*net.Interface, *net.IP, error) {
	conn, err := net.Dial("udp4", "1.1.1.1:80")
	if err != nil {
		return nil, nil, err
	}
	defer conn.Close()

	localIP := conn.LocalAddr().(*net.UDPAddr).IP

	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, nil, err
	}

	for _, iface := range interfaces {
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}

		for _, addr := range addrs {
			ip, _, err := net.ParseCIDR(addr.String())
			if err == nil && ip.Equal(localIP) {
				return &iface, &localIP, nil
			}
		}
	}

	return nil, nil, fmt.Errorf("default interface not found")
}
