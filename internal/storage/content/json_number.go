// Purpose: Check JSON number grammar without retaining an arbitrarily long numeric token.
// Pattern: Scalar syntax state machine.
// Usage: rawJSONSyntax consumes number bytes and reprocesses the first containing delimiter.
// Related: internal/storage/content/json_syntax.go, internal/storage/content/json_syntax_test.go.
package content

const (
	jsonNumberMinus byte = iota + 1
	jsonNumberZero
	jsonNumberInteger
	jsonNumberDot
	jsonNumberFraction
	jsonNumberExponent
	jsonNumberExponentSign
	jsonNumberExponentDigits
)

func (p *rawJSONSyntax) numberByte(value byte) bool {
	if value >= '0' && value <= '9' {
		switch p.number {
		case jsonNumberMinus:
			p.number = jsonNumberInteger
			if value == '0' {
				p.number = jsonNumberZero
			}
		case jsonNumberZero:
			return false
		case jsonNumberDot:
			p.number = jsonNumberFraction
		case jsonNumberExponent, jsonNumberExponentSign:
			p.number = jsonNumberExponentDigits
		}
		return true
	}
	switch value {
	case '.':
		if p.number == jsonNumberZero || p.number == jsonNumberInteger {
			p.number = jsonNumberDot
			return true
		}
	case 'e', 'E':
		if p.number == jsonNumberZero || p.number == jsonNumberInteger || p.number == jsonNumberFraction {
			p.number = jsonNumberExponent
			return true
		}
	case '+', '-':
		if p.number == jsonNumberExponent {
			p.number = jsonNumberExponentSign
			return true
		}
	}
	return false
}

func (p *rawJSONSyntax) numberComplete() bool {
	switch p.number {
	case jsonNumberZero, jsonNumberInteger, jsonNumberFraction, jsonNumberExponentDigits:
		return true
	}
	return false
}
