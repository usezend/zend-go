package zend

import (
	"encoding/json"
	"testing"
)

func TestNormalizeBodyRenamesUnderscoreIDRecursively(t *testing.T) {
	in := []byte(`{"_id":"e1","__v":0,"nested":{"_id":"n1","x":1},"list":[{"_id":"a"}]}`)
	out := normalizeBody(in)

	var m map[string]any
	if err := json.Unmarshal(out, &m); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if m["id"] != "e1" {
		t.Fatalf("top-level id = %v, want e1", m["id"])
	}
	if _, ok := m["_id"]; ok {
		t.Fatal("_id should have been renamed away")
	}
	nested := m["nested"].(map[string]any)
	if nested["id"] != "n1" {
		t.Fatalf("nested id = %v, want n1", nested["id"])
	}
	list := m["list"].([]any)
	if list[0].(map[string]any)["id"] != "a" {
		t.Fatalf("list[0] id = %v, want a", list[0].(map[string]any)["id"])
	}
}

func TestNormalizeBodyEmptyStaysEmpty(t *testing.T) {
	if got := normalizeBody(nil); len(got) != 0 {
		t.Fatalf("empty input should stay empty, got %q", got)
	}
}

func TestNormalizeBodyNonJSONUnchanged(t *testing.T) {
	raw := []byte(`<html>502</html>`)
	if string(normalizeBody(raw)) != string(raw) {
		t.Fatal("non-JSON body should be returned unchanged")
	}
}
