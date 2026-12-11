//go:build windows

package dock

import (
	"os"
	"syscall"
)

func shortName(path string) string {
	if _, err := os.Stat(path); err != nil {
		return path
	}
	long, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return path
	}
	size, err := syscall.GetShortPathName(long, nil, 0)
	if err != nil || size == 0 {
		return path
	}
	buf := make([]uint16, size)
	n, err := syscall.GetShortPathName(long, &buf[0], size)
	if err != nil || n == 0 || n > size {
		return path
	}
	short := syscall.UTF16ToString(buf[:n])
	if short == "" || spaced(short) {
		return path
	}
	return short
}
