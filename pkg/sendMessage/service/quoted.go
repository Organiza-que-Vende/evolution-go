package send_service

import (
	"strings"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"google.golang.org/protobuf/proto"
)

// maxQuotedTextRunes limita o texto citado (em runes, nao bytes).
const maxQuotedTextRunes = 500

// truncateQuotedText corta o texto em maxQuotedTextRunes runes e descarta runes
// invalidas, para nunca produzir UTF-8 quebrado (o protobuf rejeita string invalida).
func truncateQuotedText(s string) string {
	s = strings.ToValidUTF8(s, "")
	r := []rune(s)
	if len(r) > maxQuotedTextRunes {
		r = r[:maxQuotedTextRunes]
	}
	return string(r)
}

// buildQuotedMessage monta o quotedMessage do contextInfo. Com q.Text preenchido,
// o texto citado vai junto (o destino consegue exibir a citacao), limitado a 500
// runes. Sem ele, mantem o comportamento anterior (Conversation vazia).
func buildQuotedMessage(q QuotedStruct) *waE2E.Message {
	return &waE2E.Message{Conversation: proto.String(truncateQuotedText(q.Text))}
}
