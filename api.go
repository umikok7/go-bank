package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/golang-jwt/jwt/v4"
	"github.com/gorilla/mux"
)

// eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJFeHBpcmVzQXQiOjE1MDAwLCJhY2NvdW50TnVtYmVyIjoyNDQ1NTd9.F8A4SUMXLC-ebpA4Djo2jB3qfnzYKWHXCd0so5wxQUw

type APIServer struct {
	listenAddr string
	storage    Storage
}

type ApiError struct {
	Error string `json:"error"`
}

func NewAPIServer(listenAddr string, storage Storage) *APIServer {
	return &APIServer{
		listenAddr: listenAddr,
		storage:    storage,
	}
}

func WriteJSON(w http.ResponseWriter, status int, data any) error {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(data)
}

func makeHTTPHandlerFunc(f func(w http.ResponseWriter, r *http.Request) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := f(w, r); err != nil {
			WriteJSON(w, http.StatusBadRequest, ApiError{Error: err.Error()})
		}
	}
}

func (s *APIServer) Run() error {
	router := mux.NewRouter()
	router.HandleFunc("/login", makeHTTPHandlerFunc(s.handleLogin))
	router.HandleFunc("/account", makeHTTPHandlerFunc(s.handleAccount))
	router.HandleFunc("/account/{id}", withJWTAuth(makeHTTPHandlerFunc(s.handleAccountByID), s.storage))
	router.HandleFunc("/transfer", makeHTTPHandlerFunc(s.handleTransfer))

	log.Println("http server run on", s.listenAddr)

	return http.ListenAndServe(s.listenAddr, router)
}

func (s *APIServer) handleLogin(w http.ResponseWriter, r *http.Request) error {
	if r.Method != http.MethodPost {
		return fmt.Errorf("method not allowed: %s", r.Method)
	}
	req := LoginRequest{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return err
	}
	acc, err := s.storage.GetAccountByNumber(req.Number)
	if err != nil {
		return err
	}
	if !acc.ValidatePassword(req.Password) {
		return fmt.Errorf("not authorized")
	}
	//fmt.Printf("account: %+v\n", acc)
	token, err := createJWT(acc)
	if err != nil {
		return err
	}
	resp := LoginResponse{
		Number: req.Number,
		Token:  token,
	}

	return WriteJSON(w, http.StatusOK, resp)
}

func (s *APIServer) handleAccount(w http.ResponseWriter, r *http.Request) error {
	if r.Method == http.MethodGet {
		return s.handleGetAccount(w, r)
	}
	if r.Method == http.MethodPost {
		return s.handleCreateAccount(w, r)
	}
	return fmt.Errorf("method not allowed: %s", r.Method)
}

func (s *APIServer) handleAccountByID(w http.ResponseWriter, r *http.Request) error {
	if r.Method == http.MethodGet {
		i, err := s.GetID(r)
		account, err := s.storage.GetAccountByID(i)
		if err != nil {
			return fmt.Errorf("account not found")
		}
		return WriteJSON(w, http.StatusOK, &account)
	}
	if r.Method == http.MethodDelete {
		return s.handleDeleteAccount(w, r)
	}
	return fmt.Errorf("method not allowed: %s", r.Method)
}

func (s *APIServer) handleGetAccount(w http.ResponseWriter, r *http.Request) error {
	accounts, err := s.storage.GetAccounts()
	if err != nil {
		return err
	}
	return WriteJSON(w, http.StatusOK, accounts)
}

func (s *APIServer) handleCreateAccount(w http.ResponseWriter, r *http.Request) error {
	createAccountReq := CreateAccountReq{}
	if err := json.NewDecoder(r.Body).Decode(&createAccountReq); err != nil {
		return err
	}
	account, err := NewAccount(createAccountReq.FirstName, createAccountReq.LastName, createAccountReq.Password)
	if err != nil {
		return err
	}
	if err := s.storage.CreateAccount(account); err != nil {
		return err
	}

	//tokenString, err := createJWT(account)
	//if err != nil {
	//	return err
	//}
	//fmt.Println("tokenString:", tokenString)

	return WriteJSON(w, http.StatusOK, account)
}

func (s *APIServer) handleDeleteAccount(w http.ResponseWriter, r *http.Request) error {
	id, err := s.GetID(r)
	if err != nil {
		return err
	}
	err = s.storage.DeleteAccount(id)
	if err != nil {
		return err
	}
	return WriteJSON(w, http.StatusOK, map[string]int{
		"delete id:": id,
	})
}

func (s *APIServer) handleTransfer(w http.ResponseWriter, r *http.Request) error {
	transferReq := TransferRequest{}
	if err := json.NewDecoder(r.Body).Decode(&transferReq); err != nil {
		return err
	}
	defer r.Body.Close()
	fmt.Printf("transferReq: %+v\n", transferReq)
	return nil
}

func permissionDeniedError(w http.ResponseWriter) error {
	return WriteJSON(w, http.StatusForbidden, ApiError{Error: "permission denied"})
}

func withJWTAuth(fn http.HandlerFunc, storage Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("withJWTAuth Called")
		tokenString := r.Header.Get("x-jwt-token")
		token, err := validateJWT(tokenString)
		if err != nil {
			_ = permissionDeniedError(w)
			return
		}
		if !token.Valid {
			_ = permissionDeniedError(w)
			return
		}
		id := mux.Vars(r)["id"]
		i, _ := strconv.Atoi(id)
		account, err := storage.GetAccountByID(i)
		if err != nil {
			_ = permissionDeniedError(w)
			return
		}
		claims := token.Claims.(jwt.MapClaims)
		// float64?????!!!!
		//panic(reflect.TypeOf(claims["accountNumber"]))
		if account.Number != int64(claims["accountNumber"].(float64)) {
			_ = permissionDeniedError(w)
			return
		}

		fn(w, r)
	}
}

func validateJWT(tokenString string) (*jwt.Token, error) {
	secret := os.Getenv("JWT_SECRET")
	return jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(secret), nil
	})
}

func createJWT(account *Account) (string, error) {
	claims := jwt.MapClaims{
		"ExpiresAt":     15000,
		"accountNumber": account.Number,
	}
	secret := os.Getenv("JWT_SECRET")
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

func (s *APIServer) GetID(r *http.Request) (int, error) {
	id := mux.Vars(r)["id"]
	fmt.Println(id)
	i, err := strconv.Atoi(id)
	if err != nil {
		return i, err
	}
	return i, nil
}
