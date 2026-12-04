package lex

import "testing"

func TestBlankJS(t *testing.T) {
	tests := []struct {
		name, in, strings, comments string
	}{
		{"line comment", "a // eval(x)\nb", "a           \nb", "a           \nb"},
		{"block comment", "a /* x\ny */ b", "a     \n     b", "a     \n     b"},
		{"double quotes", `x = "eval(1)"`, `x = "       "`, `x = "eval(1)"`},
		{"escaped quote", `x = "a\"b" + c`, `x = "    " + c`, `x = "a\"b" + c`},
		{"template with expr", "`a ${b} c`", "`  ${b}  `", "`a ${b} c`"},
		{"nested template braces", "`${ {a:1}.a } x` + y", "`${ {a:1}.a }  ` + y", "`${ {a:1}.a } x` + y"},
		{"regex literal", `x = /"[/]/.test(s)`, `x = /    /.test(s)`, `x = /"[/]/.test(s)`},
		{"division is not regex", `a = b / c / d`, `a = b / c / d`, `a = b / c / d`},
		{"regex after return", `return /'x/`, `return /  /`, `return /'x/`},
		{"unterminated string stops at newline", "'abc\nd", "'   \nd", "'abc\nd"},
		{"comment inside string kept", `"//x" + y`, `"   " + y`, `"//x" + y`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := string(BlankJS([]byte(tt.in), CommentsAndStrings)); got != tt.strings {
				t.Errorf("strings: got %q, want %q", got, tt.strings)
			}
			if got := string(BlankJS([]byte(tt.in), Comments)); got != tt.comments {
				t.Errorf("comments: got %q, want %q", got, tt.comments)
			}
		})
	}
}

func TestBlankCSS(t *testing.T) {
	if got := string(BlankCSS([]byte("a{color:/* #fff */red}"))); got != "a{color:          red}" {
		t.Fatalf("got %q", got)
	}
}

func FuzzBlankJS(f *testing.F) {
	for _, s := range []string{"`${`${a}`}`", "/[/]/", "'\\", "/*", "a/b/c", "}`"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		out := BlankJS([]byte(s), CommentsAndStrings)
		if len(out) != len(s) {
			t.Fatalf("length changed")
		}
		for i := range out {
			if s[i] == '\n' && out[i] != '\n' {
				t.Fatalf("newline lost at %d", i)
			}
		}
	})
}
