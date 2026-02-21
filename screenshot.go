package screenshotcenter

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// ScreenshotNamespace provides screenshot-related API methods.
type ScreenshotNamespace struct {
	client *Client
}

// Create requests a new screenshot.
// url is required; params is optional.
func (s *ScreenshotNamespace) Create(targetURL string, params *CreateParams) (*Screenshot, error) {
	if targetURL == "" {
		return nil, fmt.Errorf("screenshotcenter: url is required")
	}
	p := map[string]string{"url": targetURL}
	if params != nil {
		if params.Country != "" {
			p["country"] = params.Country
		}
		if params.Lang != "" {
			p["lang"] = params.Lang
		}
		if params.TZ != "" {
			p["tz"] = params.TZ
		}
		if params.FullPage != nil {
			p["full_page"] = boolParam(*params.FullPage)
		}
		if params.Shots != nil {
			p["shots"] = intParam(*params.Shots)
		}
		if params.HTML != nil {
			p["html"] = boolParam(*params.HTML)
		}
		if params.PDF != nil {
			p["pdf"] = boolParam(*params.PDF)
		}
		if params.Video != nil {
			p["video"] = boolParam(*params.Video)
		}
		if params.VideoLength != nil {
			p["video_length"] = intParam(*params.VideoLength)
		}
		for k, v := range params.Extra {
			p[k] = v
		}
	}
	raw, err := s.client.get("/screenshot/create", p)
	if err != nil {
		return nil, err
	}
	return parseScreenshot(raw)
}

// Info returns the current state of a screenshot.
func (s *ScreenshotNamespace) Info(id int64) (*Screenshot, error) {
	raw, err := s.client.get("/screenshot/info", map[string]string{"id": fmt.Sprintf("%d", id)})
	if err != nil {
		return nil, err
	}
	return parseScreenshot(raw)
}

// List returns a list of screenshots.
func (s *ScreenshotNamespace) List(params *ListParams) ([]Screenshot, error) {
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
	raw, err := s.client.get("/screenshot/list", p)
	if err != nil {
		return nil, err
	}
	var list []Screenshot
	return list, json.Unmarshal(raw, &list)
}

// Search searches screenshots by URL.
func (s *ScreenshotNamespace) Search(params SearchParams) ([]Screenshot, error) {
	if params.URL == "" {
		return nil, fmt.Errorf("screenshotcenter: url is required for search")
	}
	p := map[string]string{"url": params.URL}
	if params.Limit != nil {
		p["limit"] = intParam(*params.Limit)
	}
	if params.Offset != nil {
		p["offset"] = intParam(*params.Offset)
	}
	for k, v := range params.Extra {
		p[k] = v
	}
	raw, err := s.client.get("/screenshot/search", p)
	if err != nil {
		return nil, err
	}
	var list []Screenshot
	return list, json.Unmarshal(raw, &list)
}

// Thumbnail returns raw image bytes for a screenshot.
func (s *ScreenshotNamespace) Thumbnail(id int64, params *ThumbnailParams) ([]byte, error) {
	p := map[string]string{"id": fmt.Sprintf("%d", id)}
	if params != nil {
		if params.Shot != nil {
			p["shot"] = intParam(*params.Shot)
		}
		if params.Width != nil {
			p["width"] = intParam(*params.Width)
		}
		if params.Height != nil {
			p["height"] = intParam(*params.Height)
		}
		for k, v := range params.Extra {
			p[k] = v
		}
	}
	return s.client.getBytes("/screenshot/thumbnail", p)
}

// HTML returns the raw HTML snapshot bytes.
func (s *ScreenshotNamespace) HTML(id int64) ([]byte, error) {
	return s.client.getBytes("/screenshot/html", map[string]string{"id": fmt.Sprintf("%d", id)})
}

// PDF returns the raw PDF bytes.
func (s *ScreenshotNamespace) PDF(id int64) ([]byte, error) {
	return s.client.getBytes("/screenshot/pdf", map[string]string{"id": fmt.Sprintf("%d", id)})
}

// Video returns the raw video bytes.
func (s *ScreenshotNamespace) Video(id int64) ([]byte, error) {
	return s.client.getBytes("/screenshot/video", map[string]string{"id": fmt.Sprintf("%d", id)})
}

// Delete deletes a screenshot and its artifacts.
func (s *ScreenshotNamespace) Delete(id int64, data string) error {
	if data == "" {
		data = "all"
	}
	_, err := s.client.get("/screenshot/delete", map[string]string{
		"id":   fmt.Sprintf("%d", id),
		"data": data,
	})
	return err
}

// SaveImage downloads the screenshot thumbnail to a local file.
func (s *ScreenshotNamespace) SaveImage(id int64, path string, params *ThumbnailParams) error {
	data, err := s.Thumbnail(id, params)
	if err != nil {
		return err
	}
	return writeFile(path, data)
}

// SavePDF downloads the PDF to a local file.
func (s *ScreenshotNamespace) SavePDF(id int64, path string) error {
	data, err := s.PDF(id)
	if err != nil {
		return err
	}
	return writeFile(path, data)
}

// SaveHTML downloads the HTML snapshot to a local file.
func (s *ScreenshotNamespace) SaveHTML(id int64, path string) error {
	data, err := s.HTML(id)
	if err != nil {
		return err
	}
	return writeFile(path, data)
}

// SaveVideo downloads the video to a local file.
func (s *ScreenshotNamespace) SaveVideo(id int64, path string) error {
	data, err := s.Video(id)
	if err != nil {
		return err
	}
	return writeFile(path, data)
}

// SavedFiles holds the paths of files saved by SaveAll.
type SavedFiles struct {
	Image string
	HTML  string
	PDF   string
	Video string
}

// SaveAll downloads all available artifacts for a screenshot.
func (s *ScreenshotNamespace) SaveAll(shot *Screenshot, dir string, basename string) (*SavedFiles, error) {
	if basename == "" {
		basename = fmt.Sprintf("%d", shot.ID)
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}
	result := &SavedFiles{}
	if shot.Status == "finished" {
		p := filepath.Join(dir, basename+".png")
		if err := s.SaveImage(shot.ID, p, nil); err != nil {
			return nil, err
		}
		result.Image = p
	}
	if shot.HasHTML {
		p := filepath.Join(dir, basename+".html")
		if err := s.SaveHTML(shot.ID, p); err != nil {
			return nil, err
		}
		result.HTML = p
	}
	if shot.HasPDF {
		p := filepath.Join(dir, basename+".pdf")
		if err := s.SavePDF(shot.ID, p); err != nil {
			return nil, err
		}
		result.PDF = p
	}
	if shot.HasVideo {
		p := filepath.Join(dir, basename+".webm")
		if err := s.SaveVideo(shot.ID, p); err != nil {
			return nil, err
		}
		result.Video = p
	}
	return result, nil
}

func parseScreenshot(raw json.RawMessage) (*Screenshot, error) {
	var s Screenshot
	return &s, json.Unmarshal(raw, &s)
}

func writeFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}
