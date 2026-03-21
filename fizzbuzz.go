package main

import (
	"fmt"
	"strings"
)

// this is just an algorithmic implementation
// assumes inputs are valid
func fizzbuzz(int1 uint, int2 uint, str1 string, str2 string) string {
	var buf strings.Builder
	for i := int1 ; i <= int2 ; i++ {
		if i > int1 {
			buf.WriteString(",")
		}
		if i % 15 == 0 {
			buf.WriteString(str1 + str2)
		} else if i % 5 == 0 {
			buf.WriteString(str2)
		} else if i % 3 == 0 {
			buf.WriteString(str1)
		} else {
			buf.WriteString(fmt.Sprintf("%v", i))
		}
	}
	buf.WriteString("\n")
	return buf.String()
}
