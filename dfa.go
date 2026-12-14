package main

import "unicode"

type TokenType string

const (
	TokenVar      TokenType = "VAR"
	TokenIntLit   TokenType = "INT_LIT"
	TokenAssign   TokenType = "ASSIGN"
	TokenArithOp  TokenType = "ARITH_OP"
	TokenLParen   TokenType = "LPAREN"
	TokenRParen   TokenType = "RPAREN"
	TokenSemi     TokenType = "SEMI"
	TokenRejected TokenType = "REJECTED"
)

// 1. dfaVariable: q0 --(huruf/_)--> ((q1)) --(huruf/digit/_)--> ((q1))
func dfaVariable(s string) (TokenType, bool) {
	if len(s) == 0 {
		return TokenRejected, false
	}

	state := "q0"
	for _, r := range s {
		switch state {
		case "q0":
			if unicode.IsLetter(r) || r == '_' {
				state = "q1"
			} else {
				return TokenRejected, false
			}
		case "q1":
			if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' {
				state = "q1"
			} else {
				return TokenRejected, false
			}
		}
	}

	if state == "q1" {
		return TokenVar, true
	}
	return TokenRejected, false
}

// 2. dfaInteger: q0 --(0-9)--> ((q1)) --(0-9)--> ((q1))
func dfaInteger(s string) (TokenType, bool) {
	if len(s) == 0 {
		return TokenRejected, false
	}

	state := "q0"
	for _, r := range s {
		switch state {
		case "q0":
			if r >= '0' && r <= '9' {
				state = "q1"
			} else {
				return TokenRejected, false
			}
		case "q1":
			if r >= '0' && r <= '9' {
				state = "q1"
			} else {
				return TokenRejected, false
			}
		}
	}

	if state == "q1" {
		return TokenIntLit, true
	}
	return TokenRejected, false
}

// 3. dfaAssignOp: q0 --(=)--> ((q1))
func dfaAssignOp(s string) (TokenType, bool) {
	if len(s) == 0 {
		return TokenRejected, false
	}

	state := "q0"
	for _, r := range s {
		switch state {
		case "q0":
			if r == '=' {
				state = "q1"
			} else {
				return TokenRejected, false
			}
		default:
			return TokenRejected, false
		}
	}

	if state == "q1" {
		return TokenAssign, true
	}
	return TokenRejected, false
}

// 4. dfaArithOp: q0 --(+,-,*,/)--> ((q1))
func dfaArithOp(s string) (TokenType, bool) {
	if len(s) == 0 {
		return TokenRejected, false
	}

	state := "q0"
	for _, r := range s {
		switch state {
		case "q0":
			switch r {
			case '+', '-', '*', '/':
				state = "q1"
			default:
				return TokenRejected, false
			}
		default:
			return TokenRejected, false
		}
	}

	if state == "q1" {
		return TokenArithOp, true
	}
	return TokenRejected, false
}

// 5. dfaDelimiter:
// q0 --(()--> ((q1)) [LPAREN]
// q0 --())--> ((q2)) [RPAREN]
// q0 --(;)--> ((q3)) [SEMI]
func dfaDelimiter(s string) (TokenType, bool) {
	if len(s) == 0 {
		return TokenRejected, false
	}

	state := "q0"
	for _, r := range s {
		switch state {
		case "q0":
			switch r {
			case '(':
				state = "q1"
			case ')':
				state = "q2"
			case ';':
				state = "q3"
			default:
				return TokenRejected, false
			}
		default:
			return TokenRejected, false
		}
	}

	switch state {
	case "q1":
		return TokenLParen, true
	case "q2":
		return TokenRParen, true
	case "q3":
		return TokenSemi, true
	default:
		return TokenRejected, false
	}
}

// MultiDFA mengecek satu string sesuai urutan prioritas 1 -> 5.
func MultiDFA(s string) (TokenType, bool) {
	checks := []func(string) (TokenType, bool){
		dfaVariable,
		dfaInteger,
		dfaAssignOp,
		dfaArithOp,
		dfaDelimiter,
	}

	for _, fn := range checks {
		if tok, ok := fn(s); ok {
			return tok, true
		}
	}
	return TokenRejected, false
}

// RunMultiDFA memvalidasi seluruh slice string; jika ada yang ditolak, kembalikan false.
func RunMultiDFA(parts []string) ([]TokenType, bool) {
	result := make([]TokenType, 0, len(parts))
	for _, part := range parts {
		tok, ok := MultiDFA(part)
		if !ok {
			return nil, false
		}
		result = append(result, tok)
	}
	return result, true
}

