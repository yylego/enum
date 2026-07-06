[![GitHub Workflow Status (branch)](https://img.shields.io/github/actions/workflow/status/yylego/enum/release.yml?branch=main&label=BUILD)](https://github.com/yylego/enum/actions/workflows/release.yml?query=branch%3Amain)
[![GoDoc](https://pkg.go.dev/badge/github.com/yylego/enum)](https://pkg.go.dev/github.com/yylego/enum)
[![Coverage Status](https://img.shields.io/coveralls/github/yylego/enum/main.svg)](https://coveralls.io/github/yylego/enum?branch=main)
[![Supported Go Versions](https://img.shields.io/badge/Go-1.25+-lightgrey.svg)](https://go.dev/)
[![GitHub Release](https://img.shields.io/github/release/yylego/enum.svg)](https://github.com/yylego/enum/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/yylego/enum)](https://goreportcard.com/report/github.com/yylego/enum)

# enum

Go 原生枚举元数据管理，支持泛型类型和索引集合。

---

<!-- TEMPLATE (ZH) BEGIN: LANGUAGE NAVIGATION -->

## 英文文档

[ENGLISH README](README.md)

<!-- TEMPLATE (ZH) END: LANGUAGE NAVIGATION -->

## 核心特性

🎯 **类型安全枚举**: 泛型枚举描述符，将自定义元数据绑定到 Go 原生枚举
⚡ **快速查找**: O(1) 索引集合，基于 code 搜索
🔄 **灵活元数据**: 支持超越字符串描述的自定义元数据类型
🌍 **默认值处理**: 通过 WithDefault 把首元素固定为默认值
📋 **存在性检查**: Get 报告某个 code 是否已注册

## 安装

```bash
go get github.com/yylego/enum
```

## 使用方法

### 基本枚举集合

```go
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
```

⬆️ **源码:** [Source](internal/demos/demo1x/main.go)

### 带描述的枚举集合

```go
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
	).WithDefault()

	// O(1) lookup using code
	// O(1) 使用 code 查找
	if res, ok := enums.Get(Success); ok {
		fmt.Println(res.Code())        // Output: success
		fmt.Println(res.Meta().Desc()) // Output: Success Status
	}

	// GetFallbackDefault falls back to the default on a miss
	// GetFallbackDefault 查不到时回落到默认值
	if result, ok := enums.GetFallbackDefault(Status("not_exists")); ok {
		fmt.Println(result.Code())        // Output: unknown (default)
		fmt.Println(result.Meta().Desc()) // Output: Unknown Status
	}
}
```

⬆️ **源码:** [Source](internal/demos/demo2x/main.go)

### 带自定义元数据的枚举集合

```go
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
```

⬆️ **源码:** [Source](internal/demos/demo3x/main.go)

## API 参考

### 枚举创建

| 函数                          | 描述                         |
| ----------------------------- | ---------------------------- |
| `NewEnum(code)`               | 创建无元数据的枚举           |
| `NewEnumWithDesc(code, desc)` | 创建带字符串描述的枚举       |
| `NewEnumWithMeta(code, meta)` | 创建带自定义元数据类型的枚举 |

### 枚举方法

| 方法     | 描述               |
| -------- | ------------------ |
| `Code()` | 获取 Go 原生枚举值 |
| `Meta()` | 获取关联的元数据   |

### 集合创建

| 函数                  | 描述                   |
| --------------------- | ---------------------- |
| `NewEnums(params...)` | 从枚举实例创建索引集合 |

### 集合查找

| 方法                       | 描述                                                |
| -------------------------- | --------------------------------------------------- |
| `Get(code)`                | 查找枚举，返回 (枚举, true) 或 (nil, false)         |
| `GetFallbackDefault(code)` | 查找枚举或默认值，返回 (枚举, true) 或 (nil, false) |

### 集合访问器

| 方法                    | 描述                         |
| ----------------------- | ---------------------------- |
| `ListCodes()`           | 按定义顺序获取枚举 code 切片 |
| `ListNonDefaultCodes()` | 获取排除默认值的 code        |
| `ListEnums()`           | 按定义顺序获取 Enum 实例切片 |
| `ListNonDefaultEnums()` | 获取排除默认值的 Enum 实例   |

### 默认值

| 方法            | 描述                                            |
| --------------- | ----------------------------------------------- |
| `WithDefault()` | 把首元素固定为默认值，返回集合                  |
| `GetDefault()`  | 获取默认枚举，返回 (枚举, true) 或 (nil, false) |

<!-- TEMPLATE (ZH) BEGIN: STANDARD PROJECT FOOTER -->
<!-- VERSION 2025-11-25 03:52:28.131064 +0000 UTC -->

## 📄 许可证类型

MIT 许可证 - 详见 [LICENSE](LICENSE)。

---

## 💬 联系与反馈

非常欢迎贡献代码！报告 BUG、建议功能、贡献代码：

- 🐛 **问题报告？** 在 GitHub 上提交问题并附上重现步骤
- 💡 **新颖思路？** 创建 issue 讨论
- 📖 **文档疑惑？** 报告问题，帮助我们完善文档
- 🚀 **需要功能？** 分享使用场景，帮助理解需求
- ⚡ **性能瓶颈？** 报告慢操作，协助解决性能问题
- 🔧 **配置困扰？** 询问复杂设置的相关问题
- 📢 **关注进展？** 关注仓库以获取新版本和功能
- 🌟 **成功案例？** 分享这个包如何改善工作流程
- 💬 **反馈意见？** 欢迎提出建议和意见

---

## 🔧 代码贡献

新代码贡献，请遵循此流程：

1. **Fork**：在 GitHub 上 Fork 仓库（使用网页界面）
2. **克隆**：克隆 Fork 的项目（`git clone https://github.com/yourname/repo-name.git`）
3. **导航**：进入克隆的项目（`cd repo-name`）
4. **分支**：创建功能分支（`git checkout -b feature/xxx`）
5. **编码**：实现您的更改并编写全面的测试
6. **测试**：（Golang 项目）确保测试通过（`go test ./...`）并遵循 Go 代码风格约定
7. **文档**：面向用户的更改需要更新文档
8. **暂存**：暂存更改（`git add .`）
9. **提交**：提交更改（`git commit -m "Add feature xxx"`）确保向后兼容的代码
10. **推送**：推送到分支（`git push origin feature/xxx`）
11. **PR**：在 GitHub 上打开 Merge Request（在 GitHub 网页上）并提供详细描述

请确保测试通过并包含相关的文档更新。

---

## 🌟 项目支持

非常欢迎通过提交 Merge Request 和报告问题来贡献此项目。

**项目支持：**

- ⭐ **给予星标**如果项目对您有帮助
- 🤝 **分享项目**给团队成员和（golang）编程朋友
- 📝 **撰写博客**关于开发工具和工作流程 - 我们提供写作支持
- 🌟 **加入生态** - 致力于支持开源和（golang）开发场景

**祝你用这个包编程愉快！** 🎉🎉🎉

<!-- TEMPLATE (ZH) END: STANDARD PROJECT FOOTER -->

---

## GitHub 标星点赞

[![Stargazers](https://starchart.cc/yylego/enum.svg?variant=adaptive)](https://starchart.cc/yylego/enum)
