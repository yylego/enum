package utils_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/enum/utils"
)

func TestGetValuePointer(t *testing.T) {
	require.Equal(t, 42, *utils.GetValuePointer(42))
}

func TestGetPointerValue(t *testing.T) {
	v := 42
	require.Equal(t, 42, utils.GetPointerValue(&v))
	require.Equal(t, 0, utils.GetPointerValue[int](nil))
}

func TestZero(t *testing.T) {
	require.Equal(t, 0, utils.Zero[int]())
	require.Equal(t, "", utils.Zero[string]())
}
