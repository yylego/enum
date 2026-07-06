package enum_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/enum"
)

// TestEnums_DefaultValue verifies WithDefault fixes the first item as the default
// A miss returns (nil, false); the explicit fallback uses GetDefault
//
// 验证 WithDefault 把首元素固定为默认值
// 查不到返回 (nil, false)，显式回落用 GetDefault
func TestEnums_DefaultValue(t *testing.T) {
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

	// The first item becomes the fixed default
	defaultEnum, ok := enums.GetDefault()
	require.True(t, ok)
	require.Equal(t, unknown, defaultEnum.Code())

	// A miss returns (nil, false); the default is used instead
	notFound, found := enums.Get(Status("not_exists"))
	require.False(t, found)
	require.Nil(t, notFound)
}

// TestEnums_NoDefault verifies a collection without WithDefault carries no default
// GetDefault and Get both return (nil, false) on a miss
//
// 验证不调用 WithDefault 的集合没有默认值
// GetDefault 和 Get 查不到时都返回 (nil, false)
func TestEnums_NoDefault(t *testing.T) {
	type Status string
	const (
		unknown Status = "unknown"
		success Status = "success"
	)

	enums := enum.NewEnums(
		enum.NewEnum(unknown),
		enum.NewEnum(success),
	)

	// GetDefault returns (nil, false) when no default has been fixed
	def, ok := enums.GetDefault()
	require.False(t, ok)
	require.Nil(t, def)

	// Get returns (nil, false) on a miss
	res, found := enums.Get(Status("not_exists"))
	require.False(t, found)
	require.Nil(t, res)
}

// TestEnums_WithDefaultSetOnce verifies WithDefault fixes the default just once
// A second WithDefault panics so the default stays fixed
//
// 验证 WithDefault 只固定一次默认值
// 第二次调用 panic，因此默认值保持固定
func TestEnums_WithDefaultSetOnce(t *testing.T) {
	type Status string
	const (
		unknown Status = "unknown"
		success Status = "success"
	)

	enums := enum.NewEnums(
		enum.NewEnum(unknown),
		enum.NewEnum(success),
	).WithDefault()

	require.Panics(t, func() {
		enums.WithDefault()
	})
}

// TestEnums_WithDefaultEmptyPanics verifies WithDefault panics when the collection has no elements
// There is no first item to fix as the default
//
// 验证 WithDefault 在集合没有元素时 panic
// 没有首元素可固定为默认值
func TestEnums_WithDefaultEmptyPanics(t *testing.T) {
	type Status string

	enums := enum.NewEnums[Status, *enum.MetaNone]()

	require.Panics(t, func() {
		enums.WithDefault()
	})
}
