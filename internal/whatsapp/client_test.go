package whatsapp

import (
	"testing"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	"google.golang.org/protobuf/proto"
)

func TestExtractMessageText(t *testing.T) {
	if got := extractMessageText(nil); got != "" {
		t.Fatalf("expected empty string for nil msg, got %q", got)
	}
	if got := extractMessageText(&waE2E.Message{Conversation: proto.String("  halo dunia  ")}); got != "halo dunia" {
		t.Fatalf("Conversation = %q", got)
	}
	if got := extractMessageText(&waE2E.Message{
		ExtendedTextMessage: &waE2E.ExtendedTextMessage{Text: proto.String("balas pesan")},
	}); got != "balas pesan" {
		t.Fatalf("ExtendedTextMessage = %q", got)
	}
	if got := extractMessageText(&waE2E.Message{
		ImageMessage: &waE2E.ImageMessage{Caption: proto.String("foto lokasi")},
	}); got != "foto lokasi" {
		t.Fatalf("ImageMessage caption = %q", got)
	}
}

func TestResolveSenderIdentity(t *testing.T) {
	pn := types.NewJID("6281234567890", types.DefaultUserServer)
	lid := types.NewJID("123456789012345", types.HiddenUserServer)

	evt := &events.Message{
		Info: types.MessageInfo{
			MessageSource: types.MessageSource{
				Chat:      lid,
				Sender:    lid,
				SenderAlt: pn,
			},
		},
	}
	if got := resolveSenderIdentity(evt); got != pn.String() {
		t.Fatalf("expected SenderAlt %q, got %q", pn.String(), got)
	}

	evtDirect := &events.Message{
		Info: types.MessageInfo{
			MessageSource: types.MessageSource{
				Chat:   pn,
				Sender: pn,
			},
		},
	}
	if got := resolveSenderIdentity(evtDirect); got != pn.String() {
		t.Fatalf("expected Sender %q, got %q", pn.String(), got)
	}
}
