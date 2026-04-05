package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type User struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

var users = []User{
	{Name: "Alice", Age: 30},
	{Name: "Bob", Age: 25},
}

// GET /hello
func helloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello world/ guys")
}

// GET /users
func usersHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-type", "application-json")
	json.NewEncoder(w).Encode(users)
}

// POST /users
func createUserHandler(w http.ResponseWriter, r *http.Request) {
	var newUser User
	err := json.NewDecoder(r.Body).Decode(&newUser)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
	}

	users = append(users, newUser)
	w.Header().Set("Content-type", "application-json")
	json.NewEncoder(w).Encode(newUser)
}

// DELETE /users
func deleteUserHandler(w http.ResponseWriter, r *http.Request) {
	var userToDelete User
	err := json.NewDecoder(r.Body).Decode(&userToDelete)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	for i, user := range users {
		if user.Name == userToDelete.Name && user.Age == userToDelete.Age {
			users = append(users[:i], users[i+1:]...)
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}

	http.Error(w, "user not found", http.StatusNotFound)
}

func main() {
	http.HandleFunc("/hello", helloHandler)

	http.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			usersHandler(w, r)
		case http.MethodPost:
			createUserHandler(w, r)
		case http.MethodDelete:
			deleteUserHandler(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	fmt.Println("Server started at http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
