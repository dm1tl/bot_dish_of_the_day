package main

import (
	"log"

	"bot_for_messenger/internal/app"
)

func main() {
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
