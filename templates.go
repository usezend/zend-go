package zend

import (
	"net/url"
	"strconv"
)

// TemplateVariable is a declared variable in a template.
type TemplateVariable struct {
	Name         string `json:"name"`
	Type         string `json:"type"`
	DefaultValue string `json:"default_value,omitempty"`
	Required     bool   `json:"required,omitempty"`
}

// TemplateChannelVariant is per-channel content for a template.
type TemplateChannelVariant struct {
	Channel   string `json:"channel"`
	Content   string `json:"content"`
	MediaURL  string `json:"media_url,omitempty"`
	MediaType string `json:"media_type,omitempty"`
	Header    string `json:"header,omitempty"`
	Footer    string `json:"footer,omitempty"`
}

// Template is a message template.
type Template struct {
	ID                 string                   `json:"id"`
	Name               string                   `json:"name"`
	Description        string                   `json:"description,omitempty"`
	Category           string                   `json:"category"`
	SystemCategory     string                   `json:"system_category,omitempty"`
	Status             string                   `json:"status"`
	Visibility         string                   `json:"visibility,omitempty"`
	IsWhatsappApproved bool                     `json:"is_whatsapp_approved,omitempty"`
	Variables          []TemplateVariable       `json:"variables,omitempty"`
	ChannelVariants    []TemplateChannelVariant `json:"channel_variants,omitempty"`
	UsageCount         int                      `json:"usage_count,omitempty"`
	CreatedAt          string                   `json:"created_at,omitempty"`
	ApprovedAt         string                   `json:"approved_at,omitempty"`
}

// TemplateList is a page of templates.
type TemplateList struct {
	Templates []Template `json:"templates"`
	Total     int        `json:"total"`
}

// ListTemplatesParams are the filters for TemplatesService.List.
type ListTemplatesParams struct {
	Category string
	Status   string
	Limit    int
	Offset   int
}

func (p ListTemplatesParams) values() url.Values {
	v := url.Values{}
	if p.Category != "" {
		v.Set("category", p.Category)
	}
	if p.Status != "" {
		v.Set("status", p.Status)
	}
	if p.Limit != 0 {
		v.Set("limit", strconv.Itoa(p.Limit))
	}
	if p.Offset != 0 {
		v.Set("offset", strconv.Itoa(p.Offset))
	}
	return v
}

// TemplatesService lists and fetches templates (read-only).
type TemplatesService struct {
	client *Client
}

// List returns templates matching the given filters.
func (s *TemplatesService) List(params ListTemplatesParams) (*TemplateList, error) {
	return do[TemplateList](s.client, "GET", "/templates", requestOptions{query: params.values()})
}

// Get fetches a template by ID.
func (s *TemplatesService) Get(id string) (*Template, error) {
	return do[Template](s.client, "GET", "/templates/"+id, requestOptions{})
}
