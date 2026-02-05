package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

func main() {
	var key [32]byte
	rand.Read(key[:])
	fmt.Println(hex.EncodeToString(key[:]))
}
