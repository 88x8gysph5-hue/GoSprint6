package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	myLog := log.New(os.Stdout, "log", log.LstdFlags)

	serv := server.NewServer(myLog)
	if err := serv.Server.ListenAndServe(); err != nil {
		myLog.Fatal(err)
	}
}
