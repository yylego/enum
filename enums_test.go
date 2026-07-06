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
	).WithDefault()

	require.Len(t, enums.ListCodes(), 3)
	def, ok := enums.GetDefault()
	require.True(t, ok)
	require.Equal(t, unknown, def.Code())
}

func TestNewEnums_Empty(t *testing.T) {
	type Status string

	enums := enum.NewEnums[Status, *enum.MetaNone]()

	require.Len(t, enums.ListCodes(), 0)
	def, ok := enums.GetDefault()
	require.False(t, ok)
	require.Nil(t, def)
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

	// Existing code returns (enum, true)
	res, ok := enums.Get(success)
	require.True(t, ok)
	require.Equal(t, success, res.Code())

	// Missing code returns (nil, false)
	res, ok = enums.Get(Status("not_exists"))
	require.False(t, ok)
	require.Nil(t, res)
}

// TestEnums_GetFallbackDefault verifies the default is used on a miss
// TestEnums_GetFallbackDefault 验证查不到时回落到默认值
func TestEnums_GetFallbackDefault(t *testing.T) {
	type Status string
	const (
		unknown Status = "unknown"
		success Status = "success"
	)

	enums := enum.NewEnums(
		enum.NewEnum(unknown),
		enum.NewEnum(success),
	).WithDefault()

	// Existing code returns (enum, true)
	res, ok := enums.GetFallbackDefault(success)
	require.True(t, ok)
	require.Equal(t, success, res.Code())

	// Missing code uses the default and returns (enum, true)
	res, ok = enums.GetFallbackDefault(Status("not_exists"))
	require.True(t, ok)
	require.Equal(t, unknown, res.Code())

	// Without a default, a miss returns (nil, false)
	noDefault := enum.NewEnums(
		enum.NewEnum(unknown),
		enum.NewEnum(success),
	)
	res, ok = noDefault.GetFallbackDefault(Status("not_exists"))
	require.False(t, ok)
	require.Nil(t, res)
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
	).WithDefault()

	// First item is the default
	res, ok := enums.GetDefault()
	require.True(t, ok)
	require.Equal(t, unknown, res.Code())
}

func TestEnums_ListCodes(t *testing.T) {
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

	codes := enums.ListCodes()
	require.Len(t, codes, 3)
	require.Equal(t, unknown, codes[0])
	require.Equal(t, success, codes[1])
	require.Equal(t, failure, codes[2])
}

func TestEnums_ListNonDefaultCodes(t *testing.T) {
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
	).WithDefault()

	// Default is excluded
	codes := enums.ListNonDefaultCodes()
	require.Len(t, codes, 2)
	require.NotContains(t, codes, unknown)
	require.Contains(t, codes, success)
	require.Contains(t, codes, failure)
}

func TestEnums_ListNonDefaultCodes_NoDefault(t *testing.T) {
	type Status string
	const (
		unknown Status = "unknown"
		success Status = "success"
	)

	enums := enum.NewEnums(
		enum.NewEnum(unknown),
		enum.NewEnum(success),
	)

	// No default fixed, so nothing is excluded
	codes := enums.ListNonDefaultCodes()
	require.Len(t, codes, 2)
	require.Contains(t, codes, unknown)
	require.Contains(t, codes, success)
}

// TestNewEnums_DuplicateCodePanics verifies NewEnums panics on a duplicate code
// The map index would collide, so the collection rejects it
//
// 验证 NewEnums 遇到重复 code 时 panic
// map 索引会冲突，因此集合拒绝它
func TestNewEnums_DuplicateCodePanics(t *testing.T) {
	type Status string
	const (
		unknown Status = "unknown"
		success Status = "success"
	)

	require.Panics(t, func() {
		enum.NewEnums(
			enum.NewEnum(unknown),
			enum.NewEnum(success),
			enum.NewEnum(success), // duplicate code // 重复的 code
		)
	})
}

// TestNewEnums_NilEnumPanics verifies NewEnums panics on a nil Enum instance
// Each item must be a valid Enum, so a nil is rejected
//
// 验证 NewEnums 遇到 nil Enum 实例时 panic
// 每个项都必须是有效的 Enum，因此 nil 被拒绝
func TestNewEnums_NilEnumPanics(t *testing.T) {
	type Status string

	require.Panics(t, func() {
		enum.NewEnums[Status, *enum.MetaNone](nil)
	})
}

// TestEnums_ListEnums verifies ListEnums returns each Enum instance in sequence
// TestEnums_ListEnums 验证 ListEnums 按次序返回每个 Enum 实例
func TestEnums_ListEnums(t *testing.T) {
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

	items := enums.ListEnums()
	require.Len(t, items, 3)
	require.Equal(t, unknown, items[0].Code())
	require.Equal(t, success, items[1].Code())
	require.Equal(t, failure, items[2].Code())
}

// TestEnums_ListNonDefaultEnums verifies the default Enum is excluded
// TestEnums_ListNonDefaultEnums 验证排除默认 Enum 实例
func TestEnums_ListNonDefaultEnums(t *testing.T) {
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
	).WithDefault()

	items := enums.ListNonDefaultEnums()
	require.Len(t, items, 2)
	require.Equal(t, success, items[0].Code())
	require.Equal(t, failure, items[1].Code())

	// Without a default, nothing is excluded
	noDefault := enum.NewEnums(
		enum.NewEnum(unknown),
		enum.NewEnum(success),
		enum.NewEnum(failure),
	)
	require.Len(t, noDefault.ListNonDefaultEnums(), 3)
}
