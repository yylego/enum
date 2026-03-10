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
	)

	// O(1) lookup using code
	// O(1) 使用 code 查找
	if res, ok := enums.Lookup(Success); ok {
		fmt.Println(res.Code()) // Output: success
	}

	// Get with default fallback
	// 获取时带默认值回退
	result := enums.Get(Status("not_exists"))
	fmt.Println(result.Code()) // Output: unknown (default)

	// List all codes
	// 列出所有 code
	fmt.Println(enums.List()) // Output: [unknown success failure]
}
