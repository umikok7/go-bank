package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	db, err := NewPostgresStorage()
	if err != nil {
		log.Fatal(err)
	}
	err = db.Init()
	if err != nil {
		log.Fatal(err)
	}
	s := NewAPIServer(":3001", db)

	if err := s.Run(); err != nil {
		log.Fatal(err)
	}

	signCh := make(chan os.Signal, 1)
	signal.Notify(signCh, syscall.SIGINT, syscall.SIGTERM)
	<-signCh
	log.Println("shutting down server...")
}
