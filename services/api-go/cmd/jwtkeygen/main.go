// Команда jwtkeygen печатает новую пару ключей Ed25519 для подписи access JWT (E9):
//
//	go run ./cmd/jwtkeygen >> ../../.env
//
// JWT_PRIVATE_KEY (seed, 32 байта, base64) получает только auth-service; JWT_PUBLIC_KEY —
// шлюз и остальные сервисы. Ключи генерируются из crypto/rand и никуда, кроме stdout, не пишутся.
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"os"
)

func main() {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		fmt.Fprintln(os.Stderr, "jwtkeygen:", err)
		os.Exit(1)
	}
	fmt.Printf("JWT_PRIVATE_KEY=%s\n", base64.StdEncoding.EncodeToString(priv.Seed()))
	fmt.Printf("JWT_PUBLIC_KEY=%s\n", base64.StdEncoding.EncodeToString(pub))
}
