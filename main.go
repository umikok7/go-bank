package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func seedAccount(s Storage, fname, lname, pw string) *Account {
	account, err := NewAccount(fname, lname, pw)
	if err != nil {
		return nil
	}
	err = s.CreateAccount(account)
	if err != nil {
		return nil
	}
	fmt.Printf("Account Number =>: %v\n", account.Number)
	return account
}

func seedAccounts(s Storage) {
	seedAccount(s, "umikokkkk", "88888", "123321")
}

func main() {
	seed := flag.Bool("seed", false, "seed the db")
	flag.Parse()

	db, err := NewPostgresStorage()
	if err != nil {
		log.Fatal(err)
	}
	err = db.Init()
	if err != nil {
		log.Fatal(err)
	}
	if *seed {
		fmt.Println("seeding the db")
		seedAccounts(db)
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
