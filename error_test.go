package zend

import (
	"errors"
	"testing"
)

func TestErrorImplementsErrorInterface(t *testing.T) {
	var err error = &Error{Message: "boom", Name: "api_error", StatusCode: 500}
	if err.Error() != "boom" {
		t.Fatalf("Error() = %q, want %q", err.Error(), "boom")
	}
}

func TestErrorIsUnwrappableWithErrorsAs(t *testing.T) {
	var err error = &Error{Message: "bad", Name: "validation_error", StatusCode: 422, Code: "x1"}
	var zerr *Error
	if !errors.As(err, &zerr) {
		t.Fatal("errors.As should match *Error")
	}
	if zerr.StatusCode != 422 || zerr.Name != "validation_error" || zerr.Code != "x1" {
		t.Fatalf("unexpected fields: %+v", zerr)
	}
}

func TestPointerHelpers(t *testing.T) {
	if b := Bool(false); b == nil || *b != false {
		t.Fatal("Bool(false) must return a non-nil *bool pointing at false")
	}
	if s := String("x"); s == nil || *s != "x" {
		t.Fatal("String")
	}
	if i := Int(0); i == nil || *i != 0 {
		t.Fatal("Int")
	}
}
