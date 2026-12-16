package larkcli

import (
	"context"
	"encoding/json"
	"testing"

	adapter "github.com/nwverse/persona/server/internal/modules/lark/larkcli"
)

func TestInboxThingReportsOnlyTheOwnersOwnMention(t *testing.T) {
	auth := adapter.AuthStatus{OpenID: "ou_example_owner", AppID: "cli_example_bot", BotOpenID: "ou_example_persona_bot", UserName: "Example Owner"}
	owner := adapter.Mention{ID: "ou_example_owner", Key: "@_user_1", Name: "Example Owner"}
	everyone := adapter.Mention{ID: "all", Key: "@_all", Name: "everyone"}
	bot := adapter.Mention{ID: "cli_example_bot", Name: "Example Bot"}
	direct := addressedMessage("om_direct", "ou_example_peer", "Example Peer", `"Lunch today?"`, "", nil)
	direct.ChatType = "p2p"
	for _, tc := range []struct {
		name          string
		message       adapter.Message
		wantKind      string
		wantMentioned bool
	}{
		{"owner mentioned by id", addressedMessage("om_owner", "ou_example_peer", "Example Peer", `"@Example Owner please review"`, "",
			[]adapter.Mention{owner}), "mention", true},
		{"owner and everyone", addressedMessage("om_owner_all", "ou_example_peer", "Example Peer", `"@_all @Example Owner please confirm"`, "",
			[]adapter.Mention{everyone, owner}), "mention", true},
		{"everyone only", addressedMessage("om_all", "ou_example_peer", "Example Peer", `"@_all please update your notes"`, "",
			[]adapter.Mention{everyone}), "mention", false},
		{"the bot only", addressedMessage("om_bot", "ou_example_peer", "Example Peer", `"Can you help?"`, "",
			[]adapter.Mention{bot}), "mention", false},
		{"a card's structured owner mention", addressedMessage("om_card", "ou_example_peer", "Example Peer",
			`{"elements":[{"tag":"at","user_id":"ou_example_owner"}]}`, "", nil), "mention", true},
		{"the owner hands off to the bot", addressedMessage("om_handoff", "ou_example_owner", "Example Owner", `"Please review this"`,
			"omt_example_topic", []adapter.Mention{bot}), "bot_handoff", false},
		{"a direct chat", direct, "dm", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := addressedTestConnector(t, []adapter.Message{tc.message}, []adapter.Message{tc.message})
			groups := c.groupMessages([]adapter.Message{tc.message}, auth, nil)
			if len(groups) != 1 {
				t.Fatalf("groups = %d, want 1", len(groups))
			}
			thing := c.thingForGroup(context.Background(), groups[0], auth)
			if thing.Kind != tc.wantKind || thing.Mentioned != tc.wantMentioned {
				t.Fatalf("kind/mentioned = %q/%v, want %q/%v", thing.Kind, thing.Mentioned, tc.wantKind, tc.wantMentioned)
			}
		})
	}
}

func TestInboxThingReportsAnOwnerMentionFoundInHistory(t *testing.T) {
	everyone := adapter.Message{MessageID: "om_all", MessagePosition: "10", ChatID: "oc_example", ChatType: "group",
		CreateTime: "2030-01-01T00:00:00Z", Mentions: []adapter.Mention{{ID: "all", Key: "@_all", Name: "everyone"}},
		Sender: adapter.Sender{ID: "ou_example_peer", Name: "Example peer"}, Content: json.RawMessage(`"@_all the release is out"`)}
	request := everyone
	request.MessageID, request.MessagePosition, request.CreateTime = "om_request", "11", "2030-01-01T00:01:00Z"
	request.Mentions = []adapter.Mention{{ID: "ou_example_user", Name: "Example user"}}
	request.Content = json.RawMessage(`"@Example user can you check the notes?"`)
	for _, tc := range []struct {
		name          string
		history       []adapter.Message
		wantLast      string
		wantMentioned bool
	}{
		{"everyone only", []adapter.Message{everyone}, everyone.MessageID, false},
		{"a later owner mention", []adapter.Message{everyone, request}, request.MessageID, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := followupConnector(t, []adapter.Message{everyone}, tc.history)
			if _, err := c.Poll(context.Background()); err != nil {
				t.Fatal(err)
			}
			got := inboxThings(t, c)["larkcli:chat:oc_example"]
			if got.Kind != "mention" || got.Last != tc.wantLast || got.Mentioned != tc.wantMentioned {
				t.Fatalf("kind/last/mentioned = %q/%q/%v, want mention/%q/%v", got.Kind, got.Last, got.Mentioned, tc.wantLast, tc.wantMentioned)
			}
		})
	}
}

func TestInboxReplayReportsEachActivitysOwnMention(t *testing.T) {
	request := addressedMessage("om_example_request", "ou_example_peer", "Example Peer", `"@Example User please review"`, "",
		[]adapter.Mention{{ID: "ou_example_user", Name: "Example User"}})
	everyone := addressedMessage("om_example_everyone", "ou_example_peer", "Example Peer", `"@_all the release is out"`, "",
		[]adapter.Mention{{ID: "all", Key: "@_all", Name: "everyone"}})
	request.CreateTime, everyone.CreateTime = "2030-01-01T00:01:00Z", "2030-01-01T00:02:00Z"
	c := addressedTestConnector(t, []adapter.Message{request, everyone}, []adapter.Message{request, everyone})
	items, err := c.ReplayMessages(context.Background(), "oc_example_chat", "2030-01-01T00:00:00Z",
		"2030-01-01T00:05:00Z", []string{request.MessageID, everyone.MessageID})
	if err != nil || len(items) != 2 {
		t.Fatalf("items=%+v err=%v", items, err)
	}
	for _, it := range items {
		if it.Kind != "mention" || it.Mentioned != (it.Last == request.MessageID) {
			t.Fatalf("activity %q: kind/mentioned = %q/%v", it.Last, it.Kind, it.Mentioned)
		}
	}
}

func TestInboxReplayNeverReportsTheOwnersHandoffAsAMention(t *testing.T) {
	handoff := addressedMessage("om_example_handoff", "ou_example_user", "Example User", `"@Example Bot @Example User please review"`,
		"omt_example_topic", []adapter.Mention{{ID: "cli_example", Name: "Example Bot"}, {ID: "ou_example_user", Name: "Example User"}})
	handoff.CreateTime = "2030-01-01T00:01:00Z"
	c := addressedTestConnector(t, []adapter.Message{handoff}, []adapter.Message{handoff})
	items, err := c.ReplayMessages(context.Background(), handoff.ChatID, "2030-01-01T00:00:00Z",
		"2030-01-01T00:05:00Z", []string{handoff.MessageID})
	if err != nil || len(items) != 1 {
		t.Fatalf("items=%+v err=%v", items, err)
	}
	if items[0].Kind != "bot_handoff" || items[0].Mentioned {
		t.Fatalf("kind/mentioned = %q/%v, want bot_handoff/false", items[0].Kind, items[0].Mentioned)
	}
}
