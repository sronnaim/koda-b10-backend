package main

import (
	"log"

	"github.com/sronnaim/koda-b10-backend/internal/mt2"
)

func main() {
	// mt1Router := mt1.NewRouter()
	mt2, err := mt2.NewApp()

	if err != nil {
		log.Println(err.Error())
		return
	}

	defer mt2.Close()

	mt2.Run()
}
