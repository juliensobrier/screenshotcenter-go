# screenshotcenter-go

Official Go client for the [ScreenshotCenter](https://screenshotcenter.com) API.

## Requirements

- Go ≥ 1.21

## Installation

```bash
go get github.com/juliensobrier/screenshotcenter-go
```

## Quick start

```go
import sc "github.com/juliensobrier/screenshotcenter-go"

client := sc.New("your_api_key")

shot, err := client.Screenshot.Create("https://example.com", nil)
if err != nil { log.Fatal(err) }

result, err := client.WaitFor(shot.ID, nil)
if err != nil { log.Fatal(err) }

fmt.Println(result.URL)     // final URL
fmt.Println(result.Status)  // "finished"
```

## Use cases

### Geo-targeting

```go
shot, err := client.Screenshot.Create("https://example.com", &sc.CreateParams{
    Country: "fr",
    Lang:    "fr-FR",
})
```

### PDF

```go
t := true
shot, _ := client.Screenshot.Create("https://example.com", &sc.CreateParams{PDF: &t})
done, _  := client.WaitFor(shot.ID, nil)
client.Screenshot.SavePDF(done.ID, "/tmp/page.pdf")
```

### Multiple shots

```go
shots := 5
shot, _ := client.Screenshot.Create("https://example.com", &sc.CreateParams{Shots: &shots})
done, _  := client.WaitFor(shot.ID, nil)
shot2 := 2
client.Screenshot.SaveImage(done.ID, "/tmp/shot2.png", &sc.ThumbnailParams{Shot: &shot2})
```

### Batch

```go
// Requires batch worker service to be running
urls  := []string{"https://example.com", "https://example.org"}
batch, _ := client.Batch.Create(urls, "us", nil)
done,  _  := client.Batch.WaitFor(batch.ID, &sc.WaitForOptions{Timeout: 120000})
client.Batch.SaveZip(done.ID, "/tmp/batch.zip")
```

### Error handling

```go
result, err := client.WaitFor(shot.ID, &sc.WaitForOptions{Timeout: 60000})
switch e := err.(type) {
case *sc.ScreenshotFailedError:
    fmt.Printf("screenshot failed: %s\n", e.Reason)
case *sc.TimeoutError:
    fmt.Printf("timed out after %dms\n", e.TimeoutMs)
case *sc.ApiError:
    fmt.Printf("API error %d: %s\n", e.Status, e.Message)
}
```

## API reference

### `sc.New(apiKey string) *Client`

Creates a client with the default production base URL.

### `sc.NewWithOptions(apiKey, baseURL string, transport Transport) *Client`

Creates a client with a custom base URL and HTTP transport (useful for testing).

### `client.Screenshot`

| Method | Description |
|--------|-------------|
| `Create(url string, params *CreateParams) (*Screenshot, error)` | Create a screenshot |
| `Info(id int64) (*Screenshot, error)` | Get screenshot metadata |
| `List(params *ListParams) ([]Screenshot, error)` | List screenshots |
| `Search(params SearchParams) ([]Screenshot, error)` | Search by URL |
| `Thumbnail(id int64, params *ThumbnailParams) ([]byte, error)` | Raw image bytes |
| `HTML(id int64) ([]byte, error)` | Raw HTML bytes |
| `PDF(id int64) ([]byte, error)` | Raw PDF bytes |
| `Video(id int64) ([]byte, error)` | Raw video bytes |
| `Delete(id int64, data string) error` | Delete a screenshot |
| `SaveImage(id int64, path string, params *ThumbnailParams) error` | Save image to disk |
| `SaveHTML(id int64, path string) error` | Save HTML to disk |
| `SavePDF(id int64, path string) error` | Save PDF to disk |
| `SaveVideo(id int64, path string) error` | Save video to disk |
| `SaveAll(shot *Screenshot, dir, basename string) (*SavedFiles, error)` | Save all artifacts |

### `client.Batch`

| Method | Description |
|--------|-------------|
| `Create(urls interface{}, country string, params *BatchCreateParams) (*Batch, error)` | Create a batch |
| `Info(id int64) (*Batch, error)` | Get batch status |
| `List(params *ListParams) ([]Batch, error)` | List batches |
| `Cancel(id int64) error` | Cancel a batch |
| `Download(id int64) ([]byte, error)` | Download ZIP bytes |
| `SaveZip(id int64, path string) error` | Save ZIP to disk |
| `WaitFor(id int64, opts *WaitForOptions) (*Batch, error)` | Poll until done |

### `client.Account`

| Method | Description |
|--------|-------------|
| `Info() (*Account, error)` | Get account info (balance, plan) |

### `client.WaitFor(id int64, opts *WaitForOptions) (*Screenshot, error)`

Poll a screenshot until `finished` or `error`.

## Testing

### Environment variables

| Variable | Description |
|----------|-------------|
| `SCREENSHOTCENTER_API_KEY` | Required for integration tests |
| `SCREENSHOTCENTER_BASE_URL` | Override base URL (default: production) |

### Running tests

```bash
# Unit tests only — no credentials needed
go test ./...

# Unit + integration tests against a local instance
SCREENSHOTCENTER_API_KEY=your_key \
SCREENSHOTCENTER_BASE_URL=http://localhost:3000/api/v1 \
go test -timeout 300s ./...
```

## License

MIT — see [LICENSE](LICENSE).
