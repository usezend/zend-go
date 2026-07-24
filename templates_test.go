package zend

import (
	"net/http"
	"testing"
)

func TestTemplatesList(t *testing.T) {
	var gotPath, gotQuery string
	c, srv := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotQuery = r.URL.Path, r.URL.RawQuery
		_, _ = w.Write([]byte(`{"templates":[{"id":"welcome","name":"Welcome","category":"transactional","status":"active"}],"total":1}`))
	})
	defer srv.Close()

	res, err := c.Templates.List(ListTemplatesParams{Category: "transactional", Status: "active", Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	if res.Total != 1 || res.Templates[0].ID != "welcome" {
		t.Fatalf("res = %+v", res)
	}
	if gotPath != "/templates" {
		t.Fatalf("path = %s", gotPath)
	}
	// url.Values.Encode sorts keys alphabetically.
	if gotQuery != "category=transactional&limit=20&status=active" {
		t.Fatalf("query = %q", gotQuery)
	}
}

func TestTemplatesGet(t *testing.T) {
	var gotPath string
	c, srv := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_, _ = w.Write([]byte(`{"id":"welcome","name":"Welcome","category":"transactional","status":"active","is_whatsapp_approved":true}`))
	})
	defer srv.Close()
	res, err := c.Templates.Get("welcome")
	if err != nil {
		t.Fatal(err)
	}
	if res.Name != "Welcome" || !res.IsWhatsappApproved || gotPath != "/templates/welcome" {
		t.Fatalf("res %+v path %s", res, gotPath)
	}
}
