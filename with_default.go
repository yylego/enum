package enum

import "github.com/yylego/must"

// WithDefault fixes the first element as the default; GetDefault then returns it
// Use it once during construction; without it the collection carries no default
// Panics when the collection has no elements / a default is fixed
//
// WithDefault 把首元素固定为默认值，之后 GetDefault 返回它
// 构造时调用一次即可；不调用则集合没有默认值
// 当集合为空或默认值已固定时 panic
func (c *Enums[C, M]) WithDefault() *Enums[C, M] {
	must.TRUE(len(c.enumElements) > 0)
	must.Null(c.defaultValue) // set-once: a fixed default never changes // set-once：固定后不再变更
	c.defaultValue = c.enumElements[0]
	return c
}
