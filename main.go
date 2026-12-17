package main

import (
	"github.com/sronnaim/koda-b10-backend/mt1"
)

func main() {
	mt1Router := mt1.NewRouter()
	mt1Router.Run()
}
