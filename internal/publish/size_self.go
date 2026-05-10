package publish

import "strconv"

// SizeCountingOwnSize returns the total byte length of a JSON document, given
// the byte length `x` excluding the size field's value, accounting for the
// number of digits required to encode the size itself.
//
// Mirrors com.pennsieve.publish.Publish.sizeCountingOwnSize. Solves the
// fixed-point problem: the number we write must equal the document's actual
// size, but adding more digits grows the document, which may add another
// digit, ad infinitum.
func SizeCountingOwnSize(x int) int {
	guess := x + strlen(x)
	if strlen(guess) > strlen(x) {
		return guess + 1
	}
	return guess
}

func strlen(x int) int {
	return len(strconv.Itoa(x))
}
