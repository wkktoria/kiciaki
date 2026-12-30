package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"

	_ "image/png"

	"github.com/dolmen-go/kittyimg"
)

const (
	BaseURL = "https://cataas.com/cat"
)

func main() {
	text := flag.String("text", "", "text on image")
	mood := flag.String("mood", "", "mood of the cat")
	flag.Parse()

	url := fmt.Sprintf("%s/%s/says/%s?width=600&height=400&format=png", BaseURL, *mood, *text)
	resp, err := http.Get(url)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		panic(fmt.Sprintf("HTTP error: %s", resp.Status))
	}

	if err := kittyimg.Transcode(os.Stdout, resp.Body); err != nil {
		panic(err)
	}
	os.Stdout.WriteString("\n")
}
