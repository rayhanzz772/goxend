package main

import (
	"log"
	"os"

	"gobridge/internal/app"
	"gobridge/internal/platform/windows"
)

func main() {
	if err := app.Run(); err != nil {
		log.Print(err)
		windows.ShowFatalError(err)
		os.Exit(1)
	}
}
