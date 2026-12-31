package cataas

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func withTransport(t *testing.T, fn roundTripFunc) {
	t.Helper()
	old := httpClient
	httpClient = &http.Client{Transport: fn}
	t.Cleanup(func() { httpClient = old })
}

func TestFetchSuccess(t *testing.T) {
	var gotURL, gotMethod string
	withTransport(t, func(r *http.Request) (*http.Response, error) {
		gotURL, gotMethod = r.URL.String(), r.Method
		return &http.Response{
			StatusCode: http.StatusOK,
			Status:     "200 OK",
			Body:       io.NopCloser(strings.NewReader("pngbytes")),
		}, nil
	})

	got, err := Fetch("hi", "happy", 800, 600)
	if err != nil {
		t.Fatalf("Fetch error: %v", err)
	}
	if string(got) != "pngbytes" {
		t.Errorf("body = %q, want %q", got, "pngbytes")
	}
	if gotMethod != http.MethodGet {
		t.Errorf("method = %q, want GET", gotMethod)
	}
	if want := "https://cataas.com/cat/happy/says/hi?width=800&height=600&format=png"; gotURL != want {
		t.Errorf("url = %q, want %q", gotURL, want)
	}
}

func TestFetchErrorResponses(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		status     string
		wantErr    error
		wantSubstr string
	}{
		{
			name:       "not found",
			statusCode: http.StatusNotFound,
			status:     "404 Not Found",
			wantErr:    ErrNotFound,
		},
		{
			name:       "unexpected status",
			statusCode: http.StatusInternalServerError,
			status:     "500 Internal Server Error",
			wantSubstr: "500 Internal Server Error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			withTransport(t, func(r *http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: tt.statusCode,
					Status:     tt.status,
					Body:       io.NopCloser(strings.NewReader("")),
				}, nil
			})

			_, err := Fetch("", "", 600, 400)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("err = %v, want %v", err, tt.wantErr)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantSubstr) {
				t.Fatalf("err = %v, want containing %q", err, tt.wantSubstr)
			}
		})
	}
}

func TestFetchTransportError(t *testing.T) {
	boom := errors.New("boom")
	withTransport(t, func(r *http.Request) (*http.Response, error) {
		return nil, boom
	})

	if _, err := Fetch("", "", 600, 400); !errors.Is(err, boom) {
		t.Fatalf("err = %v, want wrapped boom", err)
	}
}

type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, errors.New("read failed") }
func (errReader) Close() error             { return nil }

func TestFetchBodyReadError(t *testing.T) {
	withTransport(t, func(r *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Status:     "200 OK",
			Body:       errReader{},
		}, nil
	})

	_, err := Fetch("", "", 600, 400)
	if err == nil || !strings.Contains(err.Error(), "read failed") {
		t.Fatalf("err = %v, want read failure", err)
	}
}

func TestBuildURL(t *testing.T) {
	tests := []struct {
		name   string
		text   string
		mood   string
		width  int
		height int
		want   string
	}{
		{
			name:   "no text or mood",
			width:  600,
			height: 400,
			want:   "https://cataas.com/cat?width=600&height=400&format=png",
		},
		{
			name:   "text only",
			text:   "hello",
			width:  600,
			height: 400,
			want:   "https://cataas.com/cat/says/hello?width=600&height=400&format=png",
		},
		{
			name:   "mood only",
			mood:   "happy",
			width:  600,
			height: 400,
			want:   "https://cataas.com/cat/happy/says/?width=600&height=400&format=png",
		},
		{
			name:   "text and mood escaped",
			text:   "nice day",
			mood:   "happy",
			width:  600,
			height: 400,
			want:   "https://cataas.com/cat/happy/says/nice%20day?width=600&height=400&format=png",
		},
		{
			name:   "custom dimensions",
			width:  1920,
			height: 1080,
			want:   "https://cataas.com/cat?width=1920&height=1080&format=png",
		},
		{
			name: "zero dimensions",
			want: "https://cataas.com/cat?width=0&height=0&format=png",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := buildURL(tt.text, tt.mood, tt.width, tt.height); got != tt.want {
				t.Errorf("buildURL(%q, %q, %d, %d) = %q, want %q", tt.text, tt.mood, tt.width, tt.height, got, tt.want)
			}
		})
	}
}
