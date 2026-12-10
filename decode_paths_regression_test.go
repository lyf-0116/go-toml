package toml_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"
	"github.com/pelletier/go-toml/v2/internal/assert"
)

// TestSeenTrackerSpillManyKeys exercises the sibling-chain to hash-index spill
// used for wide tables, including duplicate detection after the spill.
func TestSeenTrackerSpillManyKeys(t *testing.T) {
	var sb strings.Builder
	for i := 0; i < 200; i++ {
		fmt.Fprintf(&sb, "key%d = %d\n", i, i)
	}
	doc := []byte(sb.String())

	t.Run("map", func(t *testing.T) {
		var m map[string]interface{}
		assert.NoError(t, toml.Unmarshal(doc, &m))
		assert.Equal(t, 200, len(m))
		assert.Equal(t, int64(199), m["key199"].(int64))
	})

	t.Run("struct", func(t *testing.T) {
		var s struct {
			Key0   int64
			Key100 int64
			Key199 int64
		}
		assert.NoError(t, toml.Unmarshal(doc, &s))
		assert.Equal(t, int64(100), s.Key100)
		assert.Equal(t, int64(199), s.Key199)
	})

	t.Run("duplicate after spill", func(t *testing.T) {
		var m map[string]interface{}
		err := toml.Unmarshal(append(append([]byte(nil), doc...), []byte("key42 = 1\n")...), &m)
		assert.Error(t, err)
		assert.True(t, strings.Contains(err.Error(), "already"))
	})
}

// TestFusedContainerValues checks the AST-free native container decoder used
// for generic targets against the same document decoded through the AST path.
func TestFusedContainerValues(t *testing.T) {
	doc := []byte(`
nested = { a.b = 1, c = [{ d = 2 }, { d = 3 }] }
array = [[1, 2], [], [3.5, 4.5], [true, false]]
strings = ["a", 'b', "c\n"]
`)

	var fused map[string]interface{}
	assert.NoError(t, toml.Unmarshal(doc, &fused))

	var ast map[string]interface{}
	assert.NoError(t, toml.NewDecoder(strings.NewReader(string(doc))).EnableUnmarshalerInterface().Decode(&ast))
	assert.Equal(t, ast, fused)

	for _, bad := range []string{
		"x = {a = 1, a = 2}\n",
		"x = [{a = 1, a = 2}]\n",
		"x = {a.b = 1, a.b = 2}\n",
	} {
		var v map[string]interface{}
		assert.Error(t, toml.Unmarshal([]byte(bad), &v))
	}
}
