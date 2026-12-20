package icustyle

import (
	"errors"
	"iter"
	"strings"

	"github.com/romshark/cldr/datetime"
	"github.com/romshark/cldr/locale"
	"github.com/romshark/cldr/number"
	"github.com/romshark/cldr/ordinal"
	"github.com/romshark/cldr/spellout"
	"github.com/romshark/cldr/unit"
	"github.com/romshark/icumsg"
)

var (
	// ErrInvalidSkeleton reports a [number skeleton] with invalid syntax
	// or an unknown unit, or a [date skeleton] with a character that isn't a field.
	//
	// [number skeleton]: https://unicode-org.github.io/icu/userguide/format_parse/numbers/skeletons.html
	// [date skeleton]: https://www.unicode.org/reports/tr35/tr35-dates.html#Matching_Skeletons
	ErrInvalidSkeleton = errors.New("invalid skeleton")

	// ErrInvalidPattern reports a [number pattern] that ICU4C [rejects], such as 0#.
	//
	// [number pattern]: https://www.unicode.org/reports/tr35/tr35-numbers.html#Number_Patterns
	// [rejects]: https://github.com/unicode-org/icu/blob/release-78.3/icu4c/source/i18n/msgfmt.cpp#L1724
	ErrInvalidPattern = errors.New("invalid pattern")

	// ErrUnknownRuleSet reports a spellout, ordinal or duration rule set
	// that the locale lacks. ICU4C [ignores] it and uses the default rule set.
	//
	// [ignores]: https://github.com/unicode-org/icu/blob/release-78.3/icu4c/source/i18n/msgfmt.cpp#L1576-L1585
	ErrUnknownRuleSet = errors.New("unknown rule set")

	// ErrIgnoredRuleSet reports whitespace around a rule set name,
	// as in {n, spellout, %spellout-ordinal}. ICU4C [keeps the whitespace]
	// in the name, so it ignores the rule set as for [ErrUnknownRuleSet].
	// {n, spellout,%spellout-ordinal} works.
	//
	// [keeps the whitespace]: https://github.com/unicode-org/icu/blob/release-78.3/icu4c/source/i18n/msgfmt.cpp#L1654
	ErrIgnoredRuleSet = errors.New("ignored rule set")
)

// StyleError reports an invalid argument style.
// [github.com/romshark/icumsg/icufmt.Compile] also reports a style that it
// can't format, with an Err that wraps
// [github.com/romshark/icumsg/icufmt.ErrUnsupported].
type StyleError struct {
	TokenIndex int // Index of the style token.
	// ErrInvalidSkeleton, ErrInvalidPattern, ErrUnknownRuleSet or ErrIgnoredRuleSet.
	Err error
}

func (e StyleError) Error() string { return e.Err.Error() }

func (e StyleError) Unwrap() error { return e.Err }

// Errors yields a [StyleError] for each argument style in tokens that is invalid
// in the locale of tag. tokens are the tokens of src from [icumsg.Tokenizer.Tokenize].
func Errors(tag locale.Tag, src string, tokens []icumsg.Token) iter.Seq[StyleError] {
	return func(yield func(StyleError) bool) {
		// A style token directly follows its argument type token.
		for i := 1; i < len(tokens); i++ {
			if !isStyle(tokens[i].Type) {
				continue
			}
			err := check(tag, src, tokens[i-1].Type, tokens[i])
			if err != nil && !yield(StyleError{TokenIndex: i, Err: err}) {
				return
			}
		}
	}
}

func isStyle(t icumsg.TokenType) bool {
	switch t {
	case icumsg.TokenTypeArgStyleShort, icumsg.TokenTypeArgStyleMedium,
		icumsg.TokenTypeArgStyleLong, icumsg.TokenTypeArgStyleFull,
		icumsg.TokenTypeArgStyleInteger, icumsg.TokenTypeArgStyleCurrency,
		icumsg.TokenTypeArgStylePercent, icumsg.TokenTypeArgStyleCustom,
		icumsg.TokenTypeArgStyleSkeleton:
		return true
	}
	return false
}

func check(
	tag locale.Tag, src string, argType icumsg.TokenType, style icumsg.Token,
) error {
	s := src[style.IndexStart:style.IndexEnd]
	switch argType {
	case icumsg.TokenTypeArgTypeNumber:
		switch style.Type {
		case icumsg.TokenTypeArgStyleSkeleton:
			return checkNumberSkeleton(s[len("::"):])
		case icumsg.TokenTypeArgStyleInteger, icumsg.TokenTypeArgStyleCurrency,
			icumsg.TokenTypeArgStylePercent:
			return nil
		}
		err := number.PatternValidityError(pattern(src, style))
		if errors.Is(err.Unwrap(), number.ErrSyntax) {
			return ErrInvalidPattern
		}
	case icumsg.TokenTypeArgTypeDate, icumsg.TokenTypeArgTypeTime:
		if style.Type == icumsg.TokenTypeArgStyleSkeleton {
			return checkDateSkeleton(s[len("::"):])
		}
	case icumsg.TokenTypeArgTypeSpellout, icumsg.TokenTypeArgTypeOrdinal,
		icumsg.TokenTypeArgTypeDuration:
		if !hasRuleSet(tag, argType, s) {
			return ErrUnknownRuleSet
		}
		// Style tokens exclude surrounding whitespace.
		if src[style.IndexStart-1] != ',' || src[style.IndexEnd] != '}' {
			return ErrIgnoredRuleSet
		}
	}
	return nil
}

// pattern returns the text of the style token with the whitespace around it,
// which ICU4C [keeps in patterns].
//
// [keeps in patterns]: https://github.com/unicode-org/icu/blob/release-78.3/icu4c/source/common/messagepattern.cpp#L663
func pattern(src string, style icumsg.Token) string {
	start := strings.LastIndexByte(src[:style.IndexStart], ',') + 1
	end := style.IndexEnd + strings.IndexByte(src[style.IndexEnd:], '}')
	return src[start:end]
}

func checkNumberSkeleton(s string) error {
	if err := number.SkeletonValidityError(s); errors.Is(err.Unwrap(), number.ErrSyntax) {
		return ErrInvalidSkeleton
	}
	// number.SkeletonValidityError doesn't check unit names, and
	// unit.SkeletonValidityError accepts per-measure-unit/x-y, which ICU rejects.
	return checkUnits(s)
}

// checkUnits checks the unit names of measure-unit and per-measure-unit stems,
// such as meter in measure-unit/length-meter.
func checkUnits(s string) error {
	for f := range strings.FieldsSeq(s) {
		stem, option, _ := strings.Cut(f, "/")
		if stem != "measure-unit" && stem != "per-measure-unit" {
			continue
		}
		_, name, ok := strings.Cut(option, "-")
		if !ok {
			return ErrInvalidSkeleton
		}
		if _, err := unit.Parse(name); err != nil {
			return ErrInvalidSkeleton
		}
	}
	return nil
}

func checkDateSkeleton(s string) error {
	err := datetime.SkeletonValidityError(s)
	if errors.Is(err.Unwrap(), datetime.ErrSyntax) {
		return ErrInvalidSkeleton
	}
	return nil
}

func hasRuleSet(tag locale.Tag, argType icumsg.TokenType, name string) bool {
	if argType == icumsg.TokenTypeArgTypeOrdinal {
		return ordinal.HasRuleSet(tag, name)
	}
	// Unlike package ordinal, package spellout drops the leading %.
	name, ok := strings.CutPrefix(name, "%")
	if !ok {
		return false
	}
	if argType == icumsg.TokenTypeArgTypeDuration {
		return spellout.HasDurationRuleSet(tag, name)
	}
	return spellout.HasRuleSet(tag, name)
}
