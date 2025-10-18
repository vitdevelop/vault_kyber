package server

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"vault_kyber/kyber"

	"github.com/go-chi/chi/v5"
)

var vault_host = "http://localhost:8200"

type CreateKeyRequest struct {
	Type string `json:"type"`
}

type EncryptRequest struct {
	Plaintext string `json:"plaintext"`
}
type DecryptRequest struct {
	Ciphertext string `json:"ciphertext"`
}

type DecryptResponse struct {
	Data EncryptRequest `json:"data"`
}
type EncryptResponse struct {
	Data DecryptRequest `json:"data"`
}

func (s *Server) CreateKey(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	createKeyRequest := &CreateKeyRequest{}
	err = json.Unmarshal(body, createKeyRequest)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	keyType := kyber.Type(createKeyRequest.Type)
	if !kyber.SupportsScheme(keyType) {
		proxyRequest(vault_host, w, r, body)
		return
	}

	name := chi.URLParam(r, "name")
	err = s.kyberService.CreateKey(name, keyType)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) EncryptData(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	encryptRequest := &EncryptRequest{}
	err = json.Unmarshal(body, encryptRequest)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	name := chi.URLParam(r, "name")
	if !s.kyberService.ExistsKey(name) {
		proxyRequest(vault_host, w, r, body)
		return
	}

	encryptedData, err := s.kyberService.Encrypt(name, encryptRequest.Plaintext)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	response := &EncryptResponse{
		Data: DecryptRequest{
			Ciphertext: "vault:v1:" + encryptedData,
		},
	}
	responseJSON, err := json.Marshal(response)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Write(responseJSON)
	w.WriteHeader(http.StatusOK)
}

func (s *Server) DecryptData(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	decryptRequest := &DecryptRequest{}
	err = json.Unmarshal(body, decryptRequest)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	name := chi.URLParam(r, "name")
	if !s.kyberService.ExistsKey(name) {
		proxyRequest(vault_host, w, r, body)
		return
	}

	cipherText, found := strings.CutPrefix(decryptRequest.Ciphertext, "vault:v1:")
	if !found {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	decryptedData, err := s.kyberService.Decrypt(name, cipherText)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	response := &DecryptResponse{
		Data: EncryptRequest{
			Plaintext: decryptedData,
		},
	}
	responseJSON, err := json.Marshal(response)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Write(responseJSON)
	w.WriteHeader(http.StatusOK)
}
