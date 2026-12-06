package gmclient

import "go.mau.fi/mautrix-gmessages/pkg/libgm/gmproto"

// The phone no longer populates the conversationID and messageID fields of
// the conversations and messages it reports. It carries the same identifiers
// in the someKindOfGroupID and anotherMessageID fields instead. The functions
// below copy those identifiers into the primary fields, which the rest of
// gmesg reads, and leave a populated primary field unchanged.

// RestoreConversationID fills an empty conversation identifier from the
// conversation's someKindOfGroupID field.
func RestoreConversationID(conv *gmproto.Conversation) {
	if conv == nil || conv.ConversationID != "" {
		return
	}
	conv.ConversationID = conv.GetSomeKindOfGroupID().GetConversationID()
}

// RestoreMessageIDs fills an empty message identifier from the message's
// anotherMessageID field, and an empty conversation identifier from its
// someKindOfGroupID field.
func RestoreMessageIDs(msg *gmproto.Message) {
	if msg == nil {
		return
	}
	if msg.MessageID == "" {
		msg.MessageID = msg.GetAnotherMessageID().GetMessageID()
	}
	if msg.ConversationID == "" {
		msg.ConversationID = msg.GetSomeKindOfGroupID().GetConversationID()
	}
}
