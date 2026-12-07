package h2hclient

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTrace_nextSTAN(t *testing.T) {
	t.Parallel()

	tr := &trace{stan: 999_998}

	assert.Equal(t, "999999", tr.nextSTAN())
	assert.Equal(t, "000000", tr.nextSTAN(), "999999 rolls over to 000000")
	assert.Equal(t, "000001", tr.nextSTAN())
}
