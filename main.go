package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	s := NewAPIServer(":3000")

	if err := s.Run(); err != nil {
		log.Fatal(err)
	}
	signCh := make(chan os.Signal, 1)
	signal.Notify(signCh, syscall.SIGINT, syscall.SIGTERM)
	<-signCh
	log.Println("shutting down server...")
}
