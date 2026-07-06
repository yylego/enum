package main

import (
	"fmt"

	"github.com/yylego/enum"
)

func main() {
	type Status string
	const (
		Unknown Status = "unknown"
		Success Status = "success"
		Failure Status = "failure"
	)

	// Create indexed collection without metadata
	// 创建无元数据的索引集合
	enums := enum.NewEnums(
		enum.NewEnum(Unknown),
		enum.NewEnum(Success),
		enum.NewEnum(Failure),
	).WithDefault()

	// O(1) lookup using code
	// O(1) 使用 code 查找
	if res, ok := enums.Get(Success); ok {
		fmt.Println(res.Code()) // Output: success
	}

	// GetFallbackDefault falls back to the default on a miss
	// GetFallbackDefault 查不到时回落到默认值
	if result, ok := enums.GetFallbackDefault(Status("not_exists")); ok {
		fmt.Println(result.Code()) // Output: unknown (default)
	}

	// List each code
	// 列出所有 code
	fmt.Println(enums.ListCodes()) // Output: [unknown success failure]
}
