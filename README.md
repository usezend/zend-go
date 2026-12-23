# zend-go

Official Go client for the [Zend](https://tryzend.dev) messaging platform. Send SMS, WhatsApp, email, and voice messages — and read message templates — from a single, typed client.

## Installation

```bash
go get github.com/usezend/zend-go
```

Requires Go 1.21 or later. No third-party dependencies.

## Usage

```go
import zend "github.com/usezend/zend-go"

client, err := zend.New("sent_live_...")
if err != nil {
	log.Fatal(err)
}
```

The API key falls back to the `ZEND_API_KEY` environment variable when you pass an empty string:

```go
client, err := zend.New("")
```

Override the base URL (e.g. staging) or the request timeout — or set `ZEND_BASE_URL`:

```go
client, err := zend.New("sent_live_...",
	zend.WithBaseURL("https://staging.api.tryzend.com"),
	zend.WithTimeout(30*time.Second),
)
```

`baseURL` defaults to `https://api.tryzend.com`, and the timeout defaults to 30s.

Every method returns `(*T, error)`. On failure the error is a `*zend.Error`:

```go
res, err := client.Messages.Send(zend.SendMessageParams{To: "+233201234567", Body: "Hello!"})
if err != nil {
	var zerr *zend.Error
	if errors.As(err, &zerr) {
		log.Printf("zend error %d %s: %s", zerr.StatusCode, zerr.Name, zerr.Message)
	}
	return err
}
fmt.Println(res.ID, res.Status)
```

> Migrating from `@usezend/node`? The Node SDK's `{ data, error }` becomes Go's `res, err :=`.

## Send SMS / WhatsApp

```go
sms, err := client.Messages.Send(zend.SendMessageParams{
	To:                "+233201234567",
	Body:              "Hello from Zend!",
	PreferredChannels: []zend.Channel{zend.ChannelSMS},
	SenderID:          "MyBrand",
	FallbackEnabled:   zend.Bool(true),
	Priority:          "high",
	DeliveryPriority:  "speed",
	WebhookURL:        "https://your-app.com/webhooks/zend",
})
```

WhatsApp with a template, falling back to SMS:

```go
_, err := client.Messages.Send(zend.SendMessageParams{
	To:                "+233201234567",
	TemplateID:        "welcome",
	TemplateParams:    map[string]any{"first_name": "John"},
	PreferredChannels: []zend.Channel{zend.ChannelWhatsApp, zend.ChannelSMS},
	FallbackEnabled:   zend.Bool(true),
	SenderID:          "MyBrand",
})
```

Bulk send:

```go
_, err := client.Messages.SendBulk(zend.BulkMessageParams{
	Messages: []zend.BulkMessageItem{
		{To: "+233201234567", Body: "Hi Ama!"},
		{To: "+233207654321", Body: "Your code is 123456", TemplateParams: map[string]any{"code": "123456"}},
	},
	PreferredChannels: []zend.Channel{zend.ChannelSMS},
	SenderID:          "MyBrand",
	FallbackEnabled:   zend.Bool(true),
})
```

Other `Messages` methods: `Get(id)`, `List(params)`, `Cancel(id)`, `Retry(id)`.

## Send Email

```go
email, err := client.Emails.Send(zend.SendEmailParams{
	From:    "you@example.com",
	To:      "user@gmail.com",
	Subject: "Hello world",
	HTML:    "<p>It works!</p>",
	Text:    "It works!",
})
```

Attach files — `Content` is the raw bytes, base64-encoded for you:

```go
_, err := client.Emails.Send(zend.SendEmailParams{
	From:    "you@example.com",
	To:      "user@gmail.com",
	Subject: "Your invoice",
	HTML:    "<p>Invoice attached.</p>",
	Attachments: []zend.EmailAttachment{
		{Filename: "invoice.pdf", Content: pdfBytes, ContentType: "application/pdf"},
	},
})
```

Copy other people with `CC` and `BCC` (at most 50 recipients per email):

```go
_, err := client.Emails.Send(zend.SendEmailParams{
	From:    "you@example.com",
	To:      "user@gmail.com",
	CC:      []string{"manager@example.com", "accounts@example.com"},
	BCC:     []string{"records@example.com"},
	Subject: "Your invoice",
	HTML:    "<p>Your invoice is ready.</p>",
})
```

Limits: at most 10 attachments, 7 MB total. Other `Emails` methods: `Get(id)`, `List(params)`.

## Send Voice

```go
_, err := client.Voice.Send(zend.SendVoiceParams{
	Recipients:  []string{"+233201234567"},
	Text:        "Your order has shipped.",
	Voice:       "female",
	Retry:       zend.Bool(true),
	CallbackURL: "https://your-app.com/webhooks/voice",
	Fallback:    &zend.VoiceFallback{SMS: true, SMSText: "Your order has shipped.", SenderID: "MyBrand"},
})
```

Play a hosted audio file, or upload a local one first with `client.Voice.Upload(reader, filename)` and pass the returned `URL` as `VoiceURL`.

Other `Voice` methods: `Get(batchID)`, `List(params)`, `Upload(file, filename)`.

## Templates

Templates are read-only from this SDK:

```go
templates, err := client.Templates.List(zend.ListTemplatesParams{
	Category: "transactional",
	Status:   "active",
	Limit:    20,
})

tmpl, err := client.Templates.Get("welcome")
```

## Errors

Every method returns `(*T, error)`. The error is always a `*zend.Error`:

- `Name` — e.g. `"api_error"`, `"timeout"`, `"application_error"`, or a server value like `"validation_error"`.
- `StatusCode` — HTTP status code, when available.
- `Code` — provider error code, when available.

## License

MIT
