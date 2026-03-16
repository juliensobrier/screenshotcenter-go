package screenshotcenter_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"

	sc "github.com/juliensobrier/screenshotcenter-go"
)

// ── Mock transport ────────────────────────────────────────────────────────────

type mockTransport struct {
	responses []*http.Response
	requests  []*http.Request
}

func (m *mockTransport) Do(req *http.Request) (*http.Response, error) {
	m.requests = append(m.requests, req)
	if len(m.responses) == 0 {
		return nil, fmt.Errorf("no more mock responses")
	}
	resp := m.responses[0]
	m.responses = m.responses[1:]
	return resp, nil
}

func jsonResponse(data interface{}, status int) *http.Response {
	body, _ := json.Marshal(map[string]interface{}{
		"success": true,
		"data":    data,
	})
	return &http.Response{
		StatusCode: status,
		Body:       io.NopCloser(strings.NewReader(string(body))),
		Header:     make(http.Header),
	}
}

func errorResponse(message string, status int) *http.Response {
	body, _ := json.Marshal(map[string]interface{}{
		"success": false,
		"error":   message,
	})
	return &http.Response{
		StatusCode: status,
		Body:       io.NopCloser(strings.NewReader(string(body))),
		Header:     make(http.Header),
	}
}

func binaryResponse(content string) *http.Response {
	return &http.Response{
		StatusCode: 200,
		Body:       io.NopCloser(strings.NewReader(content)),
		Header:     make(http.Header),
	}
}

// ── Fixtures ──────────────────────────────────────────────────────────────────

var fixtureShot = map[string]interface{}{
	"id": float64(1001), "status": "finished", "url": "https://example.com",
	"final_url": "https://example.com/", "error": nil, "cost": float64(1),
	"country": "us", "has_html": false, "has_pdf": false, "has_video": false,
	"shots": float64(1), "created_at": "2026-01-01T00:00:00Z",
}

var fixtureBatch = map[string]interface{}{
	"id": float64(2001), "status": "finished", "count": float64(3),
	"processed": float64(3), "failed": float64(0),
}

var fixtureAccount = map[string]interface{}{
	"balance": float64(500), "plan": "pro",
}

func makeClient(responses ...*http.Response) (*sc.Client, *mockTransport) {
	m := &mockTransport{responses: responses}
	c := sc.NewWithOptions("test-key", "https://api.screenshotcenter.com/api/v1", m)
	return c, m
}

func lastURL(m *mockTransport) *url.URL {
	u, _ := url.Parse(m.requests[len(m.requests)-1].URL.String())
	return u
}

// ── Constructor tests ─────────────────────────────────────────────────────────

func TestNew_DefaultBaseURL(t *testing.T) {
	c := sc.New("key")
	if c == nil {
		t.Fatal("expected non-nil client")
	}
}

func TestNewWithOptions_CustomBaseURL(t *testing.T) {
	m := &mockTransport{}
	c := sc.NewWithOptions("key", "http://localhost:3000/api/v1", m)
	if c == nil {
		t.Fatal("expected non-nil client")
	}
}

func TestNew_NamespacesAttached(t *testing.T) {
	c := sc.New("key")
	if c.Screenshot == nil {
		t.Error("Screenshot namespace is nil")
	}
	if c.Batch == nil {
		t.Error("Batch namespace is nil")
	}
	if c.Account == nil {
		t.Error("Account namespace is nil")
	}
}

// ── screenshot.Create ─────────────────────────────────────────────────────────

func TestScreenshot_Create_ReturnsScreenshot(t *testing.T) {
	c, _ := makeClient(jsonResponse(fixtureShot, 200))
	shot, err := c.Screenshot.Create("https://example.com", nil)
	if err != nil {
		t.Fatal(err)
	}
	if shot.ID != 1001 {
		t.Errorf("expected ID 1001, got %d", shot.ID)
	}
	if shot.Status != "finished" {
		t.Errorf("expected status finished, got %s", shot.Status)
	}
}

func TestScreenshot_Create_SendsURLAndKey(t *testing.T) {
	c, m := makeClient(jsonResponse(fixtureShot, 200))
	_, err := c.Screenshot.Create("https://example.com", nil)
	if err != nil {
		t.Fatal(err)
	}
	u := lastURL(m)
	if u.Query().Get("url") == "" {
		t.Error("url param missing")
	}
	if u.Query().Get("key") != "test-key" {
		t.Error("key param missing or wrong")
	}
}

func TestScreenshot_Create_PassesOptionalParams(t *testing.T) {
	c, m := makeClient(jsonResponse(fixtureShot, 200))
	shots := 3
	_, _ = c.Screenshot.Create("https://example.com", &sc.CreateParams{Country: "fr", Shots: &shots})
	u := lastURL(m)
	if u.Query().Get("country") != "fr" {
		t.Error("country param missing")
	}
	if u.Query().Get("shots") != "3" {
		t.Error("shots param missing")
	}
}

func TestScreenshot_Create_PassesExtraParams(t *testing.T) {
	c, m := makeClient(jsonResponse(fixtureShot, 200))
	_, _ = c.Screenshot.Create("https://example.com", &sc.CreateParams{Extra: map[string]string{"future_param": "xyz"}})
	u := lastURL(m)
	if u.Query().Get("future_param") != "xyz" {
		t.Error("future_param not sent")
	}
}

func TestScreenshot_Create_EmptyURL_ReturnsError(t *testing.T) {
	c, _ := makeClient()
	_, err := c.Screenshot.Create("", nil)
	if err == nil {
		t.Error("expected error for empty url")
	}
}

func TestScreenshot_Create_APIError_401(t *testing.T) {
	c, _ := makeClient(errorResponse("Unauthorized", 401))
	_, err := c.Screenshot.Create("https://example.com", nil)
	apiErr, ok := err.(*sc.ApiError)
	if !ok {
		t.Fatalf("expected ApiError, got %T", err)
	}
	if apiErr.Status != 401 {
		t.Errorf("expected status 401, got %d", apiErr.Status)
	}
}

// ── screenshot.Info ───────────────────────────────────────────────────────────

func TestScreenshot_Info_ReturnsScreenshot(t *testing.T) {
	c, _ := makeClient(jsonResponse(fixtureShot, 200))
	shot, err := c.Screenshot.Info(1001)
	if err != nil {
		t.Fatal(err)
	}
	if shot.ID != 1001 {
		t.Errorf("expected ID 1001, got %d", shot.ID)
	}
}

func TestScreenshot_Info_SendsIDParam(t *testing.T) {
	c, m := makeClient(jsonResponse(fixtureShot, 200))
	_, _ = c.Screenshot.Info(1001)
	u := lastURL(m)
	if u.Query().Get("id") != "1001" {
		t.Error("id param missing or wrong")
	}
}

func TestScreenshot_Info_APIError_404(t *testing.T) {
	c, _ := makeClient(errorResponse("Not found", 404))
	_, err := c.Screenshot.Info(999)
	apiErr, ok := err.(*sc.ApiError)
	if !ok {
		t.Fatalf("expected ApiError, got %T", err)
	}
	if apiErr.Status != 404 {
		t.Errorf("expected status 404, got %d", apiErr.Status)
	}
}

// ── screenshot.List ───────────────────────────────────────────────────────────

func TestScreenshot_List_ReturnsSlice(t *testing.T) {
	c, _ := makeClient(jsonResponse([]interface{}{fixtureShot}, 200))
	list, err := c.Screenshot.List(nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 {
		t.Errorf("expected 1 item, got %d", len(list))
	}
}

func TestScreenshot_List_PassesPaginationParams(t *testing.T) {
	c, m := makeClient(jsonResponse([]interface{}{}, 200))
	limit, offset := 5, 10
	_, _ = c.Screenshot.List(&sc.ListParams{Limit: &limit, Offset: &offset})
	u := lastURL(m)
	if u.Query().Get("limit") != "5" {
		t.Error("limit param missing")
	}
	if u.Query().Get("offset") != "10" {
		t.Error("offset param missing")
	}
}

// ── screenshot.Search ─────────────────────────────────────────────────────────

func TestScreenshot_Search_ReturnsSlice(t *testing.T) {
	c, _ := makeClient(jsonResponse([]interface{}{fixtureShot}, 200))
	list, err := c.Screenshot.Search(sc.SearchParams{URL: "example.com"})
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 {
		t.Errorf("expected 1 item, got %d", len(list))
	}
}

func TestScreenshot_Search_SendsURLParam(t *testing.T) {
	c, m := makeClient(jsonResponse([]interface{}{}, 200))
	_, _ = c.Screenshot.Search(sc.SearchParams{URL: "example.com"})
	u := lastURL(m)
	if u.Query().Get("url") != "example.com" {
		t.Error("url param missing")
	}
}

func TestScreenshot_Search_EmptyURL_ReturnsError(t *testing.T) {
	c, _ := makeClient()
	_, err := c.Screenshot.Search(sc.SearchParams{URL: ""})
	if err == nil {
		t.Error("expected error for empty url")
	}
}

// ── screenshot.Thumbnail ──────────────────────────────────────────────────────

func TestScreenshot_Thumbnail_ReturnsBytes(t *testing.T) {
	c, _ := makeClient(binaryResponse("PNG-DATA"))
	data, err := c.Screenshot.Thumbnail(1001, nil)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "PNG-DATA" {
		t.Errorf("unexpected data: %q", data)
	}
}

func TestScreenshot_Thumbnail_PassesOptions(t *testing.T) {
	c, m := makeClient(binaryResponse("x"))
	shot, width := 2, 400
	_, _ = c.Screenshot.Thumbnail(1001, &sc.ThumbnailParams{Shot: &shot, Width: &width})
	u := lastURL(m)
	if u.Query().Get("shot") != "2" {
		t.Error("shot param missing")
	}
	if u.Query().Get("width") != "400" {
		t.Error("width param missing")
	}
}

// ── save helpers ─────────────────────────────────────────────────────────────

func TestScreenshot_SaveImage_WritesFile(t *testing.T) {
	c, _ := makeClient(binaryResponse("PNG-CONTENT"))
	tmp, _ := os.CreateTemp("", "sc_*.png")
	tmp.Close()
	defer os.Remove(tmp.Name())
	if err := c.Screenshot.SaveImage(1001, tmp.Name(), nil); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(tmp.Name())
	if string(data) != "PNG-CONTENT" {
		t.Errorf("unexpected file content: %q", data)
	}
}

func TestScreenshot_SavePDF_WritesFile(t *testing.T) {
	c, _ := makeClient(binaryResponse("%PDF-1.4"))
	tmp, _ := os.CreateTemp("", "sc_*.pdf")
	tmp.Close()
	defer os.Remove(tmp.Name())
	if err := c.Screenshot.SavePDF(1001, tmp.Name()); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(tmp.Name())
	if string(data) != "%PDF-1.4" {
		t.Errorf("unexpected file content: %q", data)
	}
}

func TestScreenshot_SaveHTML_WritesFile(t *testing.T) {
	c, _ := makeClient(binaryResponse("<html></html>"))
	tmp, _ := os.CreateTemp("", "sc_*.html")
	tmp.Close()
	defer os.Remove(tmp.Name())
	if err := c.Screenshot.SaveHTML(1001, tmp.Name()); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(tmp.Name())
	if string(data) != "<html></html>" {
		t.Errorf("unexpected file content: %q", data)
	}
}

// ── WaitFor ───────────────────────────────────────────────────────────────────

func TestWaitFor_ResolvesWhenFinished(t *testing.T) {
	c, _ := makeClient(jsonResponse(fixtureShot, 200))
	shot, err := c.WaitFor(1001, nil)
	if err != nil {
		t.Fatal(err)
	}
	if shot.Status != "finished" {
		t.Errorf("expected finished, got %s", shot.Status)
	}
}

func TestWaitFor_PollsUntilFinished(t *testing.T) {
	proc := cloneMap(fixtureShot)
	proc["status"] = "processing"
	done := cloneMap(fixtureShot)
	done["status"] = "finished"
	c, _ := makeClient(
		jsonResponse(proc, 200),
		jsonResponse(proc, 200),
		jsonResponse(done, 200),
	)
	shot, err := c.WaitFor(1001, &sc.WaitForOptions{Interval: 1, Timeout: 10000})
	if err != nil {
		t.Fatal(err)
	}
	if shot.Status != "finished" {
		t.Errorf("expected finished, got %s", shot.Status)
	}
}

func TestWaitFor_RaisesScreenshotFailedError(t *testing.T) {
	errShot := cloneMap(fixtureShot)
	errShot["status"] = "error"
	errShot["error"] = "DNS failure"
	c, _ := makeClient(jsonResponse(errShot, 200))
	_, err := c.WaitFor(1001, nil)
	sfErr, ok := err.(*sc.ScreenshotFailedError)
	if !ok {
		t.Fatalf("expected ScreenshotFailedError, got %T: %v", err, err)
	}
	if sfErr.ScreenshotID != 1001 {
		t.Errorf("expected ID 1001, got %d", sfErr.ScreenshotID)
	}
	if sfErr.Reason != "DNS failure" {
		t.Errorf("expected reason DNS failure, got %q", sfErr.Reason)
	}
}

func TestWaitFor_RaisesTimeoutError(t *testing.T) {
	proc := cloneMap(fixtureShot)
	proc["status"] = "processing"
	responses := make([]*http.Response, 20)
	for i := range responses {
		responses[i] = jsonResponse(proc, 200)
	}
	c, _ := makeClient(responses...)
	_, err := c.WaitFor(1001, &sc.WaitForOptions{Interval: 1, Timeout: 1})
	if _, ok := err.(*sc.TimeoutError); !ok {
		t.Fatalf("expected TimeoutError, got %T: %v", err, err)
	}
}

// ── batch.Create ─────────────────────────────────────────────────────────────

func TestBatch_Create_FromStringSlice(t *testing.T) {
	c, _ := makeClient(jsonResponse(fixtureBatch, 200))
	batch, err := c.Batch.Create([]string{"https://example.com", "https://example.org"}, "us", nil)
	if err != nil {
		t.Fatal(err)
	}
	if batch.ID != 2001 {
		t.Errorf("expected ID 2001, got %d", batch.ID)
	}
}

func TestBatch_Create_FromString(t *testing.T) {
	c, _ := makeClient(jsonResponse(fixtureBatch, 200))
	_, err := c.Batch.Create("https://example.com\nhttps://example.org", "us", nil)
	if err != nil {
		t.Fatal(err)
	}
}

func TestBatch_Create_UsesPostMethod(t *testing.T) {
	c, m := makeClient(jsonResponse(fixtureBatch, 200))
	_, _ = c.Batch.Create([]string{"https://example.com"}, "us", nil)
	if m.requests[0].Method != "POST" {
		t.Errorf("expected POST, got %s", m.requests[0].Method)
	}
}

func TestBatch_Create_EmptyCountry_ReturnsError(t *testing.T) {
	c, _ := makeClient()
	_, err := c.Batch.Create([]string{"https://example.com"}, "", nil)
	if err == nil {
		t.Error("expected error for empty country")
	}
}

// ── batch.WaitFor ─────────────────────────────────────────────────────────────

func TestBatch_WaitFor_ResolvesOnFinished(t *testing.T) {
	c, _ := makeClient(jsonResponse(fixtureBatch, 200))
	b, err := c.Batch.WaitFor(2001, nil)
	if err != nil {
		t.Fatal(err)
	}
	if b.Status != "finished" {
		t.Errorf("expected finished, got %s", b.Status)
	}
}

func TestBatch_WaitFor_ResolvesOnError(t *testing.T) {
	errBatch := cloneMap(fixtureBatch)
	errBatch["status"] = "error"
	c, _ := makeClient(jsonResponse(errBatch, 200))
	b, err := c.Batch.WaitFor(2001, nil)
	if err != nil {
		t.Fatal(err)
	}
	if b.Status != "error" {
		t.Errorf("expected error, got %s", b.Status)
	}
}

func TestBatch_WaitFor_RaisesTimeout(t *testing.T) {
	proc := cloneMap(fixtureBatch)
	proc["status"] = "processing"
	responses := make([]*http.Response, 20)
	for i := range responses {
		responses[i] = jsonResponse(proc, 200)
	}
	c, _ := makeClient(responses...)
	_, err := c.Batch.WaitFor(2001, &sc.WaitForOptions{Interval: 1, Timeout: 1})
	if _, ok := err.(*sc.TimeoutError); !ok {
		t.Fatalf("expected TimeoutError, got %T: %v", err, err)
	}
}

// ── account.Info ─────────────────────────────────────────────────────────────

func TestAccount_Info_ReturnsBalance(t *testing.T) {
	c, _ := makeClient(jsonResponse(fixtureAccount, 200))
	acc, err := c.Account.Info()
	if err != nil {
		t.Fatal(err)
	}
	if acc.Balance != 500 {
		t.Errorf("expected balance 500, got %f", acc.Balance)
	}
}

func TestAccount_Info_SendsKey(t *testing.T) {
	c, m := makeClient(jsonResponse(fixtureAccount, 200))
	_, _ = c.Account.Info()
	u := lastURL(m)
	if u.Query().Get("key") != "test-key" {
		t.Error("key param missing")
	}
}

// ── Error types ───────────────────────────────────────────────────────────────

func TestApiError_ErrorString(t *testing.T) {
	e := &sc.ApiError{Message: "Bad request", Status: 400, Code: "INVALID"}
	if !strings.Contains(e.Error(), "400") {
		t.Error("error string should contain status code")
	}
	if !strings.Contains(e.Error(), "Bad request") {
		t.Error("error string should contain message")
	}
}

func TestTimeoutError_ErrorString(t *testing.T) {
	e := &sc.TimeoutError{ScreenshotID: 1001, TimeoutMs: 30000}
	if !strings.Contains(e.Error(), "1001") {
		t.Error("error string should contain screenshot ID")
	}
}

func TestScreenshotFailedError_ErrorString(t *testing.T) {
	e := &sc.ScreenshotFailedError{ScreenshotID: 1001, Reason: "DNS failure"}
	if !strings.Contains(e.Error(), "DNS failure") {
		t.Error("error string should contain reason")
	}
}

// ── steps / trackers via Extra map ────────────────────────────────────────

func TestScreenshot_Create_StepsViaExtra(t *testing.T) {
	c, m := makeClient(jsonResponse(fixtureShot, 200))
	stepsJSON := `[{"command":"click","element":"#accept"},{"command":"sleep","value":2}]`
	_, _ = c.Screenshot.Create("https://example.com", &sc.CreateParams{
		Extra: map[string]string{"steps": stepsJSON},
	})
	u := lastURL(m)
	got := u.Query().Get("steps")
	if got != stepsJSON {
		t.Errorf("expected steps=%s, got %s", stepsJSON, got)
	}
}

func TestScreenshot_Create_TrackersViaExtra(t *testing.T) {
	c, m := makeClient(jsonResponse(fixtureShot, 200))
	trackersJSON := `[{"id":"ga","name":"GA","value":"UA-12345"}]`
	_, _ = c.Screenshot.Create("https://example.com", &sc.CreateParams{
		Extra: map[string]string{"trackers": trackersJSON},
	})
	u := lastURL(m)
	got := u.Query().Get("trackers")
	if got != trackersJSON {
		t.Errorf("expected trackers=%s, got %s", trackersJSON, got)
	}
}

func TestScreenshot_Create_StepsViaExtra_IsValidJSON(t *testing.T) {
	c, m := makeClient(jsonResponse(fixtureShot, 200))
	steps := []map[string]interface{}{{"command": "click", "element": "button"}}
	stepsBytes, _ := json.Marshal(steps)
	_, _ = c.Screenshot.Create("https://example.com", &sc.CreateParams{
		Extra: map[string]string{"steps": string(stepsBytes)},
	})
	u := lastURL(m)
	got := u.Query().Get("steps")
	var parsed []map[string]interface{}
	if err := json.Unmarshal([]byte(got), &parsed); err != nil {
		t.Fatalf("steps param is not valid JSON: %v", err)
	}
	if len(parsed) != 1 || parsed[0]["command"] != "click" {
		t.Errorf("unexpected parsed steps: %v", parsed)
	}
}

func TestScreenshot_Create_PrimitiveTagViaExtra(t *testing.T) {
	c, m := makeClient(jsonResponse(fixtureShot, 200))
	_, _ = c.Screenshot.Create("https://example.com", &sc.CreateParams{
		Extra: map[string]string{"tag": "homepage"},
	})
	u := lastURL(m)
	if u.Query().Get("tag") != "homepage" {
		t.Error("tag param missing or wrong")
	}
}

// ── Helpers ───────────────────────────────────────────────────────────────────

func cloneMap(m map[string]interface{}) map[string]interface{} {
	out := make(map[string]interface{}, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}
