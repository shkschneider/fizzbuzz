package backend

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFizz(t *testing.T) {
	s := Fizzbuzz(1, 3, "fizz", "buzz")
	assert.Equal(t, s, "1,2,fizz")
}

func TestBuzz(t *testing.T) {
	s := Fizzbuzz(1, 5, "fizz", "buzz")
	assert.Equal(t, s, "1,2,fizz,4,buzz")
}

func TestFizzBuzz(t *testing.T) {
	s := Fizzbuzz(1, 15, "fizz", "buzz")
	assert.Equal(t, s, "1,2,fizz,4,buzz,fizz,7,8,fizz,buzz,11,fizz,13,14,fizzbuzz")
}
