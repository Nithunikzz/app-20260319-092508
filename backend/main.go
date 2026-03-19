// Simple HTTP Server with 1 endpoint
package main

import (
  "encoding/json"
  "fmt"
  "net/http"
)

type SignupData struct {
  Name    string `json:"name"`
  Email   string `json:"email"`
  Password string `json:"password"`
}

func signupHandler(w http.ResponseWriter, r *http.Request) {
  var data SignupData
  err := json.NewDecoder(r.Body).Decode(&data)
  if err!= nil {
    http.Error(w, err.Error(), http.StatusBadRequest)
    return
  }
  fmt.Printf("Received Signup Data: %+v\n", data)
  w.WriteHeader(http.StatusCreated)
}

func main() {
  http.HandleFunc("/signup", signupHandler)
  fmt.Println("Server listening on port 8080...")
  http.ListenAndServe(":8080", nil)
}