package main

import (
	"fmt"
	"net/http"
	"encoding/json"
	"strconv"
	"sync"
)

type User struct {
	Name string `json:"name"`
}

var localUsers = make(map[int]User)

// To remove race condition
var cacheMutex sync.RWMutex

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", handleRoot)
	mux.HandleFunc("/users", createUser)
	mux.HandleFunc("GET /users/{id}", getUser) // path param is id
	mux.HandleFunc("DELETE /users/{id}", deleteUser)

	fmt.Println("Server running at port 8000")
	http.ListenAndServe(":8000", mux)
}

func handleRoot(
	w http.ResponseWriter,
	r *http.Request,
) {
	fmt.Fprintf(w, "hello world")
}

func getUser(
	w http.ResponseWriter,
	r *http.Request,
) {
	
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(
			w, 
			err.Error(),
			http.StatusBadRequest,
		)
		return
	} 

	cacheMutex.RLock()
	user, okay := localUsers[id]
	cacheMutex.RUnlock()

	if !okay {
		http.Error(
			w,
			"The user does not exists",
			http.StatusNotFound,
		)
		return
	}

	w.Header().Set("Content-Type", "application/json")	
	j, err := json.Marshal(user)
	if err != nil {
		http.Error(
			w,
			err.Error(),
			http.StatusInternalServerError,
		)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write(j)
}

func createUser(
	w http.ResponseWriter,
	r *http.Request,
) {
	var user User 
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		http.Error(
			w,
			err.Error(),
			http.StatusBadRequest,
		)
		
		return
	}

	if user.Name == "" {
		http.Error(
			w,
			"Invalid name",
			http.StatusBadRequest,
		)

		return
	}

	cacheMutex.Lock()
	localUsers[len(localUsers) + 1] = user

	cacheMutex.Unlock()
	w.WriteHeader(http.StatusCreated)
}

func deleteUser(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(
			w,
			err.Error(),
			http.StatusBadRequest,
		)
		return
	}

	if _, ok := localUsers[id]; !ok {
		http.Error(
			w,
			"User not found",
			http.StatusBadRequest,
		)
		return
	}

	cacheMutex.Lock()
	delete(localUsers, id)
	cacheMutex.Unlock()

	w.WriteHeader(http.StatusNoContent)
}
