[![GitHub Workflow Status (branch)](https://img.shields.io/github/actions/workflow/status/yylego/enum/release.yml?branch=main&label=BUILD)](https://github.com/yylego/enum/actions/workflows/release.yml?query=branch%3Amain)
[![GoDoc](https://pkg.go.dev/badge/github.com/yylego/enum)](https://pkg.go.dev/github.com/yylego/enum)
[![Coverage Status](https://img.shields.io/coveralls/github/yylego/enum/main.svg)](https://coveralls.io/github/yylego/enum?branch=main)
[![Supported Go Versions](https://img.shields.io/badge/Go-1.25+-lightgrey.svg)](https://go.dev/)
[![GitHub Release](https://img.shields.io/github/release/yylego/enum.svg)](https://github.com/yylego/enum/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/yylego/enum)](https://goreportcard.com/report/github.com/yylego/enum)

# enum

Go native enum metadata management with generic type support and indexed collections.

---

<!-- TEMPLATE (EN) BEGIN: LANGUAGE NAVIGATION -->

## CHINESE README

[中文说明](README.zh.md)

<!-- TEMPLATE (EN) END: LANGUAGE NAVIGATION -->

## Main Features

🎯 **Type-Safe Enums**: Generic enum descriptors binding custom metadata to Go native enums
⚡ **Fast Lookup**: O(1) indexed collections with code-based search
🔄 **Flexible Metadata**: Support custom metadata types beyond string descriptions
🌍 **Default Handling**: Fix the first item as the default via WithDefault
📋 **Existence Check**: Get reports if a code is registered

## Installation

```bash
go get github.com/yylego/enum
```

## Usage

### Basic Enum Collection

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

⬆️ **Source:** [Source](internal/demos/demo1x/main.go)

### Enum Collection with Description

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

⬆️ **Source:** [Source](internal/demos/demo2x/main.go)

### Enum Collection with Custom Metadata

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

⬆️ **Source:** [Source](internal/demos/demo3x/main.go)

## API Reference

### Enum Creation

| Function                      | Description                           |
| ----------------------------- | ------------------------------------- |
| `NewEnum(code)`               | Create enum without metadata          |
| `NewEnumWithDesc(code, desc)` | Create enum with string description   |
| `NewEnumWithMeta(code, meta)` | Create enum with custom metadata type |

### Enum Methods

| Method   | Description                  |
| -------- | ---------------------------- |
| `Code()` | Get the Go native enum value |
| `Meta()` | Get the associated metadata  |

### Collection Creation

| Function              | Description                                   |
| --------------------- | --------------------------------------------- |
| `NewEnums(params...)` | Create indexed collection from enum instances |

### Collection Lookup

| Method                     | Description                                                    |
| -------------------------- | -------------------------------------------------------------- |
| `Get(code)`                | Find enum, returns (enum, true) or (nil, false)                |
| `GetFallbackDefault(code)` | Find enum or the default, returns (enum, true) or (nil, false) |

### Collection Accessors

| Method                  | Description                                     |
| ----------------------- | ----------------------------------------------- |
| `ListCodes()`           | Get slice of enum codes in defined sequence     |
| `ListNonDefaultCodes()` | Get codes excluding the default value           |
| `ListEnums()`           | Get slice of Enum instances in defined sequence |
| `ListNonDefaultEnums()` | Get Enum instances excluding the default value  |

### Default Value

| Method          | Description                                                |
| --------------- | ---------------------------------------------------------- |
| `WithDefault()` | Fix the first item as the default, returns the collection  |
| `GetDefault()`  | Get the default enum, returns (enum, true) or (nil, false) |

<!-- TEMPLATE (EN) BEGIN: STANDARD PROJECT FOOTER -->
<!-- VERSION 2025-11-25 03:52:28.131064 +0000 UTC -->

## 📄 License

MIT License - see [LICENSE](LICENSE).

---

## 💬 Contact & Feedback

Contributions are welcome! Report bugs, suggest features, and contribute code:

- 🐛 **Mistake reports?** Open an issue on GitHub with reproduction steps
- 💡 **Fresh ideas?** Create an issue to discuss
- 📖 **Documentation confusing?** Report it so we can improve
- 🚀 **Need new features?** Share the use cases to help us understand requirements
- ⚡ **Performance issue?** Help us optimize through reporting slow operations
- 🔧 **Configuration problem?** Ask questions about complex setups
- 📢 **Follow project progress?** Watch the repo to get new releases and features
- 🌟 **Success stories?** Share how this package improved the workflow
- 💬 **Feedback?** We welcome suggestions and comments

---

## 🔧 Development

New code contributions, follow this process:

1. **Fork**: Fork the repo on GitHub (using the webpage UI).
2. **Clone**: Clone the forked project (`git clone https://github.com/yourname/repo-name.git`).
3. **Navigate**: Navigate to the cloned project (`cd repo-name`)
4. **Branch**: Create a feature branch (`git checkout -b feature/xxx`).
5. **Code**: Implement the changes with comprehensive tests
6. **Testing**: (Golang project) Ensure tests pass (`go test ./...`) and follow Go code style conventions
7. **Documentation**: Update documentation to support client-facing changes
8. **Stage**: Stage changes (`git add .`)
9. **Commit**: Commit changes (`git commit -m "Add feature xxx"`) ensuring backward compatible code
10. **Push**: Push to the branch (`git push origin feature/xxx`).
11. **PR**: Open a merge request on GitHub (on the GitHub webpage) with detailed description.

Please ensure tests pass and include relevant documentation updates.

---

## 🌟 Support

Welcome to contribute to this project via submitting merge requests and reporting issues.

**Project Support:**

- ⭐ **Give GitHub stars** if this project helps you
- 🤝 **Share with teammates** and (golang) programming friends
- 📝 **Write tech blogs** about development tools and workflows - we provide content writing support
- 🌟 **Join the ecosystem** - committed to supporting open source and the (golang) development scene

**Have Fun Coding with this package!** 🎉🎉🎉

<!-- TEMPLATE (EN) END: STANDARD PROJECT FOOTER -->

---

## GitHub Stars

[![Stargazers](https://starchart.cc/yylego/enum.svg?variant=adaptive)](https://starchart.cc/yylego/enum)
