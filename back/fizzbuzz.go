package back

import (
	"fmt"
	"strings"
)

// TODO fizzbuzz(limit, []replacements)
func fizzbuzz(int1 uint, int2 uint, limit uint, str1 string, str2 string) string {
	var s = make([]string, 0, limit)
	for i := uint(1) ; i <= limit ; i++ {
		if i % int1 == 0 && i % int2 == 0 {
			s = append(s, str1 + str2)
		} else if i % int2 == 0 {
			s = append(s, str2)
		} else if i % int1 == 0 {
			s = append(s, str1)
		} else {
			s = append(s, fmt.Sprintf("%v", i))
		}
	}
	return strings.Join(s, ",")
}
