package service

import (
	"fmt"
	"strings"
	"unicode"
)

type analyticsTokenKind int

const (
	analyticsTokenWord analyticsTokenKind = iota
	analyticsTokenString
	analyticsTokenNumber
	analyticsTokenPunctuation
)

type analyticsToken struct {
	kind  analyticsTokenKind
	value string
	lower string
}

func stripAnalyticsSQLComments(raw string) (string, error) {
	var builder strings.Builder
	inSingle := false
	inDouble := false
	inLineComment := false
	inBlockComment := false
	for i := 0; i < len(raw); i++ {
		char := raw[i]
		next := byte(0)
		if i+1 < len(raw) {
			next = raw[i+1]
		}
		switch {
		case inLineComment:
			if char == '\n' {
				inLineComment = false
				builder.WriteByte(char)
			}
		case inBlockComment:
			if char == '*' && next == '/' {
				inBlockComment = false
				i++
			}
		case inSingle:
			builder.WriteByte(char)
			if char == '\'' {
				if next == '\'' {
					builder.WriteByte(next)
					i++
				} else {
					inSingle = false
				}
			}
		case inDouble:
			builder.WriteByte(char)
			if char == '"' {
				if next == '"' {
					builder.WriteByte(next)
					i++
				} else {
					inDouble = false
				}
			}
		case char == '-' && next == '-':
			inLineComment = true
			i++
		case char == '/' && next == '*':
			inBlockComment = true
			i++
		case char == '\'':
			inSingle = true
			builder.WriteByte(char)
		case char == '"':
			inDouble = true
			builder.WriteByte(char)
		default:
			builder.WriteByte(char)
		}
	}
	if inLineComment || inBlockComment || inSingle || inDouble {
		return "", fmt.Errorf("%w: SQL contains an unterminated string or comment", ErrInvalidParam)
	}
	return builder.String(), nil
}

func tokenizeAnalyticsSQL(raw string) ([]analyticsToken, error) {
	tokens := make([]analyticsToken, 0, len(raw)/4)
	for i := 0; i < len(raw); {
		char := raw[i]
		if unicode.IsSpace(rune(char)) {
			i++
			continue
		}
		if char == '\'' || char == '"' {
			quote := char
			start := i
			i++
			closed := false
			for i < len(raw) {
				if raw[i] == quote {
					if i+1 < len(raw) && raw[i+1] == quote {
						i += 2
						continue
					}
					i++
					closed = true
					break
				}
				i++
			}
			if !closed {
				return nil, fmt.Errorf("%w: SQL contains an unterminated quoted value", ErrInvalidParam)
			}
			value := raw[start:i]
			kind := analyticsTokenString
			if quote == '"' {
				kind = analyticsTokenWord
				value = strings.Trim(value, `"`)
			}
			tokens = append(tokens, analyticsToken{kind: kind, value: value, lower: strings.ToLower(value)})
			continue
		}
		if isAnalyticsIdentifierStart(char) {
			start := i
			for i < len(raw) && (isAnalyticsIdentifierChar(raw[i]) || raw[i] == '.') {
				i++
			}
			value := raw[start:i]
			tokens = append(tokens, analyticsToken{kind: analyticsTokenWord, value: value, lower: strings.ToLower(value)})
			continue
		}
		if char >= '0' && char <= '9' {
			start := i
			for i < len(raw) && (raw[i] >= '0' && raw[i] <= '9' || raw[i] == '.') {
				i++
			}
			value := raw[start:i]
			tokens = append(tokens, analyticsToken{kind: analyticsTokenNumber, value: value, lower: value})
			continue
		}
		if (char == '<' || char == '>' || char == '!' || char == '|') && i+1 < len(raw) {
			pair := raw[i : i+2]
			if pair == "<=" || pair == ">=" || pair == "!=" || pair == "<>" || pair == "||" {
				tokens = append(tokens, analyticsToken{kind: analyticsTokenPunctuation, value: pair, lower: pair})
				i += 2
				continue
			}
		}
		tokens = append(tokens, analyticsToken{kind: analyticsTokenPunctuation, value: string(char), lower: string(char)})
		i++
	}
	return tokens, nil
}

func isAnalyticsIdentifierStart(char byte) bool {
	return char == '_' || char == '$' || (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z')
}

func isAnalyticsIdentifierChar(char byte) bool {
	return isAnalyticsIdentifierStart(char) || (char >= '0' && char <= '9')
}

func validateAnalyticsSQLTokens(tokens []analyticsToken) error {
	if len(tokens) == 0 || tokens[0].kind != analyticsTokenWord || tokens[0].lower != "select" {
		return fmt.Errorf("%w: only SELECT statements are allowed", ErrInvalidParam)
	}
	for _, token := range tokens {
		if token.kind == analyticsTokenPunctuation && token.value == ";" {
			return fmt.Errorf("%w: only one statement is allowed", ErrInvalidParam)
		}
	}
	for index, token := range tokens {
		if token.kind != analyticsTokenWord {
			continue
		}
		if isForbiddenAnalyticsWord(token.lower) {
			return fmt.Errorf("%w: SQL keyword %s is not allowed", ErrInvalidParam, token.value)
		}
		if index+1 < len(tokens) && tokens[index+1].kind == analyticsTokenPunctuation && tokens[index+1].value == "(" {
			if isDangerousAnalyticsFunction(token.lower) {
				return fmt.Errorf("%w: SQL function %s is not allowed", ErrForbidden, token.value)
			}
		}
	}
	for index, token := range tokens {
		if token.kind == analyticsTokenWord && (token.lower == "from" || token.lower == "join") {
			next, err := validateAnalyticsTableRefs(tokens, index+1)
			if err != nil {
				return err
			}
			index = next
		}
	}
	return nil
}

func validateAnalyticsTableRefs(tokens []analyticsToken, start int) (int, error) {
	index := start
	for {
		if index >= len(tokens) {
			return index, fmt.Errorf("%w: unresolved table reference", ErrInvalidParam)
		}
		if tokens[index].kind == analyticsTokenPunctuation && tokens[index].value == "(" {
			if index+1 >= len(tokens) || tokens[index+1].lower != "select" {
				return index, fmt.Errorf("%w: only SELECT subqueries are allowed", ErrInvalidParam)
			}
			end, err := skipAnalyticsParentheses(tokens, index)
			if err != nil {
				return end, err
			}
			index = end + 1
		} else {
			if tokens[index].kind != analyticsTokenWord {
				return index, fmt.Errorf("%w: unresolved table reference", ErrInvalidParam)
			}
			parts := strings.Split(tokens[index].value, ".")
			if len(parts) > 2 {
				return index, fmt.Errorf("%w: unsupported table reference %s", ErrForbidden, tokens[index].value)
			}
			if len(parts) == 2 && parts[0] != "public" {
				return index, fmt.Errorf("%w: schema %q is not allowed", ErrForbidden, parts[0])
			}
			table := parts[len(parts)-1]
			if !allowedAnalyticsTables[strings.ToLower(table)] {
				return index, fmt.Errorf("%w: table %q is not allowed", ErrForbidden, table)
			}
			if index+1 < len(tokens) && tokens[index+1].kind == analyticsTokenPunctuation && tokens[index+1].value == "(" {
				return index, fmt.Errorf("%w: table functions are not allowed", ErrForbidden)
			}
			index++
		}
		if index < len(tokens) && tokens[index].kind == analyticsTokenPunctuation && tokens[index].value == "," {
			index++
			continue
		}
		if index < len(tokens) && tokens[index].kind == analyticsTokenWord && !isAnalyticsClauseKeyword(tokens[index].lower) {
			index++
		}
		return index, nil
	}
}

func skipAnalyticsParentheses(tokens []analyticsToken, start int) (int, error) {
	depth := 0
	for index := start; index < len(tokens); index++ {
		if tokens[index].kind != analyticsTokenPunctuation {
			continue
		}
		if tokens[index].value == "(" {
			depth++
		}
		if tokens[index].value == ")" {
			depth--
			if depth == 0 {
				return index, nil
			}
		}
	}
	return start, fmt.Errorf("%w: unbalanced parentheses", ErrInvalidParam)
}

func isForbiddenAnalyticsWord(word string) bool {
	switch word {
	case "insert", "update", "delete", "create", "drop", "alter", "truncate", "copy", "grant", "revoke",
		"call", "execute", "exec", "do", "set", "begin", "commit", "rollback", "savepoint", "lock", "into",
		"with", "returning", "merge", "vacuum", "analyze", "refresh", "reindex", "cluster":
		return true
	default:
		return false
	}
}

func isDangerousAnalyticsFunction(word string) bool {
	lowered := strings.ToLower(word)
	for _, prefix := range []string{"pg_", "lo_", "dblink", "xml_", "query_to"} {
		if strings.HasPrefix(lowered, prefix) {
			return true
		}
	}
	switch lowered {
	case "current_setting", "set_config", "pg_catalog", "system", "sleep", "read_file", "ls_dir":
		return true
	default:
		return false
	}
}

func isAnalyticsClauseKeyword(word string) bool {
	switch word {
	case "where", "group", "order", "limit", "offset", "having", "union", "intersect", "except", "join",
		"inner", "left", "right", "full", "cross", "natural", "on", "using", "as", "window":
		return true
	default:
		return false
	}
}
