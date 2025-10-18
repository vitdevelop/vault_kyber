package server

import (
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
)

func TestNew(t *testing.T) {
	server := New()
	assert.NotNil(t, server)

	assert.NotNil(t, server.router)
	assert.Equal(t, 2, len(server.router.Middlewares()))

	tctx := chi.NewRouteContext()
	assert.True(t, server.router.Match(tctx, "POST", "/v1/transit/keys/{name}"))
	assert.True(t, server.router.Match(tctx, "POST", "/v1/transit/encrypt/{name}"))
	assert.True(t, server.router.Match(tctx, "POST", "/v1/transit/decrypt/{name}"))
}
