package main

import (
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

// entry represents a single row in the file list.
type entry struct {
	Name string
	Path string
	Kind entryKind
}

type entryKind int

const (
	entryUp entryKind = iota
	entryDir
	entryFile
)

// LoadEntries returns directories and supported audio files in a folder.
func LoadEntries(dir string) ([]entry, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var dirs []entry
	var files []entry

	for _, item := range entries {
		name := item.Name()
		path := filepath.Join(dir, name)

		if isHiddenEntry(name, path) {
			continue
		}

		if item.IsDir() {
			dirs = append(dirs, entry{Name: name, Path: path, Kind: entryDir})
			continue
		}

		if isSupportedAudio(name) {
			files = append(files, entry{Name: name, Path: path, Kind: entryFile})
		}
	}

	sortEntries(dirs)
	sortEntries(files)

	var out []entry
	if parent, ok := parentDir(dir); ok {
		out = append(out, entry{Name: "...", Path: parent, Kind: entryUp})
	}

	out = append(out, dirs...)
	out = append(out, files...)

	return out, nil
}

func sortEntries(items []entry) {
	sort.Slice(items, func(i, j int) bool {
		return strings.ToLower(items[i].Name) < strings.ToLower(items[j].Name)
	})
}

func isSupportedAudio(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	return ext == ".mp3" || ext == ".flac"
}

func parentDir(dir string) (string, bool) {
	parent := filepath.Dir(dir)
	if parent == dir {
		return "", false
	}
	return parent, true
}

func normalizeDriveRoot(path string) string {
	if runtime.GOOS != "windows" {
		return path
	}
	volume := filepath.VolumeName(path)
	if volume == "" {
		return path
	}
	clean := filepath.Clean(path)
	root := volume + string(os.PathSeparator)
	if strings.EqualFold(clean, root) {
		return root
	}
	return path
}

func drivePathForKey(key string) (string, bool) {
	if runtime.GOOS != "windows" {
		return "", false
	}
	if len(key) != 1 {
		return "", false
	}
	letter := strings.ToUpper(key)
	for _, drive := range listAvailableDrives() {
		driveLetter := strings.TrimSuffix(strings.ToUpper(drive.Path), ":\\")
		if driveLetter == letter {
			return drive.Path, true
		}
	}
	return "", false
}

func isVolumeRoot(dir string) bool {
	if runtime.GOOS != "windows" {
		return false
	}
	volume := filepath.VolumeName(dir)
	if volume == "" {
		return false
	}
	clean := filepath.Clean(dir)
	root := volume + string(os.PathSeparator)
	return strings.EqualFold(clean, root)
}
