package cmd

import (
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"

	"skills-repository/api"
)

func runServe(args []string, staticFS fs.FS) {
	fset := newFlagSet("serve")
	port := fset.Int("port", 8080, "port to listen on")
	fset.Usage = func() {
		fmt.Fprintf(os.Stderr, `Usage: skills serve [--port <port>]

Start the web UI server.

Flags:
`)
		fset.PrintDefaults()
	}
	parseFlags(fset, args)

	addr := fmt.Sprintf(":%d", *port)
	fmt.Printf("Local:   http://localhost%s\n", addr)
	if ip := lanIP(); ip != "" {
		fmt.Printf("Network: http://%s:%d  (LAN devices use this address)\n", ip, *port)
		fmt.Printf("\nTo push a skill from another device:\n")
		fmt.Printf("  curl -X POST http://%s:%d/api/import -F \"file=@./your-skill.zip\"\n\n", ip, *port)
	}

	api.ServerPort = *port
	handler := api.NewServerHandler(staticFS)
	if err := http.ListenAndServe(addr, handler); err != nil {
		fmt.Fprintf(os.Stderr, "server error: %v\n", err)
		os.Exit(1)
	}
}

// lanIP returns the machine's LAN IPv4 address.
func lanIP() string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return ""
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			var ip net.IP
			switch v := addr.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			if ip4 := ip.To4(); ip4 != nil && !ip4.IsLoopback() {
				return ip4.String()
			}
		}
	}
	return ""
}
