package lex

type Mode int

const (
	Comments Mode = iota
	CommentsAndStrings
)

var keywordsBeforeRegex = map[string]bool{
	"return": true, "typeof": true, "case": true, "do": true, "else": true, "in": true, "of": true,
	"new": true, "delete": true, "void": true, "throw": true, "yield": true, "await": true, "instanceof": true,
}

func BlankJS(src []byte, mode Mode) []byte {
	out := make([]byte, len(src))
	copy(out, src)
	blankStrings := mode == CommentsAndStrings
	blank := func(from, to int) {
		for k := from; k < to && k < len(out); k++ {
			if out[k] != '\n' {
				out[k] = ' '
			}
		}
	}
	var templates []int
	prev := byte(0)
	word := ""
	i := 0
	n := len(src)
	inTemplate := false
	for i < n {
		if inTemplate {
			start := i
			for i < n {
				c := src[i]
				if c == '\\' {
					i += 2
					continue
				}
				if c == '`' {
					if blankStrings {
						blank(start, i)
					}
					i++
					inTemplate = false
					prev = '`'
					word = ""
					break
				}
				if c == '$' && i+1 < n && src[i+1] == '{' {
					if blankStrings {
						blank(start, i)
					}
					i += 2
					templates = append(templates, 1)
					inTemplate = false
					prev = '{'
					word = ""
					break
				}
				i++
			}
			if inTemplate && blankStrings {
				blank(start, n)
			}
			continue
		}
		c := src[i]
		switch {
		case c == '/' && i+1 < n && src[i+1] == '/':
			start := i
			for i < n && src[i] != '\n' {
				i++
			}
			blank(start, i)
			continue
		case c == '/' && i+1 < n && src[i+1] == '*':
			start := i
			i += 2
			for i < n && (src[i] != '*' || i+1 >= n || src[i+1] != '/') {
				i++
			}
			i += 2
			if i > n {
				i = n
			}
			blank(start, i)
			continue
		case c == '"' || c == '\'':
			i++
			start := i
			for i < n && src[i] != c && src[i] != '\n' {
				if src[i] == '\\' {
					i++
				}
				i++
			}
			if i > n {
				i = n
			}
			if blankStrings {
				blank(start, i)
			}
			if i < n && src[i] == c {
				i++
			}
			prev = c
			word = ""
			continue
		case c == '`':
			i++
			inTemplate = true
			continue
		case c == '/' && regexAllowed(prev, word):
			i++
			start := i
			inClass := false
		scan:
			for i < n && src[i] != '\n' {
				switch ch := src[i]; {
				case ch == '\\':
					i += 2
					continue
				case ch == '[':
					inClass = true
				case ch == ']':
					inClass = false
				case ch == '/' && !inClass:
					break scan
				}
				i++
			}
			if i > n {
				i = n
			}
			if blankStrings {
				blank(start, i)
			}
			if i < n && src[i] == '/' {
				i++
			}
			prev = '/'
			word = "regex"
			continue
		case c == '{' && len(templates) > 0:
			templates[len(templates)-1]++
		case c == '}' && len(templates) > 0:
			templates[len(templates)-1]--
			if templates[len(templates)-1] == 0 {
				templates = templates[:len(templates)-1]
				i++
				inTemplate = true
				continue
			}
		}
		if isIdent(c) {
			start := i
			for i < n && isIdent(src[i]) {
				i++
			}
			word = string(src[start:i])
			prev = 'a'
			continue
		}
		if c != ' ' && c != '\t' && c != '\n' && c != '\r' {
			prev = c
			word = ""
		}
		i++
	}
	return out
}

func regexAllowed(prev byte, word string) bool {
	if word != "" && word != "regex" {
		return keywordsBeforeRegex[word]
	}
	if word == "regex" {
		return false
	}
	switch prev {
	case 0, '(', ',', '=', ':', '[', '!', '&', '|', '?', '{', '}', ';', '+', '-', '*', '%', '~', '^':
		return true
	}
	return false
}

func isIdent(c byte) bool {
	return c == '_' || c == '$' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c >= 0x80
}

func BlankCSS(src []byte) []byte {
	out := make([]byte, len(src))
	copy(out, src)
	n := len(src)
	for i := 0; i+1 < n; i++ {
		if src[i] == '/' && src[i+1] == '*' {
			j := i + 2
			for j+1 < n && (src[j] != '*' || src[j+1] != '/') {
				j++
			}
			end := min(j+2, n)
			for k := i; k < end; k++ {
				if out[k] != '\n' {
					out[k] = ' '
				}
			}
			i = end - 1
		}
	}
	return out
}
