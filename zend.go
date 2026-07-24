package zend

import (
	"net/http"
	"os"
	"strings"
	"time"
)

const (
	defaultBaseURL = "https://api.tryzend.com"
	defaultTimeout = 30 * time.Second
)

// Client is the Zend API client. Create one with New.
type Client struct {
	// Messages sends and manages SMS/WhatsApp messages.
	Messages *MessagesService
	// Emails sends and fetches emails.
	Emails *EmailsService
	// Voice sends voice calls and manages voice batches.
	Voice *VoiceService
	// Templates lists and fetches templates (read-only).
	Templates *TemplatesService

	httpClient *http.Client
	apiKey     string
	baseURL    string
	headers    map[string]string
	timeout    time.Duration
}

type clientConfig struct {
	baseURL    string
	timeout    time.Duration
	headers    map[string]string
	httpClient *http.Client
}

// Option configures a Client in New.
type Option func(*clientConfig)

// WithBaseURL overrides the API base URL (e.g. a staging environment).
func WithBaseURL(url string) Option {
	return func(c *clientConfig) { c.baseURL = url }
}

// WithTimeout sets the per-request timeout (applied to the http.Client).
func WithTimeout(d time.Duration) Option {
	return func(c *clientConfig) { c.timeout = d }
}

// WithHeader adds a custom header sent on every request. May be called
// multiple times.
func WithHeader(key, value string) Option {
	return func(c *clientConfig) {
		if c.headers == nil {
			c.headers = map[string]string{}
		}
		c.headers[key] = value
	}
}

// WithHTTPClient supplies a custom *http.Client (for proxies, custom
// transports, etc.). The SDK uses a shallow copy and sets its Timeout to the
// configured value (WithTimeout, or the 30s default); a Timeout set on the
// passed client is therefore not used — set it via WithTimeout. The caller's
// client is left unmodified.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *clientConfig) { c.httpClient = hc }
}

// New creates a Client. apiKey falls back to ZEND_API_KEY when empty; a missing
// key is an error. baseURL falls back to ZEND_BASE_URL then the default.
func New(apiKey string, opts ...Option) (*Client, error) {
	key := apiKey
	if key == "" {
		key = os.Getenv("ZEND_API_KEY")
	}
	if key == "" {
		return nil, &Error{
			Name:    "application_error",
			Message: "zend: an API key is required. Pass it to New or set the ZEND_API_KEY environment variable.",
		}
	}

	cfg := clientConfig{timeout: defaultTimeout}
	for _, o := range opts {
		o(&cfg)
	}

	baseURL := cfg.baseURL
	if baseURL == "" {
		baseURL = os.Getenv("ZEND_BASE_URL")
	}
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	baseURL = strings.TrimRight(baseURL, "/")

	hc := cfg.httpClient
	if hc == nil {
		hc = &http.Client{}
	} else {
		// Copy the caller's client so overwriting Timeout does not mutate an
		// object they may reuse elsewhere.
		clientCopy := *hc
		hc = &clientCopy
	}
	hc.Timeout = cfg.timeout

	c := &Client{
		httpClient: hc,
		apiKey:     key,
		baseURL:    baseURL,
		headers:    cfg.headers,
		timeout:    cfg.timeout,
	}
	c.Messages = &MessagesService{client: c}
	c.Emails = &EmailsService{client: c}
	c.Voice = &VoiceService{client: c}
	c.Templates = &TemplatesService{client: c}
	return c, nil
}
