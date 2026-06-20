package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintf(os.Stderr, "Usage: %s <nickname> <zero_count>\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Example: %s slmthydesp 4\n", os.Args[0])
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

	runPoW(nickname, zeroCount)
}

func runPoW(nickname string, zeroCount int) {
	prefix := strings.Repeat("0", zeroCount)

	fmt.Printf("🔍 Mining for hash with %d leading zero(s)...\n", zeroCount)
	fmt.Printf("   Nickname: %s\n", nickname)
	fmt.Printf("   Target prefix: %s\n\n", prefix)

	nonce := 0
	start := time.Now()

	for {
		content := fmt.Sprintf("%s%d", nickname, nonce)
		hash := sha256.Sum256([]byte(content))
		hashHex := hex.EncodeToString(hash[:])

		if strings.HasPrefix(hashHex, prefix) {
			elapsed := time.Since(start)
			fmt.Printf("✅ Success!\n")
			fmt.Printf("   Time elapsed:   %s\n", elapsed)
			fmt.Printf("   Nonce:          %d\n", nonce)
			fmt.Printf("   Content (Hash input): %s\n", content)
			fmt.Printf("   Hash (SHA256):  %s\n", hashHex)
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
