//go:build windows

package main

import (
	"strings"
	"unicode/utf16"

	"golang.org/x/sys/windows"
)

func listAvailableDrives() []entry {
	mask, err := windows.GetLogicalDrives()
	if err != nil {
		return nil
	}

	entries := make([]entry, 0, 8)
	for i := 0; i < 26; i++ {
		if mask&(1<<uint(i)) == 0 {
			continue
		}
		letter := string(rune('A' + i))
		path := letter + ":\\"
		name := letter + ":"
		if label := volumeLabel(path); label != "" {
			name = letter + ": (" + label + ")"
		}
		entries = append(entries, entry{Name: name, Path: path, Kind: entryDir})
	}

	return entries
}

func volumeLabel(root string) string {
	buf := make([]uint16, 261)
	err := windows.GetVolumeInformation(
		windows.StringToUTF16Ptr(root),
		&buf[0],
		uint32(len(buf)),
		nil,
		nil,
		nil,
		nil,
		0,
	)
	if err != nil {
		return ""
	}
	label := utf16.Decode(buf)
	out := strings.TrimRight(string(label), "\x00")
	return strings.TrimSpace(out)
}
