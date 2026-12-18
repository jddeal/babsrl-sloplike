package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"stalkerl/internal/game"
)

func main() {
	dir := flag.String("content", "content", "path to game content")
	flag.Parse()
	if err := game.ValidateContent(os.DirFS(*dir)); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Validated %s\n", *dir)
}
