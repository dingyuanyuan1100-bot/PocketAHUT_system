package main

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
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
	// statusDir 状态监控前端项目目录。
	statusDir = "web/status"
	// statusDistDir 状态监控前端构建产物目录。
	statusDistDir = "web/status/dist"
	// assetsWebDir Go 嵌入资源中的前端构建产物根目录。
	assetsWebDir = "assets/web"
	// assetsAdminDistDir Go 嵌入资源中的管理后台构建产物目录。
	assetsAdminDistDir = "assets/web/admin/dist"
	// assetsStatusDistDir Go 嵌入资源中的状态监控构建产物目录。
	assetsStatusDistDir = "assets/web/status/dist"
)

const (
	// 交叉编译目标的 OS/ARCH 取值：发布矩阵与平台判断共用，避免重复字面量（goconst 门槛）。
	osLinux   = "linux"
	osDarwin  = "darwin"
	osWindows = "windows"
	archAMD64 = "amd64"
	archARM64 = "arm64"
)

// targetPlatform 表示一个 Go 交叉编译目标平台。
type targetPlatform struct {
	GOOS   string
	GOARCH string
}

// releasePlatforms 定义发布时需要输出的目标平台集合。
var releasePlatforms = []targetPlatform{
	{GOOS: osLinux, GOARCH: archAMD64},
	{GOOS: osLinux, GOARCH: archARM64},
	{GOOS: osDarwin, GOARCH: archARM64},
	{GOOS: osDarwin, GOARCH: archAMD64},
	{GOOS: osWindows, GOARCH: archARM64},
	{GOOS: osWindows, GOARCH: archAMD64},
}

// main 解析构建目标并分发到对应的构建任务。
//nolint:cyclop,funlen // CLI 子命令分发表：复杂度与语句数都等于子命令数量，改写为 map 会让 help/default 等异构分支变得不直观。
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
	case "status-install":
		err = depsStatus()
	case "status-build":
		err = statusBuild()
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
		err = test()
	case "fmt":
		err = runCmd("go", "fmt", "./...")
	case "clean":
		err = rm(outputDir)
	case "clean-admin":
		err = rm(adminDistDir)
	case "clean-frontends":
		err = cleanFrontends()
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
	fmt.Println("  deps               - install build dependencies (both frontends)")
	fmt.Println("  admin-install      - install admin frontend dependencies")
	fmt.Println("  admin-build        - build admin frontend")
	fmt.Println("  status-install     - install status frontend dependencies")
	fmt.Println("  status-build       - build status frontend")
	fmt.Println("  backend-build      - build Go backend")
	fmt.Println("  linux              - build both frontends + linux/amd64 backend")
	fmt.Printf("  backend-build-cross - build Go backend for release platforms (%s)\n", platformsLabel())
	fmt.Println("  build              - build both frontends + Go backend")
	fmt.Println("  build-all          - build both frontends + cross-compiled Go backends")
	fmt.Println("  run                - build both frontends + Go backend and run it")
	fmt.Println("  test               - run Go tests")
	fmt.Println("  fmt                - run go fmt")
	fmt.Println("  clean              - remove all build outputs")
	fmt.Println("  clean-admin        - remove admin dist")
	fmt.Println("  clean-frontends    - remove both frontends dist")
}

// ensureEmbedDist 保证前端 embed 目录存在：assets/web/admin|status/dist 被 .gitignore 忽略
// 而缺失（干净 checkout），会导致 //go:embed 编译失败（cmd/server 依赖）。
// 缺失时创建含占位 index.html 的目录，使编译通过；本地真实构建产物存在则跳过。
// 注意：embed 路径相对 assets/ 包目录，实际目录是 assets/web/*/dist，不是仓库根 web/。
func ensureEmbedDist() {
	for _, dir := range []string{"assets/web/admin/dist", "assets/web/status/dist"} {
		if _, err := os.Stat(filepath.Join(dir, "index.html")); err == nil {
			continue
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			fmt.Printf("⚠ 创建 %s 失败: %v\n", dir, err)
			continue
		}
		placeholder := "<html><body>placeholder</body></html>"
		if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte(placeholder), 0o644); err != nil {
			fmt.Printf("⚠ 写入 %s/index.html 失败: %v\n", dir, err)
		} else {
			fmt.Printf("⚠ %s 缺失，已创建占位（前端未构建，仅用于编译通过）\n", dir)
		}
	}
}

// test 运行全量单测并执行覆盖率门禁（make test 入口）。
// 优先启用 -race；仅当 race 构建失败（本机 32 位 gcc 不支持 64 位模式）时降级为非 race 补跑，
// 保证 make test 一键可跑；测试失败或 data race 检测失败必须原样上抛，避免降级掩盖真实问题。
// CI 64 位环境可直接执行 race，降级分支不会触发。
func test() error {
	ensureEmbedDist()
	stderr, err := runCmdCapture("", nil, "go", "test", "./...", "-race", "-cover", "-coverprofile=cover.out")
	if err != nil {
		if !isRaceBuildFailure(stderr) {
			return err // 测试失败 / data race，不降级
		}
		fmt.Println("⚠ -race 构建失败，降级为非 race 运行（本机 32 位 gcc 限制，CI 仍执行 race）")
		if err := runCmd("go", "test", "./...", "-cover", "-coverprofile=cover.out"); err != nil {
			return err
		}
	}
	return runCmd("go", "run", "./scripts/test/cover_gate.go", "cover.out")
}

// deps 安装当前构建流程所需依赖（admin + status 前端）。
func deps() error {
	if err := depsAdmin(); err != nil {
		return err
	}
	return depsStatus()
}

// depsAdmin 安装管理后台前端依赖。
func depsAdmin() error {
	return runCmd("pnpm", "--dir", adminDir, "install")
}

// depsStatus 安装状态监控前端依赖。
func depsStatus() error {
	return runCmd("pnpm", "--dir", statusDir, "install")
}

// adminBuild 构建管理后台前端静态资源并压缩。
func adminBuild() error {
	if err := runCmd("pnpm", "--dir", adminDir, "build"); err != nil {
		return err
	}
	return compressDist(adminDistDir)
}

// statusBuild 构建状态监控前端静态资源并压缩。
func statusBuild() error {
	if err := runCmd("pnpm", "--dir", statusDir, "build"); err != nil {
		return err
	}
	return compressDist(statusDistDir)
}

// buildFrontends 构建两个前端静态资源。
func buildFrontends() error {
	if err := adminBuild(); err != nil {
		return err
	}
	if err := statusBuild(); err != nil {
		return err
	}
	return syncFrontendAssets()
}

// build 构建两个前端 + 当前平台的后端可执行文件。
func build() error {
	if err := buildFrontends(); err != nil {
		return err
	}
	if err := mkdir(outputDir); err != nil {
		return err
	}
	return runCmd("go", "build", "-o", appBinary(), "./cmd/server")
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
		if err := runCmdEnv("", env, "go", "build", "-o", output, "./cmd/server"); err != nil {
			return err
		}
	}

	return nil
}

// buildLinux 构建两个前端 + linux/amd64 后端二进制。
func buildLinux() error {
	if err := buildFrontends(); err != nil {
		return err
	}
	if err := mkdir(outputDir); err != nil {
		return err
	}
	output := filepath.Join(outputDir, appName+"-linux-amd64")
	env := map[string]string{
		"CGO_ENABLED": "0",
		"GOOS":        osLinux,
		"GOARCH":      archAMD64,
	}
	return runCmdEnv("", env, "go", "build", "-ldflags", "-s -w", "-o", output, "./cmd/server")
}

// buildAll 构建两个前端并生成全部后端发布产物。
func buildAll() error {
	if err := buildFrontends(); err != nil {
		return err
	}
	if err := buildCross(); err != nil {
		return err
	}
	return nil
}

// runApp 构建两个前端 + 当前平台产物后直接运行。
func runApp() error {
	if err := build(); err != nil {
		return err
	}
	return runCmd(appBinary())
}

// appBinary 返回当前平台默认输出的后端可执行文件路径。
func appBinary() string {
	name := appName
	if runtime.GOOS == osWindows {
		name += ".exe"
	}
	return filepath.Join(outputDir, name)
}

// crossBinary 返回指定平台的交叉编译输出路径。
func crossBinary(platform targetPlatform) string {
	name := fmt.Sprintf("%s-%s-%s", appName, platform.GOOS, platform.GOARCH)
	if platform.GOOS == osWindows {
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

// cleanFrontends 清理两个前端的构建产物。
func cleanFrontends() error {
	if err := rm(adminDistDir); err != nil {
		return err
	}
	if err := rm(statusDistDir); err != nil {
		return err
	}
	return rm(assetsWebDir)
}

// syncFrontendAssets 将前端构建产物同步到 assets 包，供 go:embed 使用。
func syncFrontendAssets() error {
	if err := copyDir(adminDistDir, assetsAdminDistDir); err != nil {
		return fmt.Errorf("sync admin assets: %w", err)
	}
	if err := copyDir(statusDistDir, assetsStatusDistDir); err != nil {
		return fmt.Errorf("sync status assets: %w", err)
	}
	return nil
}

// copyDir 递归复制目录，目标目录会先被清空。
func copyDir(src, dst string) error {
	if err := rm(dst); err != nil {
		return err
	}
	return filepath.WalkDir(src, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return mkdir(target)
		}
		return copyFile(path, target)
	})
}

// copyFile 复制单个文件并保留文件权限。
func copyFile(src, dst string) error {
	info, err := os.Stat(src)
	if err != nil {
		return err
	}
	if err := mkdir(filepath.Dir(dst)); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, info.Mode())
	if err != nil {
		return err
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Close()
}

// compressDist 将目录下所有非 .gz/.html 文件 gzip 压缩并替换原文件。
func compressDist(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("read dist dir %s: %w", dir, err)
	}

	for _, entry := range entries {
		path := filepath.Join(dir, entry.Name())
		if entry.IsDir() {
			// 递归处理子目录（如 assets/）
			if err := compressDist(path); err != nil {
				return err
			}
			continue
		}
		if err := compressFile(path); err != nil {
			return err
		}
	}

	return nil
}

// compressFile gzip 压缩单个文件并替换原文件；.gz 与 .html 跳过。
func compressFile(srcPath string) error {
	if strings.HasSuffix(srcPath, ".gz") || strings.HasSuffix(srcPath, ".html") {
		return nil
	}

	gzPath := srcPath + ".gz"

	src, err := os.Open(srcPath)
	if err != nil {
		return fmt.Errorf("open %s: %w", srcPath, err)
	}

	gzFile, err := os.Create(gzPath)
	if err != nil {
		src.Close()
		return fmt.Errorf("create %s: %w", gzPath, err)
	}

	gw := gzip.NewWriter(gzFile)
	gw.Name = filepath.Base(srcPath)

	if _, err := io.Copy(gw, src); err != nil {
		src.Close()
		gzFile.Close()
		return fmt.Errorf("compress %s: %w", srcPath, err)
	}

	src.Close()
	gw.Close()
	gzFile.Close()

	// 压缩成功后删除原始文件
	if err := os.Remove(srcPath); err != nil {
		return fmt.Errorf("remove original %s: %w", srcPath, err)
	}

	fmt.Printf("  ✓ compressed %s\n", srcPath)
	return nil
}

// isRaceBuildFailure 判断输出是否指示 -race 构建失败（而非测试失败/data race）。
// 构建失败时 go test 在 stdout 输出 "FAIL <pkg> [build failed]"；测试失败或 data race 检测失败不含该标记。
// 纯函数，支持并发调用。
func isRaceBuildFailure(out string) bool {
	return strings.Contains(out, "build failed")
}

// runCmd 使用当前进程标准输入输出执行外部命令。
func runCmd(name string, args ...string) error {
	return runCmdEnv("", nil, name, args...)
}

// runCmdCapture 执行命令，捕获 stdout+stderr（同时回显到当前终端）并返回合并内容，
// 供调用方按输出区分失败类型（如 race 构建失败 vs 测试失败）。
// 注意：go test 的包结果/"[build failed]" 标记输出到 stdout，编译错误输出到 stderr，需合并捕获。
// 支持并发调用：无共享可变状态。
func runCmdCapture(dir string, env map[string]string, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Env = os.Environ()
	for key, value := range env {
		cmd.Env = append(cmd.Env, key+"="+value)
	}
	var buf bytes.Buffer
	cmd.Stdout = io.MultiWriter(os.Stdout, &buf)
	cmd.Stderr = io.MultiWriter(os.Stderr, &buf)
	cmd.Stdin = os.Stdin
	err := cmd.Run()
	return buf.String(), err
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
