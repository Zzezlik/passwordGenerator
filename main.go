package main

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"os"
	"strconv"
)

func passwordGenerate(length int) (string, error) {
	charset := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	password := make([]byte, length)

	for i := range password {
		num, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			fmt.Printf("[!] Error: %v", err)
			return "", err
		}

		password[i] = charset[num.Int64()]

		// fmt.Printf("Value: %v\n, %v\n", i, num)

	}

	fmt.Printf("[?] Password Bytes: %v\n[?] Charset: %v\n", password, charset)
	return string(password), nil
}

func main() {
	if len(os.Args) < 2 {
		fmt.Printf("\n[!] Error: No argument given\n")
		fmt.Printf("\n[?] Help:\n    Expample: go run main.go <arg>\n")
		fmt.Printf("    <arg> = length, example 8, then password would generate 8 characters length password\n")
		return
	}

	// var length int

	// for _, v := range os.Args[1] {
	// 	length = v
	// 	fmt.Printf("Value: %v", v)
	// }
	// fmt.Printf("\nValue: %v\n", os.Args[1])

	length, errArg := strconv.Atoi(os.Args[1])

	pass, errGen := passwordGenerate(length)
	if errArg != nil {
		fmt.Printf("\n[!] Error: %v\n", errArg)
	}
	if errGen != nil {
		fmt.Printf("\n[!] Error: %v\n", errGen)
	}
	fmt.Printf("[?] Length: %d\n", length)
	fmt.Printf("[+] Password: %v\n", pass)
}
