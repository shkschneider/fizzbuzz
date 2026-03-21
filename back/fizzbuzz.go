package back

import (
	"fmt"
	"strings"
)

type FizzBuzz struct {
	Divisor uint
	String  string
}

func fizzbuzz(limit uint, replacements []FizzBuzz) string {
	var s = make([]string, 0, limit)
	for i := uint(1); i <= limit; i++ {
		var buf strings.Builder
		for _, r := range replacements {
			if i % r.Divisor == 0 {
				buf.WriteString(r.String)
			}
		}
		if buf.Len() == 0 {
			s = append(s, fmt.Sprintf("%v", i))
		} else {
			s = append(s, buf.String())
		}
	}
	return strings.Join(s, ",")
}
