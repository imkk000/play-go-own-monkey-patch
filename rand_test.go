package patcher

import (
	"math/rand/v2"
	"testing"
)

func TestRandUint32(t *testing.T) {
	t.Error(RandUint32())

	hook(rand.Uint32, func() uint32 {
		return 1
	})
	t.Error(RandUint32())

	hook(rand.Uint32, func() uint32 {
		return 2
	})
	t.Error(RandUint32())
}
