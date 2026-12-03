package send_service

import (
	"encoding/json"
	"testing"
)

func TestBuildQuotedMessageWithText(t *testing.T) {
	m := buildQuotedMessage(QuotedStruct{MessageID: "ABC", Text: "ola citado"})
	if m.GetConversation() != "ola citado" {
		t.Fatalf("esperava texto citado, veio %q", m.GetConversation())
	}
}

func TestBuildQuotedMessageWithoutTextKeepsLegacy(t *testing.T) {
	m := buildQuotedMessage(QuotedStruct{MessageID: "ABC"})
	if m == nil || m.Conversation == nil || m.GetConversation() != "" {
		t.Fatalf("sem texto deve manter Conversation vazia")
	}
}

func TestQuotedStructJSONText(t *testing.T) {
	var d TextStruct
	if err := json.Unmarshal([]byte(`{"number":"1","text":"x","quoted":{"messageId":"A","participant":"p","text":"citado"}}`), &d); err != nil {
		t.Fatal(err)
	}
	if d.Quoted.Text != "citado" {
		t.Fatalf("quoted.text nao lido: %q", d.Quoted.Text)
	}
	var old TextStruct
	if err := json.Unmarshal([]byte(`{"number":"1","text":"x","quoted":{"messageId":"A","participant":"p"}}`), &old); err != nil || old.Quoted.Text != "" {
		t.Fatalf("payload antigo deve continuar valido")
	}
}
