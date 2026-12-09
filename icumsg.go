// Package icumsg tokenizes and prints [ICU MessageFormat] 1.0 (ICU 4.8 and later),
// but not MessageFormat 2.0 ([UTS #35 Part 9]).
//
// [ICU MessageFormat]: https://unicode-org.github.io/icu/userguide/format_parse/messages/
// [UTS #35 Part 9]: https://unicode.org/reports/tr35/tr35-messageFormat.html
package icumsg

import (
	"errors"
	"iter"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/romshark/cldr/locale"
	"github.com/romshark/cldr/plural"
)

// TokenType identifies a [Token].
type TokenType uint8

// These groups define the meaning of [Token.IndexStart] and [Token.IndexEnd].
const (
	_ TokenType = iota

	// Literal, up to [TokenTypeOptionName]. [Token.IndexStart] and
	// [Token.IndexEnd] are byte offsets in the input string.

	TokenTypeLiteral      // Any literal
	TokenTypeSimpleArg    // { arg }
	TokenTypePluralOffset // offset:1
	TokenTypeArgName      // The name of any argument

	// These types follow [TokenTypeArgName].

	TokenTypeArgTypeNumber   // "You have {count, number} new messages."
	TokenTypeArgTypeDate     // "Your appointment is on {appointmentDate, date}."
	TokenTypeArgTypeTime     // "The train departs at {departureTime, time}."
	TokenTypeArgTypeSpellout // "You have {count, spellout} new notifications."
	TokenTypeArgTypeOrdinal  // "You came in {place, ordinal} place!"
	TokenTypeArgTypeDuration // "Estimated time: {seconds, duration}."

	// These styles follow an argument type.

	TokenTypeArgStyleShort
	TokenTypeArgStyleMedium
	TokenTypeArgStyleLong
	TokenTypeArgStyleFull
	TokenTypeArgStyleInteger
	TokenTypeArgStyleCurrency
	TokenTypeArgStylePercent
	TokenTypeArgStyleCustom
	TokenTypeArgStyleSkeleton

	// TokenTypeOptionName follows [TokenTypeOption] or [TokenTypeOptionNumber].
	// Number-option names include the '='.

	TokenTypeOptionName

	// Complex. [Token.IndexStart] is an input byte offset; [Token.IndexEnd] is the
	// terminator's index among this message's tokens (see [Tokenizer.Tokenize]).

	TokenTypePlural        // {arg, plural, ...}
	TokenTypeSelect        // {arg, select, ...}
	TokenTypeSelectOrdinal // {arg, selectordinal, ...}
	TokenTypeOption        // name { ... } in a select, if name isn't other
	TokenTypeOptionZero    // zero { ... }
	TokenTypeOptionOne     // one { ... }
	TokenTypeOptionTwo     // two { ... }
	TokenTypeOptionFew     // few { ... }
	TokenTypeOptionMany    // many { ... }
	TokenTypeOptionOther   // other { ... }
	TokenTypeOptionNumber  // =2 { ... }

	// Terminator. [Token.IndexStart] is the terminated token's index;
	// [Token.IndexEnd] is the input byte offset after '}' (see [Tokenizer.Tokenize]).

	TokenTypeOptionTerm     // } Terminator of an option
	TokenTypeComplexArgTerm // } Terminator of a complex argument
)

func (t TokenType) String() string {
	switch t {
	case TokenTypeLiteral:
		return "literal"
	case TokenTypeSimpleArg:
		return "simple argument"
	case TokenTypePlural:
		return "plural argument"
	case TokenTypePluralOffset:
		return "plural argument offset"
	case TokenTypeSelect:
		return "select argument"
	case TokenTypeSelectOrdinal:
		return "select ordinal argument"
	case TokenTypeArgName:
		return "argument name"
	case TokenTypeArgTypeNumber:
		return "argument type number"
	case TokenTypeArgTypeDate:
		return "argument type date"
	case TokenTypeArgTypeTime:
		return "argument type time"
	case TokenTypeArgTypeSpellout:
		return "argument type spellout"
	case TokenTypeArgTypeOrdinal:
		return "argument type ordinal"
	case TokenTypeArgTypeDuration:
		return "argument type duration"
	case TokenTypeArgStyleShort:
		return "argument style short"
	case TokenTypeArgStyleMedium:
		return "argument style medium"
	case TokenTypeArgStyleLong:
		return "argument style long"
	case TokenTypeArgStyleFull:
		return "argument style full"
	case TokenTypeArgStyleInteger:
		return "argument style integer"
	case TokenTypeArgStyleCurrency:
		return "argument style currency"
	case TokenTypeArgStylePercent:
		return "argument style percent"
	case TokenTypeArgStyleCustom:
		return "argument style custom"
	case TokenTypeArgStyleSkeleton:
		return "argument style skeleton"
	case TokenTypeOptionName:
		return "option name"
	case TokenTypeOption:
		return "option"
	case TokenTypeOptionZero:
		return "option zero"
	case TokenTypeOptionOne:
		return "option one"
	case TokenTypeOptionTwo:
		return "option two"
	case TokenTypeOptionFew:
		return "option few"
	case TokenTypeOptionMany:
		return "option many"
	case TokenTypeOptionOther:
		return "option other"
	case TokenTypeOptionNumber:
		return "option =n"
	case TokenTypeOptionTerm:
		return "option terminator"
	case TokenTypeComplexArgTerm:
		return "complex argument terminator"
	}
	return "unknown"
}

// Token is part of a message, such as a literal or argument.
type Token struct {
	// IndexStart and IndexEnd depend on Type; see the token type groups.
	IndexStart, IndexEnd int
	Type                 TokenType
}

// Tokenizer splits messages into tokens. Its zero value is ready to use,
// but not concurrently. A Tokenizer must not be copied after first use.
type Tokenizer struct {
	cardinal, ordinal plural.Categories
	s                 string
	pos               int
	level             int // The nesting level of the current message.

	// moreNames holds the option names after the first 8 in validateOptions.
	moreNames map[string]struct{}
}

// MaxNestingLevel is the deepest option-message level, with the root at 0.
// It prevents stack overflow and matches MAX_NESTED_LEVELS in [messagepattern.h].
//
// [messagepattern.h]: https://github.com/unicode-org/icu/blob/release-78.3/icu4c/source/common/unicode/messagepattern.h
const MaxNestingLevel = 1023

// Pos returns Tokenize's error offset, or the input length after success.
func (t *Tokenizer) Pos() int { return t.pos }

// Errors returned by [Tokenizer.Tokenize]. [Tokenizer.Pos] locates them.
var (
	ErrUnclosedQuote         = errors.New("unclosed quote")
	ErrUnexpectedToken       = errors.New("unexpected token")
	ErrUnexpectedEOF         = errors.New("unexpected EOF")
	ErrExpectedComma         = errors.New("expected comma")
	ErrExpectedColon         = errors.New("expected colon")
	ErrExpectBracketOpen     = errors.New("expect opening bracket")
	ErrExpectBracketClose    = errors.New("expect closing bracket")
	ErrMissingOptionOther    = errors.New("missing the mandatory 'other' option")
	ErrInvalidOption         = errors.New("invalid option")
	ErrDuplicateOption       = errors.New("duplicate option")
	ErrInvalidArgNumber      = errors.New("invalid argument number")
	ErrNestingTooDeep        = errors.New("nesting too deep")
	ErrInvalidOffset         = errors.New("invalid offset")
	ErrUnsupportedPluralRule = errors.New("plural rule unsupported for locale")
)

// String returns the part of s represented by t.
// buffer must contain s's tokens (see [Tokenizer.Tokenize]).
func (t Token) String(s string, buffer []Token) string {
	if t.Type < TokenTypePlural {
		return s[t.IndexStart:t.IndexEnd] // Literals
	} else if t.Type > TokenTypeOptionNumber {
		return s[buffer[t.IndexStart].IndexStart:t.IndexEnd] // Terminators
	}
	// t.Type >= [TokenTypePlural] && t.Type <= [TokenTypeOptionNumber]
	return s[t.IndexStart:buffer[t.IndexEnd].IndexEnd] // Complex
}

// Options yields the option-token indexes of the select, plural, or
// selectordinal at buffer[tokenIndex]. Other token types yield nothing.
func Options(buffer []Token, tokenIndex int) iter.Seq[int] {
	var endIndex int
	switch buffer[tokenIndex].Type {
	case TokenTypeSelect, TokenTypePlural, TokenTypeSelectOrdinal:
		endIndex = buffer[tokenIndex].IndexEnd
	default:
		return func(yield func(int) bool) {}
	}
	return func(yield func(int) bool) {
		// Skip the argument name.
		for ti := tokenIndex + 2; ti < endIndex; {
			switch buffer[ti].Type {
			case TokenTypeOption,
				TokenTypeOptionZero,
				TokenTypeOptionOne,
				TokenTypeOptionTwo,
				TokenTypeOptionFew,
				TokenTypeOptionMany,
				TokenTypeOptionOther,
				TokenTypeOptionNumber:
				if !yield(ti) {
					return
				}
				// Never skip backward across separately tokenized messages.
				ti = max(ti+1, buffer[ti].IndexEnd)
			default:
				ti++
			}
		}
	}
}

// OptionsPresencePolicy defines treatment of known options.
type OptionsPresencePolicy int8

const (
	// OptionsPresencePolicyOptional permits missing select options.
	OptionsPresencePolicyOptional OptionsPresencePolicy = iota

	// OptionsPresencePolicyRequired requires every expected select option.
	OptionsPresencePolicyRequired
)

// OptionUnknownPolicy defines treatment of unknown select options.
type OptionUnknownPolicy int8

const (
	// OptionUnknownPolicyIgnore ignores unknown select options.
	OptionUnknownPolicyIgnore OptionUnknownPolicy = iota
	// OptionUnknownPolicyReject rejects unknown select options.
	OptionUnknownPolicyReject
)

// SelectOptions returns a select argument's expected options and policies.
// Options may omit "other"; nil disables policies, while an empty non-nil
// slice permits only "other".
type SelectOptions func(argName string) (
	[]string, OptionsPresencePolicy, OptionUnknownPolicy,
)

// Tokenize resets the tokenizer and appends s's tokens to buffer. Token links
// use indexes within s's tokens, so pass that subslice to [Token.String],
// [Options], [Analyze], [Errors], and [Printer.Print] when buffer was non-empty:
//
//	n := len(buffer)
//	buffer, err = tokenizer.Tokenize(locale, buffer, s)
//	tokens := buffer[n:] // The tokens of s.
//
// Invalid input returns buffer unchanged; [Tokenizer.Pos] locates the error.
// Option messages deeper than [MaxNestingLevel] fail with [ErrNestingTooDeep].
func (t *Tokenizer) Tokenize(
	locale locale.Tag, buffer []Token, s string,
) ([]Token, error) {
	t.s, t.pos, t.level = s, 0, 0 // Reset tokenizer.
	t.cardinal, t.ordinal = plural.LocaleCategories(locale)

	if s == "" {
		return buffer, nil
	}
	if strings.IndexByte(s, '{') == -1 && strings.IndexByte(s, '}') == -1 {
		// Without braces, no apostrophe can quote syntax; see startsQuote.
		t.pos = len(s)
		return append(buffer, Token{
			IndexStart: 0,
			IndexEnd:   len(s),
			Type:       TokenTypeLiteral,
		}), nil
	}

	// Start links at the first token of s.
	tokens, err := t.consumeExpr(buffer[len(buffer):], false)
	if err == nil && t.pos != len(s) {
		err = ErrUnexpectedToken
	}
	if err != nil {
		// Drop partially linked tokens.
		return buffer, err
	}
	if len(buffer) == 0 {
		return tokens, nil
	}
	return append(buffer, tokens...), nil
}

// consumeExpr consumes a message or sub-message.
// pluralStyle must be true inside a plural or selectordinal option.
// See [startsQuote].
func (t *Tokenizer) consumeExpr(buffer []Token, pluralStyle bool) ([]Token, error) {
	var err error
	for t.pos < len(t.s) {
		if t.s[t.pos] == '}' {
			break
		}
		if t.s[t.pos] == '{' {
			buffer, err = t.consumeArgument(buffer)
			if err != nil {
				return buffer, err
			}
		} else {
			buffer, err = t.consumeLiteral(buffer, pluralStyle)
			if err != nil {
				return buffer, err
			}
		}
	}
	return buffer, nil
}

// mayEndArgName marks the ASCII syntax and whitespace bytes, which end an
// argName, and the bytes of non-ASCII runes, which need a closer look.
var mayEndArgName = func() (t [256]bool) {
	for b := range t {
		r := rune(b)
		t[b] = r >= utf8.RuneSelf ||
			unicode.Is(unicode.Pattern_Syntax, r) || isWhitespace(r)
	}
	return t
}()

// indexOfArgNameEnd returns the first invalid ICU argName rune in s[i:].
func indexOfArgNameEnd(s string, i int) int {
	for j := i; j < len(s); {
		if !mayEndArgName[s[j]] {
			j++
			continue
		}
		if s[j] < utf8.RuneSelf {
			return j
		}
		r, size := utf8.DecodeRuneInString(s[j:])
		if unicode.Is(unicode.Pattern_Syntax, r) || isWhitespace(r) {
			return j
		}
		j += size
	}
	return len(s)
}

func (t *Tokenizer) consumeArgument(buffer []Token) ([]Token, error) {
	start := t.pos
	t.pos++ // Consume the '{'.

	t.skipWhitespaces()
	startName := t.pos

	endName := indexOfArgNameEnd(t.s, t.pos)
	t.pos = endName
	t.skipWhitespaces()

	if t.isEOF() {
		return buffer, ErrUnexpectedEOF
	}
	name := t.s[startName:endName]
	if name == "" {
		return buffer, ErrUnexpectedToken // An argument needs a name.
	}
	if isDigits(name) && !isValidArgNumber(name) {
		t.pos = startName
		return buffer, ErrInvalidArgNumber
	}
	beforeSign := t.pos
	switch t.s[t.pos] {
	case '}':
		// Simple argument.
		t.pos++ // Consume the '}'.
		buffer = append(buffer, Token{
			IndexStart: start,
			IndexEnd:   t.pos,
			Type:       TokenTypeSimpleArg,
		}, Token{
			IndexStart: startName,
			IndexEnd:   endName,
			Type:       TokenTypeArgName,
		})
		return buffer, nil
	case ',':
		// Simple argument with formatting or complex argument.
		t.pos++ // Consume the comma.
		t.skipWhitespaces()
		if t.isEOF() {
			return buffer, ErrUnexpectedEOF
		}

		tokenArgType := t.consumeArgType()
		if tokenArgType.Type != 0 {
			t.skipWhitespaces()
			if t.isEOF() {
				return buffer, ErrUnexpectedEOF
			}
			var tokenArgStyle Token
			if t.s[t.pos] == ',' {
				t.pos++ // Consume the comma.
				t.skipWhitespaces()
				var err error
				tokenArgStyle, err = t.consumeArgStyle()
				if err != nil {
					return buffer, err
				}
				t.skipWhitespaces()
			}

			if t.isEOF() {
				return buffer, ErrUnexpectedEOF
			}
			if t.s[t.pos] != '}' {
				return buffer, ErrExpectBracketClose
			}
			t.pos++ // Consume the closing bracket.

			buffer = append(buffer, Token{
				IndexStart: start,
				IndexEnd:   t.pos,
				Type:       TokenTypeSimpleArg,
			}, Token{
				IndexStart: startName,
				IndexEnd:   endName,
				Type:       TokenTypeArgName,
			}, tokenArgType)
			if tokenArgStyle.Type != 0 {
				buffer = append(buffer, tokenArgStyle)
			}

			return buffer, nil
		}

		switch {
		case strings.HasPrefix(t.s[t.pos:], "plural"):
			t.pos += len("plural") // Consume "plural".
			t.skipWhitespaces()
			return t.consumePluralArg(buffer, start, startName, endName,
				TokenTypePlural, t.cardinal)
		case strings.HasPrefix(t.s[t.pos:], "selectordinal"):
			t.pos += len("selectordinal") // Consume "selectordinal".
			t.skipWhitespaces()
			return t.consumePluralArg(buffer, start, startName, endName,
				TokenTypeSelectOrdinal, t.ordinal)
		case strings.HasPrefix(t.s[t.pos:], "select"):
			t.pos += len("select") // Consume "select".
			t.skipWhitespaces()
			return t.consumeSelectArg(buffer, start, startName, endName)
		}
		return buffer, ErrUnexpectedToken
	default:
		t.pos = beforeSign // Rollback.
		return buffer, ErrUnexpectedToken
	}
}

func (t *Tokenizer) consumeArgType() (token Token) {
	type TypeValPair struct {
		Value string
		Type  TokenType
	}
	for _, argType := range [...]TypeValPair{
		{"number", TokenTypeArgTypeNumber},
		{"date", TokenTypeArgTypeDate},
		{"time", TokenTypeArgTypeTime},
		{"spellout", TokenTypeArgTypeSpellout},
		{"ordinal", TokenTypeArgTypeOrdinal},
		{"duration", TokenTypeArgTypeDuration},
	} {
		if strings.HasPrefix(t.s[t.pos:], argType.Value) {
			start := t.pos
			t.pos += len(argType.Value) // Consume argType.
			return Token{
				IndexStart: start,
				IndexEnd:   t.pos,
				Type:       argType.Type,
			}
		}
	}
	return Token{}
}

// consumeArgStyle consumes a simple argument's argStyle. As in
// [ICU MessageFormat], it ends at the first unquoted, unmatched '}'. Every
// apostrophe toggles quoting, and trailing whitespace is excluded.
//
// [ICU MessageFormat]: https://unicode-org.github.io/icu-docs/apidoc/released/icu4j/com/ibm/icu/text/MessageFormat.html
func (t *Tokenizer) consumeArgStyle() (token Token, err error) {
	type TypeValPair struct {
		Value string
		Type  TokenType
	}
	start := t.pos

	nestedBraces := 0
LOOP:
	for ; t.pos < len(t.s); t.pos++ {
		switch t.s[t.pos] {
		case '\'':
			n := strings.IndexByte(t.s[t.pos+1:], '\'')
			if n == -1 {
				return Token{}, ErrUnclosedQuote
			}
			t.pos += 1 + n // Skip to the closing apostrophe.
		case '{':
			nestedBraces++
		case '}':
			if nestedBraces == 0 {
				break LOOP
			}
			nestedBraces--
		}
	}
	style := strings.TrimRightFunc(t.s[start:t.pos], isWhitespace)
	end := start + len(style)
	t.pos = end

	if strings.HasPrefix(style, "::") {
		if style == "::" {
			t.pos = start + 2 // Rollback to after the "::".
			if t.isEOF() {
				return Token{}, ErrUnexpectedEOF
			}
			return Token{}, ErrUnexpectedToken
		}
		return Token{
			IndexStart: start,
			IndexEnd:   end,
			Type:       TokenTypeArgStyleSkeleton,
		}, nil
	}

	for _, argStyle := range [...]TypeValPair{
		{"short", TokenTypeArgStyleShort},
		{"medium", TokenTypeArgStyleMedium},
		{"long", TokenTypeArgStyleLong},
		{"full", TokenTypeArgStyleFull},
		{"integer", TokenTypeArgStyleInteger},
		{"currency", TokenTypeArgStyleCurrency},
		{"percent", TokenTypeArgStylePercent},
	} {
		if style == argStyle.Value {
			return Token{
				IndexStart: start,
				IndexEnd:   end,
				Type:       argStyle.Type,
			}, nil
		}
	}

	if style == "" {
		return Token{}, nil
	}
	return Token{
		IndexStart: start,
		IndexEnd:   end,
		Type:       TokenTypeArgStyleCustom,
	}, nil
}

func (t *Tokenizer) skipWhitespaces() {
	for t.pos < len(t.s) {
		r, size := rune(t.s[t.pos]), 1
		if r >= utf8.RuneSelf {
			r, size = utf8.DecodeRuneInString(t.s[t.pos:])
		}
		if !isWhitespace(r) {
			return
		}
		t.pos += size
	}
}

// consumeSelectArg consumes a select after `{name, select`.
func (t *Tokenizer) consumeSelectArg(
	buffer []Token, start, startName, endName int,
) ([]Token, error) {
	if t.isEOF() {
		return buffer, ErrUnexpectedEOF
	}
	if t.s[t.pos] != ',' {
		return buffer, ErrExpectedComma
	}
	t.pos++ // Consume the comma.
	t.skipWhitespaces()

	initiatorBufIndex := len(buffer)

	buffer = append(buffer, Token{
		IndexStart: start,
		IndexEnd:   0, // This is determined later.
		Type:       TokenTypeSelect,
	}, Token{
		IndexStart: startName,
		IndexEnd:   endName,
		Type:       TokenTypeArgName,
	})
	for {
		t.skipWhitespaces()
		if t.isEOF() {
			return buffer, ErrUnexpectedEOF
		}
		if t.s[t.pos] == '}' {
			t.pos++ // Consume the closing bracket.
			break
		}

		var err error
		buffer, err = t.consumeOption(buffer)
		if err != nil {
			return buffer, err
		}
	}

	// Skip the select and its name.
	if err := t.validateOptions(buffer, initiatorBufIndex+2, start); err != nil {
		return buffer, err
	}

	// Link the argument to its terminator.
	buffer[initiatorBufIndex].IndexEnd = len(buffer)
	buffer = append(buffer, Token{
		IndexStart: initiatorBufIndex,
		IndexEnd:   t.pos,
		Type:       TokenTypeComplexArgTerm,
	})
	return buffer, nil
}

func (t *Tokenizer) consumeOption(buffer []Token) ([]Token, error) {
	start := t.pos
	var initiatorBufIndex int
	tp := TokenTypeOption

	end := indexOfArgNameEnd(t.s, t.pos)
	if start == end {
		return buffer, ErrInvalidOption
	}
	if t.s[start:end] == "other" {
		tp = TokenTypeOptionOther
	}
	t.pos = end

	initiatorBufIndex = len(buffer)
	buffer = append(buffer, Token{
		IndexStart: start,
		IndexEnd:   0, // Set later to terminator buffer index.
		Type:       tp,
	})
	if tp == TokenTypeOption {
		buffer = append(buffer, Token{
			IndexStart: start,
			IndexEnd:   t.pos,
			Type:       TokenTypeOptionName,
		})
	}

	t.skipWhitespaces()
	if t.isEOF() {
		return buffer, ErrUnexpectedEOF
	}
	if t.s[t.pos] != '{' {
		return buffer, ErrExpectBracketOpen
	}
	if t.level >= MaxNestingLevel {
		return buffer, ErrNestingTooDeep
	}
	t.pos++ // Consume the opening bracket.

	var err error
	// '#' is not a syntax character in a select option.
	t.level++
	buffer, err = t.consumeExpr(buffer, false)
	t.level--
	if err != nil {
		return buffer, err
	}

	if t.isEOF() {
		return buffer, ErrUnexpectedEOF
	}
	if t.s[t.pos] != '}' {
		return buffer, ErrExpectBracketClose
	}
	t.pos++ // Consume closing bracket.

	// Link the option to its terminator.
	buffer[initiatorBufIndex].IndexEnd = len(buffer)
	buffer = append(buffer, Token{
		IndexStart: initiatorBufIndex,
		IndexEnd:   t.pos,
		Type:       TokenTypeOptionTerm,
	})

	return buffer, nil
}

func (t *Tokenizer) consumeOptionPlural(
	buffer []Token, f plural.Categories,
) ([]Token, error) {
	start := t.pos
	tp := TokenTypeOptionNumber
	var initiatorBufIndex int
	numStart := t.pos
	if t.s[t.pos] == '=' {
		t.pos++ // Consume the equal sign.
		end := indexOfNumberEnd(t.s, t.pos)
		if end == len(t.s) {
			t.pos = end
			return buffer, ErrUnexpectedEOF
		}
		if !isNumber(t.s[t.pos:end]) {
			return buffer, ErrInvalidOption // '=' not followed by a number.
		}
		t.pos = end
	} else {
		for t.pos < len(t.s) {
			r, size := rune(t.s[t.pos]), 1
			if r >= utf8.RuneSelf {
				r, size = utf8.DecodeRuneInString(t.s[t.pos:])
			}
			if r == '{' || r == '}' || r == ',' || isWhitespace(r) {
				break
			}
			t.pos += size
		}

		option := t.s[start:t.pos]
		switch option {
		case "zero":
			if !f.Zero {
				t.pos = start // Rollback.
				return buffer, ErrUnsupportedPluralRule
			}
			tp = TokenTypeOptionZero
		case "one":
			if !f.One {
				t.pos = start // Rollback.
				return buffer, ErrUnsupportedPluralRule
			}
			tp = TokenTypeOptionOne
		case "two":
			if !f.Two {
				t.pos = start // Rollback.
				return buffer, ErrUnsupportedPluralRule
			}
			tp = TokenTypeOptionTwo
		case "few":
			if !f.Few {
				t.pos = start // Rollback.
				return buffer, ErrUnsupportedPluralRule
			}
			tp = TokenTypeOptionFew
		case "many":
			if !f.Many {
				t.pos = start // Rollback.
				return buffer, ErrUnsupportedPluralRule
			}
			tp = TokenTypeOptionMany
		case "other":
			tp = TokenTypeOptionOther
		default:
			t.pos = start // Roll back to start.
			return buffer, ErrInvalidOption
		}
	}

	initiatorBufIndex = len(buffer)
	buffer = append(buffer, Token{
		IndexStart: start,
		IndexEnd:   0, // Set later to terminator buffer index.
		Type:       tp,
	})
	if tp == TokenTypeOptionNumber {
		buffer = append(buffer, Token{
			IndexStart: numStart,
			IndexEnd:   t.pos,
			Type:       TokenTypeOptionName,
		})
	}

	t.skipWhitespaces()
	if t.isEOF() {
		return buffer, ErrUnexpectedEOF
	}
	if t.s[t.pos] != '{' {
		return buffer, ErrExpectBracketOpen
	}
	if t.level >= MaxNestingLevel {
		return buffer, ErrNestingTooDeep
	}
	t.pos++ // Consume the opening bracket.

	var err error
	// '#' is a syntax character in plural and selectordinal options.
	t.level++
	buffer, err = t.consumeExpr(buffer, true)
	t.level--
	if err != nil {
		return buffer, err
	}

	if t.isEOF() {
		return buffer, ErrUnexpectedEOF
	}
	if t.s[t.pos] != '}' {
		return buffer, ErrExpectBracketClose
	}

	// Link the option to its terminator.
	buffer[initiatorBufIndex].IndexEnd = len(buffer)
	t.pos++ // Consume closing bracket.
	buffer = append(buffer, Token{
		IndexStart: initiatorBufIndex,
		IndexEnd:   t.pos,
		Type:       TokenTypeOptionTerm,
	})

	return buffer, nil
}

// consumePluralArg consumes a plural or selectordinal after its type.
// Both use [ICU4C MessageFormat] pluralStyle syntax. tp identifies the
// argument and rules limits its plural categories.
//
// [ICU4C MessageFormat]: https://unicode-org.github.io/icu-docs/apidoc/released/icu4c/classicu_1_1MessageFormat.html
func (t *Tokenizer) consumePluralArg(
	buffer []Token, start, startName, endName int, tp TokenType, rules plural.Categories,
) ([]Token, error) {
	if t.isEOF() {
		return buffer, ErrUnexpectedEOF
	}
	if t.s[t.pos] != ',' {
		return buffer, ErrExpectedComma
	}
	t.pos++ // Consume the comma.
	t.skipWhitespaces()

	initiatorBufIndex := len(buffer)

	buffer = append(buffer, Token{
		IndexStart: start,
		IndexEnd:   0, // This is determined later.
		Type:       tp,
	}, Token{
		IndexStart: startName,
		IndexEnd:   endName,
		Type:       TokenTypeArgName,
	})

	// [ICU4C PluralFormat] permits whitespace after the offset colon, not before.
	//
	// [ICU4C PluralFormat]: https://unicode-org.github.io/icu-docs/apidoc/released/icu4c/classicu_1_1PluralFormat.html
	if t.isEOF() {
		return buffer, ErrUnexpectedEOF
	}
	if strings.HasPrefix(t.s[t.pos:], "offset") {
		t.pos += len("offset") // Consume "offset".
		if t.isEOF() {
			return buffer, ErrUnexpectedEOF
		}
		if t.s[t.pos] != ':' {
			return buffer, ErrExpectedColon
		}
		t.pos++ // Consume the colon.
		t.skipWhitespaces()

		var err error
		buffer, err = t.consumePluralOffsetNum(buffer)
		if err != nil {
			return buffer, err
		}
	}
	for {
		t.skipWhitespaces()
		if t.isEOF() {
			return buffer, ErrUnexpectedEOF
		}
		if t.s[t.pos] == '}' {
			t.pos++ // Consume the closing bracket.
			break
		}

		var err error
		buffer, err = t.consumeOptionPlural(buffer, rules)
		if err != nil {
			return buffer, err
		}
	}

	// Skip the argument and its name.
	if err := t.validateOptions(buffer, initiatorBufIndex+2, start); err != nil {
		return buffer, err
	}

	// Link the argument to its terminator.
	buffer[initiatorBufIndex].IndexEnd = len(buffer)
	buffer = append(buffer, Token{
		IndexStart: initiatorBufIndex,
		IndexEnd:   t.pos,
		Type:       TokenTypeComplexArgTerm,
	})
	return buffer, nil
}

func (t *Tokenizer) validateOptions(buffer []Token, bufIndex, startArg int) error {
	var zero, one, two, few, many, other bool
	// Track select names and normalized =n keys. Search the first eight
	// linearly; most arguments fit, and this is faster than a map.
	names := make([]string, 0, 8)
	defer func() {
		// Keep a small map for the next call, but not its names,
		// which hold on to t.s. Drop a large map to free its memory.
		if len(t.moreNames) > 1024 {
			t.moreNames = nil
		} else {
			clear(t.moreNames)
		}
	}()
	for i := bufIndex; i < len(buffer); i++ {
		opt := buffer[i]
		switch opt.Type {
		case TokenTypeOptionZero:
			if zero {
				t.pos = opt.IndexStart
				return ErrDuplicateOption
			}
			zero = true
			i = opt.IndexEnd // Skip contents.
		case TokenTypeOptionOne:
			if one {
				t.pos = opt.IndexStart
				return ErrDuplicateOption
			}
			one = true
			i = opt.IndexEnd // Skip contents.
		case TokenTypeOptionTwo:
			if two {
				t.pos = opt.IndexStart
				return ErrDuplicateOption
			}
			two = true
			i = opt.IndexEnd // Skip contents.
		case TokenTypeOptionFew:
			if few {
				t.pos = opt.IndexStart
				return ErrDuplicateOption
			}
			few = true
			i = opt.IndexEnd // Skip contents.
		case TokenTypeOptionMany:
			if many {
				t.pos = opt.IndexStart
				return ErrDuplicateOption
			}
			many = true
			i = opt.IndexEnd // Skip contents.
		case TokenTypeOptionOther:
			if other {
				t.pos = opt.IndexStart
				return ErrDuplicateOption
			}
			other = true
			i = opt.IndexEnd // Skip contents.
		case TokenTypeOptionNumber, TokenTypeOption:
			nameToken := buffer[i+1]
			name := t.s[nameToken.IndexStart:nameToken.IndexEnd]
			if opt.Type == TokenTypeOptionNumber {
				name = explicitValueKey(name)
			}
			_, dup := t.moreNames[name]
			if dup || slices.Contains(names, name) {
				t.pos = nameToken.IndexStart
				return ErrDuplicateOption
			}
			if len(names) < cap(names) {
				names = append(names, name)
			} else {
				if t.moreNames == nil {
					t.moreNames = make(map[string]struct{})
				}
				t.moreNames[name] = struct{}{}
			}
			i = opt.IndexEnd // Skip contents.
		}
	}
	if !other {
		t.pos = startArg // Rollback.
		return ErrMissingOptionOther
	}
	return nil
}

// explicitValueKey normalizes equal =n values such as "=1", "=01", and
// "=1.0", which [ICU4C PluralFormat] treats as duplicate options.
//
// [ICU4C PluralFormat]: https://unicode-org.github.io/icu-docs/apidoc/released/icu4c/classicu_1_1PluralFormat.html
func explicitValueKey(name string) string {
	num := name[1:] // Skip the '='.
	// Keep common integers unchanged and avoid float conversion.
	if len(num) <= 15 && (num[0] != '0' || num == "0") && isDigits(num) {
		return name
	}
	v, _ := strconv.ParseFloat(num, 64)
	if v == 0 {
		v = 0 // Make -0 the same key as 0.
	}
	return "=" + strconv.FormatFloat(v, 'f', -1, 64)
}

// isValidArgNumber reports whether ASCII digits form an ICU argument number:
// no leading zero and at most int16, as stored by [ICU4C MessagePattern].
//
// [ICU4C MessagePattern]: https://unicode-org.github.io/icu-docs/apidoc/released/icu4c/classicu_1_1MessagePattern.html
func isValidArgNumber(s string) bool {
	if s[0] == '0' {
		return s == "0" // No leading zero.
	}
	n := 0
	for i := range len(s) {
		n = n*10 + int(s[i]-'0')
		if n > math.MaxInt16 {
			return false
		}
	}
	return true
}

// isDigits reports whether s consists of ASCII digits only.
func isDigits(s string) bool {
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// isWhitespace reports ICU's ignorable Pattern_White_Space.
func isWhitespace(r rune) bool {
	if r < utf8.RuneSelf {
		return r == ' ' || ('\t' <= r && r <= '\r')
	}
	return unicode.Is(unicode.Pattern_White_Space, r)
}

func (t *Tokenizer) isEOF() bool { return t.pos >= len(t.s) }

func (t *Tokenizer) consumePluralOffsetNum(buffer []Token) ([]Token, error) {
	end := indexOfNumberEnd(t.s, t.pos)
	if end == len(t.s) {
		t.pos = end
		return buffer, ErrUnexpectedEOF
	}
	if !isNumber(t.s[t.pos:end]) {
		return buffer, ErrInvalidOffset
	}
	buffer = append(buffer, Token{
		IndexStart: t.pos,
		IndexEnd:   end,
		Type:       TokenTypePluralOffset,
	})
	t.pos = end
	return buffer, nil
}

// indexOfNumberEnd finds the end of an explicit value or offset in s[i:].
func indexOfNumberEnd(s string, i int) int {
	for ; i < len(s); i++ {
		switch b := s[i]; {
		case '0' <= b && b <= '9', b == '+', b == '-', b == '.', b == 'e', b == 'E':
		default:
			return i
		}
	}
	return len(s)
}

// isNumber reports whether s is an unlocalized ASCII double accepted by
// [ICU4C PluralFormat], as defined by [ICU4C ChoiceFormat].
//
// [ICU4C PluralFormat]: https://unicode-org.github.io/icu-docs/apidoc/released/icu4c/classicu_1_1PluralFormat.html
// [ICU4C ChoiceFormat]: https://unicode-org.github.io/icu-docs/apidoc/released/icu4c/classicu_1_1ChoiceFormat.html
func isNumber(s string) bool {
	if s != "" && isDigits(s) {
		return true // Most numbers are integers, which need no ParseFloat.
	}
	_, err := strconv.ParseFloat(s, 64)
	// Numbers out of range, such as 1e999, round to infinity.
	return err == nil || errors.Is(err, strconv.ErrRange)
}

var endOfLiteral = [256]bool{'\'': true, '{': true, '}': true}

// startsQuote reports whether an apostrophe before b starts quoted text.
// pluralStyle makes '#' syntax in plural and selectordinal options.
//
// ICU also quotes '|' in unsupported choice arguments.
func startsQuote(b byte, pluralStyle bool) bool {
	return b == '{' || b == '}' || (pluralStyle && b == '#')
}

// consumeLiteral stops before the next unquoted brace.
// It follows ICU's [DOUBLE_OPTIONAL] apostrophe mode: doubled apostrophes escape one,
// while a single apostrophe [quotes] only syntax recognized by startsQuote.
// Unlike ICU, it rejects unclosed quotes with ErrUnclosedQuote.
//
// [DOUBLE_OPTIONAL]: https://unicode-org.github.io/icu-docs/apidoc/released/icu4j/com/ibm/icu/text/MessagePattern.ApostropheMode.html
// [quotes]: https://unicode-org.github.io/icu/userguide/format_parse/messages/#quotingescaping
func (t *Tokenizer) consumeLiteral(buffer []Token, pluralStyle bool) ([]Token, error) {
	start := t.pos
	inQuote := false
	quoteStart := start

	for t.pos < len(t.s) {
		if t.pos+8 < len(t.s) {
			if endOfLiteral[t.s[t.pos]] {
				goto CHECK
			}
			if endOfLiteral[t.s[t.pos+1]] {
				t.pos++
				goto CHECK
			}
			if endOfLiteral[t.s[t.pos+2]] {
				t.pos += 2
				goto CHECK
			}
			if endOfLiteral[t.s[t.pos+3]] {
				t.pos += 3
				goto CHECK
			}
			if endOfLiteral[t.s[t.pos+4]] {
				t.pos += 4
				goto CHECK
			}
			if endOfLiteral[t.s[t.pos+5]] {
				t.pos += 5
				goto CHECK
			}
			if endOfLiteral[t.s[t.pos+6]] {
				t.pos += 6
				goto CHECK
			}
			if endOfLiteral[t.s[t.pos+7]] {
				t.pos += 7
				goto CHECK
			}
			t.pos += 8
			continue
		}

	CHECK:
		b := t.s[t.pos]
		if b == '\'' {
			// Check for an escaped quote.
			if t.pos+1 < len(t.s) && t.s[t.pos+1] == '\'' {
				t.pos += 2 // skip both
				continue
			}
			if inQuote {
				inQuote = false
				t.pos++
				continue
			}
			if t.pos+1 >= len(t.s) || !startsQuote(t.s[t.pos+1], pluralStyle) {
				t.pos++
				continue
			}
			inQuote, quoteStart = true, t.pos
			t.pos++
			continue
		}

		if !inQuote && (b == '{' || b == '}') {
			break // End of literal.
		}

		t.pos++
	}

	if inQuote {
		t.pos = quoteStart // Rollback.
		return buffer, ErrUnclosedQuote
	}
	if t.pos > start {
		buffer = append(buffer, Token{
			IndexStart: start,
			IndexEnd:   t.pos,
			Type:       TokenTypeLiteral,
		})
	}
	return buffer, nil
}
