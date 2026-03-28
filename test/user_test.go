package test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"golang-clean/internal/model"

	"github.com/stretchr/testify/assert"
)

func TestRegisterSuccess(t *testing.T) {
	ClearAll()

	requestBody := strings.NewReader(`{"name":"John Doe","email":"john@example.com","password":"secret123"}`)
	request := httptest.NewRequest(http.MethodPost, "/api/users", requestBody)
	request.Header.Set("Content-Type", "application/json")

	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, http.StatusCreated, response.StatusCode)

	body, _ := io.ReadAll(response.Body)
	webResponse := new(model.WebResponse[*model.UserResponse])
	err = json.Unmarshal(body, webResponse)
	assert.Nil(t, err)

	assert.NotEmpty(t, webResponse.Data.ID)
	assert.Equal(t, "John Doe", webResponse.Data.Name)
	assert.Equal(t, "john@example.com", webResponse.Data.Email)
	assert.NotEmpty(t, webResponse.Data.Token)
}

func TestRegisterDuplicateEmail(t *testing.T) {
	ClearAll()

	// Register first user
	requestBody := strings.NewReader(`{"name":"John Doe","email":"john@example.com","password":"secret123"}`)
	request := httptest.NewRequest(http.MethodPost, "/api/users", requestBody)
	request.Header.Set("Content-Type", "application/json")
	_, _ = app.Test(request)

	// Register duplicate
	requestBody = strings.NewReader(`{"name":"Jane Doe","email":"john@example.com","password":"secret456"}`)
	request = httptest.NewRequest(http.MethodPost, "/api/users", requestBody)
	request.Header.Set("Content-Type", "application/json")

	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, http.StatusConflict, response.StatusCode)
}

func TestRegisterValidationError(t *testing.T) {
	ClearAll()

	requestBody := strings.NewReader(`{"name":"","email":"invalid","password":"123"}`)
	request := httptest.NewRequest(http.MethodPost, "/api/users", requestBody)
	request.Header.Set("Content-Type", "application/json")

	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, http.StatusBadRequest, response.StatusCode)
}

func TestLoginSuccess(t *testing.T) {
	ClearAll()

	// Register first
	requestBody := strings.NewReader(`{"name":"John Doe","email":"john@example.com","password":"secret123"}`)
	request := httptest.NewRequest(http.MethodPost, "/api/users", requestBody)
	request.Header.Set("Content-Type", "application/json")
	_, _ = app.Test(request)

	// Login
	requestBody = strings.NewReader(`{"email":"john@example.com","password":"secret123"}`)
	request = httptest.NewRequest(http.MethodPost, "/api/users/_login", requestBody)
	request.Header.Set("Content-Type", "application/json")

	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, http.StatusOK, response.StatusCode)

	body, _ := io.ReadAll(response.Body)
	webResponse := new(model.WebResponse[*model.UserResponse])
	err = json.Unmarshal(body, webResponse)
	assert.Nil(t, err)

	assert.NotEmpty(t, webResponse.Data.Token)
}

func TestLoginWrongPassword(t *testing.T) {
	ClearAll()

	// Register first
	requestBody := strings.NewReader(`{"name":"John Doe","email":"john@example.com","password":"secret123"}`)
	request := httptest.NewRequest(http.MethodPost, "/api/users", requestBody)
	request.Header.Set("Content-Type", "application/json")
	_, _ = app.Test(request)

	// Login with wrong password
	requestBody = strings.NewReader(`{"email":"john@example.com","password":"wrongpassword"}`)
	request = httptest.NewRequest(http.MethodPost, "/api/users/_login", requestBody)
	request.Header.Set("Content-Type", "application/json")

	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, http.StatusUnauthorized, response.StatusCode)
}

func TestGetCurrentSuccess(t *testing.T) {
	ClearAll()

	// Register
	requestBody := strings.NewReader(`{"name":"John Doe","email":"john@example.com","password":"secret123"}`)
	request := httptest.NewRequest(http.MethodPost, "/api/users", requestBody)
	request.Header.Set("Content-Type", "application/json")

	response, _ := app.Test(request)
	body, _ := io.ReadAll(response.Body)
	registerResponse := new(model.WebResponse[*model.UserResponse])
	_ = json.Unmarshal(body, registerResponse)

	// Get current
	request = httptest.NewRequest(http.MethodGet, "/api/users/_current", nil)
	request.Header.Set("Authorization", registerResponse.Data.Token)

	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, http.StatusOK, response.StatusCode)

	body, _ = io.ReadAll(response.Body)
	webResponse := new(model.WebResponse[*model.UserResponse])
	err = json.Unmarshal(body, webResponse)
	assert.Nil(t, err)

	assert.Equal(t, "John Doe", webResponse.Data.Name)
	assert.Equal(t, "john@example.com", webResponse.Data.Email)
}

func TestGetCurrentUnauthorized(t *testing.T) {
	ClearAll()

	request := httptest.NewRequest(http.MethodGet, "/api/users/_current", nil)

	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, http.StatusUnauthorized, response.StatusCode)
}

func TestUpdateSuccess(t *testing.T) {
	ClearAll()

	// Register
	requestBody := strings.NewReader(`{"name":"John Doe","email":"john@example.com","password":"secret123"}`)
	request := httptest.NewRequest(http.MethodPost, "/api/users", requestBody)
	request.Header.Set("Content-Type", "application/json")

	response, _ := app.Test(request)
	body, _ := io.ReadAll(response.Body)
	registerResponse := new(model.WebResponse[*model.UserResponse])
	_ = json.Unmarshal(body, registerResponse)

	// Update
	requestBody = strings.NewReader(`{"name":"John Updated"}`)
	request = httptest.NewRequest(http.MethodPatch, "/api/users/_current", requestBody)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", registerResponse.Data.Token)

	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, http.StatusOK, response.StatusCode)

	body, _ = io.ReadAll(response.Body)
	webResponse := new(model.WebResponse[*model.UserResponse])
	err = json.Unmarshal(body, webResponse)
	assert.Nil(t, err)

	assert.Equal(t, "John Updated", webResponse.Data.Name)
}

func TestLogoutSuccess(t *testing.T) {
	ClearAll()

	// Register
	requestBody := strings.NewReader(`{"name":"John Doe","email":"john@example.com","password":"secret123"}`)
	request := httptest.NewRequest(http.MethodPost, "/api/users", requestBody)
	request.Header.Set("Content-Type", "application/json")

	response, _ := app.Test(request)
	body, _ := io.ReadAll(response.Body)
	registerResponse := new(model.WebResponse[*model.UserResponse])
	_ = json.Unmarshal(body, registerResponse)

	// Logout
	request = httptest.NewRequest(http.MethodDelete, "/api/users", nil)
	request.Header.Set("Authorization", registerResponse.Data.Token)

	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, http.StatusOK, response.StatusCode)

	// Verify token is invalidated
	request = httptest.NewRequest(http.MethodGet, "/api/users/_current", nil)
	request.Header.Set("Authorization", registerResponse.Data.Token)

	response, err = app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, http.StatusUnauthorized, response.StatusCode)
}
