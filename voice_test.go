package zend

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestVoiceSendSnakeCasesNestedFallback(t *testing.T) {
	var gotPath string
	var gotBody map[string]any
	c, srv := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		_, _ = w.Write([]byte(`{"batch_id":"b1","status":"queued","recipients":1,"message_ids":["x"]}`))
	})
	defer srv.Close()

	res, err := c.Voice.Send(SendVoiceParams{
		Recipients: []string{"+233201234567"},
		Text:       "hello",
		Retry:      Bool(true),
		Fallback:   &VoiceFallback{SMS: true, SMSText: "hello", SenderID: "Brand"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.BatchID != "b1" || res.Recipients != 1 || res.MessageIDs[0] != "x" {
		t.Fatalf("res = %+v", res)
	}
	if gotPath != "/voice/send" {
		t.Fatalf("path = %s", gotPath)
	}
	fb := gotBody["fallback"].(map[string]any)
	if fb["sms"] != true || fb["sms_text"] != "hello" || fb["sender_id"] != "Brand" {
		t.Fatalf("fallback = %v", fb)
	}
	if gotBody["retry"] != true {
		t.Fatalf("retry = %v", gotBody["retry"])
	}
}

func TestVoiceUploadPostsMultipart(t *testing.T) {
	var gotPath, gotCT, gotFilename string
	var gotContent []byte
	c, srv := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotCT = r.Header.Get("Content-Type")
		f, hdr, err := r.FormFile("file")
		if err == nil {
			gotFilename = hdr.Filename
			gotContent, _ = io.ReadAll(f)
		}
		_, _ = w.Write([]byte(`{"url":"https://cdn/x.mp3"}`))
	})
	defer srv.Close()

	res, err := c.Voice.Upload(strings.NewReader("audio-bytes"), "x.mp3")
	if err != nil {
		t.Fatal(err)
	}
	if res.URL != "https://cdn/x.mp3" {
		t.Fatalf("url = %s", res.URL)
	}
	if gotPath != "/voice/upload" {
		t.Fatalf("path = %s", gotPath)
	}
	if !strings.HasPrefix(gotCT, "multipart/form-data") {
		t.Fatalf("content-type = %s", gotCT)
	}
	if gotFilename != "x.mp3" || string(gotContent) != "audio-bytes" {
		t.Fatalf("file = %s / %s", gotFilename, gotContent)
	}
}

func TestVoiceGetNormalizesRecipientIDs(t *testing.T) {
	c, srv := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"batch":{"batch_id":"voice_1","status":"failed","counts":{"total":1,"answered":0,"no_answer":0,"busy":0,"failed":0,"fallback_sent":0}},"recipients":[{"_id":"r1","to":"233201234567","status":"failed","voice_refunded":false,"fallback_sms_sent":false}]}`))
	})
	defer srv.Close()
	res, err := c.Voice.Get("voice_1")
	if err != nil {
		t.Fatal(err)
	}
	if res.Batch.BatchID != "voice_1" || res.Batch.Counts.FallbackSent != 0 {
		t.Fatalf("batch = %+v", res.Batch)
	}
	if res.Recipients[0].ID != "r1" || res.Recipients[0].FallbackSMSSent != false {
		t.Fatalf("recipient = %+v", res.Recipients[0])
	}
}

func TestVoiceList(t *testing.T) {
	c, srv := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"batches":[{"batch_id":"voice_1","status":"failed"}],"total":6,"page":1,"limit":2}`))
	})
	defer srv.Close()
	res, err := c.Voice.List(ListParams{Limit: 2})
	if err != nil {
		t.Fatal(err)
	}
	if res.Batches[0].BatchID != "voice_1" || res.Total != 6 || res.Limit != 2 {
		t.Fatalf("res = %+v", res)
	}
}
