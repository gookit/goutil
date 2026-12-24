// Package jsonutil provide some util functions for quick operate JSON data
package jsonutil

import (
	"bytes"
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"text/scanner"
)

// WriteFile write data to JSON file
func WriteFile(filePath string, data any) error {
	jsonBytes, err := json.Marshal(data)
	if err != nil {
		return err
	}
	return os.WriteFile(filePath, jsonBytes, 0664)
}

// WritePretty write pretty data to JSON file
func WritePretty(filePath string, data any) error {
	bs, err := json.MarshalIndent(data, "", "    ")
	if err != nil {
		return err
	}
	return os.WriteFile(filePath, bs, 0664)
}

// ReadFile Read JSON file data
func ReadFile(filePath string, v any) error {
	file, err := os.Open(filePath)
	if err != nil {
		return err
	}

	defer file.Close()
	return json.NewDecoder(file).Decode(v)
}

// Pretty JSON string and return
func Pretty(v any) (string, error) {
	out, err := json.MarshalIndent(v, "", "    ")
	return string(out), err
}

// MustPretty data to JSON string, will panic on error
func MustPretty(v any) string {
	out, err := json.MarshalIndent(v, "", "    ")
	if err != nil {
		panic(err)
	}
	return string(out)
}

// Mapping src data(map,struct) to dst struct use json tags.
//
// On src, dst both is struct, equivalent to merging two structures (src should be a subset of dsc)
func Mapping(src, dst any) error {
	bts, err := json.Marshal(src)
	if err != nil {
		return err
	}
	return Decode(bts, dst)
}

// IsJSON check if the string is valid JSON. (Note: uses json.Valid)
func IsJSON(s string) bool {
	if s == "" {
		return false
	}
	return json.Valid([]byte(s))
}

// jsonBounds returns the indexes of the first and last non-whitespace
// bytes in s, or -1, -1 when s is all whitespace. JSON whitespace is
// space, tab, carriage return and line feed.
func jsonBounds(s string) (int, int) {
	lo, hi := 0, len(s)-1
	for lo <= hi && isJSONSpace(s[lo]) {
		lo++
	}
	for hi >= lo && isJSONSpace(s[hi]) {
		hi--
	}
	if lo > hi {
		return -1, -1
	}
	return lo, hi
}

func isJSONSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\r' || c == '\n'
}

// IsJSONFast simple and fast check input is valid JSON array or object.
func IsJSONFast(s string) bool {
	lo, hi := jsonBounds(s)
	if hi-lo < 1 {
		return false
	}

	// object
	if s[lo] == '{' {
		return isJSONObject(s, lo, hi)
	}

	// array
	return s[lo] == '[' && s[hi] == ']'
}

// IsArray check if the string is valid JSON array.
func IsArray(s string) bool {
	lo, hi := jsonBounds(s)
	if hi-lo < 1 {
		return false
	}
	return s[lo] == '[' && s[hi] == ']'
}

// IsObject check if the string is valid JSON object.
func IsObject(s string) bool {
	lo, hi := jsonBounds(s)
	if hi-lo < 1 {
		return false
	}
	return isJSONObject(s, lo, hi)
}

// isJSONObject reports whether s[lo:hi+1] looks like a JSON object: it
// starts with '{', ends with '}' and the first key (if any) is quoted.
func isJSONObject(s string, lo, hi int) bool {
	if s[lo] != '{' || s[hi] != '}' {
		return false
	}
	// skip whitespace between '{' and the first key
	i := lo + 1
	for i < hi && isJSONSpace(s[i]) {
		i++
	}
	return i == hi || s[i] == '"'
}

// Match strings and line comments too, so their contents cannot start a block comment.
var jsonMLComments = regexp.MustCompile(`(?s:"(?:\\.|[^"\\])*"|//[^\r\n]*|/\*.*?\*/\s*)`)

// StripComments strip comments for a JSON string
func StripComments(src string) string {
	// multi line comments
	if strings.Contains(src, "/*") {
		src = jsonMLComments.ReplaceAllStringFunc(src, func(s string) string {
			if strings.HasPrefix(s, "/*") {
				return ""
			}
			return s
		})
	}

	// single line comments
	if !strings.Contains(src, "//") {
		return strings.TrimSpace(src)
	}

	// strip inline comments
	var s scanner.Scanner

	// The Go scanner only ends line comments at LF. A literal CR cannot
	// occur inside a valid JSON string, so escaped carriage returns stay intact.
	s.Init(strings.NewReader(strings.ReplaceAll(src, "\r", "\n")))
	s.Filename = "comments"
	// Go rejects some JSON escapes, eg "\/". The token text is still returned,
	// so keep the scanner from printing an error to stderr.
	s.Error = func(*scanner.Scanner, string) {}
	s.Mode ^= scanner.SkipComments // don't skip comments

	buf := new(bytes.Buffer)
	for tok := s.Scan(); tok != scanner.EOF; tok = s.Scan() {
		txt := s.TokenText()
		if !strings.HasPrefix(txt, "//") && !strings.HasPrefix(txt, "/*") {
			buf.WriteString(txt)
			// } else {
			// fmt.Printf("%s: %s\n", s.Position, txt)
		}
	}

	return buf.String()
}
