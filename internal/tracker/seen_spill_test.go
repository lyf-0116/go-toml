package tracker

import (
	"fmt"
	"testing"

	"github.com/pelletier/go-toml/v2/internal/assert"
)

// TestSeenTrackerSpillAndRefresh drives the spill/index paths directly: a wide
// table moves to the hash index, and array-table elements under that same
// parent are refreshed through the indexed branch.
func TestSeenTrackerSpillAndRefresh(t *testing.T) {
	var s SeenTracker
	for i := 0; i < 200; i++ {
		_, err := s.CheckKeyValue([][]byte{[]byte(fmt.Sprintf("key%d", i))})
		assert.NoError(t, err)
	}

	_, err := s.CheckKeyValue([][]byte{[]byte("key42")})
	assert.Error(t, err)

	items := [][]byte{[]byte("items")}
	_, err = s.CheckArrayTable(items)
	assert.NoError(t, err)
	_, err = s.CheckKeyValue([][]byte{[]byte("v")})
	assert.NoError(t, err)

	// A new element starts with a fresh key scope.
	_, err = s.CheckArrayTable(items)
	assert.NoError(t, err)
	_, err = s.CheckKeyValue([][]byte{[]byte("v")})
	assert.NoError(t, err)
	_, err = s.CheckKeyValue([][]byte{[]byte("v")})
	assert.Error(t, err)
}
