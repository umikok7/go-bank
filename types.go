package main

import (
	"math/rand"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type LoginResponse struct {
	Number int64  `json:"number"`
	Token  string `json:"token"`
}
type LoginRequest struct {
	Number   int64  `json:"number"`
	Password string `json:"password"`
}

type TransferRequest struct {
	ToAccount int `json:"to_account"`
	Account   int `json:"account"`
}

type CreateAccountReq struct {
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Password  string `json:"password"`
}

type Account struct {
	Id                int       `json:"id"`
	FirstName         string    `json:"firstName"`
	LastName          string    `json:"LastName"`
	Number            int64     `json:"number"`
	EncryptedPassword string    `json:"encrypted_password"`
	Balance           int64     `json:"balance"`
	CreateAt          time.Time `json:"CreateAt"`
}

func NewAccount(firstName, lastName, password string) (*Account, error) {
	fromPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	return &Account{
		FirstName:         firstName,
		LastName:          lastName,
		Number:            int64(rand.Intn(1000000)),
		EncryptedPassword: string(fromPassword),
		CreateAt:          time.Now().UTC(),
	}, nil
}

func (a *Account) ValidatePassword(password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(a.EncryptedPassword), []byte(password)) == nil
}
