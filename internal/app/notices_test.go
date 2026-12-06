package app

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sorokin-vladimir/tele/internal/notices"
)

func serviceNotice(all []notices.Notice) (notices.Notice, bool) {
	for _, n := range all {
		if n.ID == "service-prompt-v2.0" {
			return n, true
		}
	}
	return notices.Notice{}, false
}

func TestStartupNotices_AServiceIsOfferedOnceLoggedIn(t *testing.T) {
	installs := 0
	offer := &ServiceOffer{App: "tele-beta", Install: func(context.Context) (string, error) {
		installs++
		return "installed", nil
	}}

	n, ok := serviceNotice(StartupNotices("/state", false, false, offer, OldRepo{}))

	require.True(t, ok, "a tele that can install its service offers to")
	assert.True(t, n.Asks(), "it is a question")
	assert.True(t, n.AfterLogin, "asked only once logged in")
	assert.Contains(t, n.Body, "tele-beta daemon install", "naming the command for whoever changes their mind")
	text, err := n.Yes(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "installed", text)
	assert.Equal(t, 1, installs, "a yes installs it")
}

func TestStartupNotices_NoOfferNoQuestion(t *testing.T) {
	_, ok := serviceNotice(StartupNotices("/state", false, false, nil, OldRepo{}))

	assert.False(t, ok)
}

func repoNotice(all []notices.Notice) (notices.Notice, bool) {
	for _, n := range all {
		if n.ID == "signed-packages-v2.1.7" {
			return n, true
		}
	}
	return notices.Notice{}, false
}

const wantDocLink = "https://github.com/sorokin-vladimir/tele/blob/main/docs/signed-packages.md"

func TestStartupNotices_AnOldRepositoryLineIsNamed(t *testing.T) {
	n, ok := repoNotice(StartupNotices("/state", false, false, nil,
		OldRepo{File: "/etc/apt/sources.list.d/tele.list"}))

	require.True(t, ok)
	assert.False(t, n.Asks(), "it tells, it does not ask")
	assert.Positive(t, n.Delay, "it is read before it goes")
	assert.Contains(t, n.Body, "/etc/apt/sources.list.d/tele.list", "naming the file to change")
	assert.Contains(t, n.Body, wantDocLink, "and where to read what to put instead")
	assert.NotContains(t, n.Body, "If ", "there is no doubt about it")
}

func TestStartupNotices_AnUnreadableRepositoryFileIsNamedWithADoubt(t *testing.T) {
	n, ok := repoNotice(StartupNotices("/state", false, false, nil,
		OldRepo{File: "/etc/yum.repos.d/tele.repo", Unsure: true}))

	require.True(t, ok)
	assert.Contains(t, n.Body, "/etc/yum.repos.d/tele.repo")
	assert.Contains(t, n.Body, "could not be read", "saying why it cannot tell")
	assert.Contains(t, n.Body, "If ", "and that it may not apply")
	assert.Contains(t, n.Body, wantDocLink)
}

func TestStartupNotices_NoOldRepositoryNoNotice(t *testing.T) {
	_, ok := repoNotice(StartupNotices("/state", false, false, nil, OldRepo{}))

	assert.False(t, ok)
}
