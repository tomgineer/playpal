//go:build windows

package main

import (
	"strings"
	"syscall"
)

func isHiddenEntry(name, path string) bool {
	lower := strings.ToLower(name)
	switch lower {
	case "$recycle.bin", "recycle bin", "system volume information":
		return true
	}
	if strings.HasPrefix(lower, ".") {
		return true
	}

	attrs, err := syscall.GetFileAttributes(syscall.StringToUTF16Ptr(path))
	if err != nil {
		return false
	}

	if attrs&syscall.FILE_ATTRIBUTE_HIDDEN != 0 {
		return true
	}
	if attrs&syscall.FILE_ATTRIBUTE_SYSTEM != 0 {
		return true
	}
	return false
}
