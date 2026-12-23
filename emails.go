package zend

import (
	"encoding/base64"
	"encoding/json"
)

// EmailAttachment is a file attached to an email. Content is the raw bytes; it
// is base64-encoded onto the wire as a "content" string when sent.
type EmailAttachment struct {
	Filename    string
	Content     []byte
	ContentType string
}

// MarshalJSON encodes the attachment with its content base64-encoded.
func (a EmailAttachment) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Filename    string `json:"filename"`
		Content     string `json:"content"`
		ContentType string `json:"content_type,omitempty"`
	}{
		Filename:    a.Filename,
		Content:     base64.StdEncoding.EncodeToString(a.Content),
		ContentType: a.ContentType,
	})
}

// SendEmailParams are the options for EmailsService.Send. At most 10
// attachments totaling 7 MB (enforced server-side).
type SendEmailParams struct {
	From string `json:"from"`
	To   string `json:"to"`
	// CC and BCC copy other people. At most 50 recipients across To, CC and BCC.
	CC          []string          `json:"cc,omitempty"`
	BCC         []string          `json:"bcc,omitempty"`
	Subject     string            `json:"subject"`
	HTML        string            `json:"html"`
	Text        string            `json:"text,omitempty"`
	Attachments []EmailAttachment `json:"attachments,omitempty"`
}

// Email is an email record.
type Email struct {
	ID          string   `json:"id"`
	Status      string   `json:"status,omitempty"`
	From        string   `json:"from,omitempty"`
	To          string   `json:"to,omitempty"`
	CC          []string `json:"cc,omitempty"`
	BCC         []string `json:"bcc,omitempty"`
	Subject     string   `json:"subject,omitempty"`
	HTML        string   `json:"html,omitempty"`
	Text        string   `json:"text,omitempty"`
	Cost        float64  `json:"cost,omitempty"`
	UserID      string   `json:"user_id,omitempty"`
	ExternalID  string   `json:"external_id,omitempty"`
	DeliveredAt string   `json:"delivered_at,omitempty"`
	CreatedAt   string   `json:"created_at,omitempty"`
	UpdatedAt   string   `json:"updated_at,omitempty"`
}

// EmailList is a list of emails.
type EmailList []Email

// EmailsService sends and fetches emails.
type EmailsService struct {
	client *Client
}

// Send sends an email.
func (s *EmailsService) Send(params SendEmailParams) (*Email, error) {
	return do[Email](s.client, "POST", "/email/send", requestOptions{body: params})
}

// Get fetches an email by ID.
func (s *EmailsService) Get(id string) (*Email, error) {
	return do[Email](s.client, "GET", "/email/messages/"+id, requestOptions{})
}

// List returns a list of emails.
func (s *EmailsService) List(params ListParams) (EmailList, error) {
	out, err := do[EmailList](s.client, "GET", "/email/messages", requestOptions{query: params.values()})
	if err != nil {
		return nil, err
	}
	return *out, nil
}
