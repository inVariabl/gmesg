package gmclient

import (
	"testing"

	"go.mau.fi/mautrix-gmessages/pkg/libgm/gmproto"
)

func TestRestoreConversationID(t *testing.T) {
	conv := &gmproto.Conversation{
		SomeKindOfGroupID: &gmproto.SomeKindOfGroupID{ConversationID: "1528"},
	}
	RestoreConversationID(conv)
	if conv.ConversationID != "1528" {
		t.Errorf("ConversationID = %q, want %q", conv.ConversationID, "1528")
	}

	conv = &gmproto.Conversation{
		ConversationID:    "7",
		SomeKindOfGroupID: &gmproto.SomeKindOfGroupID{ConversationID: "1528"},
	}
	RestoreConversationID(conv)
	if conv.ConversationID != "7" {
		t.Errorf("populated ConversationID changed to %q", conv.ConversationID)
	}

	RestoreConversationID(nil)
	RestoreConversationID(&gmproto.Conversation{})
}

func TestRestoreMessageIDs(t *testing.T) {
	msg := &gmproto.Message{
		AnotherMessageID:  &gmproto.AnotherMessageID{MessageID: "48454"},
		SomeKindOfGroupID: &gmproto.SomeKindOfGroupID{ConversationID: "1528"},
	}
	RestoreMessageIDs(msg)
	if msg.MessageID != "48454" {
		t.Errorf("MessageID = %q, want %q", msg.MessageID, "48454")
	}
	if msg.ConversationID != "1528" {
		t.Errorf("ConversationID = %q, want %q", msg.ConversationID, "1528")
	}

	msg = &gmproto.Message{
		MessageID:         "1",
		ConversationID:    "2",
		AnotherMessageID:  &gmproto.AnotherMessageID{MessageID: "48454"},
		SomeKindOfGroupID: &gmproto.SomeKindOfGroupID{ConversationID: "1528"},
	}
	RestoreMessageIDs(msg)
	if msg.MessageID != "1" || msg.ConversationID != "2" {
		t.Errorf("populated identifiers changed to %q, %q", msg.MessageID, msg.ConversationID)
	}

	RestoreMessageIDs(nil)
	RestoreMessageIDs(&gmproto.Message{})
}
