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

	// Create indexed collection with description
	// 创建带描述的索引集合
	enums := enum.NewEnums(
		enum.NewEnumWithDesc(Unknown, "Unknown Status"),
		enum.NewEnumWithDesc(Success, "Success Status"),
		enum.NewEnumWithDesc(Failure, "Failure Status"),
	)

	// O(1) lookup using code
	// O(1) 使用 code 查找
	if res, ok := enums.Lookup(Success); ok {
		fmt.Println(res.Code())        // Output: success
		fmt.Println(res.Meta().Desc()) // Output: Success Status
	}

	// Get with default fallback
	// 获取时带默认值回退
	result := enums.Get(Status("not_exists"))
	fmt.Println(result.Code())        // Output: unknown (default)
	fmt.Println(result.Meta().Desc()) // Output: Unknown Status
}
