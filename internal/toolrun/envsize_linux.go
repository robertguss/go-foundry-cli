//go:build linux

package toolrun

import "golang.org/x/sys/unix"

// sysconfARGMAX returns the host _SC_ARG_MAX value via sysconf. If the value
// cannot be read, it falls back to a conservative 2 MiB upper bound.
func sysconfARGMAX() int64 {
	if n, err := unix.Sysconf(unix.SC_ARG_MAX); err == nil && n > 0 {
		return int64(n)
	}
	return 2 << 20
}
