package enum_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/enum"
)

func TestNewEnums(t *testing.T) {
	type Status string
	const (
		unknown Status = "unknown"
		success Status = "success"
		failure Status = "failure"
	)

	enums := enum.NewEnums(
		enum.NewEnum(unknown),
		enum.NewEnum(success),
		enum.NewEnum(failure),
	)

	require.Len(t, enums.List(), 3)
	require.Equal(t, unknown, enums.GetDefaultCode())
}

func TestNewEnums_Empty(t *testing.T) {
	type Status string

	enums := enum.NewEnums[Status, *enum.MetaNone]()

	require.Len(t, enums.List(), 0)
	require.Panics(t, func() {
		enums.GetDefault()
	})
}

func TestEnums_Lookup(t *testing.T) {
	type Status string
	const (
		unknown Status = "unknown"
		success Status = "success"
	)

	enums := enum.NewEnums(
		enum.NewEnum(unknown),
		enum.NewEnum(success),
	)

	// Lookup existing code
	res, ok := enums.Lookup(success)
	require.True(t, ok)
	require.Equal(t, success, res.Code())

	// Lookup non-existing code
	res, ok = enums.Lookup(Status("not_exists"))
	require.False(t, ok)
	require.Nil(t, res)
}

func TestEnums_Get(t *testing.T) {
	type Status string
	const (
		unknown Status = "unknown"
		success Status = "success"
	)

	enums := enum.NewEnums(
		enum.NewEnum(unknown),
		enum.NewEnum(success),
	)

	// Get existing code
	res := enums.Get(success)
	require.Equal(t, success, res.Code())

	// Get non-existing code returns default
	res = enums.Get(Status("not_exists"))
	require.Equal(t, unknown, res.Code())
}

func TestEnums_MustGet(t *testing.T) {
	type Status string
	const (
		unknown Status = "unknown"
		success Status = "success"
	)

	enums := enum.NewEnums(
		enum.NewEnum(unknown),
		enum.NewEnum(success),
	)

	// MustGet existing code
	res := enums.MustGet(success)
	require.Equal(t, success, res.Code())

	// MustGet non-existing code panics
	require.Panics(t, func() {
		enums.MustGet(Status("not_exists"))
	})
}

func TestEnums_GetDefault(t *testing.T) {
	type Status string
	const (
		unknown Status = "unknown"
		success Status = "success"
	)

	enums := enum.NewEnums(
		enum.NewEnum(unknown),
		enum.NewEnum(success),
	)

	// First item is default
	res := enums.GetDefault()
	require.Equal(t, unknown, res.Code())
}

func TestEnums_List(t *testing.T) {
	type Status string
	const (
		unknown Status = "unknown"
		success Status = "success"
		failure Status = "failure"
	)

	enums := enum.NewEnums(
		enum.NewEnum(unknown),
		enum.NewEnum(success),
		enum.NewEnum(failure),
	)

	codes := enums.List()
	require.Len(t, codes, 3)
	require.Equal(t, unknown, codes[0])
	require.Equal(t, success, codes[1])
	require.Equal(t, failure, codes[2])
}

func TestEnums_ListValid(t *testing.T) {
	type Status string
	const (
		unknown Status = "unknown"
		success Status = "success"
		failure Status = "failure"
	)

	enums := enum.NewEnums(
		enum.NewEnum(unknown),
		enum.NewEnum(success),
		enum.NewEnum(failure),
	)

	// Default is excluded
	codes := enums.ListValid()
	require.Len(t, codes, 2)
	require.NotContains(t, codes, unknown)
	require.Contains(t, codes, success)
	require.Contains(t, codes, failure)
}

func TestEnums_ListValid_NoDefault(t *testing.T) {
	type Status string

	enums := enum.NewEnums[Status, *enum.MetaNone]()

	// No default, returns each code
	codes := enums.ListValid()
	require.Len(t, codes, 0)
}
