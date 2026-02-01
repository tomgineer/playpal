//go:build !windows

package main

import "strings"

func isHiddenEntry(name, path string) bool {
	_ = path
	return strings.HasPrefix(name, ".")
}
