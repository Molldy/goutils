# goutils

Go语言实用工具库。

## 安装

```bash
go get github.com/Molldy/goutils
```

## 使用

```go
import "github.com/Molldy/goutils/pkg/strgen"

// 字符串反转，支持多语言
result := strgen.Reverse("Hello")  // "olleH"
result := strgen.Reverse("你好")   // "好你"
```

## 测试

```bash
go test ./...
```

## License

MIT