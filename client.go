package zend

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// multipartBody describes a single-file multipart upload.
type multipartBody struct {
	fieldName string
	filename  string
	reader    io.Reader
}

// requestOptions carries the optional parts of an HTTP request.
type requestOptions struct {
	query     url.Values
	body      any            // JSON-encoded when non-nil and multipart is nil
	multipart *multipartBody // sent as multipart/form-data when set
}

// doRequest performs an HTTP request and returns the normalized success body,
// or a *Error. It never panics.
func (c *Client) doRequest(method, path string, opts requestOptions) ([]byte, error) {
	u := c.baseURL + path
	if len(opts.query) > 0 {
		u += "?" + opts.query.Encode()
	}

	var bodyReader io.Reader
	contentType := ""

	switch {
	case opts.multipart != nil:
		var buf bytes.Buffer
		w := multipart.NewWriter(&buf)
		fw, err := w.CreateFormFile(opts.multipart.fieldName, opts.multipart.filename)
		if err != nil {
			return nil, &Error{Name: "application_error", Message: err.Error()}
		}
		if _, err := io.Copy(fw, opts.multipart.reader); err != nil {
			return nil, &Error{Name: "application_error", Message: err.Error()}
		}
		if err := w.Close(); err != nil {
			return nil, &Error{Name: "application_error", Message: err.Error()}
		}
		contentType = w.FormDataContentType()
		bodyReader = &buf
	case opts.body != nil:
		b, err := json.Marshal(opts.body)
		if err != nil {
			return nil, &Error{Name: "application_error", Message: err.Error()}
		}
		contentType = "application/json"
		bodyReader = bytes.NewReader(b)
	}

	req, err := http.NewRequest(method, u, bodyReader)
	if err != nil {
		return nil, &Error{Name: "application_error", Message: err.Error()}
	}

	req.Header.Set("X-API-Key", c.apiKey)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "usezend-go/"+Version)
	for k, v := range c.headers {
		req.Header.Set(k, v)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		if isTimeout(err) {
			return nil, &Error{Name: "timeout", Message: fmt.Sprintf("request timed out after %s", c.timeout)}
		}
		return nil, &Error{Name: "application_error", Message: err.Error()}
	}
	defer res.Body.Close()

	raw, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, &Error{Name: "application_error", Message: err.Error()}
	}

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, mapAPIError(res.StatusCode, raw)
	}

	return normalizeBody(raw), nil
}

// do performs a request and unmarshals the response into T.
func do[T any](c *Client, method, path string, opts requestOptions) (*T, error) {
	body, err := c.doRequest(method, path, opts)
	if err != nil {
		return nil, err
	}
	var out T
	if len(body) > 0 {
		if err := json.Unmarshal(body, &out); err != nil {
			return nil, &Error{Name: "application_error", Message: err.Error()}
		}
	}
	return &out, nil
}

// mapAPIError converts a non-2xx response into a *Error, mirroring the Node SDK.
func mapAPIError(status int, body []byte) *Error {
	var parsed struct {
		Message json.RawMessage `json:"message"`
		Error   string          `json:"error"`
	}
	_ = json.Unmarshal(body, &parsed)

	msg := ""
	if len(parsed.Message) > 0 {
		var s string
		if err := json.Unmarshal(parsed.Message, &s); err == nil {
			msg = s
		} else {
			var arr []string
			if err := json.Unmarshal(parsed.Message, &arr); err == nil {
				msg = strings.Join(arr, ", ")
			}
		}
	}
	if msg == "" {
		msg = parsed.Error
	}
	if msg == "" {
		msg = strings.TrimSpace(string(body))
	}
	if msg == "" {
		msg = http.StatusText(status)
	}
	if msg == "" {
		msg = "Request failed"
	}

	name := parsed.Error
	if name == "" {
		name = "api_error"
	}
	return &Error{Message: msg, Name: name, StatusCode: status}
}

// isTimeout reports whether err is a request timeout.
func isTimeout(err error) bool {
	var ne net.Error
	return errors.As(err, &ne) && ne.Timeout()
}

// ListParams holds common pagination filters for list endpoints.
type ListParams struct {
	Limit  int
	Offset int
}

func (p ListParams) values() url.Values {
	v := url.Values{}
	if p.Limit != 0 {
		v.Set("limit", strconv.Itoa(p.Limit))
	}
	if p.Offset != 0 {
		v.Set("offset", strconv.Itoa(p.Offset))
	}
	return v
}
