// Package enum: Collection management to handle Go native enum metadata
// Provides indexed collections of enum descriptors with lookup methods
// Enables fast lookup using code value with efficient enum handling
//
// enum: Go 原生枚举元数据集合管理
// 提供带有查找方法的枚举描述符索引集合
// 支持按 code 枚举值快速检索，实现高效枚举处理
package enum

import (
	"slices"

	"github.com/yylego/must"
)

// Enums manages a collection of Enum instances with indexed lookups
// Maintains map enabling efficient lookup using code value
// Provides O(1) lookup when searching code value
// GetFallbackDefault returns a fixed default on a miss when WithDefault was called
//
// Enums 管理 Enum 实例集合并提供索引查找
// 维护映射表以通过 code 值高效检索
// 为 code 枚举值搜索提供 O(1) 查找
// GetFallbackDefault 查不到时返回 WithDefault 固定的默认值
type Enums[C comparable, M any] struct {
	enumElements  []*Enum[C, M]     // Holds complete Enum instances in defined sequence // 存放所有 Enum 实例，并维持其定义的次序
	mapCodeToEnum map[C]*Enum[C, M] // Map from code to Enum // 从 code 到 Enum 的映射
	defaultValue  *Enum[C, M]       // Default that GetFallbackDefault returns on a miss; nil before WithDefault fixes it // GetFallbackDefault 查不到时返回的默认值；WithDefault 固定前为 nil
}

// NewEnums creates a new Enums collection from the given Enum instances
// Builds indexed map enabling efficient lookup using code value
// Carries no default; use WithDefault to fix the first item as the default
// Returns a reference to the created Enums collection
//
// 从给定的 Enum 实例创建新的 Enums 集合
// 构建索引映射以通过 code 值高效查找
// 不设默认值；调用 WithDefault 可把第一个项固定为默认值
// 返回创建的 Enums 集合指针
func NewEnums[C comparable, M any](params ...*Enum[C, M]) *Enums[C, M] {
	res := &Enums[C, M]{
		enumElements:  slices.Clone(params), // Clone the slice to preserve the defined sequence // 克隆切片以保持枚举元素的定义次序
		mapCodeToEnum: make(map[C]*Enum[C, M], len(params)),
	}
	for _, one := range params {
		must.Full(one)

		// Check code collision // 检查 code 冲突
		must.Null(res.mapCodeToEnum[one.Code()])
		res.mapCodeToEnum[one.Code()] = one
	}
	return res
}

// Get finds an Enum using its code value
// Returns (enum, true) when found; (nil, false) otherwise
//
// 通过 code 值查找 Enum
// 找到时返回 (enum, true)，否则返回 (nil, false)
func (c *Enums[C, M]) Get(code C) (*Enum[C, M], bool) {
	res, ok := c.mapCodeToEnum[code]
	return res, ok
}

// GetFallbackDefault returns the code's Enum, else the default
// Returns (result, true) when usable; (nil, false) when the code misses and no default has been fixed
//
// 通过 code 值查找 Enum，查不到时回落到默认值
// 命中或有默认值兜底时返回 (enum, true)；都没有时返回 (nil, false)
func (c *Enums[C, M]) GetFallbackDefault(code C) (*Enum[C, M], bool) {
	if res, ok := c.Get(code); ok {
		return res, true
	}
	return c.defaultValue, c.defaultValue != nil
}

// GetDefault returns the default Enum
// Returns (default, true) when fixed; (nil, false) when no default has been fixed
//
// 返回默认 Enum
// 已固定时返回 (默认值, true)，未固定时返回 (nil, false)
func (c *Enums[C, M]) GetDefault() (*Enum[C, M], bool) {
	return c.defaultValue, c.defaultValue != nil
}

// ListCodes returns a slice containing each code value in the defined sequence
// Maintains the same sequence as enum values were registered
//
// 返回一个包含各 code 值的切片，次序与定义时一致
// 保持枚举值注册时的顺序
func (c *Enums[C, M]) ListCodes() []C {
	var results = make([]C, 0, len(c.enumElements))
	for _, item := range c.enumElements {
		results = append(results, item.Code())
	}
	return results
}

// ListNonDefaultCodes returns a slice excluding the default code value
// If no default value is configured, returns each code value
//
// 返回一个切片，排除默认 code 值，其余按定义次序排列
// 如果未配置默认值，则返回所有 code 值
func (c *Enums[C, M]) ListNonDefaultCodes() []C {
	if c.defaultValue == nil {
		return c.ListCodes()
	}
	results := make([]C, 0, len(c.enumElements))
	for _, item := range c.enumElements {
		if item.Code() != c.defaultValue.Code() {
			results = append(results, item.Code())
		}
	}
	return results
}

// ListEnums returns a slice containing each Enum instance in the defined sequence
// Maintains the same sequence as enum values were registered
//
// ListEnums 返回一个包含各 Enum 实例的切片，次序与定义时一致
// 保持枚举值注册时的顺序
func (c *Enums[C, M]) ListEnums() []*Enum[C, M] {
	return slices.Clone(c.enumElements)
}

// ListNonDefaultEnums returns a slice of Enum instances excluding the default
// If no default value is configured, returns each Enum instance
//
// ListNonDefaultEnums 返回排除默认值的 Enum 实例切片，其余按定义次序排列
// 如果未配置默认值，则返回所有 Enum 实例
func (c *Enums[C, M]) ListNonDefaultEnums() []*Enum[C, M] {
	if c.defaultValue == nil {
		return c.ListEnums()
	}
	results := make([]*Enum[C, M], 0, len(c.enumElements))
	for _, item := range c.enumElements {
		if item.Code() != c.defaultValue.Code() {
			results = append(results, item)
		}
	}
	return results
}
