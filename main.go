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

// map of notifications
var (
	notifications = map[int]Notification{}
	nextId        int
)

type Notification struct {
	ID        int    `json:"id"`
	Recipient string `json:"to"`
	Subject   string `json:"subject"`
	Body      string `json:"body"`
	Channel   string `json:"channel"`
	IsUrgent  bool   `json:"urgent"`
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

func healthHandler(w http.ResponseWriter, r *http.Request) {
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
func getNotification(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")

	id, err := strconv.Atoi(idStr)

	if err != nil {
		w.Header().Set("Content-type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error": "invalid id"}`))

		return
	}

	n, ok := notifications[id]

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
func listNotifications(w http.ResponseWriter, r *http.Request) {
	var all []Notification

	for _, n := range notifications {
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

func createNotification(w http.ResponseWriter, r *http.Request) {
	var n Notification

	err := json.NewDecoder(r.Body).Decode(&n)

	if err != nil {
		w.Header().Set("Content-type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error": "invalid JSON"}`))

		return
	}

	err = n.Validate()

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

	nextId++
	n.ID = nextId
	notifications[n.ID] = n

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
	fmt.Printf("starting %s %s on :8080\n", appName, appVersion)

	http.HandleFunc("GET /health", healthHandler)

	http.HandleFunc("GET /api/notifications", listNotifications)
	http.HandleFunc("GET /api/notifications/{id}", getNotification)

	http.HandleFunc("POST /api/notifications", createNotification)

	// Starting a server and storing error message to a variable
	http.ListenAndServe(":8080", nil)

	fmt.Println(notifications)
}
