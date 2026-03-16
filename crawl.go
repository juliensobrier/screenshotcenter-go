package screenshotcenter

import (
	"bytes"
	"encoding/json"
	"fmt"
	"time"
)

// CrawlNamespace provides crawl API methods.
type CrawlNamespace struct {
	client *Client
}

// Create starts a website crawl.
func (c *CrawlNamespace) Create(url string, domain string, maxURLs int, params *CrawlCreateParams) (*Crawl, error) {
	body := map[string]interface{}{
		"url":       url,
		"domain":    domain,
		"max_urls": maxURLs,
	}
	if params != nil {
		if params.Country != "" {
			body["country"] = params.Country
		}
		if params.Lang != "" {
			body["lang"] = params.Lang
		}
		if params.TZ != "" {
			body["tz"] = params.TZ
		}
		if params.FullPage != nil {
			body["full_page"] = *params.FullPage
		}
		if params.Shots != nil {
			body["shots"] = *params.Shots
		}
		if params.HTML != nil {
			body["html"] = *params.HTML
		}
		if params.PDF != nil {
			body["pdf"] = *params.PDF
		}
		if params.Video != nil {
			body["video"] = *params.Video
		}
		if params.VideoLength != nil {
			body["video_length"] = *params.VideoLength
		}
		for k, v := range params.Extra {
			body[k] = v
		}
	}
	rawBody, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	raw, err := c.client.post("/crawl/create", bytes.NewReader(rawBody), "application/json", nil)
	if err != nil {
		return nil, err
	}
	return parseCrawl(raw)
}

// Info returns the current status of a crawl.
func (c *CrawlNamespace) Info(id int64) (*Crawl, error) {
	raw, err := c.client.get("/crawl/info", map[string]string{"id": fmt.Sprintf("%d", id)})
	if err != nil {
		return nil, err
	}
	return parseCrawl(raw)
}

// List returns a list of crawls.
func (c *CrawlNamespace) List(params *ListParams) ([]Crawl, error) {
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
	raw, err := c.client.get("/crawl/list", p)
	if err != nil {
		return nil, err
	}
	var list []Crawl
	return list, json.Unmarshal(raw, &list)
}

// Cancel cancels an in-progress crawl.
func (c *CrawlNamespace) Cancel(id int64) error {
	body, _ := json.Marshal(map[string]int64{"id": id})
	_, err := c.client.post("/crawl/cancel", bytes.NewReader(body), "application/json", nil)
	return err
}

// WaitFor polls a crawl until it reaches "finished", "cancelled", or "error".
func (c *CrawlNamespace) WaitFor(id int64, opts *WaitForOptions) (*Crawl, error) {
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
		crawl, err := c.Info(id)
		if err != nil {
			return nil, err
		}
		if crawl.Status == "finished" || crawl.Status == "cancelled" || crawl.Status == "error" {
			return crawl, nil
		}
		if time.Now().Add(time.Duration(interval) * time.Millisecond).After(deadline) {
			return nil, &TimeoutError{ScreenshotID: id, TimeoutMs: timeout}
		}
		time.Sleep(time.Duration(interval) * time.Millisecond)
	}
}

func parseCrawl(raw json.RawMessage) (*Crawl, error) {
	var cr Crawl
	return &cr, json.Unmarshal(raw, &cr)
}
