package screenshotcenter

// Screenshot represents a single screenshot resource.
type Screenshot struct {
	ID         int64   `json:"id"`
	Status     string  `json:"status"`      // "processing" | "finished" | "error"
	URL        string  `json:"url"`
	FinalURL   string  `json:"final_url"`
	Error      *string `json:"error"`
	Cost       int     `json:"cost"`
	Country    string  `json:"country"`
	HasHTML    bool    `json:"has_html"`
	HasPDF     bool    `json:"has_pdf"`
	HasVideo   bool    `json:"has_video"`
	Shots      int     `json:"shots"`
	CreatedAt  string  `json:"created_at"`
	FinishedAt *string `json:"finished_at"`
	// Extra holds any additional fields returned by the API.
	Extra map[string]interface{} `json:"-"`
}

// Batch represents a batch job resource.
type Batch struct {
	ID        int64   `json:"id"`
	Status    string  `json:"status"` // "processing" | "finished" | "error"
	Count     int     `json:"count"`
	Processed int     `json:"processed"`
	Failed    int     `json:"failed"`
	CreatedAt string  `json:"created_at"`
	Extra     map[string]interface{} `json:"-"`
}

// Account holds account details returned by the API.
type Account struct {
	Balance  float64 `json:"balance"`
	Plan     string  `json:"plan"`
	Extra    map[string]interface{} `json:"-"`
}

// CreateParams holds optional parameters for screenshot creation.
// Use any extra API parameters via Extra (they are merged into the query string).
type CreateParams struct {
	Country     string
	Lang        string
	TZ          string
	FullPage    *bool
	Shots       *int
	HTML        *bool
	PDF         *bool
	Video       *bool
	VideoLength *int
	Extra       map[string]string
}

// ThumbnailParams holds optional parameters for thumbnail retrieval.
type ThumbnailParams struct {
	Shot   *int
	Width  *int
	Height *int
	Extra  map[string]string
}

// ListParams holds pagination parameters.
type ListParams struct {
	Limit  *int
	Offset *int
	Extra  map[string]string
}

// SearchParams holds screenshot search parameters.
type SearchParams struct {
	URL    string // required
	Limit  *int
	Offset *int
	Extra  map[string]string
}

// BatchCreateParams holds optional parameters for batch creation.
type BatchCreateParams struct {
	Extra map[string]string
}

// Crawl represents a crawl job resource.
type Crawl struct {
	ID              int64         `json:"id"`
	Status          string        `json:"status"`
	Domain          string        `json:"domain"`
	StartURL        string        `json:"start_url"`
	MaxURLs         int           `json:"max_urls"`
	TotalDiscovered int           `json:"total_discovered"`
	Processed       int           `json:"processed"`
	Failed          int           `json:"failed"`
	Error           string        `json:"error"`
	CreatedAt       string        `json:"created_at"`
	Started         int64         `json:"started"`
	Finished        int64         `json:"finished"`
	Screenshots     []interface{} `json:"screenshots"`
}

// CrawlCreateParams holds optional parameters for crawl creation (matching screenshot params).
type CrawlCreateParams struct {
	Country     string
	Lang        string
	TZ          string
	FullPage    *bool
	Shots       *int
	HTML        *bool
	PDF         *bool
	Video       *bool
	VideoLength *int
	Extra       map[string]string
}

// WaitForOptions configures polling behaviour.
type WaitForOptions struct {
	Interval int64 // milliseconds between polls (default 2000)
	Timeout  int64 // total timeout in milliseconds (default 120000)
}
