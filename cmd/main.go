package main

import (
	"log"

	_ "github.com/joho/godotenv/autoload"
	app "github.com/sronnaim/koda-b10-backend/internal"
)

func main() {
	app, err := app.NewApp()

	if err != nil {
		log.Fatal(err.Error())
	}

	app.Run()
}
