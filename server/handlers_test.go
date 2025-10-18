package server

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"vault_kyber/kyber"

	"github.com/stretchr/testify/assert"
)

var testText = []byte("test123")

func TestServer_CreateKey(t *testing.T) {
	keyName := "test"
	s := New()

	req := httptest.NewRequest(http.MethodPost, "/v1/transit/keys/"+keyName, bytes.NewBufferString(`
	{
		"type": "kyber512"
	}`))
	req.Header.Set("Content-Type", "application/json")

	response := executeRequest(req, s)
	assert.Equal(t, http.StatusNoContent, response.Code)

	assert.True(t, s.kyberService.ExistsKey(keyName))
}

func TestServer_EncryptData(t *testing.T) {
	keyName := "test"
	scheme := kyber.Kyber512

	s := New()
	err := s.kyberService.CreateKey(keyName, scheme)
	assert.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/v1/transit/encrypt/"+keyName, bytes.NewBufferString(`
	{
		"plaintext": "`+base64.StdEncoding.EncodeToString(testText)+`"
	}`))
	req.Header.Set("Content-Type", "application/json")

	response := executeRequest(req, s)
	assert.Equal(t, http.StatusOK, response.Code)

	expectedCipherText, err := s.kyberService.Encrypt(keyName, base64.StdEncoding.EncodeToString(testText))
	assert.NoError(t, err)
	assert.NotEmpty(t, expectedCipherText)

	responseData := EncryptResponse{}
	err = json.Unmarshal(response.Body.Bytes(), &responseData)
	assert.NoError(t, err)

	assert.Equal(t, "vault:v1:"+expectedCipherText, responseData.Data.Ciphertext)
}

func TestServer_DecryptData(t *testing.T) {
	keyName := "test"
	scheme := kyber.Kyber512

	s := New()
	err := s.kyberService.CreateKey(keyName, scheme)
	assert.NoError(t, err)

	cipherText, err := s.kyberService.Encrypt(keyName, base64.StdEncoding.EncodeToString(testText))
	assert.NoError(t, err)
	assert.NotEmpty(t, cipherText)

	req := httptest.NewRequest(http.MethodPost, "/v1/transit/decrypt/"+keyName, bytes.NewBufferString(`
	{
		"ciphertext": "vault:v1:`+cipherText+`"
	}`))
	req.Header.Set("Content-Type", "application/json")

	response := executeRequest(req, s)
	assert.Equal(t, http.StatusOK, response.Code)

	responseData := DecryptResponse{}
	err = json.Unmarshal(response.Body.Bytes(), &responseData)
	assert.NoError(t, err)

	assert.Equal(t, base64.StdEncoding.EncodeToString(testText), responseData.Data.Plaintext)
}

func TestServer_CreateKey_Proxy(t *testing.T) {
	keyName := "test"

	s := New()
	mockServer := testServer()
	vault_host = mockServer.URL

	req := httptest.NewRequest(http.MethodPost, "/v1/transit/keys/"+keyName, bytes.NewBufferString(`
	{
		"type": "test"
	}`))
	req.Header.Set("Content-Type", "application/json")

	response := executeRequest(req, s)
	assert.Equal(t, http.StatusOK, response.Code)
	assert.Equal(t, testMessage, response.Body.String())
}

func TestServer_EncryptData_Proxy(t *testing.T) {
	keyName := "test"

	s := New()
	mockServer := testServer()
	vault_host = mockServer.URL

	req := httptest.NewRequest(http.MethodPost, "/v1/transit/encrypt/"+keyName, bytes.NewBufferString(`
	{
		"plaintext": "`+base64.StdEncoding.EncodeToString(testText)+`"
	}`))
	req.Header.Set("Content-Type", "application/json")

	response := executeRequest(req, s)

	assert.Equal(t, http.StatusOK, response.Code)
	assert.Equal(t, testMessage, response.Body.String())
}

func TestServer_DecryptData_Proxy(t *testing.T) {
	keyName := "test"

	s := New()
	mockServer := testServer()
	vault_host = mockServer.URL

	req := httptest.NewRequest(http.MethodPost, "/v1/transit/decrypt/"+keyName, bytes.NewBufferString(`
	{
		"ciphertext": "vault:v1:test"
	}`))
	req.Header.Set("Content-Type", "application/json")

	response := executeRequest(req, s)
	assert.Equal(t, http.StatusOK, response.Code)
	assert.Equal(t, testMessage, response.Body.String())
}

func executeRequest(req *http.Request, s *Server) *httptest.ResponseRecorder {
	rr := httptest.NewRecorder()
	s.router.ServeHTTP(rr, req)

	return rr
}
