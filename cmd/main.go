package main

import (
	"bufio"
	"bytes"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"

	_ "image/png"

	"github.com/dolmen-go/kittyimg"
	"github.com/wkktoria/kiciaki/internal/cataas"
)

func main() {
	text := flag.String("text", "", "text on image")
	mood := flag.String("mood", "", "mood of the cat")
	width := flag.Int("width", 600, "width of the image")
	height := flag.Int("height", 400, "height of the image")
	flag.Parse()

	data, err := cataas.Fetch(*text, *mood, *width, *height)
	if errors.Is(err, cataas.ErrNotFound) {
		log.Fatalf("could not find cat with the given mood: %s", *mood)
	}
	if err != nil {
		panic(err)
	}

	if err := kittyimg.Transcode(os.Stdout, bytes.NewReader(data)); err != nil {
		panic(err)
	}
	os.Stdout.WriteString("\n")

	input := bufio.NewScanner(os.Stdin)

	fmt.Println("save? [y]es/[n]o")
	input.Scan()
	save := input.Text()

	if save != "y" && save != "yes" {
		return
	}

	fmt.Println("image name? (the default is 'cat')")
	input.Scan()
	imageName := input.Text()

	if imageName == "" {
		imageName = "cat"
	}

	filename, err := saveImage(data, imageName)
	if err != nil {
		panic(err)
	}

	fmt.Println("image saved to:", filename)
}
