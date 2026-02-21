package screenshotcenter_test

import (
	"os"
	"testing"

	sc "github.com/juliensobrier/screenshotcenter-go"
)

// Integration tests run only when SCREENSHOTCENTER_API_KEY is set.
//
// Run unit tests only (default):
//
//	go test ./...
//
// Run against a local instance:
//
//	SCREENSHOTCENTER_API_KEY=your_key \
//	SCREENSHOTCENTER_BASE_URL=http://localhost:3000/api/v1 \
//	go test -run TestIntegration -timeout 300s ./...

func liveClient(t *testing.T) *sc.Client {
	t.Helper()
	apiKey := os.Getenv("SCREENSHOTCENTER_API_KEY")
	if apiKey == "" {
		t.Skip("SCREENSHOTCENTER_API_KEY not set")
	}
	baseURL := os.Getenv("SCREENSHOTCENTER_BASE_URL")
	if baseURL == "" {
		return sc.New(apiKey)
	}
	return sc.NewWithOptions(apiKey, baseURL, nil)
}

func createAndWait(t *testing.T, c *sc.Client, targetURL string, params *sc.CreateParams) *sc.Screenshot {
	t.Helper()
	shot, err := c.Screenshot.Create(targetURL, params)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	result, err := c.WaitFor(shot.ID, &sc.WaitForOptions{Interval: 3000, Timeout: 110000})
	if err != nil {
		t.Fatalf("waitFor: %v", err)
	}
	t.Cleanup(func() {
		_ = c.Screenshot.Delete(shot.ID, "all")
	})
	return result
}

func TestIntegrationAccount_Info(t *testing.T) {
	c := liveClient(t)
	acc, err := c.Account.Info()
	if err != nil {
		t.Fatal(err)
	}
	if acc.Balance < 0 {
		t.Errorf("unexpected balance %f", acc.Balance)
	}
}

func TestIntegrationScreenshot_CreateAndWait(t *testing.T) {
	c := liveClient(t)
	result := createAndWait(t, c, "https://example.com", nil)
	if result.Status != "finished" {
		t.Errorf("expected finished, got %s", result.Status)
	}
	if result.URL == "" {
		t.Error("expected non-empty URL")
	}
}

func TestIntegrationScreenshot_Info(t *testing.T) {
	c := liveClient(t)
	shot, err := c.Screenshot.Create("https://example.com", nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Screenshot.Delete(shot.ID, "all") })
	info, err := c.Screenshot.Info(shot.ID)
	if err != nil {
		t.Fatal(err)
	}
	if info.ID != shot.ID {
		t.Errorf("expected ID %d, got %d", shot.ID, info.ID)
	}
}

func TestIntegrationScreenshot_List(t *testing.T) {
	c := liveClient(t)
	limit := 5
	list, err := c.Screenshot.List(&sc.ListParams{Limit: &limit})
	if err != nil {
		t.Fatal(err)
	}
	if list == nil {
		t.Error("expected non-nil list")
	}
}

func TestIntegrationScreenshot_Search(t *testing.T) {
	c := liveClient(t)
	limit := 5
	list, err := c.Screenshot.Search(sc.SearchParams{URL: "example.com", Limit: &limit})
	if err != nil {
		t.Fatal(err)
	}
	if list == nil {
		t.Error("expected non-nil list")
	}
}

func TestIntegrationScreenshot_SaveImage(t *testing.T) {
	c := liveClient(t)
	result := createAndWait(t, c, "https://example.com", nil)
	tmp := t.TempDir() + "/shot.png"
	if err := c.Screenshot.SaveImage(result.ID, tmp, nil); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(tmp)
	if err != nil {
		t.Fatal(err)
	}
	if info.Size() == 0 {
		t.Error("expected non-empty file")
	}
}

func TestIntegrationInvalidAPIKey(t *testing.T) {
	baseURL := os.Getenv("SCREENSHOTCENTER_BASE_URL")
	if os.Getenv("SCREENSHOTCENTER_API_KEY") == "" {
		t.Skip("SCREENSHOTCENTER_API_KEY not set")
	}
	var c *sc.Client
	if baseURL != "" {
		c = sc.NewWithOptions("invalid-key", baseURL, nil)
	} else {
		c = sc.New("invalid-key")
	}
	_, err := c.Account.Info()
	if _, ok := err.(*sc.ApiError); !ok {
		t.Fatalf("expected ApiError for invalid key, got %T: %v", err, err)
	}
}

func TestIntegrationBatch_CreateAndWait(t *testing.T) {
	// Requires batch worker service to be running
	c := liveClient(t)
	urls := []string{"https://example.com", "https://example.org"}
	batch, err := c.Batch.Create(urls, "us", nil)
	if err != nil {
		t.Fatal(err)
	}
	result, err := c.Batch.WaitFor(batch.ID, &sc.WaitForOptions{Interval: 3000, Timeout: 110000})
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != "finished" && result.Status != "error" {
		t.Errorf("unexpected status: %s", result.Status)
	}
}
