package main

import (
	"log"

	"github.com/sronnaim/koda-b10-backend/mt2"
)

func main() {
	// mt1Router := mt1.NewRouter()
	mt2Router, mt2Db, err := mt2.NewRouter()

	if err != nil {
		log.Println(err.Error())
		return
	}

	defer mt2Db.Close()

	mt2Router.Run()
}
