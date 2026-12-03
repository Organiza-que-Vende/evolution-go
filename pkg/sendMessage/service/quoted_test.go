package send_service

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf8"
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

func TestBuildQuotedMessageTruncatesByRunes(t *testing.T) {
	long := strings.Repeat("ã", 600) + "\xff"
	got := buildQuotedMessage(QuotedStruct{Text: long}).GetConversation()
	if n := utf8.RuneCountInString(got); n != 500 {
		t.Fatalf("esperava 500 runes, veio %d", n)
	}
	if !utf8.ValidString(got) {
		t.Fatalf("UTF-8 invalido")
	}
	inv := buildQuotedMessage(QuotedStruct{Text: "a\xffb"}).GetConversation()
	if inv != "ab" {
		t.Fatalf("runes invalidas devem ser descartadas, veio %q", inv)
	}
	short := strings.Repeat("x", 500)
	if buildQuotedMessage(QuotedStruct{Text: short}).GetConversation() != short {
		t.Fatalf("texto de 500 runes nao deve ser cortado")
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
