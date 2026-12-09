package icumsg

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/romshark/cldr/plural"
)

// Printer pretty-prints messages. It only changes the whitespace that
// [Tokenizer.Tokenize] skips and, with SortOptions, the order of options.
// Literal text and argument styles stay as written.
//
// Sorting options is safe. Options are unique,
// and [PluralFormat] matches =n options before keywords.
//
// [PluralFormat]: https://unicode-org.github.io/icu-docs/apidoc/released/icu4c/classicu_1_1PluralFormat.html
type Printer struct {
	// Indent is the whitespace for one nesting level, such as "\t".
	// If set, each option of a select, plural or selectordinal
	// goes on its own line. Otherwise, each argument stays on one line.
	Indent string

	// SortOptions sorts plural and selectordinal options by =n value,
	// then zero, one, two, few, many and other.
	// It sorts select options by name, with other last.
	SortOptions bool
}

// Print returns s pretty-printed.
// tokens are the tokens of s from [Tokenizer.Tokenize].
func (p Printer) Print(s string, tokens []Token) string {
	return string(p.Append(nil, s, tokens))
}

// Append is like [Printer.Print], but appends to dst and returns the extended buffer.
func (p Printer) Append(dst []byte, s string, tokens []Token) []byte {
	return p.appendMessage(dst, s, tokens, 0, len(tokens), 0)
}

// appendMessage appends the message in tokens[i:end].
func (p Printer) appendMessage(
	dst []byte, s string, tokens []Token, i, end, depth int,
) []byte {
	for i < end {
		t := tokens[i]
		switch t.Type {
		case TokenTypeLiteral:
			dst = append(dst, s[t.IndexStart:t.IndexEnd]...)
			i++
		case TokenTypeSimpleArg:
			dst = append(dst, '{')
			dst = append(dst, tokens[i+1].String(s, tokens)...)
			for i += 2; i < end && TokenTypeArgTypeNumber <= tokens[i].Type &&
				tokens[i].Type <= TokenTypeArgStyleSkeleton; i++ {
				dst = append(dst, ", "...)
				dst = append(dst, tokens[i].String(s, tokens)...)
			}
			dst = append(dst, '}')
		case TokenTypePlural, TokenTypeSelect, TokenTypeSelectOrdinal:
			dst = p.appendComplexArg(dst, s, tokens, i, depth)
			i = t.IndexEnd + 1
		default:
			i++ // Unreachable with the tokens of Tokenize.
		}
	}
	return dst
}

// appendComplexArg appends the select, plural or selectordinal at tokens[i].
func (p Printer) appendComplexArg(
	dst []byte, s string, tokens []Token, i, depth int,
) []byte {
	dst = append(dst, '{')
	dst = append(dst, tokens[i+1].String(s, tokens)...)
	switch tokens[i].Type {
	case TokenTypePlural:
		dst = append(dst, ", plural,"...)
	case TokenTypeSelect:
		dst = append(dst, ", select,"...)
	default:
		dst = append(dst, ", selectordinal,"...)
	}
	j := i + 2 // The first option, unless there's an offset.
	if tokens[j].Type == TokenTypePluralOffset {
		dst = append(dst, " offset:"...)
		dst = append(dst, tokens[j].String(s, tokens)...)
		j++
	}

	// Each option follows the terminator of the one before.
	end := tokens[i].IndexEnd
	if !p.SortOptions {
		for ; j < end; j = tokens[j].IndexEnd + 1 {
			dst = p.appendOption(dst, s, tokens, j, depth+1)
		}
	} else {
		dst = p.appendSortedOptions(dst, s, tokens, j, end, depth+1)
	}
	if p.Indent != "" {
		dst = p.appendBreak(dst, depth)
	}
	return append(dst, '}')
}

// sortBuffers holds the buffers of arguments with too many options to sort on the stack.
var sortBuffers = sync.Pool{New: func() any { return new([]int) }}

// appendSortedOptions appends the options from tokens[j] to tokens[end]
// in the order of [Printer.SortOptions].
func (p Printer) appendSortedOptions(
	dst []byte, s string, tokens []Token, j, end, depth int,
) []byte {
	n := 0
	for k := j; k < end; k = tokens[k].IndexEnd + 1 {
		n++
	}
	var buf [16]int // Enough for most arguments.
	options := buf[:0]
	var pooled *[]int
	if n > len(buf) {
		pooled = sortBuffers.Get().(*[]int)
		*pooled = slices.Grow((*pooled)[:0], n)
		options = *pooled
	}
	// Keywords are unique, so their types put them in order.
	var keywords [TokenTypeOptionOther - TokenTypeOptionZero + 1]int
	for ; j < end; j = tokens[j].IndexEnd + 1 {
		if t := tokens[j].Type; t == TokenTypeOption || t == TokenTypeOptionNumber {
			options = append(options, j)
		} else {
			keywords[t-TokenTypeOptionZero] = j
		}
	}
	// An argument has either select names or =n values.
	// Tokenize rejects equal names and values.
	if len(options) > 0 && tokens[options[0]].Type == TokenTypeOption {
		slices.SortFunc(options, func(a, b int) int {
			return strings.Compare(optionName(s, tokens, a), optionName(s, tokens, b))
		})
	} else {
		slices.SortFunc(options, func(a, b int) int {
			return cmp.Compare(optionValue(s, tokens, a), optionValue(s, tokens, b))
		})
	}
	for _, j := range options {
		dst = p.appendOption(dst, s, tokens, j, depth)
	}
	if pooled != nil {
		sortBuffers.Put(pooled)
	}
	for _, j := range keywords {
		if j != 0 { // No option is at index 0.
			dst = p.appendOption(dst, s, tokens, j, depth)
		}
	}
	return dst
}

// appendOption appends the option at tokens[j].
func (p Printer) appendOption(
	dst []byte, s string, tokens []Token, j, depth int,
) []byte {
	dst = p.appendBreak(dst, depth)
	start := j + 1
	switch tokens[j].Type {
	case TokenTypeOption, TokenTypeOptionNumber:
		dst = append(dst, tokens[j+1].String(s, tokens)...)
		start++ // Skip the option name.
	default:
		dst = append(dst, keyword(tokens[j].Type)...)
	}
	dst = append(dst, " {"...)
	dst = p.appendMessage(dst, s, tokens, start, tokens[j].IndexEnd, depth)
	return append(dst, '}')
}

// appendBreak starts a new line indented depth times,
// or appends a space if p.Indent is empty.
func (p Printer) appendBreak(dst []byte, depth int) []byte {
	if p.Indent == "" {
		return append(dst, ' ')
	}
	dst = append(dst, '\n')
	for range depth {
		dst = append(dst, p.Indent...)
	}
	return dst
}

// optionName returns the name of the select option at tokens[i].
func optionName(s string, tokens []Token, i int) string {
	name := tokens[i+1]
	return s[name.IndexStart:name.IndexEnd]
}

// optionValue returns the value of the =n option at tokens[i].
// A value out of range, such as 1e999, is ±Inf.
func optionValue(s string, tokens []Token, i int) float64 {
	name := tokens[i+1]
	v, _ := strconv.ParseFloat(s[name.IndexStart+len("="):name.IndexEnd], 64)
	return v
}

// keyword returns the keyword of the option type t,
// such as one for [TokenTypeOptionOne].
func keyword(t TokenType) string {
	switch t {
	case TokenTypeOptionZero:
		return plural.Zero
	case TokenTypeOptionOne:
		return plural.One
	case TokenTypeOptionTwo:
		return plural.Two
	case TokenTypeOptionFew:
		return plural.Few
	case TokenTypeOptionMany:
		return plural.Many
	}
	return plural.Other
}
