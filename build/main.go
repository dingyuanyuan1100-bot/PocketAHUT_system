package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

const (
	// appName 后端二进制名称。
	appName = "pocket-ahut"
	// outputDir 默认构建输出目录。
	outputDir = "out"
	// binOutDir 交叉编译产物输出目录。
	binOutDir = "out/bin"
	// adminDir 管理后台前端项目目录。
	adminDir = "web/admin"
	// adminDistDir 管理后台前端构建产物目录。
	adminDistDir = "web/admin/dist"
)

// targetPlatform 表示一个 Go 交叉编译目标平台。
type targetPlatform struct {
	GOOS   string
	GOARCH string
}

// releasePlatforms 定义发布时需要输出的目标平台集合。
var releasePlatforms = []targetPlatform{
	{GOOS: "linux", GOARCH: "amd64"},
	{GOOS: "linux", GOARCH: "arm64"},
	{GOOS: "darwin", GOARCH: "arm64"},
	{GOOS: "darwin", GOARCH: "amd64"},
	{GOOS: "windows", GOARCH: "arm64"},
	{GOOS: "windows", GOARCH: "amd64"},
}

// main 解析构建目标并分发到对应的构建任务。
func main() {
	if len(os.Args) < 2 {
		printHelp()
		os.Exit(1)
	}

	var err error
	switch os.Args[1] {
	case "help":
		printHelp()
		return
	case "deps":
		err = deps()
	case "admin-install":
		err = depsAdmin()
	case "admin-build":
		err = adminBuild()
	case "backend-build", "build":
		err = build()
	case "linux":
		err = buildLinux()
	case "backend-build-cross":
		err = buildCross()
	case "build-all":
		err = buildAll()
	case "run":
		err = runApp()
	case "test":
		err = runCmd("", "go", "test", "./...")
	case "fmt":
		err = runCmd("", "go", "fmt", "./...")
	case "clean":
		err = rm(outputDir)
	case "clean-admin":
		err = rm(adminDistDir)
	default:
		printHelp()
		fatalf("unknown target: %s", os.Args[1])
	}

	if err != nil {
		fatalf("%v", err)
	}
}

// printHelp 输出当前支持的构建目标列表。
func printHelp() {
	fmt.Println("Available targets:")
	fmt.Println("  deps               - install build dependencies")
	fmt.Println("  admin-install      - install admin frontend dependencies")
	fmt.Println("  admin-build        - build admin frontend")
	fmt.Println("  backend-build      - build Go backend")
	fmt.Println("  linux              - build linux/amd64 backend only")
	fmt.Printf("  backend-build-cross - build Go backend for release platforms (%s)\n", platformsLabel())
	fmt.Println("  build              - build admin frontend + Go backend")
	fmt.Println("  build-all          - build admin frontend + cross-compiled Go backends")
	fmt.Println("  run                - build admin frontend + Go backend and run it")
	fmt.Println("  test               - run Go tests")
	fmt.Println("  fmt                - run go fmt")
	fmt.Println("  clean              - remove all build outputs")
	fmt.Println("  clean-admin        - remove admin dist")
}

// deps 安装当前构建流程所需依赖。
func deps() error {
	return depsAdmin()
}

// depsAdmin 安装管理后台前端依赖。
func depsAdmin() error {
	return runCmd("", "pnpm", "--dir", adminDir, "install")
}

// adminBuild 构建管理后台前端静态资源。
func adminBuild() error {
	return runCmd("", "pnpm", "--dir", adminDir, "build")
}

// build 构建当前平台的后端可执行文件，并确保前端资源已生成。
func build() error {
	if err := adminBuild(); err != nil {
		return err
	}
	if err := mkdir(outputDir); err != nil {
		return err
	}
	return runCmd("", "go", "build", "-o", appBinary(), ".")
}

// buildCross 为发布平台集合生成交叉编译产物。
func buildCross() error {
	if err := mkdir(binOutDir); err != nil {
		return err
	}

	for _, platform := range releasePlatforms {
		output := crossBinary(platform)
		env := map[string]string{
			"CGO_ENABLED": "0",
			"GOOS":        platform.GOOS,
			"GOARCH":      platform.GOARCH,
		}
		if err := runCmdEnv("", env, "go", "build", "-o", output, "."); err != nil {
			return err
		}
	}

	return nil
}

// buildLinux 仅编译 linux/amd64 后端二进制。
func buildLinux() error {
	if err := mkdir(outputDir); err != nil {
		return err
	}
	output := filepath.Join(outputDir, appName+"-linux-amd64")
	env := map[string]string{
		"CGO_ENABLED": "0",
		"GOOS":        "linux",
		"GOARCH":      "amd64",
	}
	return runCmdEnv("", env, "go", "build", "-ldflags", "-s -w", "-o", output, ".")
}

// buildAll 构建管理后台并生成全部后端发布产物。
func buildAll() error {
	if err := adminBuild(); err != nil {
		return err
	}
	if err := buildCross(); err != nil {
		return err
	}
	return nil
}

// runApp 构建当前平台产物后直接运行。
func runApp() error {
	if err := build(); err != nil {
		return err
	}
	return runCmd("", appBinary())
}

// appBinary 返回当前平台默认输出的后端可执行文件路径。
func appBinary() string {
	name := appName
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return filepath.Join(outputDir, name)
}

// crossBinary 返回指定平台的交叉编译输出路径。
func crossBinary(platform targetPlatform) string {
	name := fmt.Sprintf("%s-%s-%s", appName, platform.GOOS, platform.GOARCH)
	if platform.GOOS == "windows" {
		name += ".exe"
	}
	return filepath.Join(binOutDir, name)
}

// mkdir 创建目录及其父目录。
func mkdir(path string) error {
	return os.MkdirAll(path, 0o755)
}

// rm 删除目录或文件，忽略不存在的情况。
func rm(path string) error {
	return os.RemoveAll(path)
}

// runCmd 使用当前进程标准输入输出执行外部命令。
func runCmd(dir, name string, args ...string) error {
	return runCmdEnv(dir, nil, name, args...)
}

// runCmdEnv 在附加环境变量后执行外部命令。
func runCmdEnv(dir string, env map[string]string, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Env = os.Environ()
	for key, value := range env {
		cmd.Env = append(cmd.Env, key+"="+value)
	}
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	return cmd.Run()
}

// platformsLabel 返回发布平台集合的人类可读标签。
func platformsLabel() string {
	parts := make([]string, 0, len(releasePlatforms))
	for _, platform := range releasePlatforms {
		parts = append(parts, platform.GOOS+"/"+platform.GOARCH)
	}
	return strings.Join(parts, ", ")
}

// fatalf 输出错误信息并终止进程。
func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
