package comfunc

import (
	"fmt"
	"strings"
)

// Cmdline build a command line string from args, quoting each arg
// the same way ShellQuote does.
func Cmdline(args []string, binName ...string) string {
	parts := make([]string, 0, len(args)+1)

	if len(binName) > 0 && binName[0] != "" {
		parts = append(parts, ShellQuote(binName[0]))
	}

	for _, a := range args {
		parts = append(parts, ShellQuote(a))
	}
	return strings.Join(parts, " ")
}

// ShellQuote quote a string on contains ', ", SPACE or a shell
// metacharacter. refer strconv.Quote()
func ShellQuote(a string) string {
	if a == "" {
		return `""`
	}

	// use quote char
	var quote byte

	// has double quote
	if pos := strings.IndexByte(a, '"'); pos > -1 {
		if !checkNeedQuote(a, pos, '"') {
			return a
		}

		quote = '\''
	} else if pos := strings.IndexByte(a, '\''); pos > -1 {
		// single quote
		if !checkNeedQuote(a, pos, '\'') {
			return a
		}
		quote = '"'
	} else if strings.ContainsAny(a, " \t") {
		quote = '"'
	} else if strings.ContainsAny(a, shellMeta) {
		// A shell metacharacter needs no space to act: a bare $HOME
		// expands, a;b runs two commands, *.go globs. Single quotes
		// keep every one of them literal.
		quote = '\''
	}

	// no quote char OR not need quote
	if quote == 0 {
		return a
	}

	// Double quotes still let a shell expand $ and backticks, so an
	// arg holding either one has to be single quoted instead.
	if quote == '"' && strings.ContainsAny(a, "$`") {
		quote = '\''
	}

	if quote == '\'' {
		// A single quote cannot appear inside single quotes. Close
		// the quoted part, add an escaped quote and reopen it, so an
		// arg holding both quote chars survives: a"b'c -> 'a"b'\''c'
		return "'" + strings.ReplaceAll(a, "'", `'\''`) + "'"
	}
	return fmt.Sprintf("%c%s%c", quote, a, quote)
}

// shellMeta holds the characters a shell acts on even without a space:
// $HOME expands, a;b runs two commands, *.go globs.
const shellMeta = "$`;&|<>()\n\r\\*?~#{}[]!"

func checkNeedQuote(a string, pos int, char byte) bool {
	// end with char. eg: "
	lastIsQ := a[len(a)-1] == char

	// start with char. eg: "
	if pos == 0 {
		if lastIsQ {
			// eg: `"a";id;"b"` is more than one quoted part, and the
			// part between them is bare shell syntax
			return strings.Count(a, string(char)) > 2
		}

		if pos1 := strings.IndexByte(a[pos+1:], char); pos1 > -1 {
			// eg: `"one two" three four`
			lastS := a[pos1+pos+1:]
			if !strings.ContainsAny(lastS, " "+shellMeta) {
				return false
			}
		}
	} else {
		startS := a[:pos]

		// eg: `--one="two three"`
		if lastIsQ && !strings.ContainsAny(startS, " "+shellMeta) {
			return false
		}
	}

	return true
}
