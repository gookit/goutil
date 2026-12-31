package cliutil

import (
	"io"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gookit/goutil/x/ccolor"
	"github.com/gookit/goutil/x/termenv"
)

// the global input output stream
var (
	// Input global input stream
	Input io.Reader = os.Stdin
	// Output global output stream
	Output io.Writer = os.Stdout
)

// ReadInput read user input form Stdin
func ReadInput(question string) (string, error) {
	if len(question) > 0 {
		ccolor.Info.Fprint(Output, question)
	}

	answer, err := readInputLine()
	if err == io.EOF { // no input
		err = nil
	}
	return answer, err
}

// readInputLine reads one line from Input and trims the spaces around it.
func readInputLine() (string, error) {
	line, err := readRawLine()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(line)), nil
}

// readRawLine reads one line from Input, with its line end. It does not read ahead,
// so the following lines are still there for the next call. eg: on input is a pipe
func readRawLine() ([]byte, error) {
	var line []byte
	buf := make([]byte, 1)

	for {
		if _, err := io.ReadFull(Input, buf); err != nil {
			// the last line may have no line end
			if err == io.EOF && len(line) > 0 {
				break
			}
			return line, err
		}

		line = append(line, buf[0])
		if buf[0] == '\n' {
			break
		}
	}
	return line, nil
}

// ReadLine read first line from user input.
//
// Usage:
//
//	in := cliutil.ReadLine("")
//	ans, _ := cliutil.ReadLine("your name?")
func ReadLine(question string) (string, error) {
	if len(question) > 0 {
		ccolor.Info.Fprint(Output, question)
	}

	return readInputLine()
}

// ReadInt read input value as int
func ReadInt(question string) (int, error) {
	answer, err := ReadLine(question)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(answer)
}

// ReadFirst read first char
//
// Usage:
//
//	ans, _ := cliutil.ReadFirst("continue?[y/n] ")
func ReadFirst(question string) (string, error) {
	answer, err := ReadFirstByte(question)
	return string(answer), err
}

// ReadFirstByte read first byte char of a line, the rest of the line is dropped.
//
// Usage:
//
//	ans, _ := cliutil.ReadFirstByte("continue?[y/n] ")
func ReadFirstByte(question string) (byte, error) {
	if len(question) > 0 {
		ccolor.Info.Fprint(Output, question)
	}

	line, err := readRawLine()
	if len(line) == 0 {
		return 0, err
	}
	return line[0], nil
}

// ReadFirstRune read first rune char of a line, the rest of the line is dropped.
func ReadFirstRune(question string) (rune, error) {
	if len(question) > 0 {
		ccolor.Info.Fprint(Output, question)
	}

	line, err := readRawLine()
	if len(line) == 0 {
		return 0, err
	}

	answer, _ := utf8.DecodeRune(line)
	return answer, nil
}

// ReadAsBool check user inputted answer is right
//
// Usage:
//
//	ok := ReadAsBool("are you OK? [y/N]", false)
func ReadAsBool(tip string, defVal bool) bool {
	fChar, err := ReadFirstByte(tip)
	// only a line end: no answer is given
	if err == nil && fChar != 0 && fChar != '\n' && fChar != '\r' {
		return ByteIsYes(fChar)
	}
	return defVal
}

// Confirm with user input
func Confirm(tip string, defVal ...bool) bool {
	var defV bool
	mark := " [y/N]: "

	if len(defVal) > 0 && defVal[0] {
		defV = true
		mark = " [Y/n]: "
	}

	return ReadAsBool(tip+mark, defV)
}

// InputIsYes answer: yes, y, Yes, Y
func InputIsYes(ans string) bool {
	return len(ans) > 0 && (ans[0] == 'y' || ans[0] == 'Y')
}

// ByteIsYes answer: yes, y, Yes, Y
func ByteIsYes(ans byte) bool {
	return ans == 'y' || ans == 'Y'
}

// ReadPassword from console terminal
func ReadPassword(question ...string) string {
	return termenv.ReadPassword(question...)
}
