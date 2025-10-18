package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

const testMessage = "test"

func testServer() *httptest.Server {
	handler := http.NewServeMux()
	handler.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(testMessage))
	})

	server := httptest.NewServer(handler)
	http.DefaultClient = server.Client()

	return server
}

func TestProxyRequest(t *testing.T) {
	ctx := context.Background()
	server := testServer()

	// successful case
	{
		request, err := http.NewRequestWithContext(ctx, "GET", "https://example.com/", nil)
		assert.NoError(t, err)

		response := httptest.NewRecorder()
		proxyRequest(server.URL, response, request, nil)
		assert.Equal(t, http.StatusOK, response.Code)
		assert.Equal(t, "text/plain", response.Header().Get("Content-Type"))
		assert.Equal(t, testMessage, response.Body.String())

	}

	// unknown host error case
	{
		host := "http://example.invalid/"
		request, err := http.NewRequestWithContext(ctx, "GET", host, nil)
		assert.NoError(t, err)

		response := httptest.NewRecorder()
		proxyRequest(host, response, request, nil)
		assert.Equal(t, response.Code, http.StatusInternalServerError)
	}

	// construct url error case
	{
		host := "http://example.invalid/"
		request, err := http.NewRequestWithContext(ctx, "GET", host, nil)
		assert.NoError(t, err)
		request.Method = "IN/VALID"

		response := httptest.NewRecorder()
		proxyRequest(host, response, request, nil)
		assert.Equal(t, response.Code, http.StatusInternalServerError)

		request.Method = "GET"
		// invalid ascii char host
		proxyRequest(string(rune(0x7f)), response, request, nil)
		assert.Equal(t, response.Code, http.StatusInternalServerError)
	}
}
