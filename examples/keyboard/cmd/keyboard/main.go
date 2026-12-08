package main

import (
	"log"

	"github.com/nsgo-dev/nsgo"
)

func main() {
	if err := nsgo.RunKeyboard(newDemoIME); err != nil {
		log.Fatal(err)
	}
}
