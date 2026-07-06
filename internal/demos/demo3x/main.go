package main

import (
	"fmt"

	"github.com/yylego/enum"
)

type MetaInfo struct {
	HTTPCode int
	Message  string
}

func main() {
	type Status string
	const (
		Unknown Status = "unknown"
		Success Status = "success"
		Failure Status = "failure"
	)

	// Create indexed collection with custom metadata
	// 创建带自定义元数据的索引集合
	enums := enum.NewEnums(
		enum.NewEnumWithMeta(Unknown, &MetaInfo{HTTPCode: 0, Message: "Unknown"}),
		enum.NewEnumWithMeta(Success, &MetaInfo{HTTPCode: 200, Message: "OK"}),
		enum.NewEnumWithMeta(Failure, &MetaInfo{HTTPCode: 500, Message: "Error"}),
	).WithDefault()

	// O(1) lookup using code
	// O(1) 使用 code 查找
	if res, ok := enums.Get(Success); ok {
		fmt.Println(res.Code())          // Output: success
		fmt.Println(res.Meta().HTTPCode) // Output: 200
		fmt.Println(res.Meta().Message)  // Output: OK
	}

	// GetFallbackDefault falls back to the default on a miss
	// GetFallbackDefault 查不到时回落到默认值
	if result, ok := enums.GetFallbackDefault(Status("not_exists")); ok {
		fmt.Println(result.Code())          // Output: unknown (default)
		fmt.Println(result.Meta().HTTPCode) // Output: 0
		fmt.Println(result.Meta().Message)  // Output: Unknown
	}
}
