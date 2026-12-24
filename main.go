package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

const (
	appName    = "My App"
	appVersion = "0.1.0"
)

type Notification struct {
	ID        int    `json:"id"`
	Recipient string `json:"to"`
	Subject   string `json:"subject"`
	Body      string `json:"body"`
	Channel   string `json:"channel"`
	IsUrgent  bool   `json:"urgent"`
}

// fields are in lower case,
// i.e. they're private for this package and can't be used outside
type Server struct {
	notifications map[int]Notification
	nextId        int
}

// Formating a message
func (n Notification) Format() string {
	return fmt.Sprintf("to: %s | subject: %s | body: %s | channel: %s,", n.Recipient, n.Subject, n.Body, n.Channel)
}

// Sending a message
func (n Notification) Send() (string, string) {
	message := n.Format()
	status := "queued"

	return message, status
}

// Validating data
func (n Notification) Validate() error {
	if n.Recipient == "" {
		return fmt.Errorf("Recipient is empty")
	}

	return nil
}

func (s *Server) healthHandler(w http.ResponseWriter, r *http.Request) {
	// anonymous structure
	data := struct {
		App     string `json: "app"`
		Version string `json: "version"`
		Status  string `json: "status"`
	}{
		App:     appName,
		Version: appVersion,
		Status:  "available",
	}

	// turning Go data into json-bytes
	js, err := json.Marshal(data)

	// handling error
	if err != nil {
		fmt.Println("Marshal error: ", err)

		return
	}

	// setting headers
	w.Header().Set("Content-type", "application/json")

	// sending response to a client
	w.Write(js)
}

// GET api/notifications/{id} handler-controller
func (s *Server) getNotification(w http.ResponseWriter, r *http.Request) {
	// getting id from pathname
	idStr := r.PathValue("id")

	// parsing id
	id, err := strconv.Atoi(idStr)

	// handling invalid id in pathname
	if err != nil {
		w.Header().Set("Content-type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error": "invalid id"}`))

		return
	}

	n, ok := s.notifications[id]

	// handling absence of item with id in a map
	if !ok {
		w.Header().Set("Content-type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error": "invalid id"}`))

		return
	}

	js, err := json.Marshal(n)

	if err != nil {
		fmt.Println("marshal error", err)

		return
	}

	w.Header().Set("Content-type", "application/json")
	w.Write(js)
}

// GET api/notifications handler-controller
func (s *Server) listNotifications(w http.ResponseWriter, r *http.Request) {
	// slice of all notifications
	var all []Notification

	// adding notifications
	for _, n := range s.notifications {
		all = append(all, n)
	}

	js, err := json.Marshal(all)

	if err != nil {
		fmt.Println("marshal error:", err)

		return
	}

	w.Header().Set("Content-type", "application/json")
	w.Write(js)
}

func (s *Server) createNotification(w http.ResponseWriter, r *http.Request) {
	var n Notification

	// turning json-bytes into Go data type
	err := json.NewDecoder(r.Body).Decode(&n)

	// handling error when parsing request data
	if err != nil {
		w.Header().Set("Content-type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error": "invalid JSON"}`))

		return
	}

	err = n.Validate()

	// handling error of creating a new notification
	if err != nil {
		errResp := struct {
			Error string `json: "error"`
		}{
			Error: err.Error(),
		}

		js, _ := json.Marshal(errResp)

		w.Header().Set("Content-type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		w.Write(js)

		return
	}

	s.nextId++
	n.ID = s.nextId
	s.notifications[n.ID] = n

	js, err := json.Marshal(n)

	if err != nil {
		fmt.Println("marshal error:", err)

		return
	}

	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write(js)
}

func main() {
	// initializing a server struct instance
	// here s is a reference to RAM
	s := &Server{
		notifications: map[int]Notification{},
	}

	// // here s is a full copy of Server struct
	// // it copies it by values,
	// // i.e. not by reference in RAM and won't have updates
	// s := Server{
	// 	notifications: map[int]Notification{},
	// }

	fmt.Printf("starting %s %s on :8080\n", appName, appVersion)

	http.HandleFunc("GET /health", s.healthHandler)

	http.HandleFunc("GET /api/notifications", s.listNotifications)
	http.HandleFunc("GET /api/notifications/{id}", s.getNotification)

	http.HandleFunc("POST /api/notifications", s.createNotification)

	// Starting a server and storing error message to a variable
	http.ListenAndServe(":8080", nil)

	fmt.Println(s.notifications)
}
