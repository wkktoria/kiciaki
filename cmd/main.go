package main

import (
	"fmt"
	"net/http"
	"os"

	_ "image/png"

	"github.com/dolmen-go/kittyimg"
)

func main() {
	url := "https://cataas.com/cat?width=600&height=400&format=png"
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
