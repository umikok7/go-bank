package main

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq"
)

type Storage interface {
	CreateAccount(*Account) error
	DeleteAccount(int) error
	UpdateAccount(*Account) error
	GetAccounts() ([]*Account, error)
	GetAccountByID(int) (*Account, error)
	GetAccountByNumber(int64) (*Account, error)
}

type PostgresStorage struct {
	db *sql.DB
}

func NewPostgresStorage() (*PostgresStorage, error) {
	conStr := "user=gobank password=gobank dbname=gobank sslmode=disable"
	db, err := sql.Open("postgres", conStr)
	if err != nil {
		return nil, err
	}
	if err = db.Ping(); err != nil {
		return nil, err
	}
	return &PostgresStorage{db: db}, nil
}

func (s *PostgresStorage) Init() error {
	return s.CreateAccountTable()
}

func (s *PostgresStorage) CreateAccountTable() error {
	query := `
		CREATE TABLE IF NOT EXISTS accounts (
			id serial PRIMARY KEY,
			first_name VARCHAR(50) NOT NULL,
			last_name VARCHAR(50) NOT NULL,
			number serial,
		    encrypted_password VARCHAR(255) NOT NULL,
			balance serial,
			created_at TIMESTAMP 
		)
	`
	_, err := s.db.Exec(query)
	return err
}

func (s *PostgresStorage) GetAccountByNumber(number int64) (*Account, error) {
	rows, err := s.db.Query("select * from accounts WHERE number = $1", number)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		return s.ScanIntoAccount(rows)
	}
	return nil, fmt.Errorf("account not found, number: %s", number)
}

func (s *PostgresStorage) CreateAccount(account *Account) error {
	row := s.db.QueryRow(`
		insert into accounts 
		(first_name, last_name, number, encrypted_password ,balance, created_at)
		values ($1, $2, $3, $4, $5, $6)
		returning id;`,
		account.FirstName, account.LastName, account.Number, account.EncryptedPassword, account.Balance, time.Now().UTC())
	err := row.Scan(&account.Id)
	return err
}

func (s *PostgresStorage) DeleteAccount(id int) error {
	_, err := s.db.Query("delete from accounts where id = $1", id)
	if err != nil {
		return err
	}
	return nil
}

func (s *PostgresStorage) UpdateAccount(account *Account) error {
	return nil
}

func (s *PostgresStorage) GetAccounts() ([]*Account, error) {
	rows, err := s.db.Query("select * from accounts")
	if err != nil {
		return nil, err
	}
	var accounts []*Account
	for rows.Next() {
		account, err := s.ScanIntoAccount(rows)
		if err != nil {
			return nil, err
		}
		accounts = append(accounts, account)
	}
	return accounts, nil
}

func (s *PostgresStorage) ScanIntoAccount(rows *sql.Rows) (*Account, error) {
	account := new(Account)
	err := rows.Scan(
		&account.Id,
		&account.FirstName,
		&account.LastName,
		&account.Number,
		&account.Balance,
		&account.CreateAt,
		&account.EncryptedPassword)
	if err != nil {
		return nil, err
	}
	return account, nil
}

func (s *PostgresStorage) GetAccountByID(id int) (*Account, error) {
	rows, err := s.db.Query("select * from accounts where id = $1;", id)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		return s.ScanIntoAccount(rows)
	}
	return nil, fmt.Errorf("account not found")
}
