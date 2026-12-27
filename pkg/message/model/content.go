package message_model

import (
	"strings"

	"go.mau.fi/whatsmeow/proto/waE2E"
)

const maxContentLength = 1000

func truncateContent(s string) string {
	s = strings.TrimSpace(s)
	if len(s) <= maxContentLength {
		return s
	}
	return s[:maxContentLength] + "…"
}

// ExtractContent retorna um preview textual da mensagem (texto, legenda ou resposta de botão).
func ExtractContent(msg *waE2E.Message) string {
	if msg == nil {
		return ""
	}
	if v := msg.GetConversation(); v != "" {
		return truncateContent(v)
	}
	if v := msg.GetExtendedTextMessage().GetText(); v != "" {
		return truncateContent(v)
	}
	if v := msg.GetImageMessage().GetCaption(); v != "" {
		return truncateContent(v)
	}
	if v := msg.GetVideoMessage().GetCaption(); v != "" {
		return truncateContent(v)
	}
	if v := msg.GetDocumentMessage().GetCaption(); v != "" {
		return truncateContent(v)
	}
	if v := msg.GetButtonsResponseMessage().GetSelectedDisplayText(); v != "" {
		return truncateContent(v)
	}
	if v := msg.GetListResponseMessage().GetTitle(); v != "" {
		return truncateContent(v)
	}
	if v := msg.GetTemplateButtonReplyMessage().GetSelectedDisplayText(); v != "" {
		return truncateContent(v)
	}
	if v := msg.GetInteractiveResponseMessage().GetBody().GetText(); v != "" {
		return truncateContent(v)
	}
	return ""
}
