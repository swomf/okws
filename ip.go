package main

import (
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"syscall"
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
	return conn.LocalAddr().(*net.UDPAddr).IP.String()
}

func SetupIPAndPort(bind string, port int) (usefulIPForTerminal string, actualPort int) {
	actualPort = UnusedTCPPort(bind, port) // port++ until port untaken
	if bind == "0.0.0.0" {
		return getPreferredOutboundIP(), actualPort
	}
	return bind, actualPort
}

// technically theres a race condition but idgaf
func UnusedTCPPort(bind string, startPort int) int {
	// https://github.com/google/syzkaller/blob/master/vm/vmimpl/vmimpl.go
	for port := startPort; port <= 65535; port++ {
		ln, err := net.Listen("tcp", fmt.Sprintf("%s:%d", bind, port))
		if err == nil {
			// --port 0 makes the os pick it so we dont just return port directly
			defer ln.Close()
			return ln.Addr().(*net.TCPAddr).Port
		}
		var opErr *net.OpError
		if errors.As(err, &opErr) && opErr.Op == "listen" {
			var syscallErr *os.SyscallError
			if errors.As(opErr.Err, &syscallErr) {
				if errors.Is(syscallErr.Err, syscall.EADDRINUSE) || errors.Is(syscallErr.Err, syscall.EACCES) {
					continue
				}
			}
		}
		log.Fatalf("error allocating port %s:%d: %v", bind, port, err)
	}
	log.Fatalf("no open port >= %d", startPort)
	return 0
}
