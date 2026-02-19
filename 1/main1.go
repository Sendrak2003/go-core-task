package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

func printTypes(values *[]any) error {
	if values == nil {
		return fmt.Errorf("values pointer is nil")
	}
	if len(*values) == 0 {
		return fmt.Errorf("values slice is empty")
	}

	for _, v := range *values {
		fmt.Printf("\nValue %v Type %T\n ", v, v)
	}
	return nil
}

func mystrconvandcancat(values *[]any) (string, error) {
	if values == nil {
		return "", fmt.Errorf("values pointer is nil")
	}
	if len(*values) == 0 {
		return "", fmt.Errorf("values slice is empty")
	}

	var builder strings.Builder
	builder.Grow(len(*values))
	for _, v := range *values {
		builder.WriteString(fmt.Sprint(v))
	}
	return builder.String(), nil
}

func convertToRune(str *string) ([]rune, error) {
	if str == nil {
		return nil, fmt.Errorf("string pointer is nil")
	}
	if *str == "" {
		return nil, fmt.Errorf("string is empty")
	}

	resRunes := []rune(*str)
	return resRunes, nil
}

func hashRunesWithSalt(runes *[]rune, salt *string) (string, error) {
	if runes == nil {
		return "", fmt.Errorf("runes pointer is nil")
	}
	if len(*runes) == 0 {
		return "", fmt.Errorf("runes slice is empty")
	}
	if salt == nil {
		return "", fmt.Errorf("salt pointer is nil")
	}
	if *salt == "" {
		return "", fmt.Errorf("salt is empty")
	}

	var str = string(*runes)
	var middle = len(str) / 2
	var saltedStr = str[middle:] + *salt + str[:middle]
	var hashData = sha256.Sum256([]byte(saltedStr))
	return hex.EncodeToString(hashData[:]), nil
}

func main() {
	fmt.Println("task 1")

	var values = []any{
		25,
		031,
		0x19,
		3.14,
		"hello",
		true,
		complex64(2 + 3i),
	}
	fmt.Print("Sub Task 1 \n")
	if err := printTypes(&values); err != nil {
		fmt.Printf("printTypes error: %v\n", err)
		return
	}

	fmt.Print("---------------------\n")
	fmt.Print("Sub Task 2 \n")
	str, err := mystrconvandcancat(&values)
	if err != nil {
		fmt.Printf("mystrconvandcancat error: %v\n", err)
		return
	}
	fmt.Println(str)

	fmt.Print("---------------------\n")
	fmt.Print("Sub Task 3 \n")
	runes, err := convertToRune(&str)
	if err != nil {
		fmt.Printf("convertToRun error: %v\n", err)
		return
	}
	fmt.Println("Runes:", runes)

	var salt = string("go-2024")
	hash, err := hashRunesWithSalt(&runes, &salt)
	if err != nil {
		fmt.Printf("hashRunesWithSalt error: %v\n", err)
		return
	}
	fmt.Print("---------------------\n")
	fmt.Print("Sub Task 4 \n")
	fmt.Printf("SHA256 With Salt:%s\n", hash)
}
