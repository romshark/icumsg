package icufmt

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/romshark/cldr/currency"
	"github.com/romshark/cldr/datetime"
	"github.com/romshark/cldr/locale"
	"github.com/romshark/cldr/number"
	"github.com/romshark/cldr/ordinal"
	"github.com/romshark/cldr/plural"
	"github.com/romshark/cldr/spellout"
	"github.com/romshark/cldr/unit"
	"github.com/romshark/icumsg"
	"github.com/romshark/icumsg/icustyle"
)

var (
	// ErrUnsupported reports an argument style that ICU formats but cldr can't,
	// such as the pattern ¤#,##0 ¤¤ or the skeleton ::currency/XYZ.
	ErrUnsupported = errors.New("unsupported style")

	// ErrMissingArg reports an argument without a value.
	ErrMissingArg = errors.New("missing argument")

	// ErrArgType reports an argument value of a type that the argument doesn't take.
	ErrArgType = errors.New("wrong argument type")
)

// ArgError reports an argument that [Message.Format] can't format.
type ArgError struct {
	Name string // Name of the argument.
	Err  error  // ErrMissingArg or ErrArgType.
}

func (e ArgError) Error() string { return e.Name + ": " + e.Err.Error() }

func (e ArgError) Unwrap() error { return e.Err }

// Message is a compiled message. It's safe for concurrent use.
type Message struct {
	nodes []node
}

// Compile returns the message src in the locale of tag.
// tokens are the tokens of src from [icumsg.Tokenizer.Tokenize].
//
// Compile fails with the first [icustyle.StyleError] of [icustyle.Errors],
// or with one whose Err wraps [ErrUnsupported] for a style that cldr can't
// format, such as the skeleton ::currency/XYZ or the date pattern y-ii.
//
// A pattern, such as #,##0.00 or yyyy-MM-dd, includes the whitespace around it,
// as ICU's [MessagePattern] parses it. So {n, number, 0.0} writes " 2.0" for 2.
// Style keywords, such as integer, [ignore case].
//
// {n, number, currency} takes the currency from [currency.ForLocale]
// at the current time. So it infers the region of a locale without one,
// such as US for en. ICU [doesn't infer it] and writes ¤3.00 in en.
// Patterns don't infer it, as [number.Pattern] describes.
//
// [MessagePattern]: https://github.com/unicode-org/icu/blob/release-78.3/icu4c/source/common/messagepattern.cpp#L663
// [ignore case]: https://github.com/unicode-org/icu/blob/release-78.3/icu4c/source/i18n/msgfmt.cpp#L1796
// [doesn't infer it]: https://github.com/unicode-org/icu/blob/release-78.3/icu4c/source/common/ucurr.cpp#L346
func Compile(tag locale.Tag, src string, tokens []icumsg.Token) (*Message, error) {
	for err := range icustyle.Errors(tag, src, tokens) {
		return nil, err
	}
	c := compiler{tag: tag, src: src, tokens: tokens, decimal: number.Decimal(tag)}
	c.cardinal, c.ordinal = plural.LocaleFuncs(tag)
	nodes, err := c.message(0, len(tokens), false)
	if err != nil {
		return nil, err
	}
	return &Message{nodes: nodes}, nil
}

// Format returns the message with args. It fails with an [ArgError]
// if an argument is missing or has a value of the wrong type.
// For a missing argument, ICU's [MessageFormat] [writes {name}] instead.
// If two args have the same name, the first one counts.
//
// A numbered argument, such as {0}, takes the name "0".
// The arguments take these values:
//   - number, plural, selectordinal, spellout, ordinal and duration:
//     a number from [Int], [Int64], [Uint64] or [Float64]
//   - date and time: a [Time], written in its location
//   - select: a [String]
//   - an argument without a type, such as {name}: a string or a number.
//     Use {name, date, short} for a time.
//
// Numbers group digits by the minimum grouping digits of the locale,
// such as 1234 in es. Except with skeletons, ICU [ignores them] and writes 1.234.
// An ordinal rounds a fraction to an integer, half to even, such as 3rd for 2.7.
//
// Use [Message.Append] to append to a buffer instead.
//
// [MessageFormat]: https://unicode-org.github.io/icu-docs/apidoc/released/icu4c/classicu_1_1MessageFormat.html
// [writes {name}]: https://github.com/unicode-org/icu/blob/release-78.3/icu4c/source/i18n/msgfmt.cpp#L1071-L1073
// [ignores them]: https://unicode-org.github.io/icu-docs/apidoc/released/icu4c/classicu_1_1DecimalFormat.html#a670067bae056acfaf1c1eb48ece23dfc
func (m *Message) Format(args ...Arg) (string, error) {
	b, err := m.Append(nil, args...)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// Append is like [Message.Format], but appends to dst and returns the extended buffer.
// On error, it returns dst with its length unchanged.
// Once dst has grown, Append doesn't allocate.
func (m *Message) Append(dst []byte, args ...Arg) ([]byte, error) {
	b, err := appendNodes(dst, m.nodes, state{args: args})
	if err != nil {
		return dst, err
	}
	return b, nil
}

type compiler struct {
	tag               locale.Tag
	src               string
	tokens            []icumsg.Token
	decimal           numFormat
	cardinal, ordinal func(plural.Operands) string
}

func (c *compiler) text(i int) string {
	return c.src[c.tokens[i].IndexStart:c.tokens[i].IndexEnd]
}

// message compiles the tokens from i to end.
// Unquoted # stands for the plural number if pluralStyle.
func (c *compiler) message(i, end int, pluralStyle bool) ([]node, error) {
	var nodes []node
	for i < end {
		var n node
		var err error
		switch t := c.tokens[i]; t.Type {
		case icumsg.TokenTypeLiteral:
			nodes = c.appendLiteral(nodes, c.text(i), pluralStyle)
			i++
			continue
		case icumsg.TokenTypeSimpleArg:
			n, i, err = c.simpleArg(i)
		case icumsg.TokenTypePlural, icumsg.TokenTypeSelectOrdinal:
			n, err = c.pluralArg(i)
			i = t.IndexEnd + 1
		case icumsg.TokenTypeSelect:
			n, err = c.selectArg(i)
			i = t.IndexEnd + 1
		default:
			i++ // Unreachable with the tokens of Tokenize.
			continue
		}
		if err != nil {
			return nil, err
		}
		nodes = append(nodes, n)
	}
	return nodes, nil
}

// appendLiteral appends the nodes of the literal s.
// Its apostrophes follow the DOUBLE_OPTIONAL mode, as in [icumsg.Tokenizer.Tokenize].
func (c *compiler) appendLiteral(nodes []node, s string, pluralStyle bool) []node {
	if strings.IndexByte(s, '\'') < 0 && (!pluralStyle || strings.IndexByte(s, '#') < 0) {
		return append(nodes, text(s))
	}
	var b []byte
	inQuote := false
	for i := 0; i < len(s); i++ {
		switch {
		case s[i] == '\'':
			switch {
			case i+1 < len(s) && s[i+1] == '\'':
				b = append(b, '\'')
				i++
			case inQuote:
				inQuote = false
			case i+1 < len(s) && (s[i+1] == '{' || s[i+1] == '}' ||
				(pluralStyle && s[i+1] == '#')):
				inQuote = true
			default:
				b = append(b, '\'')
			}
		case s[i] == '#' && pluralStyle && !inQuote:
			if len(b) > 0 {
				nodes = append(nodes, text(b))
				b = b[:0]
			}
			nodes = append(nodes, pound{c.decimal})
		default:
			b = append(b, s[i])
		}
	}
	if len(b) > 0 {
		nodes = append(nodes, text(b))
	}
	return nodes
}

// simpleArg compiles the simple argument at i
// and returns the index of the token after it.
func (c *compiler) simpleArg(i int) (node, int, error) {
	a := &simpleArg{name: c.text(i + 1)}
	i += 2
	if i == len(c.tokens) || !isArgType(c.tokens[i].Type) {
		a.f = anyFormat{c.decimal}
		return a, i, nil
	}
	argType, style := c.tokens[i].Type, -1
	i++
	if i < len(c.tokens) && isStyle(c.tokens[i].Type) {
		style = i
		i++
	}
	var err error
	a.f, err = c.format(argType, style)
	return a, i, err
}

// styleType returns the type of the style token at index i.
// ICU [ignores the case] of keywords, such as INTEGER.
//
// [ignores the case]: https://github.com/unicode-org/icu/blob/release-78.3/icu4c/source/i18n/msgfmt.cpp#L1796
func (c *compiler) styleType(i int) icumsg.TokenType {
	t := c.tokens[i].Type
	if t != icumsg.TokenTypeArgStyleCustom {
		return t
	}
	s := c.text(i)
	for _, k := range [...]struct {
		name string
		t    icumsg.TokenType
	}{
		{"short", icumsg.TokenTypeArgStyleShort},
		{"medium", icumsg.TokenTypeArgStyleMedium},
		{"long", icumsg.TokenTypeArgStyleLong},
		{"full", icumsg.TokenTypeArgStyleFull},
		{"integer", icumsg.TokenTypeArgStyleInteger},
		{"currency", icumsg.TokenTypeArgStyleCurrency},
		{"percent", icumsg.TokenTypeArgStylePercent},
	} {
		if equalFoldASCII(s, k.name) {
			return k.t
		}
	}
	return t
}

// equalFoldASCII reports whether s equals the lowercase word w,
// ignoring the case of ASCII letters only.
func equalFoldASCII(s, w string) bool {
	if len(s) != len(w) {
		return false
	}
	for i := range len(s) {
		if s[i]|0x20 != w[i] {
			return false
		}
	}
	return true
}

// pattern returns the text of the style token at index i with the
// whitespace around it, which ICU [keeps in patterns].
//
// [keeps in patterns]: https://github.com/unicode-org/icu/blob/release-78.3/icu4c/source/common/messagepattern.cpp#L663
func (c *compiler) pattern(i int) string {
	t := c.tokens[i]
	start := strings.LastIndexByte(c.src[:t.IndexStart], ',') + 1
	end := t.IndexEnd + strings.IndexByte(c.src[t.IndexEnd:], '}')
	return c.src[start:end]
}

func isArgType(t icumsg.TokenType) bool {
	return icumsg.TokenTypeArgTypeNumber <= t && t <= icumsg.TokenTypeArgTypeDuration
}

func isStyle(t icumsg.TokenType) bool {
	return icumsg.TokenTypeArgStyleShort <= t && t <= icumsg.TokenTypeArgStyleSkeleton
}

// format returns the formatter of an argument type with the style token
// at index style, or without a style if style is -1.
func (c *compiler) format(argType icumsg.TokenType, style int) (formatter, error) {
	var styleType icumsg.TokenType
	var s string
	if style >= 0 {
		styleType, s = c.styleType(style), c.text(style)
	}
	switch argType {
	case icumsg.TokenTypeArgTypeNumber:
		switch styleType {
		case 0:
			return numberFormat{c.decimal, true}, nil
		case icumsg.TokenTypeArgStyleInteger:
			return numberFormat{number.Decimal(c.tag).WithFractionDigits(0, 0), true}, nil
		case icumsg.TokenTypeArgStyleCurrency:
			code, _ := currency.ForLocale(c.tag, time.Now())
			return numberFormat{number.Currency(c.tag, code), true}, nil
		case icumsg.TokenTypeArgStylePercent:
			return numberFormat{number.Percent(c.tag), true}, nil
		case icumsg.TokenTypeArgStyleSkeleton:
			f, err := number.Skeleton(c.tag, s[len("::"):])
			if errors.Is(err, number.ErrUnit) {
				u, err := unit.Skeleton(c.tag, s[len("::"):])
				if err != nil {
					return nil, styleError(style, err)
				}
				return numberFormat{u, false}, nil
			}
			if err != nil {
				return nil, styleError(style, err)
			}
			return numberFormat{f, false}, nil
		}
		f, err := number.Pattern(c.tag, c.pattern(style))
		if err != nil {
			return nil, styleError(style, err)
		}
		return numberFormat{f, true}, nil
	case icumsg.TokenTypeArgTypeDate, icumsg.TokenTypeArgTypeTime:
		length := datetime.Medium
		switch styleType {
		case 0, icumsg.TokenTypeArgStyleMedium:
		case icumsg.TokenTypeArgStyleShort:
			length = datetime.Short
		case icumsg.TokenTypeArgStyleLong:
			length = datetime.Long
		case icumsg.TokenTypeArgStyleFull:
			length = datetime.Full
		case icumsg.TokenTypeArgStyleSkeleton:
			f, err := datetime.Skeleton(c.tag, s[len("::"):])
			if err != nil {
				return nil, styleError(style, err)
			}
			return dateFormat{f}, nil
		default:
			f, err := datetime.Pattern(c.tag, c.pattern(style))
			if err != nil {
				return nil, unsupported(style, err)
			}
			return dateFormat{f}, nil
		}
		if argType == icumsg.TokenTypeArgTypeDate {
			return dateFormat{datetime.Date(c.tag, length)}, nil
		}
		return dateFormat{datetime.Time(c.tag, length)}, nil
	case icumsg.TokenTypeArgTypeSpellout, icumsg.TokenTypeArgTypeDuration:
		var f spellout.Format
		var err error
		switch {
		case style < 0 && argType == icumsg.TokenTypeArgTypeSpellout:
			f = spellout.New(c.tag)
		case style < 0:
			f = spellout.Duration(c.tag)
		case argType == icumsg.TokenTypeArgTypeSpellout:
			// icustyle.Errors checked the leading %, which package spellout drops.
			f, err = spellout.WithRuleSet(c.tag, s[1:])
		default:
			f, err = spellout.DurationWithRuleSet(c.tag, s[1:])
		}
		if err != nil {
			return nil, styleError(style, err)
		}
		return spelloutFormat{f}, nil
	case icumsg.TokenTypeArgTypeOrdinal:
		if style < 0 {
			return ordinalFormat{ordinal.New(c.tag), c.decimal}, nil
		}
		f, err := ordinal.NewRuleSet(c.tag, s)
		if err != nil {
			return nil, styleError(style, err)
		}
		return ordinalFormat{f, c.decimal}, nil
	}
	return nil, nil // Unreachable with the tokens of Tokenize.
}

// styleError returns the error of the style token at index i with err from cldr.
func styleError(i int, err error) error {
	if errors.Is(err, number.ErrUnsupported) || errors.Is(err, datetime.ErrUnsupported) {
		return unsupported(i, err)
	}
	return icustyle.StyleError{TokenIndex: i, Err: err}
}

// unsupported returns the error of the style token at index i, which ICU
// formats and cldr fails to format with err. ICU [takes any date pattern].
// It stops writing at a letter that's no field, such as i in y-ii.
//
// [takes any date pattern]: https://github.com/unicode-org/icu/blob/release-78.3/icu4c/source/i18n/msgfmt.cpp#L1754
func unsupported(i int, err error) error {
	err = fmt.Errorf("%w: %w", ErrUnsupported, err)
	return icustyle.StyleError{TokenIndex: i, Err: err}
}

func (c *compiler) pluralArg(i int) (node, error) {
	p := &pluralArg{name: c.text(i + 1), rules: c.cardinal}
	if c.tokens[i].Type == icumsg.TokenTypeSelectOrdinal {
		p.rules = c.ordinal
	}
	if c.tokens[i+2].Type == icumsg.TokenTypePluralOffset {
		p.offset = parseFloat(c.text(i + 2))
	}
	for j := range icumsg.Options(c.tokens, i) {
		o := c.tokens[j]
		start := j + 1
		if o.Type == icumsg.TokenTypeOptionNumber {
			start++ // Skip the option name.
		}
		msg, err := c.message(start, o.IndexEnd, true)
		if err != nil {
			return nil, err
		}
		switch o.Type {
		case icumsg.TokenTypeOptionOther:
			p.other = msg
		case icumsg.TokenTypeOptionNumber:
			p.options = append(p.options, pluralOption{
				value: parseFloat(c.text(j + 1)[len("="):]), msg: msg,
			})
		default:
			p.options = append(p.options, pluralOption{
				keyword: keyword(o.Type), msg: msg,
			})
		}
	}
	p.selector = c.selector(p.name, p.other)
	return p, nil
}

// parseFloat parses a number that the tokenizer accepted.
func parseFloat(s string) float64 {
	f, _ := strconv.ParseFloat(s, 64) // Out of range is ±Inf or 0.
	return f
}

func keyword(t icumsg.TokenType) string {
	switch t {
	case icumsg.TokenTypeOptionZero:
		return plural.Zero
	case icumsg.TokenTypeOptionOne:
		return plural.One
	case icumsg.TokenTypeOptionTwo:
		return plural.Two
	case icumsg.TokenTypeOptionFew:
		return plural.Few
	case icumsg.TokenTypeOptionMany:
		return plural.Many
	}
	return plural.Other
}

// selector returns the format whose operands select the plural keyword,
// or nil to select it by the number. ICU [takes] the format of the first
// argument named name in other, unless # comes first. It selects by the
// formatted number only if a DecimalFormat formats it, as with patterns and
// the styles integer, currency and percent.
//
// [takes]: https://github.com/unicode-org/icu/blob/release-78.3/icu4c/source/i18n/msgfmt.cpp#L1962-L1996
func (c *compiler) selector(name string, other []node) numFormat {
	for _, n := range other {
		switch n := n.(type) {
		case pound:
			return c.decimal
		case *simpleArg:
			if n.name != name {
				continue
			}
			switch f := n.f.(type) {
			case anyFormat:
				return c.decimal
			case numberFormat:
				if f.decimal {
					return f.f
				}
			}
			return nil
		}
	}
	return c.decimal
}

func (c *compiler) selectArg(i int) (node, error) {
	a := &selectArg{name: c.text(i + 1)}
	for j := range icumsg.Options(c.tokens, i) {
		o := c.tokens[j]
		if o.Type == icumsg.TokenTypeOptionOther {
			msg, err := c.message(j+1, o.IndexEnd, false)
			if err != nil {
				return nil, err
			}
			a.other = msg
			continue
		}
		msg, err := c.message(j+2, o.IndexEnd, false) // Skip the option name.
		if err != nil {
			return nil, err
		}
		a.options = append(a.options, selectOption{key: c.text(j + 1), msg: msg})
	}
	return a, nil
}

// state is the state of [Message.Append].
type state struct {
	args  []Arg
	pound num // The plural number minus the offset.
}

// arg returns the value of the argument name.
func (s *state) arg(name string) (value, bool) {
	for i := range s.args {
		if s.args[i].name == name {
			return s.args[i].v, true
		}
	}
	return value{}, false
}

// node is a text, pound, *simpleArg, *pluralArg or *selectArg.
type node any

// appendNodes switches on the node types instead of calling an interface method,
// which would move the args of [Message.Append] to the heap.
func appendNodes(dst []byte, nodes []node, s state) ([]byte, error) {
	var err error
	for _, n := range nodes {
		switch n := n.(type) {
		case text:
			dst = append(dst, n...)
		case pound:
			dst, _ = s.pound.appendTo(dst, n.f)
		case *simpleArg:
			dst, err = n.appendTo(dst, &s)
		case *pluralArg:
			dst, err = n.appendTo(dst, s)
		case *selectArg:
			dst, err = n.appendTo(dst, s)
		}
		if err != nil {
			return dst, err
		}
	}
	return dst, nil
}

type text string

// pound is an unquoted # in a plural or selectordinal option.
type pound struct{ f numFormat }

type simpleArg struct {
	name string
	f    formatter
}

func (a *simpleArg) appendTo(dst []byte, s *state) ([]byte, error) {
	v, ok := s.arg(a.name)
	if !ok {
		return dst, ArgError{a.name, ErrMissingArg}
	}
	if dst, ok = a.f.append(dst, v); !ok {
		return dst, ArgError{a.name, ErrArgType}
	}
	return dst, nil
}

type pluralArg struct {
	name     string
	offset   float64
	options  []pluralOption // Without other.
	other    []node
	rules    func(plural.Operands) string
	selector numFormat
}

type pluralOption struct {
	keyword string  // Empty for =value.
	value   float64 // The value of =value.
	msg     []node
}

func (p *pluralArg) appendTo(dst []byte, s state) ([]byte, error) {
	x, ok := s.arg(p.name)
	if !ok {
		return dst, ArgError{p.name, ErrMissingArg}
	}
	if !x.isNum() {
		return dst, ArgError{p.name, ErrArgType}
	}
	s.pound = x.num
	if p.offset != 0 {
		s.pound = floatNum(x.float() - p.offset)
	}
	return appendNodes(dst, p.choose(dst, x.float(), s.pound), s)
}

// choose returns the message of the option for x, and x minus the offset.
// It formats into the spare capacity of scratch.
func (p *pluralArg) choose(scratch []byte, x float64, minusOffset num) []node {
	for _, o := range p.options {
		if o.keyword == "" && o.value == x {
			return o.msg
		}
	}
	var operands plural.Operands
	if p.selector != nil {
		_, operands = minusOffset.appendTo(scratch, p.selector)
	} else {
		operands = doubleOperands(minusOffset.float())
	}
	keyword := p.rules(operands)
	for _, o := range p.options {
		if o.keyword == keyword {
			return o.msg
		}
	}
	return p.other
}

// doubleOperands returns the operands of x as ICU [takes them] from a double,
// with up to 16 significant digits. Above the int64 range, they are zero.
//
// [takes them]: https://github.com/unicode-org/icu/blob/release-78.3/icu4c/source/i18n/plurrule.cpp#L1828-L1851
func doubleOperands(x float64) plural.Operands {
	x = math.Abs(x)
	if !(x < math.MaxInt64) { // NaN too.
		return plural.Operands{}
	}
	x, _ = strconv.ParseFloat(strconv.FormatFloat(x, 'e', 15, 64), 64)
	o, _ := plural.OperandsOf(strconv.FormatFloat(x, 'f', -1, 64))
	return o
}

type selectArg struct {
	name    string
	options []selectOption // Without other.
	other   []node
}

type selectOption struct {
	key string
	msg []node
}

func (a *selectArg) appendTo(dst []byte, s state) ([]byte, error) {
	v, ok := s.arg(a.name)
	if !ok {
		return dst, ArgError{a.name, ErrMissingArg}
	}
	if v.kind != kindString {
		return dst, ArgError{a.name, ErrArgType}
	}
	msg := a.other
	for _, o := range a.options {
		if o.key == v.str {
			msg = o.msg
			break
		}
	}
	return appendNodes(dst, msg, s)
}

// formatter formats the values of a simple argument.
type formatter interface {
	// append reports false if v has the wrong type.
	append(dst []byte, v value) ([]byte, bool)
}

// numFormat is a [number.Format] or a [unit.Format].
type numFormat interface {
	AppendInt(dst []byte, x int64) ([]byte, plural.Operands)
	AppendUint(dst []byte, x uint64) ([]byte, plural.Operands)
	AppendFloat(dst []byte, x float64) ([]byte, plural.Operands)
}

// anyFormat formats arguments without a type.
type anyFormat struct{ decimal numFormat }

func (f anyFormat) append(dst []byte, v value) ([]byte, bool) {
	switch {
	case v.kind == kindString:
		return append(dst, v.str...), true
	case v.isNum():
		dst, _ = v.appendTo(dst, f.decimal)
		return dst, true
	}
	return dst, false
}

type numberFormat struct {
	f numFormat
	// decimal reports whether ICU formats by a DecimalFormat,
	// whose output selects plural keywords.
	decimal bool
}

func (f numberFormat) append(dst []byte, v value) ([]byte, bool) {
	if !v.isNum() {
		return dst, false
	}
	dst, _ = v.appendTo(dst, f.f)
	return dst, true
}

type dateFormat struct{ f datetime.Format }

func (f dateFormat) append(dst []byte, v value) ([]byte, bool) {
	if v.kind != kindTime {
		return dst, false
	}
	return f.f.Append(dst, v.time()), true
}

type spelloutFormat struct{ f spellout.Format }

func (f spelloutFormat) append(dst []byte, v value) ([]byte, bool) {
	switch v.kind {
	case kindInt:
		return f.f.AppendInt(dst, int64(v.bits)), true
	case kindUint:
		return f.f.AppendUint(dst, v.bits), true
	case kindFloat:
		return f.f.AppendFloat(dst, v.float()), true
	}
	return dst, false
}

type ordinalFormat struct {
	f       ordinal.Format
	decimal numFormat // For the floats that f can't take.
}

func (f ordinalFormat) append(dst []byte, v value) ([]byte, bool) {
	switch v.kind {
	case kindInt:
		return f.f.AppendInt(dst, int64(v.bits)), true
	case kindUint:
		return f.f.AppendUint(dst, v.bits), true
	case kindFloat:
	default:
		return dst, false
	}
	x := v.float()
	switch r := math.RoundToEven(x); {
	case math.MinInt64 <= r && r < math.MaxInt64:
		return f.f.AppendInt(dst, int64(r)), true
	case 0 < r && r < math.MaxUint64:
		return f.f.AppendUint(dst, uint64(r)), true
	}
	dst, _ = f.decimal.AppendFloat(dst, x) // NaN, ±Inf and very large numbers.
	return dst, true
}
