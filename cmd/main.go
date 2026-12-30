package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"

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

	var url string
	if *text == "" && *mood == "" {
		url = fmt.Sprintf("%s?width=600&height=400&format=png", BaseURL)
	} else if *mood != "" {
		url = fmt.Sprintf("%s/%s/says/%s?width=600&height=400&format=png", BaseURL, *mood, *text)
	} else {
		url = fmt.Sprintf("%s/says/%s?width=600&height=400&format=png", BaseURL, *text)
	}

	resp, err := http.Get(url)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		log.Fatalf("could not find cat with the given mood: %s", *mood)
	}

	if resp.StatusCode != http.StatusOK {
		panic(fmt.Sprintf("HTTP error: %s", resp.Status))
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		panic(err)
	}

	if err := kittyimg.Transcode(os.Stdout, bytes.NewReader(data)); err != nil {
		panic(err)
	}
	os.Stdout.WriteString("\n")

	fmt.Println("save? [y]es/[n]o")
	var save string
	fmt.Scan(&save)

	if save != "y" && save != "yes" {
		return
	}

	home, err := os.UserHomeDir()
	if err != nil {
		panic(err)
	}

	downloads := filepath.Join(home, "Downloads")
	if err := os.MkdirAll(downloads, 0755); err != nil {
		panic(err)
	}

	filename := filepath.Join(downloads, "cat.png")
	if err := os.WriteFile(filename, data, 0644); err != nil {
		panic(err)
	}

	fmt.Println("image saved to:", filename)
}
