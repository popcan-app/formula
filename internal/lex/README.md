# internal/lex

Blanks parts of JavaScript/TypeScript and CSS source so pattern checks neither miss nor fake a match.

- `BlankJS(src, Comments)` replaces comments with spaces; `BlankJS(src, CommentsAndStrings)` also blanks string, template (outside `${}` expressions, nesting followed) and regular expression literal contents, telling a regex from a division by the previous token. Quotes and delimiters stay.
- `BlankCSS(src)` blanks `/* */` comments.
- Output has the length of the input and keeps every newline, so offsets and line numbers map one to one. Never panics on any input (`FuzzBlankJS`). JSX text is lexed as code, which can only blank more, never less.
