package version

// 编译时通过 -ldflags 注入：
//
//	go build -ldflags="-X keystore_cli/internal/version.Version=1.0.0"
var (
	Version = "dev" // 默认 dev，发布时注入实际版本
)
