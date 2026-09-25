package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/domye/campus/config"
	"github.com/domye/campus/pkg/crypto"
)

func main() {
	if err := config.Init(); err != nil {
		fmt.Fprintln(os.Stderr, "failed to init config:", err)
		os.Exit(1)
	}
	cfg := config.GetConfig()

	crypto.InitKeyPair(cfg.Auth.RSAPrivateKey)
	pubPEM := crypto.GetKeyPair().PublicKeyPEM()

	// 转为单行，用 \n 分隔，适合写入 .env
	oneLine := strings.ReplaceAll(pubPEM, "\n", "\\n")
	fmt.Println(oneLine)
}
