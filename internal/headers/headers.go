package headers

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
)

type HeaderParseStatus bool

const (
	ParseInit = false
	ParseDone = true
)

var NEW_LINE_SYMBOL = []byte("\r\n")

type Headers map[string]string

func NewHeaders() Headers {
	return make(Headers)
}

func (h Headers) Set(k, v string) {
	k = strings.ToLower(k)
	if _, ok := h.Get(k); ok {
		h[k] = fmt.Sprintf("%v,%v", h[k], v)
	} else {
		h[k] = v
	}
}

func (h Headers) Get(k string) (string, bool) {
	val, ok := h[k]
	return val, ok
}

func (h Headers) Replace(k, v string) {
	h[k] = v
}

func (h Headers) Delete(k string) {
	delete(h, strings.ToLower(k))
}

func (h Headers) isValidName(name []byte) bool {
	const validSpecial = "!#$%&'*+-.^_`|~"
	for _, c := range name {
		isAlpha := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
		isDigit := c >= '0' && c <= '9'
		isSpecial := strings.ContainsRune(validSpecial, rune(c))
		if !isAlpha && !isDigit && !isSpecial {
			return false
		}
	}
	return true
}

func (h Headers) Parse(data []byte) (n int, done HeaderParseStatus, err error) {
	rnSymbolIdx := bytes.Index(data, NEW_LINE_SYMBOL)
	if rnSymbolIdx == -1 {
		return n, ParseInit, nil
	}
	if rnSymbolIdx == 0 {
		return n + 2, ParseDone, nil
	}
	//field-line   = field-name ":" OWS field-value OWS
	fieldLine := bytes.SplitN(data[:rnSymbolIdx], []byte(":"), 2)
	if len(fieldLine) != 2 {
		return n, ParseInit, errors.New("smt got wrong")
	}
	// check the field-name
	if bytes.Contains(fieldLine[0], []byte(" ")) {
		return n, ParseInit, errors.New("the field-name shouldn't have a space before ':'")
	}
	if !h.isValidName(fieldLine[0]) {
		return n, ParseInit, errors.New("the field-name contains an invalid character.")
	}
	fName := strings.ToLower(string(fieldLine[0]))
	fValue := strings.ReplaceAll(string(fieldLine[1]), " ", "")

	h.Set(fName, fValue)
	n += len(data[:rnSymbolIdx]) + len(NEW_LINE_SYMBOL) // coz we've already dropped it

	return n, ParseInit, nil
}
