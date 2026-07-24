package zend

import (
	"net/http"
	"testing"
	"time"
)

func TestNewMissingKeyReturnsError(t *testing.T) {
	t.Setenv("ZEND_API_KEY", "")
	if _, err := New(""); err == nil {
		t.Fatal("expected an error when no API key is provided")
	}
}

func TestNewFallsBackToEnvKey(t *testing.T) {
	t.Setenv("ZEND_API_KEY", "envkey")
	c, err := New("")
	if err != nil {
		t.Fatal(err)
	}
	if c.apiKey != "envkey" {
		t.Fatalf("apiKey = %q, want envkey", c.apiKey)
	}
}

func TestNewExplicitKeyBeatsEnv(t *testing.T) {
	t.Setenv("ZEND_API_KEY", "envkey")
	c, _ := New("explicit")
	if c.apiKey != "explicit" {
		t.Fatalf("apiKey = %q, want explicit", c.apiKey)
	}
}

func TestNewDefaultsAndTrimsBaseURL(t *testing.T) {
	t.Setenv("ZEND_BASE_URL", "")
	c, _ := New("k", WithBaseURL("https://x.example/"))
	if c.baseURL != "https://x.example" {
		t.Fatalf("baseURL = %q, want trailing slash trimmed", c.baseURL)
	}
	if c.timeout != 30*time.Second {
		t.Fatalf("timeout = %v, want 30s", c.timeout)
	}
}

func TestNewBaseURLFromEnv(t *testing.T) {
	t.Setenv("ZEND_BASE_URL", "https://staging.example")
	c, _ := New("k")
	if c.baseURL != "https://staging.example" {
		t.Fatalf("baseURL = %q", c.baseURL)
	}
}

func TestNewDefaultBaseURL(t *testing.T) {
	t.Setenv("ZEND_BASE_URL", "")
	c, _ := New("k")
	if c.baseURL != "https://api.tryzend.com" {
		t.Fatalf("baseURL = %q, want default", c.baseURL)
	}
}

func TestWithTimeoutAppliesToHTTPClient(t *testing.T) {
	c, _ := New("k", WithTimeout(5*time.Second))
	if c.httpClient.Timeout != 5*time.Second {
		t.Fatalf("httpClient.Timeout = %v, want 5s", c.httpClient.Timeout)
	}
}

func TestWithHTTPClientIsCopiedNotMutated(t *testing.T) {
	mine := &http.Client{Timeout: 2 * time.Second}
	c, _ := New("k", WithHTTPClient(mine), WithTimeout(9*time.Second))
	if c.httpClient.Timeout != 9*time.Second {
		t.Fatalf("client timeout = %v, want 9s", c.httpClient.Timeout)
	}
	if mine.Timeout != 2*time.Second {
		t.Fatalf("caller's client was mutated: Timeout = %v, want 2s untouched", mine.Timeout)
	}
	if c.httpClient == mine {
		t.Fatal("expected a copy, got the caller's exact client pointer")
	}
}

func TestWithHeaderAccumulates(t *testing.T) {
	c, _ := New("k", WithHeader("A", "1"), WithHeader("B", "2"), WithHeader("A", "3"))
	if c.headers["A"] != "3" || c.headers["B"] != "2" {
		t.Fatalf("headers = %v, want A=3 (overwritten) B=2", c.headers)
	}
}
