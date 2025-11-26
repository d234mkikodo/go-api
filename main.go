package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// User structure
type User struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// Standard response structure
type Response struct {
	Success    bool        `json:"success"`
	Message    string      `json:"message"`
	Data       interface{} `json:"data,omitempty"`
	Error      string      `json:"error,omitempty"`
	Pagination *Pagination `json:"pagination,omitempty"`
}

type Pagination struct {
	Page      int `json:"page"`
	Limit     int `json:"limit"`
	Total     int `json:"total"`
	TotalPage int `json:"total_page"`
}

type SearchFilter struct {
	Name  string `json:"name,omitempty"`
	Page  int    `json:"page,omitempty"`
	Limit int    `json:"limit,omitempty"`
}

var (
	users  = []User{
		{ID: 1, Name: "John Doe", Email: "john@example.com", CreatedAt: time.Now()},
		{ID: 2, Name: "Alice Smith", Email: "alice@example.com", CreatedAt: time.Now()},
		{ID: 3, Name: "Bob Johnson", Email: "bob@example.com", CreatedAt: time.Now()},
		{ID: 4, Name: "Johnny Walker", Email: "johnny@example.com", CreatedAt: time.Now()},
	}
	nextID = 5
	mutex  = &sync.Mutex{}
)

// Logger middleware
func loggerMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
	}
}

// Send standardized JSON response
func sendResponse(w http.ResponseWriter, statusCode int, success bool, message string, data interface{}, pagination *Pagination, err string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	
	response := Response{
		Success:    success,
		Message:    message,
		Data:       data,
		Error:      err,
		Pagination: pagination,
	}
	json.NewEncoder(w).Encode(response)
}

// Validate user input
func validateUser(name, email string) (bool, string) {
	if len(name) < 2 || len(name) > 50 {
		return false, "Name must be between 2 and 50 characters"
	}
	if email != "" && !strings.Contains(email, "@") {
		return false, "Email must be valid"
	}
	return true, ""
}

// Search and filter users
func searchUsers(users []User, filter SearchFilter) ([]User, Pagination) {
	var result []User
	
	// Filter by name
	for _, user := range users {
		if filter.Name == "" || strings.Contains(strings.ToLower(user.Name), strings.ToLower(filter.Name)) {
			result = append(result, user)
		}
	}
	
	// Pagination
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.Limit <= 0 {
		filter.Limit = 10
	}
	
	total := len(result)
	totalPage := (total + filter.Limit - 1) / filter.Limit
	
	start := (filter.Page - 1) * filter.Limit
	end := start + filter.Limit
	if end > total {
		end = total
	}
	
	if start >= total {
		return []User{}, Pagination{
			Page:      filter.Page,
			Limit:     filter.Limit,
			Total:     total,
			TotalPage: totalPage,
		}
	}
	
	pagination := Pagination{
		Page:      filter.Page,
		Limit:     filter.Limit,
		Total:     total,
		TotalPage: totalPage,
	}
	
	return result[start:end], pagination
}

func getUsers(w http.ResponseWriter, r *http.Request) {
	// Get query parameters
	name := r.URL.Query().Get("name")
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	
	filter := SearchFilter{
		Name:  name,
		Page:  page,
		Limit: limit,
	}
	
	filteredUsers, pagination := searchUsers(users, filter)
	
	sendResponse(w, http.StatusOK, true, "Users retrieved successfully", filteredUsers, &pagination, "")
}

func getUserByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Path[len("/users/"):]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		sendResponse(w, http.StatusBadRequest, false, "Invalid user ID", nil, nil, "ID must be a number")
		return
	}

	for _, user := range users {
		if user.ID == id {
			sendResponse(w, http.StatusOK, true, "User retrieved successfully", user, nil, "")
			return
		}
	}

	sendResponse(w, http.StatusNotFound, false, "User not found", nil, nil, "User with specified ID does not exist")
}

func createUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		sendResponse(w, http.StatusMethodNotAllowed, false, "Method not allowed", nil, nil, "Only POST method is allowed")
		return
	}

	var newUser User
	err := json.NewDecoder(r.Body).Decode(&newUser)
	if err != nil {
		sendResponse(w, http.StatusBadRequest, false, "Invalid request body", nil, nil, "Request body must be valid JSON")
		return
	}

	// Validation
	if valid, errMsg := validateUser(newUser.Name, newUser.Email); !valid {
		sendResponse(w, http.StatusBadRequest, false, "Invalid user data", nil, nil, errMsg)
		return
	}

	mutex.Lock()
	newUser.ID = nextID
	newUser.CreatedAt = time.Now()
	nextID++
	users = append(users, newUser)
	mutex.Unlock()

	sendResponse(w, http.StatusCreated, true, "User created successfully", newUser, nil, "")
}

func updateUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		sendResponse(w, http.StatusMethodNotAllowed, false, "Method not allowed", nil, nil, "Only PUT method is allowed")
		return
	}

	idStr := r.URL.Path[len("/users/"):]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		sendResponse(w, http.StatusBadRequest, false, "Invalid user ID", nil, nil, "ID must be a number")
		return
	}

	var updatedUser User
	err = json.NewDecoder(r.Body).Decode(&updatedUser)
	if err != nil {
		sendResponse(w, http.StatusBadRequest, false, "Invalid request body", nil, nil, "Request body must be valid JSON")
		return
	}

	// Validation
	if valid, errMsg := validateUser(updatedUser.Name, updatedUser.Email); !valid {
		sendResponse(w, http.StatusBadRequest, false, "Invalid user data", nil, nil, errMsg)
		return
	}

	mutex.Lock()
	for i, user := range users {
		if user.ID == id {
			users[i].Name = updatedUser.Name
			if updatedUser.Email != "" {
				users[i].Email = updatedUser.Email
			}
			mutex.Unlock()
			sendResponse(w, http.StatusOK, true, "User updated successfully", users[i], nil, "")
			return
		}
	}
	mutex.Unlock()

	sendResponse(w, http.StatusNotFound, false, "User not found", nil, nil, "User with specified ID does not exist")
}

func deleteUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		sendResponse(w, http.StatusMethodNotAllowed, false, "Method not allowed", nil, nil, "Only DELETE method is allowed")
		return
	}

	idStr := r.URL.Path[len("/users/"):]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		sendResponse(w, http.StatusBadRequest, false, "Invalid user ID", nil, nil, "ID must be a number")
		return
	}

	mutex.Lock()
	for i, user := range users {
		if user.ID == id {
			users = append(users[:i], users[i+1:]...)
			mutex.Unlock()
			sendResponse(w, http.StatusOK, true, "User deleted successfully", nil, nil, "")
			return
		}
	}
	mutex.Unlock()

	sendResponse(w, http.StatusNotFound, false, "User not found", nil, nil, "User with specified ID does not exist")
}

func usersHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		if r.URL.Path == "/users" {
			getUsers(w, r)
		} else {
			getUserByID(w, r)
		}
	case http.MethodPost:
		createUser(w, r)
	case http.MethodPut:
		updateUser(w, r)
	case http.MethodDelete:
		deleteUser(w, r)
	default:
		sendResponse(w, http.StatusMethodNotAllowed, false, "Method not allowed", nil, nil, "HTTP method not supported")
	}
}

func main() {
	// Use logger middleware
	http.HandleFunc("/users", loggerMiddleware(usersHandler))
	http.HandleFunc("/users/", loggerMiddleware(usersHandler))

	log.Println("🚀 Advanced Go API Server running on port 8080...")
	log.Println("📝 Available APIs:")
	log.Println("   GET    /users           - Get all users (with search & pagination)")
	log.Println("   GET    /users/:id       - Get user by ID") 
	log.Println("   POST   /users           - Create new user")
	log.Println("   PUT    /users/:id       - Update user")
	log.Println("   DELETE /users/:id       - Delete user")
	log.Println("🔍 Search & Pagination:")
	log.Println("   GET /users?name=john    - Search users by name")
	log.Println("   GET /users?page=1&limit=2 - Pagination")
	log.Println("✨ Features: Search, Pagination, Validation, Logging, Standard Response")
	
	log.Fatal(http.ListenAndServe(":8080", nil))
}
