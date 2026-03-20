package fetcher

import (
	"testing"
	"time"
)

func TestFetchWithBrowserInvalidURL(t *testing.T) {
	_, err := FetchWithBrowser("", 5*time.Second)
	if err == nil {
		t.Fatal("FetchWithBrowser() expected error for empty URL")
	}
}

func TestFetchWithBrowserBadScheme(t *testing.T) {
	_, err := FetchWithBrowser("ftp://example.com", 5*time.Second)
	if err == nil {
		t.Fatal("FetchWithBrowser() expected error for ftp scheme")
	}
}

func TestFetchWithBrowserDefaultTimeout(t *testing.T) {
	// Just test that passing 0 timeout doesn't panic (uses default)
	// We don't actually fetch since Chrome may not always be available in CI
	_, err := FetchWithBrowser("not-a-url", 0)
	if err == nil {
		t.Fatal("FetchWithBrowser() expected error for invalid URL")
	}
}
