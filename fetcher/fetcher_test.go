package fetcher

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestValidateURL(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		wantErr bool
	}{
		{"valid https", "https://www.aliexpress.com/item/123.html", false},
		{"valid http", "http://example.com", false},
		{"empty string", "", true},
		{"no scheme", "www.example.com", true},
		{"ftp scheme", "ftp://example.com", true},
		{"no host", "https://", true},
		{"just path", "/foo/bar", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateURL(tt.url)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateURL(%q) error = %v, wantErr %v", tt.url, err, tt.wantErr)
			}
		})
	}
}

func TestFetch(t *testing.T) {
	t.Run("successful fetch", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("User-Agent") == "" {
				t.Error("expected User-Agent header to be set")
			}
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("<html>EPYC 7551</html>"))
		}))
		defer server.Close()

		body, err := Fetch(server.URL)
		if err != nil {
			t.Fatalf("Fetch() unexpected error: %v", err)
		}
		if body != "<html>EPYC 7551</html>" {
			t.Errorf("Fetch() got %q, want %q", body, "<html>EPYC 7551</html>")
		}
	})

	t.Run("non-200 status", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotFound)
		}))
		defer server.Close()

		_, err := Fetch(server.URL)
		if err == nil {
			t.Fatal("Fetch() expected error for 404 status")
		}
	})

	t.Run("invalid URL", func(t *testing.T) {
		_, err := Fetch("")
		if err == nil {
			t.Fatal("Fetch() expected error for empty URL")
		}
	})
}
