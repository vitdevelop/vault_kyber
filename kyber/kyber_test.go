package kyber

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSupportsScheme(t *testing.T) {
	assert.True(t, SupportsScheme(Kyber512))
	assert.True(t, SupportsScheme(Kyber768))
	assert.True(t, SupportsScheme(Kyber1024))

	assert.False(t, SupportsScheme("test"))
}
