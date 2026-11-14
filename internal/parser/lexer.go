package parser

import (
	"fmt"
	"strconv"
)

func Tokenize(input string) ([]Token, error) {
	// The token list that will be returned
	var tokens []Token

	// Current character
	i := 0

	// Line and column information for errors
	line := 0
	col := 0

	length := len(input)

	for i < length {
		// Get the current character
		ch := input[i]

		// White space
		if ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r' {
			i++
			continue
		}

		// Parens
		if ch == '(' {
			tokens = append(tokens, Token{Type: TokenLParen, Value: "(", Line: line, Col: col})
			i++
			continue
		}

		if ch == ')' {
			tokens = append(tokens, Token{Type: TokenRParen, Value: ")", Line: line, Col: col})
			i++
			continue
		}

		// Handle keywords
		if ch == ':' {
			start := i
			i++

			// Get the whole keyword
			for i < length && isKeywordChar(input[i]) {
				i++
			}
			val := input[start:i]
			tokens = append(tokens, Token{Type: TokenKeyword, Value: val, Line: line, Col: col})
			continue
		}

		// Handle TokenStrings
		if ch == '"' {
			start := i
			i++

			for {
				if i >= length {
					return nil, fmt.Errorf("Error End of file in TokenString expected '\"'")
				}

				// Handle escape sequences
				if input[i] == '\\' {
					if i+1 >= length {
						return nil, fmt.Errorf("ERROR End of file when expecting next character in escape sequence")
					}
					i++
				}

				// Break at end of TokenString
				if input[i] == '"' {
					i++
					break
				}
				i++
			}

			// Checks for escape sequences and removes quotes
			val, error := strconv.Unquote(input[start:i])
			if error != nil {
				return nil, fmt.Errorf("Error invalid escape sequence in TokenString: %w", error)
			}

			tokens = append(tokens, Token{Type: TokenString, Value: val, Line: line, Col: col})
			continue
		}

		// Handle TokenNumbers
		if ch == '-' || isTokenChar(ch) {
			// Tracks whether or not the TokenNumber already has a dot
			dot := false
			// Tracks whether or not the TokenNumber has a digit before allowing dot
			var firstDigit bool
			if ch == '-' {
				firstDigit = false
			} else {
				firstDigit = true
			}

			start := i
			i++

			for i < length && (isTokenChar(input[i]) || input[i] == '.') {
				if input[i] == '.' && (dot || !firstDigit) {
					return nil, fmt.Errorf("Error invalid TokenNumber literal")
				} else if input[i] == '.' {
					dot = true
				} else {
					firstDigit = true
				}

				i++
			}
			val := input[start:i]
			tokens = append(tokens, Token{Type: TokenNumber, Value: val, Line: line, Col: col})
			continue
		}

		// Handle TokenSymbols
		if isSymbolChar(ch) {
			start := i
			i++

			for i < length && isSymbolChar(input[i]) {
				i++
			}

			val := input[start:i]

			switch val {
			case "true":
				tokens = append(tokens, Token{Type: TokenBoolean, Value: val, Line: line, Col: col})
			case "false":
				tokens = append(tokens, Token{Type: TokenBoolean, Value: val, Line: line, Col: col})
			default:
				tokens = append(tokens, Token{Type: TokenSymbol, Value: val, Line: line, Col: col})
			}
			continue
		}
		// Invalid token
		return nil, fmt.Errorf("Error invalid token")
	}

	return tokens, nil
}

func isKeywordChar(ch byte) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || ch == '_' || (ch >= '0' && ch <= '9')
}

func isSymbolChar(ch byte) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || ch == '_'
}

func isTokenChar(ch byte) bool {
	return (ch >= '0' && ch <= '9')
}
