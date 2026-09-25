package main

import (
	"fmt"

	"github.com/domye/campus/pkg/crypto"
)

func main() {
	privPEM, pubPEM, err := crypto.GenerateKeyPairPEM()
	if err != nil {
		panic(err)
	}

	fmt.Println("=== RSA Private Key (放入 config.toml [auth].rsa_private_key) ===")
	fmt.Println(privPEM)
	fmt.Println("=== RSA Public Key (前端会自动获取，无需配置) ===")
	fmt.Println(pubPEM)
}
