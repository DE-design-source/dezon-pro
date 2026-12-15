package sales

import (
	"errors"
	"strings"
	"testing"

	"qspro-backend/internal/shared/omap"
)

func TestFixDictation(t *testing.T) {
	f := newFake()
	s := newSvc(f, "")
	ctx, a := ctxAs("admin", "ct-1")
	up := RecordingUpload{Meta: omap.Of("text", "gửi khách con xép"), Audio: []byte("RIFF-giả"), AudioMIME: "audio/webm;codecs=opus"}

	if _, err := s.FixDictation(ctx, a, up); status(err) != 503 {
		t.Errorf("chưa cấu hình AI phải 503: %v", err)
	}
	ai := &fakeAI{text: "```json\n{\"text\":\"Gửi khách concept.\"}\n```"}
	s.ai = ai
	r, err := s.FixDictation(ctx, a, up)
	if err != nil || js(r) != `{"text":"Gửi khách concept.","model":"gemini-test"}` {
		t.Fatalf("kết quả: %s %v", js(r), err)
	}
	if len(ai.parts) != 2 || ai.parts[0].MIME != "audio/webm" || string(ai.parts[0].Data) != "RIFF-giả" ||
		!strings.Contains(ai.parts[1].Text, "gửi khách con xép") || !strings.Contains(ai.system, "tiếng Anh") {
		t.Errorf("gửi Gemini sai: %+v", ai.parts)
	}
	if _, err := s.FixDictation(ctx, a, up); status(err) != 429 {
		t.Errorf("gửi liền phải 429: %v", err)
	}

	s2 := newSvc(f, "")
	s2.ai = &fakeAI{text: `{"text":"Ok"}`}
	if _, err := s2.FixDictation(ctx, a, RecordingUpload{Meta: omap.New()}); status(err) != 400 {
		t.Errorf("không âm thanh, không nháp phải 400: %v", err)
	}
	if _, err := s2.FixDictation(ctx, a, RecordingUpload{Audio: []byte("x"), AudioMIME: "image/png"}); status(err) != 400 {
		t.Errorf("sai định dạng phải 400: %v", err)
	}
	if _, err := s2.FixDictation(ctx, a, RecordingUpload{Audio: make([]byte, dictMaxAudio+1), AudioMIME: "audio/webm"}); status(err) != 413 {
		t.Errorf("quá lớn phải 413: %v", err)
	}
	r, err = s2.FixDictation(ctx, a, RecordingUpload{Meta: omap.Of("text", "lây ao")})
	if err != nil || js(r) != `{"text":"Ok","model":"gemini-test"}` {
		t.Errorf("chỉ có nháp: %s %v", js(r), err)
	}

	s3 := newSvc(f, "")
	s3.ai = &fakeAI{text: "không phải json"}
	if _, err := s3.FixDictation(ctx, a, up); status(err) != 502 {
		t.Errorf("JSON hỏng phải 502: %v", err)
	}
	s4 := newSvc(f, "")
	s4.ai = &fakeAI{err: errors.New("hết hạn mức")}
	if _, err := s4.FixDictation(ctx, a, up); status(err) != 502 {
		t.Errorf("Gemini lỗi phải 502: %v", err)
	}

	sx, ax := ctxAs("user", "ct-1")
	if _, err := s2.FixDictation(sx, ax, up); status(err) != 403 {
		t.Errorf("nhân viên không có quyền khách hàng phải 403: %v", err)
	}
}
