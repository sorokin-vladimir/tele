package app

import (
	"io/fs"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
)

func file(text string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(text)} }

func TestFindOldRepo_TheOldAptLineIsFound(t *testing.T) {
	root := fstest.MapFS{
		"etc/apt/sources.list.d/tele.list": file("deb [trusted=yes] https://apt.fury.io/sorokin-vladimir/ /\n"),
	}

	got := FindOldRepo("linux", root)

	assert.Equal(t, OldRepo{File: "/etc/apt/sources.list.d/tele.list"}, got)
}

func TestFindOldRepo_TheOldAptLineIsFoundInTheMainList(t *testing.T) {
	root := fstest.MapFS{
		"etc/apt/sources.list": file("deb http://deb.debian.org/debian trixie main\n" +
			"deb [trusted=yes] https://apt.fury.io/sorokin-vladimir/ /\n"),
	}

	got := FindOldRepo("linux", root)

	assert.Equal(t, OldRepo{File: "/etc/apt/sources.list"}, got)
}

// apt modernize-sources turns tele.list into this on Debian 13 and Ubuntu
// 24.04 and later.
func TestFindOldRepo_TheOldAptEntryIsFoundInADeb822File(t *testing.T) {
	root := fstest.MapFS{
		"etc/apt/sources.list.d/tele.sources": file("Types: deb\n" +
			"URIs: https://apt.fury.io/sorokin-vladimir/\n" +
			"Suites: /\n" +
			"trusted: Yes\n"),
	}

	got := FindOldRepo("linux", root)

	assert.Equal(t, OldRepo{File: "/etc/apt/sources.list.d/tele.sources"}, got)
}

const oldRepoFile = "[tele]\n" +
	"name=tele\n" +
	"baseurl=https://yum.fury.io/sorokin-vladimir/\n" +
	"enabled=1\n" +
	"gpgcheck=0\n"

func TestFindOldRepo_TheOldRpmSectionIsFound(t *testing.T) {
	root := fstest.MapFS{"etc/yum.repos.d/tele.repo": file(oldRepoFile)}

	got := FindOldRepo("linux", root)

	assert.Equal(t, OldRepo{File: "/etc/yum.repos.d/tele.repo"}, got)
}

func TestFindOldRepo_TheOldRpmSectionIsFoundWhereZypperReads(t *testing.T) {
	root := fstest.MapFS{"etc/zypp/repos.d/tele.repo": file(oldRepoFile)}

	got := FindOldRepo("linux", root)

	assert.Equal(t, OldRepo{File: "/etc/zypp/repos.d/tele.repo"}, got)
}

// The Alpine repository goes away whole, so any line naming it is old.
func TestFindOldRepo_TheAlpineRepositoryIsFound(t *testing.T) {
	root := fstest.MapFS{
		"etc/apk/repositories": file("https://dl-cdn.alpinelinux.org/alpine/v3.23/main\n" +
			"https://alpine.fury.io/sorokin-vladimir/\n"),
	}

	got := FindOldRepo("linux", root)

	assert.Equal(t, OldRepo{File: "/etc/apk/repositories"}, got)
}

func TestFindOldRepo_NewLinesAndOtherRepositoriesAreLeftAlone(t *testing.T) {
	cases := map[string]fstest.MapFS{
		"nothing at all": {},
		"the signed apt line": {
			"etc/apt/sources.list.d/tele.list": file("deb [signed-by=/etc/apt/keyrings/tele.asc] https://apt.fury.io/sorokin-vladimir/ * *\n"),
		},
		"the old apt line commented out": {
			"etc/apt/sources.list.d/tele.list": file("# deb [trusted=yes] https://apt.fury.io/sorokin-vladimir/ /\n"),
		},
		"another repository trusted unchecked": {
			"etc/apt/sources.list.d/other.list": file("deb [trusted=yes] https://example.org/apt/ /\n"),
			"etc/apt/sources.list.d/tele.list":  file("deb [signed-by=/etc/apt/keyrings/tele.asc] https://apt.fury.io/sorokin-vladimir/ * *\n"),
		},
		"a signed deb822 entry beside another trusted one": {
			"etc/apt/sources.list.d/all.sources": file("Types: deb\n" +
				"URIs: https://apt.fury.io/sorokin-vladimir/\n" +
				"Suites: *\n" +
				"Signed-By: /etc/apt/keyrings/tele.asc\n" +
				"\n" +
				"Types: deb\n" +
				"URIs: https://example.org/apt/\n" +
				"Suites: /\n" +
				"Trusted: yes\n"),
		},
		"the signed rpm section": {
			"etc/yum.repos.d/tele.repo": file("[tele]\n" +
				"baseurl=https://yum.fury.io/sorokin-vladimir/\n" +
				"gpgcheck=1\n" +
				"repo_gpgcheck=1\n"),
		},
		"another rpm section unchecked after a signed one of ours": {
			"etc/yum.repos.d/mixed.repo": file("[tele]\n" +
				"baseurl=https://yum.fury.io/sorokin-vladimir/\n" +
				"gpgcheck=1\n" +
				"[other]\n" +
				"baseurl=https://example.org/rpm/\n" +
				"gpgcheck=0\n"),
		},
		"the Alpine repository commented out": {
			"etc/apk/repositories": file("#https://alpine.fury.io/sorokin-vladimir/\n"),
		},
	}
	for name, root := range cases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, OldRepo{}, FindOldRepo("linux", root))
		})
	}
}

func TestFindOldRepo_OnlyLinuxIsLookedAt(t *testing.T) {
	root := fstest.MapFS{"etc/yum.repos.d/tele.repo": file(oldRepoFile)}

	for _, goos := range []string{"darwin", "windows", "freebsd"} {
		assert.Equal(t, OldRepo{}, FindOldRepo(goos, root), goos)
	}
}

func TestFindOldRepo_AnOldLineOutweighsAnUnreadableFile(t *testing.T) {
	root := denying{
		MapFS: fstest.MapFS{
			"etc/apt/sources.list.d/tele.list": file(""),
			"etc/yum.repos.d/tele.repo":        file(oldRepoFile),
		},
		names: []string{"etc/apt/sources.list.d/tele.list"},
	}

	got := FindOldRepo("linux", root)

	assert.Equal(t, OldRepo{File: "/etc/yum.repos.d/tele.repo"}, got)
}

func TestFindOldRepo_AnUnreadableFileNobodyWasToldToWriteIsLeftAlone(t *testing.T) {
	name := "etc/apt/sources.list.d/private.list"
	root := denying{MapFS: fstest.MapFS{name: file("")}, names: []string{name}}

	assert.Equal(t, OldRepo{}, FindOldRepo("linux", root))
}

// denying refuses to open the names it holds, the way a file made under
// umask 077 refuses anyone but root, and lists them all the same.
type denying struct {
	fstest.MapFS
	names []string
}

func (d denying) Open(name string) (fs.File, error) {
	if slices.Contains(d.names, name) {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrPermission}
	}
	return d.MapFS.Open(name)
}

// ReadFile goes through Open: MapFS's own would skip the refusal.
func (d denying) ReadFile(name string) ([]byte, error) {
	return fs.ReadFile(struct{ fs.FS }{d}, name)
}

// With umask 077 the README's commands leave a file only root reads, on
// Debian 13 and Fedora 43: whether it holds the old line cannot be told.
func TestFindOldRepo_AnUnreadableFileOfTheReadmesNameIsUnsure(t *testing.T) {
	for _, name := range []string{"etc/apt/sources.list.d/tele.list", "etc/yum.repos.d/tele.repo"} {
		t.Run(name, func(t *testing.T) {
			root := denying{MapFS: fstest.MapFS{name: file("")}, names: []string{name}}

			got := FindOldRepo("linux", root)

			assert.Equal(t, OldRepo{File: "/" + name, Unsure: true}, got)
		})
	}
}
