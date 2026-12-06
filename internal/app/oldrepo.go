package app

import (
	"io/fs"
	"path"
	"slices"
	"strings"
)

// OldRepo is a package repository line left from before tele's packages were
// signed (#342): one that installs tele with no check and stops working once
// the old repositories go. File is where it was found, empty when nothing
// was. Unsure says the file could not be read, so it may hold the old line or
// a new one.
type OldRepo struct {
	File   string
	Unsure bool
}

const aptRepo = "apt.fury.io/sorokin-vladimir"

// FindOldRepo looks for an old repository line in the system's package
// manager configuration under root, the file system's root. Only Linux has
// one.
func FindOldRepo(goos string, root fs.FS) OldRepo {
	if goos != "linux" {
		return OldRepo{}
	}
	var unsure OldRepo
	for _, place := range repoPlaces {
		names, _ := fs.Glob(root, place.glob)
		for _, name := range names {
			data, err := fs.ReadFile(root, name)
			if err != nil {
				if unsure.File == "" && slices.Contains(readmeFiles, name) {
					unsure = OldRepo{File: "/" + name, Unsure: true}
				}
				continue
			}
			if place.old(string(data)) {
				return OldRepo{File: "/" + path.Clean(name)}
			}
		}
	}
	return unsure
}

// readmeFiles are the files the README told people to write before the
// packages were signed. One that cannot be read may hold the old line; any
// other file nobody told them to write is left alone.
var readmeFiles = []string{
	"etc/apt/sources.list.d/tele.list",
	"etc/yum.repos.d/tele.repo",
}

// repoPlaces is where each package manager keeps its repositories, and how an
// old line for tele's repository reads there.
var repoPlaces = []struct {
	glob string
	old  func(text string) bool
}{
	{"etc/apt/sources.list", oldAptList},
	{"etc/apt/sources.list.d/*.list", oldAptList},
	{"etc/apt/sources.list.d/*.sources", oldAptSources},
	{"etc/yum.repos.d/*.repo", oldRpmRepo},
	{"etc/zypp/repos.d/*.repo", oldRpmRepo},
	{"etc/apk/repositories", oldApkRepositories},
}

const apkRepo = "alpine.fury.io/sorokin-vladimir"

// oldApkRepositories reports whether apk's repository list names tele's
// Alpine repository at all: it goes away whole, signed or not.
func oldApkRepositories(text string) bool {
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "#") && strings.Contains(line, apkRepo) {
			return true
		}
	}
	return false
}

const rpmRepo = "yum.fury.io/sorokin-vladimir"

// oldRpmRepo reports whether a dnf or zypper repository file has a section
// for tele's repository that does not turn package checks on. A section
// starts at its [name] line and runs to the next one.
func oldRpmRepo(text string) bool {
	ours, checked := false, false
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";"):
			continue
		case strings.HasPrefix(line, "["):
			if ours && !checked {
				return true
			}
			ours, checked = false, false
		case strings.Contains(line, rpmRepo):
			ours = true
		}
		key, value, ok := strings.Cut(line, "=")
		if ok && strings.TrimSpace(key) == "gpgcheck" {
			checked = isOn(strings.TrimSpace(value))
		}
	}
	return ours && !checked
}

// isOn reads a dnf or zypper boolean the way they do.
func isOn(value string) bool {
	switch strings.ToLower(value) {
	case "1", "yes", "true", "on":
		return true
	}
	return false
}

// oldAptSources reports whether a deb822 source file has an entry for tele's
// repository that tells apt to trust it unchecked. Entries are separated by
// blank lines, and field names are matched without regard to case.
func oldAptSources(text string) bool {
	for _, entry := range strings.Split(text, "\n\n") {
		ours, trusted := false, false
		for _, line := range strings.Split(entry, "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "#") {
				continue
			}
			if strings.Contains(line, aptRepo) {
				ours = true
			}
			key, value, ok := strings.Cut(line, ":")
			if ok && strings.EqualFold(strings.TrimSpace(key), "trusted") &&
				strings.EqualFold(strings.TrimSpace(value), "yes") {
				trusted = true
			}
		}
		if ours && trusted {
			return true
		}
	}
	return false
}

// oldAptList reports whether a one-line-style apt source list has a line for
// tele's repository that tells apt to trust it unchecked.
func oldAptList(text string) bool {
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "#") {
			continue
		}
		if strings.Contains(line, aptRepo) && strings.Contains(line, "trusted=yes") {
			return true
		}
	}
	return false
}
