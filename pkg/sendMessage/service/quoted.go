package send_service

import (
	"go.mau.fi/whatsmeow/proto/waE2E"
	"google.golang.org/protobuf/proto"
)

// buildQuotedMessage monta o quotedMessage do contextInfo. Com q.Text preenchido,
// o texto citado vai junto (o destino consegue exibir a citacao). Sem ele, mantem
// o comportamento anterior (Conversation vazia).
func buildQuotedMessage(q QuotedStruct) *waE2E.Message {
	return &waE2E.Message{Conversation: proto.String(q.Text)}
}
