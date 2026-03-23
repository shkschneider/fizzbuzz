package back

import (
	"bytes"
	"fmt"
)

func fizzbuzz(int1 uint, int2 uint, limit uint, str1 string, str2 string) <-chan string {
	ch := make(chan string)
	go func () {
		defer close(ch)
		for i := uint(1) ; i <= limit ; i++ {
			var buf bytes.Buffer
			if i > 1 {
				fmt.Fprintf(&buf, ",")
			}
			if i % int1 == 0 && i % int2 == 0 {
				fmt.Fprintf(&buf, "%s%s", str1, str2)
			} else if i % int2 == 0 {
				fmt.Fprintf(&buf, "%s", str2)
			} else if i % int1 == 0 {
				fmt.Fprintf(&buf, "%s", str1)
			} else {
				fmt.Fprintf(&buf, "%d", i)
			}
			ch <- buf.String()
		}
	}()
	return ch
}
