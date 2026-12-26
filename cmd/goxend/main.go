package main

import (
	"log"
	"os"

	"goxend/internal/app"
	"goxend/internal/platform/windows"
)

func main() {
	if err := app.Run(); err != nil {
		log.Print(err)
		windows.ShowFatalError(err)
		os.Exit(1)
	}
}
