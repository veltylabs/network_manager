//go:build wasm

package tests

import (
	"github.com/veltylabs/network_manager/seed"
	"testing"
)

func TestDemo_Valid(t *testing.T) {
	d := seed.Demo()
	if d.Label == "" {
		t.Errorf("demo label is empty")
	}
}
