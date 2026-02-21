package screenshotcenter

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"strings"
	"time"
)

// BatchNamespace provides batch job API methods.
type BatchNamespace struct {
	client *Client
}

// Create submits a batch of URLs for screenshot processing.
// urls may be a string (newline-separated), a []string, or an io.Reader.
// country is required.
func (b *BatchNamespace) Create(urls interface{}, country string, params *BatchCreateParams) (*Batch, error) {
	if country == "" {
		return nil, fmt.Errorf("screenshotcenter: country is required")
	}
	var content string
	switch v := urls.(type) {
	case string:
		content = v
	case []string:
		content = strings.Join(v, "\n")
	case io.Reader:
		buf := new(strings.Builder)
		if _, err := io.Copy(buf, v); err != nil {
			return nil, err
		}
		content = buf.String()
	default:
		return nil, fmt.Errorf("screenshotcenter: urls must be a string, []string, or io.Reader")
	}

	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	_ = w.WriteField("country", country)
	if params != nil {
		for k, v := range params.Extra {
			_ = w.WriteField(k, v)
		}
	}
	fw, err := w.CreateFormFile("file", "urls.txt")
	if err != nil {
		return nil, err
	}
	if _, err := fmt.Fprint(fw, content); err != nil {
		return nil, err
	}
	w.Close()

	raw, err := b.client.post("/batch/create", &buf, w.FormDataContentType(), nil)
	if err != nil {
		return nil, err
	}
	return parseBatch(raw)
}

// Info returns the current status of a batch.
func (b *BatchNamespace) Info(id int64) (*Batch, error) {
	raw, err := b.client.get("/batch/info", map[string]string{"id": fmt.Sprintf("%d", id)})
	if err != nil {
		return nil, err
	}
	return parseBatch(raw)
}

// List returns a list of batches.
func (b *BatchNamespace) List(params *ListParams) ([]Batch, error) {
	p := map[string]string{}
	if params != nil {
		if params.Limit != nil {
			p["limit"] = intParam(*params.Limit)
		}
		if params.Offset != nil {
			p["offset"] = intParam(*params.Offset)
		}
		for k, v := range params.Extra {
			p[k] = v
		}
	}
	raw, err := b.client.get("/batch/list", p)
	if err != nil {
		return nil, err
	}
	var list []Batch
	return list, json.Unmarshal(raw, &list)
}

// Cancel cancels an in-progress batch.
func (b *BatchNamespace) Cancel(id int64) error {
	body, _ := json.Marshal(map[string]int64{"id": id})
	_, err := b.client.post("/batch/cancel", bytes.NewReader(body), "application/json", nil)
	return err
}

// Download returns the ZIP archive bytes for a finished batch.
func (b *BatchNamespace) Download(id int64) ([]byte, error) {
	return b.client.getBytes("/batch/download", map[string]string{"id": fmt.Sprintf("%d", id)})
}

// SaveZip downloads the batch ZIP to a local file.
func (b *BatchNamespace) SaveZip(id int64, path string) error {
	data, err := b.Download(id)
	if err != nil {
		return err
	}
	return writeFile(path, data)
}

// WaitFor polls a batch until it reaches "finished" or "error".
func (b *BatchNamespace) WaitFor(id int64, opts *WaitForOptions) (*Batch, error) {
	interval := int64(2000)
	timeout := int64(120000)
	if opts != nil {
		if opts.Interval > 0 {
			interval = opts.Interval
		}
		if opts.Timeout > 0 {
			timeout = opts.Timeout
		}
	}
	deadline := time.Now().Add(time.Duration(timeout) * time.Millisecond)
	for {
		batch, err := b.Info(id)
		if err != nil {
			return nil, err
		}
		if batch.Status == "finished" || batch.Status == "error" {
			return batch, nil
		}
		if time.Now().Add(time.Duration(interval) * time.Millisecond).After(deadline) {
			return nil, &TimeoutError{ScreenshotID: id, TimeoutMs: timeout}
		}
		time.Sleep(time.Duration(interval) * time.Millisecond)
	}
}

func parseBatch(raw json.RawMessage) (*Batch, error) {
	var bt Batch
	return &bt, json.Unmarshal(raw, &bt)
}
