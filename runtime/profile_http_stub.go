//go:build !flagprofilehttp

package runtime

import (
	"fmt"
	"os"
)

func startProfileHTTP(addr string) bool {
	if addr == "" {
		return false
	}
	fmt.Fprintf(os.Stderr, "flag-lang: FLAG_PROFILE_HTTP=%q requires the flagprofilehttp build tag\n", addr)
	return false
}
