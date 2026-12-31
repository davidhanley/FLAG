//go:build flagprofilehttp

package runtime

import (
	"fmt"
	"net/http"
	_ "net/http/pprof"
	"os"
)

func startProfileHTTP(addr string) bool {
	if addr == "" {
		return false
	}
	go func() {
		if err := http.ListenAndServe(addr, nil); err != nil {
			fmt.Fprintf(os.Stderr, "flag-lang: profile HTTP server failed: %v\n", err)
		}
	}()
	return true
}
