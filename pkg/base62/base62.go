package base62

import (
	"errors"
	"strings"
)

const (
	alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	base     = uint64(62)
)

var (
	ErrInvalidBase62String = errors.New("invalid base62 string")
)

// Encode converts an integer to a Base62 string.
func Encode(num uint64) string {
	if num == 0 {
		return string(alphabet[0])
	}

	var chars []byte
	for num > 0 {
		rem := num % base
		chars = append(chars, alphabet[rem])
		num = num / base
	}

	// Reverse the characters
	for i, j := 0, len(chars)-1; i < j; i, j = i+1, j-1 {
		chars[i], chars[j] = chars[j], chars[i]
	}

	return string(chars)
}

// Decode converts a Base62 string back to an integer.
func Decode(str string) (uint64, error) {
	if len(str) == 0 {
		return 0, ErrInvalidBase62String
	}

	var num uint64
	for i := 0; i < len(str); i++ {
		char := str[i]
		idx := strings.IndexByte(alphabet, char)
		if idx == -1 {
			return 0, ErrInvalidBase62String
		}
		num = num*base + uint64(idx)
	}

	return num, nil
}
