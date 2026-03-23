package back

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func collect(int1 uint, int2 uint, limit uint, str1 string, str2 string) string {
	var sb strings.Builder
	ch := fizzbuzz(int1, int2, limit, str1, str2)
	i := 0
	for val := range ch {
		if i == 0 {
			i++
		} else {
			sb.WriteString(",")
		}
		sb.WriteString(val)
	}
	return sb.String()
}

func Test_Back_FizzBuzz_Fizz(t *testing.T) {
	s := collect(3, 5, 3, "fizz", "buzz")
	assert.Equal(t, "1,2,fizz", s)
}

func Test_Back_FizzBuzz_Buzz(t *testing.T) {
	s := collect(3, 5, 5, "fizz", "buzz")
	assert.Equal(t, "1,2,fizz,4,buzz", s)
}

func Test_Back_FizzBuzz_FizzBuzz(t *testing.T) {
	s := collect(3, 5, 15, "fizz", "buzz")
	assert.Equal(t, "1,2,fizz,4,buzz,fizz,7,8,fizz,buzz,11,fizz,13,14,fizzbuzz", s)
}
