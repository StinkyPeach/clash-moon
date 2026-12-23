//go:build windows || linux || darwin

package platform

import (
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"
)

func servePAC(opts ProxyOptions) (*http.Server, string, error) {
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return nil, "", err
	}
	path := "/" + RandomID() + ".pac"
	addr := "http://" + l.Addr().String() + path

	script := strings.ReplaceAll(opts.PAC, "%mixed-port%", opts.Port)
	srv := &http.Server{ReadHeaderTimeout: 3 * time.Second, Handler: http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r.URL.Path != path {
			http.NotFound(rw, r)
			return
		}
		rw.Header().Set("Content-Type", "application/x-ns-proxy-autoconfig")
		fmt.Fprint(rw, script)
	})}
	go srv.Serve(l)
	return srv, addr, nil
}
