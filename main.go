package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println(ValidateBase("17253", 8))
}
func ValidateBase(num string, base int) bool {
	digits := "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	allowed := digits[:base]
	for _, ch := range num {
		upperCh := strings.ToUpper(string(ch))
		if !strings.Contains(allowed, upperCh) {
			return false
		}
	}
	return true
}
