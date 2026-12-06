package main

import "strings"

type hlMode uint8

const (
	hlNone hlMode = iota
	hlBlockComment
	hlTripleDQ
	hlTripleSQ
	hlBacktick
)

type hlState struct {
	mode hlMode
	nest int
}

type langSpec struct {
	keywords      map[string]bool
	types         map[string]bool
	builtins      map[string]bool
	lineComment   string
	blockComment  bool
	nestComments  bool
	tripleQuotes  bool
	backtickStr   bool
	hashPreproc   bool
	atDecorator   bool
	dollarVars    bool
	rustMacros    bool
	rustLifetimes bool
}

func makeSet(words ...string) map[string]bool {
	m := make(map[string]bool, len(words))
	for _, w := range words {
		m[w] = true
	}
	return m
}

var langSpecs = map[string]*langSpec{
	"python": {
		keywords: makeSet(
			"False", "None", "True", "and", "as", "assert", "async", "await",
			"break", "class", "continue", "def", "del", "elif", "else",
			"except", "finally", "for", "from", "global", "if", "import",
			"in", "is", "lambda", "nonlocal", "not", "or", "pass", "raise",
			"return", "try", "while", "with", "yield", "match", "case",
		),
		types: makeSet(
			"int", "float", "str", "bool", "list", "dict", "set", "tuple",
			"bytes", "bytearray", "object", "type", "complex", "frozenset",
			"self", "cls", "Exception", "ValueError", "TypeError", "KeyError",
		),
		builtins: makeSet(
			"print", "len", "range", "open", "enumerate", "zip", "map",
			"filter", "isinstance", "issubclass", "super", "sorted", "reversed",
			"sum", "min", "max", "abs", "any", "all", "input", "repr", "id",
		),
		lineComment:  "#",
		tripleQuotes: true,
		atDecorator:  true,
	},
	"bash": {
		keywords: makeSet(
			"if", "then", "else", "elif", "fi", "case", "esac", "for", "while",
			"until", "do", "done", "in", "function", "select", "time", "coproc",
			"break", "continue", "return", "exit", "export", "local", "readonly",
			"declare", "typeset", "unset", "shift", "source", "eval", "exec",
			"trap", "set", "shopt",
		),
		types: makeSet(
			"true", "false",
		),
		builtins: makeSet(
			"echo", "printf", "read", "cd", "pwd", "test", "command", "which",
			"grep", "sed", "awk", "curl", "cat", "ls", "mkdir", "rm", "cp",
			"mv", "chmod", "chown", "sudo", "tar", "find", "xargs", "sleep",
			"kill", "uname", "dirname", "basename", "mktemp", "install",
		),
		lineComment: "#",
		backtickStr: true,
		dollarVars:  true,
	},
	"c": {
		keywords: makeSet(
			"auto", "break", "case", "const", "continue", "default", "do",
			"else", "enum", "extern", "for", "goto", "if", "inline", "register",
			"restrict", "return", "sizeof", "static", "struct", "switch",
			"typedef", "union", "volatile", "while", "_Alignas", "_Alignof",
			"_Atomic", "_Bool", "_Complex", "_Generic", "_Imaginary",
			"_Noreturn", "_Static_assert", "_Thread_local", "NULL", "true", "false",
		),
		types: makeSet(
			"void", "bool", "char", "short", "int", "long", "float", "double",
			"signed", "unsigned", "size_t", "ssize_t", "ptrdiff_t", "FILE",
			"int8_t", "int16_t", "int32_t", "int64_t",
			"uint8_t", "uint16_t", "uint32_t", "uint64_t", "uintptr_t",
		),
		builtins: makeSet(
			"printf", "fprintf", "sprintf", "snprintf", "scanf", "malloc",
			"calloc", "realloc", "free", "memcpy", "memset", "strlen",
			"strcmp", "strcpy", "fopen", "fclose", "fread", "fwrite", "exit",
		),
		lineComment:  "//",
		blockComment: true,
		hashPreproc:  true,
	},
	"cpp": {
		keywords: makeSet(
			"alignas", "alignof", "and", "and_eq", "asm", "auto", "bitand",
			"bitor", "break", "case", "catch", "class", "compl", "concept",
			"const", "consteval", "constexpr", "constinit", "const_cast",
			"continue", "co_await", "co_return", "co_yield", "decltype",
			"default", "delete", "do", "dynamic_cast", "else", "enum",
			"explicit", "export", "extern", "false", "for", "friend", "goto",
			"if", "inline", "mutable", "namespace", "new", "noexcept", "not",
			"not_eq", "nullptr", "operator", "or", "or_eq", "private",
			"protected", "public", "register", "reinterpret_cast", "requires",
			"return", "sizeof", "static", "static_assert", "static_cast",
			"struct", "switch", "template", "this", "thread_local", "throw",
			"true", "try", "typedef", "typeid", "typename", "union", "using",
			"virtual", "volatile", "while", "xor", "xor_eq", "override", "final", "NULL",
		),
		types: makeSet(
			"void", "bool", "char", "wchar_t", "char8_t", "char16_t", "char32_t",
			"short", "int", "long", "float", "double", "signed", "unsigned",
			"size_t", "ssize_t", "int8_t", "int16_t", "int32_t", "int64_t",
			"uint8_t", "uint16_t", "uint32_t", "uint64_t",
			"std", "string", "string_view", "vector", "map", "unordered_map",
			"set", "pair", "tuple", "optional", "variant", "unique_ptr", "shared_ptr",
		),
		builtins: makeSet(
			"cout", "cin", "cerr", "endl", "printf", "malloc", "free", "move", "forward",
		),
		lineComment:  "//",
		blockComment: true,
		hashPreproc:  true,
	},
	"go": {
		keywords: makeSet(
			"break", "case", "chan", "const", "continue", "default", "defer",
			"else", "fallthrough", "for", "func", "go", "goto", "if", "import",
			"interface", "map", "package", "range", "return", "select",
			"struct", "switch", "type", "var", "true", "false", "iota", "nil",
		),
		types: makeSet(
			"any", "bool", "byte", "comparable", "complex64", "complex128",
			"error", "float32", "float64", "int", "int8", "int16", "int32",
			"int64", "rune", "string", "uint", "uint8", "uint16", "uint32",
			"uint64", "uintptr",
		),
		builtins: makeSet(
			"append", "cap", "clear", "close", "complex", "copy", "delete",
			"imag", "len", "make", "max", "min", "new", "panic", "print",
			"println", "real", "recover",
		),
		lineComment:  "//",
		blockComment: true,
		backtickStr:  true,
	},
	"rust": {
		keywords: makeSet(
			"as", "async", "await", "break", "const", "continue", "crate",
			"dyn", "else", "enum", "extern", "false", "fn", "for", "if",
			"impl", "in", "let", "loop", "match", "mod", "move", "mut", "pub",
			"ref", "return", "self", "Self", "static", "struct", "super",
			"trait", "true", "type", "unsafe", "use", "where", "while", "yield",
		),
		types: makeSet(
			"bool", "char", "str", "i8", "i16", "i32", "i64", "i128", "isize",
			"u8", "u16", "u32", "u64", "u128", "usize", "f32", "f64",
			"String", "Vec", "Option", "Result", "Box", "Rc", "Arc",
			"Some", "None", "Ok", "Err", "HashMap", "HashSet",
		),
		builtins: makeSet(
			"drop", "clone", "into", "from", "unwrap", "expect",
		),
		lineComment:   "//",
		blockComment:  true,
		nestComments:  true,
		rustMacros:    true,
		rustLifetimes: true,
	},
	"typescript": {
		keywords: makeSet(
			"abstract", "any", "as", "asserts", "async", "await", "break",
			"case", "catch", "class", "const", "continue", "debugger",
			"declare", "default", "delete", "do", "else", "enum", "export",
			"extends", "false", "finally", "for", "from", "function", "get",
			"if", "implements", "import", "in", "infer", "instanceof",
			"interface", "is", "keyof", "let", "module", "namespace", "never",
			"new", "null", "of", "override", "package", "private", "protected",
			"public", "readonly", "return", "satisfies", "set", "static",
			"super", "switch", "this", "throw", "true", "try", "type",
			"typeof", "undefined", "unique", "unknown", "var", "void", "while",
			"with", "yield",
		),
		types: makeSet(
			"string", "number", "boolean", "symbol", "bigint", "object",
			"Array", "Promise", "Record", "Partial", "Required", "Readonly",
			"Pick", "Omit", "Map", "Set", "Error", "Date", "RegExp",
		),
		builtins: makeSet(
			"console", "Math", "JSON", "Object", "parseInt", "parseFloat",
			"setTimeout", "setInterval", "fetch", "require",
		),
		lineComment:  "//",
		blockComment: true,
		backtickStr:  true,
		atDecorator:  true,
	},
	"javascript": {
		keywords: makeSet(
			"async", "await", "break", "case", "catch", "class", "const",
			"continue", "debugger", "default", "delete", "do", "else", "export",
			"extends", "false", "finally", "for", "from", "function", "get",
			"if", "import", "in", "instanceof", "let", "new", "null", "of",
			"return", "set", "static", "super", "switch", "this", "throw",
			"true", "try", "typeof", "undefined", "var", "void", "while",
			"with", "yield",
		),
		types: makeSet(
			"Array", "Promise", "Map", "Set", "WeakMap", "WeakSet", "Error",
			"Date", "RegExp", "Symbol", "BigInt",
		),
		builtins: makeSet(
			"console", "Math", "JSON", "Object", "parseInt", "parseFloat",
			"setTimeout", "setInterval", "fetch", "require", "module",
			"process", "window", "document",
		),
		lineComment:  "//",
		blockComment: true,
		backtickStr:  true,
		atDecorator:  true,
	},
}

func isIdentStart(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || r == '_'
}

func isIdentPart(r rune) bool {
	return isIdentStart(r) || (r >= '0' && r <= '9')
}

func isDigit(r rune) bool {
	return r >= '0' && r <= '9'
}

func isHexDigit(r rune) bool {
	return isDigit(r) || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')
}

func isOperatorRune(r rune) bool {
	return strings.ContainsRune("+-*/%=<>!&|^~?:.;,()[]{}", r)
}

func fillRoles(roles []TokenRole, a, b int, role TokenRole) {
	for i := a; i < b && i < len(roles); i++ {
		roles[i] = role
	}
}

func isPyStrPrefix(rs []rune, i int) int {
	// Checks for Python string prefixes like r"...", f"...", rf"...", b'...'
	for k := 0; k < 2 && i+k < len(rs); k++ {
		c := rs[i+k]
		if c == '"' || c == '\'' {
			if k > 0 {
				return k
			}
			return 0
		}
		if !strings.ContainsRune("rfbuRFBU", c) {
			return 0
		}
	}
	if i+2 < len(rs) && (rs[i+2] == '"' || rs[i+2] == '\'') {
		return 2
	}
	return 0
}

func highlightLine(lang string, line string, in hlState) ([]TokenRole, hlState) {
	rs := []rune(line)
	n := len(rs)
	roles := make([]TokenRole, n)
	for i := range roles {
		roles[i] = RoleNormal
	}
	spec := langSpecs[lang]
	if spec == nil || n == 0 {
		return roles, in
	}

	i := 0
	st := in

	// Continue active multi-line state
	switch st.mode {
	case hlBlockComment:
		for i < n {
			if spec.nestComments && i+1 < n && rs[i] == '/' && rs[i+1] == '*' {
				roles[i], roles[i+1] = RoleComment, RoleComment
				st.nest++
				i += 2
				continue
			}
			if i+1 < n && rs[i] == '*' && rs[i+1] == '/' {
				roles[i], roles[i+1] = RoleComment, RoleComment
				i += 2
				if st.nest > 1 {
					st.nest--
				} else {
					st = hlState{}
					break
				}
				continue
			}
			roles[i] = RoleComment
			i++
		}
		if st.mode != hlNone {
			return roles, st
		}
	case hlTripleDQ, hlTripleSQ:
		q := '"'
		if st.mode == hlTripleSQ {
			q = '\''
		}
		for i < n {
			if rs[i] == '\\' && i+1 < n {
				roles[i], roles[i+1] = RoleString, RoleString
				i += 2
				continue
			}
			if i+2 < n && rs[i] == q && rs[i+1] == q && rs[i+2] == q {
				roles[i], roles[i+1], roles[i+2] = RoleString, RoleString, RoleString
				i += 3
				st = hlState{}
				break
			}
			roles[i] = RoleString
			i++
		}
		if st.mode != hlNone {
			return roles, st
		}
	case hlBacktick:
		for i < n {
			if rs[i] == '`' {
				roles[i] = RoleString
				i++
				st = hlState{}
				break
			}
			roles[i] = RoleString
			i++
		}
		if st.mode != hlNone {
			return roles, st
		}
	}

	// Leading whitespace check for preprocessor / decorators / shebang
	firstNonSpace := 0
	for firstNonSpace < n && (rs[firstNonSpace] == ' ' || rs[firstNonSpace] == '\t') {
		firstNonSpace++
	}
	if i == 0 && firstNonSpace < n {
		if lang == "bash" && firstNonSpace == 0 && n >= 2 && rs[0] == '#' && rs[1] == '!' {
			fillRoles(roles, 0, n, RolePreprocessor)
			return roles, hlState{}
		}
		if spec.hashPreproc && rs[firstNonSpace] == '#' {
			fillRoles(roles, firstNonSpace, n, RolePreprocessor)
			return roles, hlState{}
		}
		if lang == "rust" && rs[firstNonSpace] == '#' && firstNonSpace+1 < n && (rs[firstNonSpace+1] == '[' || (rs[firstNonSpace+1] == '!' && firstNonSpace+2 < n && rs[firstNonSpace+2] == '[')) {
			fillRoles(roles, firstNonSpace, n, RolePreprocessor)
			return roles, hlState{}
		}
		if lang == "go" && firstNonSpace+5 <= n && string(rs[firstNonSpace:firstNonSpace+5]) == "//go:" {
			fillRoles(roles, firstNonSpace, n, RolePreprocessor)
			return roles, hlState{}
		}
	}

	for i < n {
		r := rs[i]
		if r == ' ' || r == '\t' {
			i++
			continue
		}

		// Line comment
		if spec.lineComment == "//" && i+1 < n && rs[i] == '/' && rs[i+1] == '/' {
			fillRoles(roles, i, n, RoleComment)
			break
		}
		if spec.lineComment == "#" && r == '#' {
			// In bash, # starts a comment after whitespace or start of command
			if lang != "bash" || i == 0 || rs[i-1] == ' ' || rs[i-1] == '\t' || rs[i-1] == ';' {
				fillRoles(roles, i, n, RoleComment)
				break
			}
		}

		// Block comment
		if spec.blockComment && i+1 < n && rs[i] == '/' && rs[i+1] == '*' {
			roles[i], roles[i+1] = RoleComment, RoleComment
			i += 2
			st = hlState{mode: hlBlockComment, nest: 1}
			for i < n {
				if spec.nestComments && i+1 < n && rs[i] == '/' && rs[i+1] == '*' {
					roles[i], roles[i+1] = RoleComment, RoleComment
					st.nest++
					i += 2
					continue
				}
				if i+1 < n && rs[i] == '*' && rs[i+1] == '/' {
					roles[i], roles[i+1] = RoleComment, RoleComment
					i += 2
					if st.nest > 1 {
						st.nest--
					} else {
						st = hlState{}
						break
					}
					continue
				}
				roles[i] = RoleComment
				i++
			}
			continue
		}

		// Python triple-quoted strings (with optional prefix)
		if spec.tripleQuotes {
			plen := isPyStrPrefix(rs, i)
			if i+plen+2 < n && ((rs[i+plen] == '"' && rs[i+plen+1] == '"' && rs[i+plen+2] == '"') ||
				(rs[i+plen] == '\'' && rs[i+plen+1] == '\'' && rs[i+plen+2] == '\'')) {
				q := rs[i+plen]
				mode := hlTripleDQ
				if q == '\'' {
					mode = hlTripleSQ
				}
				fillRoles(roles, i, i+plen+3, RoleString)
				i += plen + 3
				st = hlState{mode: mode}
				for i < n {
					if rs[i] == '\\' && i+1 < n {
						roles[i], roles[i+1] = RoleString, RoleString
						i += 2
						continue
					}
					if i+2 < n && rs[i] == q && rs[i+1] == q && rs[i+2] == q {
						roles[i], roles[i+1], roles[i+2] = RoleString, RoleString, RoleString
						i += 3
						st = hlState{}
						break
					}
					roles[i] = RoleString
					i++
				}
				continue
			}
			if plen > 0 {
				q := rs[i+plen]
				fillRoles(roles, i, i+plen+1, RoleString)
				i += plen + 1
				for i < n {
					roles[i] = RoleString
					if rs[i] == '\\' && i+1 < n {
						roles[i+1] = RoleString
						i += 2
						continue
					}
					if rs[i] == q {
						i++
						break
					}
					i++
				}
				continue
			}
		}

		// Rust raw strings r"..." or r#"..."#
		if lang == "rust" && r == 'r' && i+1 < n && (rs[i+1] == '"' || rs[i+1] == '#') {
			hashes := 0
			j := i + 1
			for j < n && rs[j] == '#' {
				hashes++
				j++
			}
			if j < n && rs[j] == '"' {
				fillRoles(roles, i, j+1, RoleString)
				i = j + 1
				for i < n {
					roles[i] = RoleString
					if rs[i] == '"' {
						k := 0
						for k < hashes && i+1+k < n && rs[i+1+k] == '#' {
							roles[i+1+k] = RoleString
							k++
						}
						if k == hashes {
							i += 1 + hashes
							break
						}
					}
					i++
				}
				continue
			}
		}

		// Backtick raw / template strings
		if spec.backtickStr && r == '`' {
			roles[i] = RoleString
			i++
			st = hlState{mode: hlBacktick}
			for i < n {
				roles[i] = RoleString
				if rs[i] == '\\' && lang != "go" && i+1 < n {
					roles[i+1] = RoleString
					i += 2
					continue
				}
				if rs[i] == '`' {
					i++
					st = hlState{}
					break
				}
				i++
			}
			continue
		}

		// Single/double quoted strings & char literals
		if r == '"' || r == '\'' {
			// Rust lifetime `'a` vs char literal `'a'`
			if spec.rustLifetimes && r == '\'' && i+1 < n && isIdentStart(rs[i+1]) && !(i+2 < n && rs[i+2] == '\'') {
				j := i + 1
				for j < n && isIdentPart(rs[j]) {
					j++
				}
				if j >= n || rs[j] != '\'' {
					fillRoles(roles, i, j, RoleType)
					i = j
					continue
				}
			}
			q := r
			roles[i] = RoleString
			i++
			for i < n {
				roles[i] = RoleString
				if rs[i] == '\\' && !(lang == "bash" && q == '\'') && i+1 < n {
					roles[i+1] = RoleString
					i += 2
					continue
				}
				if rs[i] == q {
					i++
					break
				}
				i++
			}
			continue
		}

		// Decorators (@name)
		if spec.atDecorator && r == '@' {
			j := i + 1
			for j < n && (isIdentPart(rs[j]) || rs[j] == '.') {
				j++
			}
			fillRoles(roles, i, j, RolePreprocessor)
			i = j
			continue
		}

		// Bash variables ($VAR, ${VAR}, $1, $?)
		if spec.dollarVars && r == '$' {
			j := i + 1
			if j < n && rs[j] == '{' {
				j++
				for j < n && rs[j] != '}' {
					j++
				}
				if j < n {
					j++
				}
			} else if j < n && (isIdentStart(rs[j]) || isDigit(rs[j]) || strings.ContainsRune("?@#*$!-", rs[j])) {
				if isIdentStart(rs[j]) {
					for j < n && isIdentPart(rs[j]) {
						j++
					}
				} else {
					j++
				}
			}
			fillRoles(roles, i, j, RolePreprocessor)
			i = j
			continue
		}

		// Numbers
		if isDigit(r) || (r == '.' && i+1 < n && isDigit(rs[i+1])) {
			j := i
			if j+1 < n && rs[j] == '0' && (rs[j+1] == 'x' || rs[j+1] == 'X') {
				j += 2
				for j < n && (isHexDigit(rs[j]) || rs[j] == '_') {
					j++
				}
			} else if j+1 < n && rs[j] == '0' && (rs[j+1] == 'b' || rs[j+1] == 'B' || rs[j+1] == 'o' || rs[j+1] == 'O') {
				j += 2
				for j < n && (isDigit(rs[j]) || rs[j] == '_') {
					j++
				}
			} else {
				for j < n && (isDigit(rs[j]) || rs[j] == '_' || rs[j] == '.') {
					if rs[j] == '.' && j+1 < n && rs[j+1] == '.' {
						break
					}
					j++
				}
				if j < n && (rs[j] == 'e' || rs[j] == 'E') {
					j++
					if j < n && (rs[j] == '+' || rs[j] == '-') {
						j++
					}
					for j < n && (isDigit(rs[j]) || rs[j] == '_') {
						j++
					}
				}
			}
			// Optional numeric suffix (Rust u32/usize/f64, C UL, JS BigInt n)
			for j < n && isIdentPart(rs[j]) {
				j++
			}
			fillRoles(roles, i, j, RoleNumber)
			i = j
			continue
		}

		// Identifiers / keywords / types / functions / Rust macros
		if isIdentStart(r) {
			j := i + 1
			for j < n && isIdentPart(rs[j]) {
				j++
			}
			word := string(rs[i:j])
			role := RoleNormal
			if spec.rustMacros && j < n && rs[j] == '!' {
				j++
				role = RolePreprocessor
			} else if spec.keywords[word] {
				role = RoleKeyword
			} else if spec.types[word] {
				role = RoleType
			} else if spec.builtins[word] {
				role = RoleFunction
			} else {
				// Identifier immediately followed by '(' (ignoring spaces) is a function call/decl
				k := j
				for k < n && rs[k] == ' ' {
					k++
				}
				if k < n && rs[k] == '(' {
					role = RoleFunction
				}
			}
			fillRoles(roles, i, j, role)
			i = j
			continue
		}

		// Operators
		if isOperatorRune(r) {
			roles[i] = RoleOperator
			i++
			continue
		}

		i++
	}

	return roles, st
}
