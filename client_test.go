package zend

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func newTestClient(t *testing.T, h http.HandlerFunc) (*Client, *httptest.Server) {
	t.Helper()
	srv := httptest.NewServer(h)
	c, err := New("sent_live_x", WithBaseURL(srv.URL))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return c, srv
}

func TestDoRequestSendsHeadersSnakeBodyAndDecodesResponse(t *testing.T) {
	var gotBody []byte
	var gotHeader http.Header
	c, srv := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotHeader = r.Header.Clone()
		gotBody, _ = io.ReadAll(r.Body)
		_, _ = w.Write([]byte(`{"estimated_cost":0.02,"id":"m1"}`))
	})
	defer srv.Close()

	type sendBody struct {
		PreferredChannels []string       `json:"preferred_channels,omitempty"`
		TemplateParams    map[string]any `json:"template_params,omitempty"`
	}
	type result struct {
		EstimatedCost float64 `json:"estimated_cost"`
		ID            string  `json:"id"`
	}
	out, err := do[result](c, "POST", "/messages", requestOptions{
		body: sendBody{PreferredChannels: []string{"sms"}, TemplateParams: map[string]any{"firstName": "J"}},
	})
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if out.ID != "m1" || out.EstimatedCost != 0.02 {
		t.Fatalf("out = %+v", out)
	}
	if gotHeader.Get("X-API-Key") != "sent_live_x" {
		t.Fatalf("X-API-Key = %q", gotHeader.Get("X-API-Key"))
	}
	if !strings.HasPrefix(gotHeader.Get("User-Agent"), "usezend-go/") {
		t.Fatalf("User-Agent = %q", gotHeader.Get("User-Agent"))
	}
	var sent map[string]any
	if err := json.Unmarshal(gotBody, &sent); err != nil {
		t.Fatal(err)
	}
	if _, ok := sent["preferred_channels"]; !ok {
		t.Fatalf("expected snake_case key preferred_channels: %v", sent)
	}
	tp := sent["template_params"].(map[string]any)
	if tp["firstName"] != "J" {
		t.Fatalf("template_params keys must be preserved verbatim: %v", tp)
	}
}

func TestDoRequestMaps4xxJSONError(t *testing.T) {
	c, srv := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(422)
		_, _ = w.Write([]byte(`{"statusCode":422,"message":"Invalid recipient","error":"validation_error"}`))
	})
	defer srv.Close()
	_, err := c.doRequest("POST", "/messages", requestOptions{body: map[string]any{}})
	var zerr *Error
	if !errors.As(err, &zerr) {
		t.Fatalf("want *Error, got %T", err)
	}
	if zerr.StatusCode != 422 || zerr.Message != "Invalid recipient" || zerr.Name != "validation_error" {
		t.Fatalf("zerr = %+v", zerr)
	}
}

func TestDoRequestJoinsArrayMessage(t *testing.T) {
	c, srv := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(400)
		_, _ = w.Write([]byte(`{"message":["a must be set","b invalid"],"error":"validation_error"}`))
	})
	defer srv.Close()
	_, err := c.doRequest("POST", "/x", requestOptions{})
	var zerr *Error
	_ = errors.As(err, &zerr)
	if zerr.Message != "a must be set, b invalid" {
		t.Fatalf("message = %q", zerr.Message)
	}
}

func TestDoRequestNonJSONErrorKeepsStatus(t *testing.T) {
	c, srv := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(502)
		_, _ = w.Write([]byte(`<html>502 Bad Gateway</html>`))
	})
	defer srv.Close()
	_, err := c.doRequest("GET", "/x", requestOptions{})
	var zerr *Error
	_ = errors.As(err, &zerr)
	if zerr.StatusCode != 502 || zerr.Name != "api_error" {
		t.Fatalf("zerr = %+v", zerr)
	}
}

func TestDoRequestTransportErrorIsApplicationError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	base := srv.URL
	srv.Close() // nothing listening now
	c, _ := New("k", WithBaseURL(base))
	_, err := c.doRequest("GET", "/x", requestOptions{})
	var zerr *Error
	if !errors.As(err, &zerr) || zerr.Name != "application_error" {
		t.Fatalf("want application_error, got %+v", err)
	}
}

func TestDoRequestTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(50 * time.Millisecond)
	}))
	defer srv.Close()
	c, _ := New("k", WithBaseURL(srv.URL), WithTimeout(10*time.Millisecond))
	_, err := c.doRequest("GET", "/x", requestOptions{})
	var zerr *Error
	if !errors.As(err, &zerr) || zerr.Name != "timeout" {
		t.Fatalf("want timeout, got %+v", err)
	}
}

func TestDoRequestBuildsQuerySkippingZero(t *testing.T) {
	var gotURL string
	c, srv := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotURL = r.URL.String()
		_, _ = w.Write([]byte(`{}`))
	})
	defer srv.Close()
	_, _ = c.doRequest("GET", "/messages", requestOptions{query: ListParams{Limit: 10}.values()})
	if gotURL != "/messages?limit=10" {
		t.Fatalf("url = %q", gotURL)
	}
}

func TestDoRequestNormalizesResponseID(t *testing.T) {
	c, srv := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"_id":"e1","__v":0,"user_id":"u1"}`))
	})
	defer srv.Close()
	type doc struct {
		ID     string `json:"id"`
		UserID string `json:"user_id"`
	}
	out, err := do[doc](c, "GET", "/x", requestOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if out.ID != "e1" || out.UserID != "u1" {
		t.Fatalf("out = %+v", out)
	}
}

func TestDoRequestMultipart(t *testing.T) {
	var gotCT, gotFilename string
	var gotContent []byte
	c, srv := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotCT = r.Header.Get("Content-Type")
		f, hdr, err := r.FormFile("file")
		if err == nil {
			gotFilename = hdr.Filename
			gotContent, _ = io.ReadAll(f)
		}
		_, _ = w.Write([]byte(`{"ok":true}`))
	})
	defer srv.Close()

	_, err := c.doRequest("POST", "/upload", requestOptions{
		multipart: &multipartBody{fieldName: "file", filename: "a.mp3", reader: strings.NewReader("audio-data")},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(gotCT, "multipart/form-data") {
		t.Fatalf("content-type = %q, want multipart/form-data", gotCT)
	}
	if gotCT == "application/json" {
		t.Fatalf("multipart request must not use application/json")
	}
	if gotFilename != "a.mp3" || string(gotContent) != "audio-data" {
		t.Fatalf("file = %s / %q", gotFilename, gotContent)
	}
}
