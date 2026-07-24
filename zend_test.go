package zend

import (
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
