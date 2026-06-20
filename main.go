package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"example_crypto/rsautil"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintf(os.Stderr, "Usage: %s <nickname> <zero_count>\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Example: %s Alice 4\n", os.Args[0])
		os.Exit(1)
	}

	nickname := os.Args[1]
	zeroCount, err := strconv.Atoi(os.Args[2])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: zero_count must be an integer: %v\n", err)
		os.Exit(1)
	}
	if zeroCount <= 0 {
		fmt.Fprintf(os.Stderr, "Error: zero_count must be a positive integer\n")
		os.Exit(1)
	}

	// 1. POW mining
	content, _ := runPoW(nickname, zeroCount)

	// 2. RSA sign/verify on the POW result
	runRSASignVerify(content)
}

func runPoW(nickname string, zeroCount int) (content string, hashHex string) {
	prefix := strings.Repeat("0", zeroCount)

	fmt.Printf("🔍 Mining for hash with %d leading zero(s)...\n", zeroCount)
	fmt.Printf("   Nickname: %s\n", nickname)
	fmt.Printf("   Target prefix: %s\n\n", prefix)

	nonce := 0
	start := time.Now()

	for {
		content = fmt.Sprintf("%s%d", nickname, nonce)
		hash := sha256.Sum256([]byte(content))
		hashHex = hex.EncodeToString(hash[:])

		if strings.HasPrefix(hashHex, prefix) {
			elapsed := time.Since(start)
			fmt.Printf("✅ Success!\n")
			fmt.Printf("   Time elapsed:   %s\n", elapsed)
			fmt.Printf("   Nonce:          %d\n", nonce)
			fmt.Printf("   Content (Hash input): %s\n", content)
			fmt.Printf("   Hash (SHA256):  %s\n\n", hashHex)
			return
		}

		nonce++

		// Progress indicator every 100k attempts
		if nonce%100000 == 0 {
			elapsed := time.Since(start)
			fmt.Printf("   ... tried %d nonces in %s (current: %s)\n", nonce, elapsed, content)
		}
	}
}

func runRSASignVerify(data string) {
	fmt.Println("===== RSA 非对称加密签名验签演示 =====")
	fmt.Printf("待签名数据: %s\n\n", data)

	// 生成 RSA 公私钥对
	fmt.Println("🔑 生成 RSA 2048 公私钥对...")
	pri, pub, err := rsautil.GenRsaKeyPair()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error generating RSA key pair: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("   公私钥对生成成功！")
	fmt.Printf("   公钥: %x\n\n", pub)

	// 私钥签名
	fmt.Println("✍️  使用私钥对数据进行签名...")
	sig, err := rsautil.RsaSign(pri, []byte(data))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error signing data: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("   签名 (HEX): %x\n\n", sig)

	// 公钥验签 — 正常数据
	fmt.Println("🔍 使用公钥验证签名...")
	ok := rsautil.RsaVerify(pub, []byte(data), sig)
	fmt.Printf("   正常数据验签结果: %t ✅\n\n", ok)

	// 公钥验签 — 篡改数据
	tampered := data + "_tampered"
	fmt.Printf("🔍 使用公钥验证篡改后的数据...\n")
	okTampered := rsautil.RsaVerify(pub, []byte(tampered), sig)
	fmt.Printf("   篡改数据验签结果: %t ❌ (预期为 false)\n", okTampered)

	if ok && !okTampered {
		fmt.Println("\n🎉 RSA 签名验签演示完成！签名有效，篡改检测正常。")
	}
}
