package send_handler

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	instance_model "github.com/EvolutionAPI/evolution-go/pkg/instance/model"
	send_service "github.com/EvolutionAPI/evolution-go/pkg/sendMessage/service"
	"github.com/gin-gonic/gin"
)

type stubSendService struct {
	send_service.SendService
	got *send_service.MediaStruct
}

func (s *stubSendService) SendMediaFile(data *send_service.MediaStruct, _ []byte, _ *instance_model.Instance) (*send_service.MessageSendStruct, error) {
	s.got = data
	return &send_service.MessageSendStruct{}, nil
}

func TestSendMediaMultipartQuotedText(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	for k, v := range map[string]string{
		"number":             "5511999999999",
		"type":               "image",
		"quoted.messageId":   "ABC",
		"quoted.participant": "5511888888888@s.whatsapp.net",
		"quoted.text":        "texto citado",
	} {
		_ = w.WriteField(k, v)
	}
	fw, _ := w.CreateFormFile("file", "a.png")
	_, _ = fw.Write([]byte("data"))
	_ = w.Close()

	stub := &stubSendService{}
	h := &sendHandler{sendMessageService: stub}

	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/send/media", &body)
	c.Request.Header.Set("Content-Type", w.FormDataContentType())
	c.Set("instance", &instance_model.Instance{})

	h.SendMedia(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	if stub.got == nil || stub.got.Quoted.Text != "texto citado" || stub.got.Quoted.MessageID != "ABC" {
		t.Fatalf("quoted nao propagado: %+v", stub.got)
	}
}
