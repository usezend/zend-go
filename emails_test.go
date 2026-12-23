package zend

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"testing"
)

func TestEmailsSendEncodesAttachmentsAndNormalizesID(t *testing.T) {
	var gotPath string
	var gotBody map[string]any
	c, srv := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		_, _ = w.Write([]byte(`{"_id":"e1","status":"pending","user_id":"u1"}`))
	})
	defer srv.Close()

	res, err := c.Emails.Send(SendEmailParams{
		From: "a@x.com", To: "b@y.com", Subject: "Hi", HTML: "<p>hi</p>",
		Attachments: []EmailAttachment{
			{Filename: "f.pdf", Content: []byte("PDF"), ContentType: "application/pdf"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.ID != "e1" || res.UserID != "u1" {
		t.Fatalf("res = %+v (expected _id normalized to id)", res)
	}
	if gotPath != "/email/send" {
		t.Fatalf("path = %s", gotPath)
	}
	att := gotBody["attachments"].([]any)[0].(map[string]any)
	if att["content"] != base64.StdEncoding.EncodeToString([]byte("PDF")) {
		t.Fatalf("attachment content should be base64, got %v", att["content"])
	}
	if att["filename"] != "f.pdf" || att["content_type"] != "application/pdf" {
		t.Fatalf("attachment = %v", att)
	}
}

func TestEmailsGet(t *testing.T) {
	var gotPath string
	c, srv := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_, _ = w.Write([]byte(`{"_id":"e1","status":"sent"}`))
	})
	defer srv.Close()
	res, err := c.Emails.Get("e1")
	if err != nil {
		t.Fatal(err)
	}
	if res.ID != "e1" || gotPath != "/email/messages/e1" {
		t.Fatalf("res %+v path %s", res, gotPath)
	}
}

func TestEmailsListReturnsSlice(t *testing.T) {
	c, srv := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`[{"_id":"e1","status":"sent"},{"_id":"e2","status":"pending"}]`))
	})
	defer srv.Close()
	list, err := c.Emails.List(ListParams{})
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0].ID != "e1" || list[1].ID != "e2" {
		t.Fatalf("list = %+v", list)
	}
}

func TestEmailsSendCCAndBCC(t *testing.T) {
	var gotBody map[string]any
	c, srv := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotBody = nil
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		_, _ = w.Write([]byte(`{"id":"e1","cc":["c@y.com","d@y.com"],"bcc":["e@y.com"]}`))
	})
	defer srv.Close()

	res, err := c.Emails.Send(SendEmailParams{
		From: "a@x.com", To: "b@y.com", Subject: "Hi", HTML: "<p>hi</p>",
		CC: []string{"c@y.com", "d@y.com"}, BCC: []string{"e@y.com"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if cc, _ := gotBody["cc"].([]any); len(cc) != 2 || cc[1] != "d@y.com" {
		t.Fatalf("cc = %v", gotBody["cc"])
	}
	if bcc, _ := gotBody["bcc"].([]any); len(bcc) != 1 || bcc[0] != "e@y.com" {
		t.Fatalf("bcc = %v", gotBody["bcc"])
	}
	if len(res.CC) != 2 || len(res.BCC) != 1 {
		t.Fatalf("res = %+v", res)
	}

	if _, err := c.Emails.Send(SendEmailParams{From: "a@x.com", To: "b@y.com", Subject: "Hi", HTML: "x"}); err != nil {
		t.Fatal(err)
	}
	if _, ok := gotBody["cc"]; ok {
		t.Fatal("cc should be omitted when not set")
	}
}
