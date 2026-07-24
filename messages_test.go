package zend

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestMessagesSend(t *testing.T) {
	var gotMethod, gotPath string
	var gotBody map[string]any
	c, srv := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		_, _ = w.Write([]byte(`{"id":"m1","status":"queued","estimated_cost":0.02}`))
	})
	defer srv.Close()

	res, err := c.Messages.Send(SendMessageParams{
		To:                "+233201234567",
		Body:              "hi",
		PreferredChannels: []Channel{ChannelSMS},
		FallbackEnabled:   Bool(true),
		TemplateParams:    map[string]any{"firstName": "J"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.ID != "m1" || res.Status != MessageStatusQueued || res.EstimatedCost != 0.02 {
		t.Fatalf("res = %+v", res)
	}
	if gotMethod != "POST" || gotPath != "/messages" {
		t.Fatalf("%s %s", gotMethod, gotPath)
	}
	if gotBody["preferred_channels"].([]any)[0] != "sms" {
		t.Fatalf("preferred_channels = %v", gotBody["preferred_channels"])
	}
	if gotBody["fallback_enabled"] != true {
		t.Fatalf("fallback_enabled = %v", gotBody["fallback_enabled"])
	}
	if gotBody["template_params"].(map[string]any)["firstName"] != "J" {
		t.Fatalf("template_params keys must be preserved: %v", gotBody["template_params"])
	}
}

func TestMessagesSendBulk(t *testing.T) {
	var gotPath string
	var gotBody map[string]any
	c, srv := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		_, _ = w.Write([]byte(`{"total":2,"queued":2}`))
	})
	defer srv.Close()

	res, err := c.Messages.SendBulk(BulkMessageParams{
		Messages: []BulkMessageItem{
			{To: "+1", Body: "a"},
			{To: "+2", Body: "b", TemplateParams: map[string]any{"code": "123"}},
		},
		SenderID:        "Brand",
		FallbackEnabled: Bool(true),
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Total != 2 || res.Queued != 2 {
		t.Fatalf("res = %+v", res)
	}
	if gotPath != "/messages/bulk" {
		t.Fatalf("path = %s", gotPath)
	}
	if len(gotBody["messages"].([]any)) != 2 {
		t.Fatalf("messages = %v", gotBody["messages"])
	}
}

func TestMessagesList(t *testing.T) {
	var gotQuery string
	c, srv := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		_, _ = w.Write([]byte(`{"messages":[{"id":"m1","status":"sent"}],"total":1}`))
	})
	defer srv.Close()
	res, err := c.Messages.List(ListParams{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if res.Total != 1 || len(res.Messages) != 1 || res.Messages[0].ID != "m1" {
		t.Fatalf("res = %+v", res)
	}
	if gotQuery != "limit=10" {
		t.Fatalf("query = %q", gotQuery)
	}
}

func TestMessagesIDMethods(t *testing.T) {
	cases := []struct {
		name, wantMethod, wantPath string
		call                       func(*Client) (*Message, error)
	}{
		{"get", "GET", "/messages/m1", func(c *Client) (*Message, error) { return c.Messages.Get("m1") }},
		{"cancel", "PUT", "/messages/m1/cancel", func(c *Client) (*Message, error) { return c.Messages.Cancel("m1") }},
		{"retry", "PUT", "/messages/m1/retry", func(c *Client) (*Message, error) { return c.Messages.Retry("m1") }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var gotMethod, gotPath string
			c, srv := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				gotMethod, gotPath = r.Method, r.URL.Path
				_, _ = w.Write([]byte(`{"id":"m1","status":"sent"}`))
			})
			defer srv.Close()
			res, err := tc.call(c)
			if err != nil {
				t.Fatal(err)
			}
			if res.ID != "m1" {
				t.Fatalf("id = %s", res.ID)
			}
			if gotMethod != tc.wantMethod || gotPath != tc.wantPath {
				t.Fatalf("got %s %s, want %s %s", gotMethod, gotPath, tc.wantMethod, tc.wantPath)
			}
		})
	}
}
