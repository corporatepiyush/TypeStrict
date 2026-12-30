package main

import (
	"fmt"
	"regexp"
)

const (
	letters = "abcdefghijklmnopqrstuvwxyz"
	digits  = "0123456789"
)

var (
	emailRe    = regexp.MustCompile(`^(?P<user>[a-zA-Z0-9._-]+)@(?P<host>[a-zA-Z0-9_-]+)(?P<subhost>\.?[a-zA-Z0-9_-]*)\.(?P<tld>[a-zA-Z]{2,3})$`)
	usernameRe = regexp.MustCompile(`^(?P<name>[a-z]{6})$`)
	zipValidRe = regexp.MustCompile(`^(?P<digits>[0-9]{1,5})$`)
)

func nextSeed(seed int64) int64 {
	return (seed*48271 + 12345) % 2147483647
}

func main() {
	const n = 50000
	var seed int64 = 1234567

	validEmails := 0
	invalidEmails := 0
	validUsers := 0
	resultChars := 0

	var nameBuf [6]byte
	emailBuf := make([]byte, 0, 32)
	msgBuf := make([]byte, 0, 96)

	for k := 0; k < n; k++ {
		for i := 0; i < 6; i++ {
			seed = nextSeed(seed)
			nameBuf[i] = letters[(seed>>16)%26]
		}
		if usernameRe.Match(nameBuf[:]) {
			validUsers++
		}
		emailBuf = append(emailBuf[:0], nameBuf[:]...)
		if k%2 != 0 {
			emailBuf = append(emailBuf, "@mac.com"...)
		} else {
			emailBuf = append(emailBuf, "(at)mac.com"...)
		}
		matched := emailRe.Match(emailBuf)
		msgBuf = append(msgBuf[:0], emailBuf...)
		if matched {
			msgBuf = append(msgBuf, " appears to be a valid email address."...)
			validEmails++
		} else {
			msgBuf = append(msgBuf, " does NOT appear to be a valid email address."...)
			invalidEmails++
		}
		resultChars += 1 + len(msgBuf)
	}

	validZips := 0
	invalidZips := 0
	badCharCount := 0

	var numBuf [4]byte
	zipBuf := make([]byte, 0, 16)

	for s := 0; s < n; s++ {
		for i := 0; i < 4; i++ {
			seed = nextSeed(seed)
			numBuf[i] = digits[(seed>>16)%9]
		}
		zipBuf = append(zipBuf[:0], numBuf[:]...)
		if s%2 != 0 {
			zipBuf = append(zipBuf, "xyz"...)
		} else {
			zipBuf = append(zipBuf, '7')
		}
		zipGood := true
		for _, ch := range zipBuf {
			if ch < '0' || ch > '9' {
				zipGood = false
				badCharCount++
				resultChars += 1 + len(zipBuf) + 18
			}
		}
		tooLong := zipGood && len(zipBuf) > 5
		regexOk := zipValidRe.Match(zipBuf)
		finalGood := zipGood && !tooLong && regexOk
		msgBuf = msgBuf[:0]
		if tooLong {
			msgBuf = append(msgBuf, '\n')
			msgBuf = append(msgBuf, zipBuf...)
			msgBuf = append(msgBuf, " is longer than five characters."...)
		} else if finalGood {
			msgBuf = append(msgBuf, '\n')
			msgBuf = append(msgBuf, zipBuf...)
			msgBuf = append(msgBuf, " appears to be a valid ZIP code."...)
		}
		resultChars += len(msgBuf)
		if finalGood {
			validZips++
		} else {
			invalidZips++
		}
	}

	fmt.Printf("%d %d %d %d %d %d %d %d\n",
		validEmails, invalidEmails, validUsers, validZips, invalidZips, badCharCount, resultChars, seed)
}
