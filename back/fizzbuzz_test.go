package back

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFizz(t *testing.T) {
	s := fizzbuzz(3, []FizzBuzz {
		FizzBuzz { 3, "fizz" },
		FizzBuzz { 5, "buzz" },
	})
	assert.Equal(t, "1,2,fizz", s)
}

func TestBuzz(t *testing.T) {
	s := fizzbuzz(5, []FizzBuzz {
		FizzBuzz { 3, "fizz" },
		FizzBuzz { 5, "buzz" },
	})
	assert.Equal(t,"1,2,fizz,4,buzz", s)
}

func TestFizzBuzz(t *testing.T) {
	s := fizzbuzz(15, []FizzBuzz {
		FizzBuzz { 3, "fizz" },
		FizzBuzz { 5, "buzz" },
	})
	assert.Equal(t, "1,2,fizz,4,buzz,fizz,7,8,fizz,buzz,11,fizz,13,14,fizzbuzz", s)
}
