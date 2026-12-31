package cataas

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const baseURL = "https://cataas.com/cat"

var ErrNotFound = errors.New("cat not found")

var httpClient = &http.Client{Timeout: 30 * time.Second}

// Fetch returns the PNG bytes for the given text, mood, width and height.
func Fetch(text, mood string, width, height int) ([]byte, error) {
	resp, err := httpClient.Get(buildURL(text, mood, width, height))
	if err != nil {
		return nil, fmt.Errorf("fetch cat: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, ErrNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch cat: unexpected status %s", resp.Status)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read cat image: %w", err)
	}
	return data, nil
}

func buildURL(text, mood string, width, height int) string {
	u := baseURL
	switch {
	case mood != "":
		u += "/" + url.PathEscape(mood) + "/says/" + url.PathEscape(text)
	case text != "":
		u += "/says/" + url.PathEscape(text)
	}
	return u + "?width=" + strconv.Itoa(width) + "&height=" + strconv.Itoa(height) + "&format=png"

}
