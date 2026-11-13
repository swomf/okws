package main

import (
	"fmt"
	"net"
)

func getPreferredOutboundIP() string {
	// the destination below does not need to exist at all but the
	// destination itself determines the preferred outbound IP
	// in particular, 127.0.0.1 may be used as a default bind if 0.0.0.0
	// is used instead; this would be useless
	conn, err := net.Dial("udp", "9.9.9.9:80")
	if err != nil {
		// dont even try
		return "0.0.0.0"
	}
	defer conn.Close()

	localAddr := conn.LocalAddr().(*net.UDPAddr)

	return localAddr.IP.String()
}

// if bind is an empty string, 0.0.0.0 is chosen.
func setupAddress(bind string, port int) (address string, bindToDisplay string) {
	if len(bind) == 0 {
		return fmt.Sprintf("%s:%d", "0.0.0.0", port), getPreferredOutboundIP()
	} else {
		return fmt.Sprintf("%s:%d", bind, port), bind
	}
}
