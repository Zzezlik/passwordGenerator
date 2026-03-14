package main

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"os"
	"strconv"
	"bufio"
	"strings"
)

func passwordGenerate(length int, charset string) (string, error) {
	password := make([]byte, length)
	for i := range password {
		num, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			return "", err
		}
		password[i] = charset[num.Int64()]
	}
	return string(password), nil
}

func main() {
		
	scanner := bufio.NewScanner(os.Stdin)
	var length int

	// for _, v := range os.Args[1] {
	// 	length = v
	// 	fmt.Printf("Value: %v", v)
	// }
	// fmt.Printf("\nValue: %v\n", os.Args[1])
	if len(os.Args) < 2 {
		fmt.Print("Type Length: ")
		if scanner.Scan() {
			var err error
			length, err = strconv.Atoi(scanner.Text())
			if err != nil || length <= 0 {
				fmt.Printf("\n[!] Error: %v\n", err)
				return
			}
		}
	} else {
		length, _ = strconv.Atoi(os.Args[1])
	}
	smallChars := "abcdefghijklmnopqrstuvwxyz"
	finalCharset := ""
	ask := func(question string, chars string) {
		fmt.Printf("%s (y/n): ", question)
		if scanner.Scan() {
			input := strings.ToLower(strings.TrimSpace(scanner.Text()))
			if input == "y" || input == "yes" || input == "1" || input == "true" {
				finalCharset += chars
			}
		}
	}
	ask("Use small case in password? (abc)", "abcdefghijklmnopqrstuvwxyz")
	ask("Use big case in password? (ABC)", "ABCDEFGHIJKLMNOPQRSTUVWXYZ")
	ask("Use number chars in password? (123)", "0123456789")
	ask("Use special chars in password? (!@#)", "!@#$%^&*()_+")

	if finalCharset == "" {
		fmt.Println("[?] No charset selected, using small letters by default.")
		finalCharset = smallChars
	}
	pass, errGen := passwordGenerate(length, finalCharset)
	
	if errGen != nil {
		fmt.Printf("\n[!] Error: %v\n", errGen)
	}
	fmt.Printf("[?] Length: %d\n", length)
	fmt.Printf("[+] Password: %v\n", pass)
}
