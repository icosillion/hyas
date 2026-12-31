package ui

import (
	"strings"
	"unicode"
)

var sqlKeywords = map[string]bool{
	"ADD": true, "AFTER": true, "ALL": true, "ALTER": true, "ALWAYS": true,
	"AND": true, "AS": true, "ASC": true, "AUTHORIZATION": true,
	"BEFORE": true, "BEGIN": true, "BETWEEN": true, "BY": true,
	"CACHE": true, "CASCADE": true, "CASE": true, "CHECK": true,
	"COLLATE": true, "COLUMN": true, "COMMENT": true, "COMMIT": true,
	"COMPRESSION": true, "CONCURRENTLY": true, "CONSTRAINT": true, "CREATE": true,
	"CYCLE": true, "DATA": true, "DEFAULT": true, "DEFERRABLE": true,
	"DEFERRED": true, "DEFINER": true, "DELETE": true, "DESC": true,
	"DISABLE": true, "DISTINCT": true, "DO": true, "DOMAIN": true, "DROP": true,
	"EACH": true, "ELSE": true, "ENABLE": true, "END": true, "ENUM": true,
	"EXCLUDE": true, "EXECUTE": true, "EXISTS": true, "EXTENSION": true,
	"FALSE": true, "FOR": true, "FORCE": true, "FOREIGN": true, "FROM": true,
	"FUNCTION": true, "GENERATED": true, "GRANT": true, "GROUP": true,
	"HAVING": true, "IDENTITY": true, "IF": true, "IMMEDIATE": true, "IN": true,
	"INCLUDE": true, "INCREMENT": true, "INDEX": true, "INHERIT": true,
	"INHERITS": true, "INITIALLY": true, "INSERT": true, "INSTEAD": true,
	"INTO": true, "INVOKER": true, "IS": true, "JOIN": true, "KEY": true,
	"LANGUAGE": true, "LEFT": true, "LEVEL": true, "LIKE": true, "LIMIT": true,
	"MATCH": true, "MATERIALIZED": true, "MAXVALUE": true, "MINVALUE": true,
	"NO": true, "NOT": true, "NULL": true, "NULLS": true,
	"OF": true, "ON": true, "ONLY": true, "OPTION": true, "OR": true,
	"ORDER": true, "OWNED": true, "PARALLEL": true, "PARTITION": true,
	"POLICY": true, "PRIMARY": true, "PRIVILEGES": true, "PROCEDURE": true,
	"RANGE": true, "REFERENCES": true, "RENAME": true, "REPLACE": true,
	"RESTRICTIVE": true, "RETURNS": true, "REVOKE": true, "RIGHT": true,
	"ROLE": true, "ROW": true, "SCHEMA": true, "SECURITY": true, "SELECT": true,
	"SEQUENCE": true, "SET": true, "START": true, "STORAGE": true, "STORED": true,
	"STRICT": true, "SUBTYPE": true, "TABLE": true, "TABLESPACE": true,
	"THEN": true, "TO": true, "TRIGGER": true, "TRUE": true, "TYPE": true,
	"UNIQUE": true, "UNLOGGED": true, "UPDATE": true, "USING": true,
	"VALID": true, "VALUE": true, "VALUES": true, "VIEW": true,
	"WHEN": true, "WHERE": true, "WITH": true,
}

// HighlightSQL applies ANSI syntax highlighting to SQL statements.
// If enabled is false, sql is returned unchanged.
func HighlightSQL(sql string, enabled bool) string {
	if !enabled || sql == "" {
		return sql
	}

	var sb strings.Builder
	sb.Grow(len(sql) + len(sql)/4)

	n := len(sql)
	i := 0
	for i < n {
		// Line comment: -- ...
		if i+1 < n && sql[i] == '-' && sql[i+1] == '-' {
			end := i + 2
			for end < n && sql[end] != '\n' {
				end++
			}
			sb.WriteString(Gray)
			sb.WriteString(sql[i:end])
			sb.WriteString(Reset)
			i = end
			continue
		}

		// Single-quoted string literal
		if sql[i] == '\'' {
			end := i + 1
			for end < n {
				if sql[end] == '\'' {
					if end+1 < n && sql[end+1] == '\'' {
						end += 2
						continue
					}
					end++
					break
				}
				end++
			}
			sb.WriteString(Green)
			sb.WriteString(sql[i:end])
			sb.WriteString(Reset)
			i = end
			continue
		}

		// Double-quoted identifier
		if sql[i] == '"' {
			end := i + 1
			for end < n {
				if sql[end] == '"' {
					if end+1 < n && sql[end+1] == '"' {
						end += 2
						continue
					}
					end++
					break
				}
				end++
			}
			sb.WriteString(Yellow)
			sb.WriteString(sql[i:end])
			sb.WriteString(Reset)
			i = end
			continue
		}

		// Dollar-quoted string ($tag$...$tag$)
		if sql[i] == '$' {
			if tagEnd := matchDollarTag(sql, i); tagEnd > i {
				tag := sql[i:tagEnd]
				closeIdx := strings.Index(sql[tagEnd:], tag)
				if closeIdx >= 0 {
					end := tagEnd + closeIdx + len(tag)
					sb.WriteString(Green)
					sb.WriteString(sql[i:end])
					sb.WriteString(Reset)
					i = end
					continue
				}
			}
		}

		// Identifiers / keywords
		if isIdentStart(sql[i]) {
			end := i + 1
			for end < n && isIdentPart(sql[end]) {
				end++
			}
			word := sql[i:end]
			if sqlKeywords[strings.ToUpper(word)] {
				sb.WriteString(Bold)
				sb.WriteString(Cyan)
				sb.WriteString(word)
				sb.WriteString(Reset)
			} else {
				sb.WriteString(word)
			}
			i = end
			continue
		}

		// Numeric literals (not preceded by identifier char, handled above)
		if unicode.IsDigit(rune(sql[i])) {
			end := i + 1
			for end < n && (unicode.IsDigit(rune(sql[end])) || sql[end] == '.') {
				end++
			}
			sb.WriteString(Magenta)
			sb.WriteString(sql[i:end])
			sb.WriteString(Reset)
			i = end
			continue
		}

		sb.WriteByte(sql[i])
		i++
	}

	return sb.String()
}

func matchDollarTag(sql string, start int) int {
	n := len(sql)
	if start >= n || sql[start] != '$' {
		return -1
	}
	j := start + 1
	for j < n && (isIdentPart(sql[j])) {
		j++
	}
	if j < n && sql[j] == '$' {
		return j + 1
	}
	return -1
}

func isIdentStart(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || b == '_'
}

func isIdentPart(b byte) bool {
	return isIdentStart(b) || (b >= '0' && b <= '9')
}
