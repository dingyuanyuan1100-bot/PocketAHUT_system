package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

const (
	appName             = "campus"
	outputDir           = "out"
	adminDir            = "web/admin"
	frontDir            = "web/front"
	adminDistDir        = "web/admin/dist"
	frontH5DistDir      = "web/front/dist/build/h5"
	frontWeixinDistDir  = "web/front/dist/build/mp-weixin"
	outDistDir          = "out/dist"
	adminOutDir         = "out/dist/admin"
	frontH5OutDir       = "out/dist/front-h5"
	frontWeixinOutDir   = "out/dist/front-weixin"
)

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
	case "deps-admin", "admin-install":
		err = depsAdmin()
	case "deps-front", "front-install":
		err = depsFront()
	case "front-gen-api":
		err = frontGenAPI()
	case "admin-build":
		err = adminBuild()
	case "front-build", "front-build-h5":
		err = frontBuildH5()
	case "front-build-weixin":
		err = frontBuildWeixin()
	case "frontend-build":
		err = frontendBuild()
	case "backend-build", "build":
		err = build()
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
	case "clean-front":
		err = rm(filepath.Join(frontDir, "dist"))
	default:
		printHelp()
		fatalf("unknown target: %s", os.Args[1])
	}

	if err != nil {
		fatalf("%v", err)
	}
}

func printHelp() {
	fmt.Println("Available targets:")
	fmt.Println("  deps               - install all frontend dependencies")
	fmt.Println("  admin-install      - install admin frontend dependencies")
	fmt.Println("  front-install      - install uni-app frontend dependencies")
	fmt.Println("  admin-build        - build admin frontend")
	fmt.Println("  front-build-h5     - build uni-app H5 frontend")
	fmt.Println("  front-build-weixin - build uni-app Weixin frontend")
	fmt.Println("  frontend-build     - build all frontends")
	fmt.Println("  backend-build      - build Go backend")
	fmt.Println("  build              - build admin frontend + Go backend")
	fmt.Println("  build-all          - build all frontends + Go backend")
	fmt.Println("  run                - build admin frontend + Go backend and run it")
	fmt.Println("  test               - run Go tests")
	fmt.Println("  fmt                - run go fmt")
	fmt.Println("  clean              - remove all build outputs")
	fmt.Println("  clean-admin        - remove admin dist")
	fmt.Println("  clean-front        - remove uni-app dist")
}

func deps() error {
	if err := depsAdmin(); err != nil {
		return err
	}
	return depsFront()
}

func depsAdmin() error {
	return runCmd("", "pnpm", "--dir", adminDir, "install")
}

func depsFront() error {
	return runCmd("", "pnpm", "--dir", frontDir, "install")
}

func frontGenAPI() error {
	return runCmd("", "pnpm", "--dir", frontDir, "gen:api")
}

func adminBuild() error {
	return runCmd("", "pnpm", "--dir", adminDir, "build")
}

func frontBuildH5() error {
	return runCmd("", "pnpm", "--dir", frontDir, "build:h5")
}

func frontBuildWeixin() error {
	return runCmd("", "pnpm", "--dir", frontDir, "build:mp-weixin")
}

func frontendBuild() error {
	if err := adminBuild(); err != nil {
		return err
	}
	if err := frontBuildH5(); err != nil {
		return err
	}
	return frontBuildWeixin()
}

func build() error {
	if err := adminBuild(); err != nil {
		return err
	}
	if err := mkdir(outputDir); err != nil {
		return err
	}
	return runCmd("", "go", "build", "-o", appBinary(), ".")
}

func buildAll() error {
	if err := frontendBuild(); err != nil {
		return err
	}
	if err := mkdir(outDistDir); err != nil {
		return err
	}
	if err := runCmd("", "go", "build", "-o", appBinary(), "."); err != nil {
		return err
	}
	if err := cpdir(adminDistDir, adminOutDir); err != nil {
		return err
	}
	if err := cpdir(frontH5DistDir, frontH5OutDir); err != nil {
		return err
	}
	return cpdir(frontWeixinDistDir, frontWeixinOutDir)
}

func runApp() error {
	if err := build(); err != nil {
		return err
	}
	return runCmd("", appBinary())
}

func appBinary() string {
	name := appName
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return filepath.Join(outputDir, name)
}

func mkdir(path string) error {
	return os.MkdirAll(path, 0o755)
}

func rm(path string) error {
	return os.RemoveAll(path)
}

func cpdir(src, dst string) error {
	return runCmd("", "go", "run", "./build/fsops", "cpdir", src, dst)
}

func runCmd(dir, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	return cmd.Run()
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
