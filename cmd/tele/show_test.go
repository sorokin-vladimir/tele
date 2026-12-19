package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/sorokin-vladimir/tele/internal/config"
	"github.com/sorokin-vladimir/tele/internal/core"
	"github.com/sorokin-vladimir/tele/internal/core/project"
	"github.com/sorokin-vladimir/tele/internal/domain"
	"github.com/sorokin-vladimir/tele/internal/telerr"
)

var me = project.LoggedInUser{ID: 77, Username: "ada", Name: "Ada Lovelace"}

func (f *fakeAccount) History(_ context.Context, h domain.HistoryKey, before, limit int) ([]domain.Message, error) {
	f.historyAsked = append(f.historyAsked, historyAsk{h, before, limit})
	return f.history, nil
}

func (f *fakeAccount) HistoryAround(_ context.Context, h domain.HistoryKey, id, limit int) ([]domain.Message, error) {
	f.aroundAsked = append(f.aroundAsked, historyAsk{h, id, limit})
	if f.aroundErr != nil {
		return nil, f.aroundErr
	}
	return f.history, nil
}

func (f *fakeAccount) MarkRead(_ context.Context, h domain.HistoryKey, maxID int) error {
	f.markedRead = append(f.markedRead, historyAsk{h: h, before: maxID})
	return f.markErr
}

// historyAsk is a history asked for, and from where.
type historyAsk struct {
	h             domain.HistoryKey
	before, limit int
}

func held(acc *fakeAccount) heldAccount {
	return heldAccount{accountSurface: acc, me: me, cfg: &config.Config{CLI: config.CLIConfig{NameWidth: 20}}}
}

// cli.name_width is read by each command from its own config as it starts:
// the next `tele show` cuts a sender's name, and the next `tele chats` a
// chat's title, at the width the file names, and at 20 when it names none
// (#181).
func TestTakesHold_cli_name_width(t *testing.T) {
	_, cfgPath := isolatedHome(t)
	const long = "Alexander Konstantinovich Long"
	shown := func() (show, chats string) {
		t.Helper()
		s, err := newSetup(cfgPath)
		if err != nil {
			t.Fatal(err)
		}
		acc := newFakeAccount()
		acc.byName = map[core.ChatName]project.ChatRow{{ID: 42}: {ID: 42, Title: "Group"}}
		acc.history = []domain.Message{{ID: 1, Date: at(25, 9, 0), SenderName: long, Text: "hi"}}
		acc.chats = []project.ChatRow{{ID: 42, Title: long, Unread: 1}}
		a := heldAccount{accountSurface: acc, me: me, cfg: s.store.Current()}
		var showOut, chatsOut bytes.Buffer
		if err := showMessages(shortCtx(t), a, &showOut, "42", showQuery{limit: 1}); err != nil {
			t.Fatal(err)
		}
		if err := listChats(shortCtx(t), a, &chatsOut, nil, chatsQuery{nameWidth: a.cfg.CLI.NameWidth}); err != nil {
			t.Fatal(err)
		}
		return showOut.String(), chatsOut.String()
	}

	show, chats := shown()
	assertSays(t, show, "Alexander Konstanti…:")
	assertSays(t, chats, "Alexander Konstanti…  1 unread")

	body := "telegram:\n  api_id: 1\n  api_hash: x\ncli:\n  name_width: 6\n"
	if err := os.WriteFile(cfgPath, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	show, chats = shown()
	assertSays(t, show, "Alexa…:")
	assertSays(t, chats, "Alexa…  1 unread")
}

// show asks for the history it was named, from before and at most limit, and
// marks nothing read unless asked (#181).
func TestShow_AsksForTheHistoryNamed(t *testing.T) {
	acc := newFakeAccount()
	acc.byName = map[core.ChatName]project.ChatRow{{Username: "bob"}: {ID: 42, Title: "Bob"}}
	acc.history = []domain.Message{{ID: 9, Date: at(25, 9, 0), SenderName: "Bob", Text: "hi"}}
	var out bytes.Buffer

	err := showMessages(shortCtx(t), held(acc), &out, "@bob", showQuery{limit: 5, before: 10})

	if err != nil {
		t.Fatal(err)
	}
	want := []historyAsk{{h: domain.HistoryKey{ChatID: 42}, before: 10, limit: 5}}
	if !reflect.DeepEqual(acc.historyAsked, want) {
		t.Errorf("asked %+v, want %+v", acc.historyAsked, want)
	}
	if len(acc.markedRead) != 0 {
		t.Errorf("marked read unasked: %+v", acc.markedRead)
	}
	assertSays(t, out.String(), "Bob:", "hi")
}

// --mark-read marks the chat read up to the last message shown and no
// further, so nothing the script never saw is marked read.
func TestShow_MarkReadStopsAtTheLastMessageShown(t *testing.T) {
	acc := newFakeAccount()
	acc.byName = map[core.ChatName]project.ChatRow{{ID: 42}: {ID: 42, Title: "Bob"}}
	acc.history = []domain.Message{{ID: 7, Date: at(25, 9, 0)}, {ID: 9, Date: at(25, 9, 1)}}
	var out bytes.Buffer

	if err := showMessages(shortCtx(t), held(acc), &out, "42", showQuery{limit: 2, markRead: true}); err != nil {
		t.Fatal(err)
	}

	want := []historyAsk{{h: domain.HistoryKey{ChatID: 42}, before: 9}}
	if !reflect.DeepEqual(acc.markedRead, want) {
		t.Errorf("marked %+v, want %+v", acc.markedRead, want)
	}
}

// Marking read that fails leaves nothing printed: a script reads either the
// whole answer or nothing (docs/cli.md).
func TestShow_AFailedMarkReadPrintsNothing(t *testing.T) {
	acc := newFakeAccount()
	acc.byName = map[core.ChatName]project.ChatRow{{ID: 42}: {ID: 42, Title: "Bob"}}
	acc.history = []domain.Message{{ID: 9, Date: at(25, 9, 0), Text: "hi"}}
	acc.markErr = errors.New("refused")
	var out bytes.Buffer

	err := showMessages(shortCtx(t), held(acc), &out, "42", showQuery{limit: 2, markRead: true})

	if err == nil || out.Len() != 0 {
		t.Errorf("got %v and printed %q", err, out.String())
	}
}

// A forum has no history of its own: show without --topic exits 5 and points
// at the topics. A topic of a chat that is no forum exits 5 too (#181).
func TestShow_AForumNeedsATopicAndOnlyAForumHasOne(t *testing.T) {
	acc := newFakeAccount()
	acc.byName = map[core.ChatName]project.ChatRow{
		{Username: "gophers"}: {ID: 300, Title: "Gophers", IsForum: true},
		{Username: "bob"}:     {ID: 42, Title: "Bob"},
	}
	for _, c := range []struct {
		chat  string
		q     showQuery
		wants []string
	}{
		{"@gophers", showQuery{limit: 5}, []string{"forum", "tele topics @gophers"}},
		{"@bob", showQuery{limit: 5, topic: 3}, []string{"Bob", "not a forum"}},
	} {
		err := showMessages(shortCtx(t), held(acc), &bytes.Buffer{}, c.chat, c.q)

		var code *exitCode
		if !errors.As(err, &code) || code.code != notFoundCode {
			t.Fatalf("%s: got %v, want exit %d", c.chat, err, notFoundCode)
		}
		assertSays(t, code.msg, c.wants...)
	}
	if len(acc.historyAsked) != 0 {
		t.Errorf("asked for a history anyway: %+v", acc.historyAsked)
	}
}

// --around asks for the history around the message named, and not for the
// newest (#348).
func TestShow_AroundAsksAroundTheMessage(t *testing.T) {
	acc := newFakeAccount()
	acc.byName = map[core.ChatName]project.ChatRow{{ID: 42}: {ID: 42, Title: "Bob"}}
	acc.history = []domain.Message{{ID: 49, Date: at(25, 9, 0), Text: "before"}, {ID: 50, Date: at(25, 9, 1), Text: "found"}}
	var out bytes.Buffer

	if err := showMessages(shortCtx(t), held(acc), &out, "42", showQuery{limit: 7, around: 50}); err != nil {
		t.Fatal(err)
	}

	want := []historyAsk{{h: domain.HistoryKey{ChatID: 42}, before: 50, limit: 7}}
	if !reflect.DeepEqual(acc.aroundAsked, want) {
		t.Errorf("asked %+v, want %+v", acc.aroundAsked, want)
	}
	if len(acc.historyAsked) != 0 {
		t.Errorf("asked for the newest too: %+v", acc.historyAsked)
	}
	assertSays(t, out.String(), "before", "found")
}

// A message that is not there exits 5 and says which.
func TestShow_AroundAMessageNotThereExitsFive(t *testing.T) {
	acc := newFakeAccount()
	acc.byName = map[core.ChatName]project.ChatRow{{ID: 42}: {ID: 42, Title: "Bob"}}
	acc.aroundErr = &telerr.Error{Kind: telerr.NotFound, Op: core.OpNoMessage}

	err := showMessages(shortCtx(t), held(acc), &bytes.Buffer{}, "42", showQuery{limit: 7, around: 50})

	var code *exitCode
	if !errors.As(err, &code) || code.code != notFoundCode {
		t.Fatalf("got %v, want exit %d", err, notFoundCode)
	}
	assertSays(t, code.msg, "No message 50", "Bob")
}

// A topic that is not there exits 5 and says it is the topic, not the
// message, that is missing (#348).
func TestShow_AroundInATopicNotThereSaysTheTopic(t *testing.T) {
	acc := newFakeAccount()
	acc.byName = map[core.ChatName]project.ChatRow{{ID: 300}: {ID: 300, Title: "Gophers", IsForum: true}}
	acc.aroundErr = &telerr.Error{Kind: telerr.NotFound, Op: core.OpNoTopic}

	err := showMessages(shortCtx(t), held(acc), &bytes.Buffer{}, "300", showQuery{limit: 7, around: 50, topic: 999})

	var code *exitCode
	if !errors.As(err, &code) || code.code != notFoundCode {
		t.Fatalf("got %v, want exit %d", err, notFoundCode)
	}
	assertSays(t, code.msg, "No topic 999", "Gophers")
	if strings.Contains(code.msg, "message") {
		t.Errorf("blames the message: %q", code.msg)
	}
}

// A topic of a forum is asked for by its id.
func TestShow_ATopicOfAForum(t *testing.T) {
	acc := newFakeAccount()
	acc.byName = map[core.ChatName]project.ChatRow{{Username: "gophers"}: {ID: 300, Title: "Gophers", IsForum: true}}

	if err := showMessages(shortCtx(t), held(acc), &bytes.Buffer{}, "@gophers", showQuery{limit: 5, topic: 17}); err != nil {
		t.Fatal(err)
	}

	if len(acc.historyAsked) != 1 || acc.historyAsked[0].h != (domain.HistoryKey{ChatID: 300, TopicID: 17}) {
		t.Errorf("asked %+v", acc.historyAsked)
	}
}

// A service message prints what happened as an object of its own, with the
// words the chat shows and what a script needs to tell one from another;
// unsupported media keeps its kind and adds what it is (#344, #427).
func TestShowJSON_ServiceMessagesAndUnsupportedMedia(t *testing.T) {
	bob := func(id, minute int, a domain.ServiceAction) domain.Message {
		return domain.Message{ID: id, Date: at(25, 9, minute), SenderID: 42, SenderName: "Bob", Service: &a}
	}
	msgs := []domain.Message{
		bob(600, 0, domain.ServiceAction{Kind: domain.ServiceCall, Video: true, CallEnd: domain.CallMissed}),
		bob(601, 1, domain.ServiceAction{Kind: domain.ServiceCall, CallEnd: domain.CallHangup, Duration: 125}),
		bob(602, 2, domain.ServiceAction{Kind: domain.ServiceAdd, UserIDs: []int64{5}, UserNames: []string{"Carol"}}),
		bob(603, 3, domain.ServiceAction{Kind: domain.ServicePin, PinnedMsgID: 3}),
		bob(604, 4, domain.ServiceAction{Kind: domain.ServiceTitle, Title: "Hikers"}),
		bob(605, 5, domain.ServiceAction{Kind: domain.ServiceOther, Noun: "gift"}),
		{ID: 606, Date: at(25, 9, 6), SenderID: 42, SenderName: "Bob",
			Media: &domain.MediaRef{Kind: domain.MediaUnsupported, Noun: "poll"}},
	}
	var out bytes.Buffer

	if err := showJSON(&out, msgs, me); err != nil {
		t.Fatal(err)
	}

	head := func(id, minute int) string {
		return fmt.Sprintf(`{"id":%d,"date":"2026-10-25T09:%02d:00Z","sender_id":42,"sender":"Bob","out":false,`, id, minute)
	}
	want := "" +
		head(600, 0) + `"service":{"kind":"call","label":"Missed video call","video":true,"end":"missed"}}` + "\n" +
		head(601, 1) + `"service":{"kind":"call","label":"Incoming call, 2:05","end":"hangup","duration":125}}` + "\n" +
		head(602, 2) + `"service":{"kind":"add","label":"Bob added Carol","users":[{"id":5,"name":"Carol"}]}}` + "\n" +
		head(603, 3) + `"service":{"kind":"pin","label":"Bob pinned a message","pinned_id":3}}` + "\n" +
		head(604, 4) + `"service":{"kind":"title","label":"Bob changed the group name to \"Hikers\"","title":"Hikers"}}` + "\n" +
		head(605, 5) + `"service":{"kind":"other","label":"gift (not supported)","noun":"gift"}}` + "\n" +
		head(606, 6) + `"media":{"kind":"other","noun":"poll"}}` + "\n"
	if out.String() != want {
		t.Errorf("printed\n%s\nwant\n%s", out.String(), want)
	}
}

func at(day, hour, minute int) time.Time {
	return time.Date(2026, 10, day, hour, minute, 0, 0, time.UTC)
}

// As JSON a message is an object a line, oldest first. The sender is named by
// id and by name on every message, your own included; what a message does not
// have is left out, and a file is described, never pointed at (#181).
func TestShowJSON(t *testing.T) {
	msgs := []domain.Message{
		{ID: 512, Date: at(25, 9, 12), IsOut: true, Text: "morning!", ReplyToMsgID: 511},
		{ID: 513, Date: at(25, 9, 13), SenderID: 42, SenderName: "Bob", Media: &domain.MediaRef{Kind: domain.MediaVoice, Duration: 12}},
		{ID: 514, Date: at(25, 9, 14), SenderID: 42, SenderName: "Bob", Text: "here", Media: &domain.MediaRef{Kind: domain.MediaFile, FileName: "report.pdf", Size: 2048}},
	}
	var out bytes.Buffer

	if err := showJSON(&out, msgs, me); err != nil {
		t.Fatal(err)
	}

	want := "" +
		`{"id":512,"date":"2026-10-25T09:12:00Z","sender_id":77,"sender":"Ada Lovelace","out":true,"text":"morning!","reply_to":511}` + "\n" +
		`{"id":513,"date":"2026-10-25T09:13:00Z","sender_id":42,"sender":"Bob","out":false,"media":{"kind":"voice","duration":12}}` + "\n" +
		`{"id":514,"date":"2026-10-25T09:14:00Z","sender_id":42,"sender":"Bob","out":false,"text":"here","media":{"kind":"file","file_name":"report.pdf","size":2048}}` + "\n"
	if out.String() != want {
		t.Errorf("printed\n%s\nwant\n%s", out.String(), want)
	}
}
