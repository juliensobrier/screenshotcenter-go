package screenshotcenter

import "fmt"

// ApiError is returned when the API responds with a non-2xx status or
// when success=false in the response body.
type ApiError struct {
	Message string
	Status  int
	Code    string
	Fields  map[string][]string
}

func (e *ApiError) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("screenshotcenter: %s (HTTP %d, code=%s)", e.Message, e.Status, e.Code)
	}
	return fmt.Sprintf("screenshotcenter: %s (HTTP %d)", e.Message, e.Status)
}

// TimeoutError is returned by WaitFor when polling exceeds the timeout.
type TimeoutError struct {
	ScreenshotID int64
	TimeoutMs    int64
}

func (e *TimeoutError) Error() string {
	return fmt.Sprintf("screenshotcenter: screenshot %d did not complete within %dms", e.ScreenshotID, e.TimeoutMs)
}

// ScreenshotFailedError is returned by WaitFor when the screenshot status is "error".
type ScreenshotFailedError struct {
	ScreenshotID int64
	Reason       string
}

func (e *ScreenshotFailedError) Error() string {
	return fmt.Sprintf("screenshotcenter: screenshot %d failed: %s", e.ScreenshotID, e.Reason)
}
