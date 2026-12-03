// Package sqlutil divide scripts SQL con directivas DELIMITER para poder
// ejecutar procedimientos y triggers desde Go sin depender del cliente CLI.
package sqlutil

import (
	"fmt"
	"strings"
)

// SplitScript convierte un script MariaDB en sentencias individuales.
// Soporta comentarios --, # y /* */, cadenas, identificadores entre
// backticks y directivas DELIMITER.
func SplitScript(script string) ([]string, error) {
	var statements []string
	var buf strings.Builder
	delimiter := ";"
	hasContent := false
	lines := strings.SplitAfter(script, "\n")

	inSingle := false
	inDouble := false
	inBacktick := false
	inBlockComment := false
	inLineComment := false

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		upper := strings.ToUpper(trimmed)
		if !inSingle && !inDouble && !inBacktick && !inBlockComment && !inLineComment &&
			strings.HasPrefix(upper, "DELIMITER ") {
			if strings.TrimSpace(buf.String()) != "" {
				return nil, fmt.Errorf("DELIMITER encontrado en medio de una sentencia")
			}
			delimiter = strings.TrimSpace(trimmed[len("DELIMITER "):])
			if delimiter == "" {
				return nil, fmt.Errorf("DELIMITER vacío")
			}
			continue
		}

		for i := 0; i < len(line); i++ {
			ch := line[i]
			next := byte(0)
			if i+1 < len(line) {
				next = line[i+1]
			}

			if inLineComment {
				buf.WriteByte(ch)
				if ch == '\n' {
					inLineComment = false
				}
				continue
			}
			if inBlockComment {
				buf.WriteByte(ch)
				if ch == '*' && next == '/' {
					buf.WriteByte(next)
					i++
					inBlockComment = false
				}
				continue
			}
			if inSingle {
				buf.WriteByte(ch)
				if ch == '\\' && i+1 < len(line) {
					buf.WriteByte(next)
					i++
					continue
				}
				if ch == '\'' {
					if next == '\'' {
						buf.WriteByte(next)
						i++
						continue
					}
					inSingle = false
				}
				continue
			}
			if inDouble {
				buf.WriteByte(ch)
				if ch == '\\' && i+1 < len(line) {
					buf.WriteByte(next)
					i++
					continue
				}
				if ch == '"' {
					if next == '"' {
						buf.WriteByte(next)
						i++
						continue
					}
					inDouble = false
				}
				continue
			}
			if inBacktick {
				buf.WriteByte(ch)
				if ch == '`' {
					if next == '`' {
						buf.WriteByte(next)
						i++
						continue
					}
					inBacktick = false
				}
				continue
			}

			// Estado normal.
			if ch == '-' && next == '-' &&
				(i+2 >= len(line) || line[i+2] == ' ' || line[i+2] == '\t' || line[i+2] == '\r' || line[i+2] == '\n') {
				buf.WriteString("--")
				i++
				inLineComment = true
				continue
			}
			if ch == '#' {
				buf.WriteByte(ch)
				inLineComment = true
				continue
			}
			if ch == '/' && next == '*' {
				buf.WriteString("/*")
				i++
				inBlockComment = true
				continue
			}
			if ch == '\'' {
				inSingle = true
				hasContent = true
				buf.WriteByte(ch)
				continue
			}
			if ch == '"' {
				inDouble = true
				hasContent = true
				buf.WriteByte(ch)
				continue
			}
			if ch == '`' {
				inBacktick = true
				hasContent = true
				buf.WriteByte(ch)
				continue
			}
			if strings.HasPrefix(line[i:], delimiter) {
				stmt := strings.TrimSpace(buf.String())
				if hasContent && stmt != "" {
					statements = append(statements, stmt)
				}
				buf.Reset()
				hasContent = false
				i += len(delimiter) - 1
				continue
			}
			if ch != ' ' && ch != '\t' && ch != '\r' && ch != '\n' {
				hasContent = true
			}
			buf.WriteByte(ch)
		}
		buf.WriteByte('\n')
	}
	if inSingle || inDouble || inBacktick || inBlockComment {
		return nil, fmt.Errorf("script SQL con cadena o comentario sin cerrar")
	}
	if rest := strings.TrimSpace(buf.String()); rest != "" && hasContent {
		// Un script puede terminar sin delimitador final; se acepta.
		statements = append(statements, rest)
	}
	return statements, nil
}
