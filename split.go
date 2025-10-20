package piscine

import (
	"bytes"
)

func ConvertBase(nbr, baseFrom, baseTo string) string {
	var result bytes.Buffer

	var digitChar byte = 'A'

	result.WriteRune(rune(digitChar))

	return result.String()
}
