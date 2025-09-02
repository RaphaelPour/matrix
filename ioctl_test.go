package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestIO(t *testing.T) {
	require.Equal(t, uintptr(0xAE), KVMIO)
	require.Equal(t, uintptr(0xAE00), _IO(0xAE, 0x00))
	require.Equal(t, uintptr(0xAE41), _IO(0xAE, 0x41))
	require.Equal(t, uintptr(0xAE41), _IO(0xAE, 0x41))
}
