package icustyle_test

import (
	"testing"

	"github.com/romshark/cldr/locale"
	"github.com/romshark/icumsg"
	"github.com/romshark/icumsg/icustyle"
	"github.com/romshark/icumsg/internal/test"
)

// styleError is a [icustyle.StyleError] with the text of its style token.
type styleError struct {
	Style string
	Err   error
}

func errorsOf(tb testing.TB, loc, msg string) []styleError {
	tb.Helper()
	tag := locale.MustParse(loc)
	var tokenizer icumsg.Tokenizer
	tokens, err := tokenizer.Tokenize(tag, nil, msg)
	test.RequireNoErr(tb, err, msg)
	var errs []styleError
	for e := range icustyle.Errors(tag, msg, tokens) {
		errs = append(errs, styleError{tokens[e.TokenIndex].String(msg, tokens), e.Err})
	}
	return errs
}

func TestErrors(t *testing.T) {
	t.Parallel()

	f := func(t *testing.T, loc, msg string, expect ...styleError) {
		t.Helper()
		test.RequireDeepEqual(t, expect, errorsOf(t, loc, msg), "%s: %s", loc, msg)
	}
	invalid := func(style string) styleError {
		return styleError{style, icustyle.ErrInvalidSkeleton}
	}
	invalidPattern := func(style string) styleError {
		return styleError{style, icustyle.ErrInvalidPattern}
	}
	unknown := func(style string) styleError {
		return styleError{style, icustyle.ErrUnknownRuleSet}
	}
	ignored := func(style string) styleError {
		return styleError{style, icustyle.ErrIgnoredRuleSet}
	}

	f(t, "en", "{n, number, ::compact-short}")
	f(t, "en", "{n, number, ::currency/EUR sign-accounting}")
	f(t, "en", "{n, number, ::measure-unit/length-meter unit-width-full-name}")
	f(t, "en",
		"{n, number, ::measure-unit/length-meter per-measure-unit/duration-second}")
	f(t, "en", "{d, date, ::yMMMd}")
	f(t, "en", "{t, time, ::jmm}")
	f(t, "en", "{d, date, ::yMMMdw} {d, date, ::yQQQ} {d, date, ::yMMMdq}")
	f(t, "en", "{d, date, ::GGGGGG}")
	f(t, "en", "{n,spellout,%spellout-ordinal}")
	f(t, "en", "{n, spellout,%spellout-ordinal}")
	f(t, "de", "{n,spellout,%spellout-cardinal-feminine}")
	f(t, "de-CH", "{n,spellout,%spellout-cardinal-feminine}")
	f(t, "fr", "{n,ordinal,%digits-ordinal-feminine}")
	f(t, "en", "{n,duration,%with-words}")
	f(t, "en", "{n, spellout} {n, ordinal} {n, duration} {n, number, integer}")
	f(t, "en", "{d, date, short} {d, time, full} {n, number, percent}")
	f(t, "en", "{n, number, #,##0.00} {n, number, 0.###E0;(0.###E0)} {n, number, short}")
	f(t, "en", "{n, number, INTEGER} {n, number, '0#'0}")
	// The pad character is the space before }.
	f(t, "en", "{n, number,0* }")

	// Unchecked.
	f(t, "en", "{d, date, yyyy-MM-dd} {d, date, y-ii} {d, date, percent}")
	f(t, "en", "{n, number, ::unit/kilosecond} {n, number, ::unit/meterz}")

	// cldr can't format these valid skeletons and patterns.
	f(t, "en", "{n, number, ::currency/XYZ}")
	f(t, "en", "{n, number, ::unit/meter usage/road}")
	f(t, "en", "{n, number, ::rounding-mode-unnecessary}")
	f(t, "en", "{t, time, ::Cmm}")
	f(t, "en", "{n, number, ¤#,##0 ¤¤}")

	f(t, "en", "{n, number, ::compact-shrt}", invalid("::compact-shrt"))
	f(t, "en", "{n, number, ::currency/EURO}", invalid("::currency/EURO"))
	f(t, "en", "{n, number, ::measure-unit/length-meterz}",
		invalid("::measure-unit/length-meterz"))
	f(t, "en", "{n, number, ::measure-unit/meter}", invalid("::measure-unit/meter"))
	f(t, "en", "{n, number, ::measure-unit/length-meter per-measure-unit/x-y}",
		invalid("::measure-unit/length-meter per-measure-unit/x-y"))
	f(t, "en", "{n, number, ::per-measure-unit/x-y}", invalid("::per-measure-unit/x-y"))
	// Unit names are checked even if cldr can't format the skeleton.
	f(t, "en", "{n, number, ::usage/road measure-unit/length-meterz}",
		invalid("::usage/road measure-unit/length-meterz"))
	f(t, "en", "{d, date, ::yMMMd!}", invalid("::yMMMd!"))
	f(t, "en", "{d, date, ::yMMMdi}", invalid("::yMMMdi"))

	f(t, "en", "{n, number, 0#}", invalidPattern("0#"))
	f(t, "en", "{n, number, @0}", invalidPattern("@0"))
	f(t, "en", "{n, number, #,##0,}", invalidPattern("#,##0,"))
	f(t, "en", "{n, number, #,,##0}", invalidPattern("#,,##0"))
	f(t, "en", "{n, number, #,##0E0}", invalidPattern("#,##0E0"))
	f(t, "en", "{n, number, 0.0.0}", invalidPattern("0.0.0"))
	f(t, "en", "{n, number, 0;0;0}", invalidPattern("0;0;0"))
	f(t, "en", "{n, number, *x0*y}", invalidPattern("*x0*y"))
	f(t, "en", "{n, number, 0*}", invalidPattern("0*"))

	f(t, "en", "{n,spellout,%spellout-cardinal-feminine}",
		unknown("%spellout-cardinal-feminine"))
	f(t, "en", "{n,spellout,spellout-ordinal}", unknown("spellout-ordinal"))
	f(t, "en", "{n,spellout,%%spellout-ordinal}", unknown("%%spellout-ordinal"))
	f(t, "en", "{n, spellout, short}", unknown("short"))
	f(t, "en", "{n, spellout, ::x}", unknown("::x"))
	f(t, "en", "{n,ordinal,%digits-ordinal-feminine}",
		unknown("%digits-ordinal-feminine"))
	f(t, "en", "{n,duration,%nonexistent}", unknown("%nonexistent"))
	f(t, "en", "{n,duration,%spellout-ordinal}", unknown("%spellout-ordinal"))
	// With whitespace, an unknown name is still unknown.
	f(t, "en", "{n, spellout, %nonexistent}", unknown("%nonexistent"))

	f(t, "en", "{n, spellout, %spellout-ordinal}", ignored("%spellout-ordinal"))
	f(t, "en", "{n,spellout,%spellout-ordinal }", ignored("%spellout-ordinal"))
	f(t, "en", "{n,spellout,%spellout-ordinal\t}", ignored("%spellout-ordinal"))
	f(t, "en", "{n, ordinal, %digits-ordinal}", ignored("%digits-ordinal"))
	f(t, "en", "{n, duration, %with-words}", ignored("%with-words"))

	// Errors follow message order, including inside options.
	f(t, "en", "{x, plural, other{{n, number, ::compact-shrt} "+
		"{x, select, other{{d, date, ::yMMMd!}}}}} {n, spellout, %spellout-ordinal}"+
		" {n, number, 0#}",
		invalid("::compact-shrt"), invalid("::yMMMd!"), ignored("%spellout-ordinal"),
		invalidPattern("0#"))
}

func TestErrorsBreak(t *testing.T) {
	t.Parallel()

	en := locale.MustParse("en")
	msg := "{a, number, ::x} {b, number, ::x} {c, number, ::x}"
	var tokenizer icumsg.Tokenizer
	tokens, err := tokenizer.Tokenize(en, nil, msg)
	test.RequireNoErr(t, err)
	for n := 1; n <= 3; n++ {
		count := 0
		for err := range icustyle.Errors(en, msg, tokens) {
			test.RequireErrIs(t, icustyle.ErrInvalidSkeleton, err)
			count++
			if count == n {
				break
			}
		}
		test.RequireEqual(t, n, count)
	}
}

func BenchmarkErrors(b *testing.B) {
	for _, bb := range []struct {
		name, locale   string
		valid, invalid string // Either may be empty.
		invalidErrs    int
	}{
		{
			name: "no styles", locale: "en",
			valid: "Hi {name}, {n, plural, one{# message} other{# messages}}",
		},
		{
			name: "keywords", locale: "en",
			valid: "{n, number, integer} {d, date, short} {n, spellout}",
		},
		{
			name: "number skeleton", locale: "en",
			valid:   "{n, number, ::compact-short}",
			invalid: "{n, number, ::compact-shrt}", invalidErrs: 1,
		},
		{
			name: "number unit", locale: "en",
			valid:       "{n, number, ::measure-unit/length-meter unit-width-full-name}",
			invalid:     "{n, number, ::measure-unit/length-meterz unit-width-full-name}",
			invalidErrs: 1,
		},
		{
			name: "number unsupported", locale: "en",
			valid: "{n, number, ::currency/XYZ}",
		},
		{
			name: "number pattern", locale: "en",
			valid:   "{n, number, #,##0.00 ¤}",
			invalid: "{n, number, #,##0.00,}", invalidErrs: 1,
		},
		{
			name: "date skeleton", locale: "en",
			valid:   "{d, date, ::yMMMd}",
			invalid: "{d, date, ::yMMMd!}", invalidErrs: 1,
		},
		{
			name: "date unsupported", locale: "en",
			valid: "{t, time, ::Cmm}",
		},
		{
			name: "spellout", locale: "en",
			valid:   "{n,spellout,%spellout-ordinal}",
			invalid: "{n,spellout,%nonexistent}", invalidErrs: 1,
		},
		{
			name: "spellout whitespace", locale: "en",
			invalid: "{n, spellout, %spellout-ordinal}", invalidErrs: 1,
		},
		{
			name: "spellout ru", locale: "ru",
			valid:   "{n,spellout,%spellout-ordinal-plural-ablative}",
			invalid: "{n,spellout,%spellout-ordinal-plural-ablativ}", invalidErrs: 1,
		},
		{
			name: "ordinal", locale: "fr",
			valid:   "{n,ordinal,%digits-ordinal-feminine}",
			invalid: "{n,ordinal,%digits-ordinal-feminin}", invalidErrs: 1,
		},
		{
			name: "duration", locale: "en",
			valid:   "{n,duration,%with-words}",
			invalid: "{n,duration,%with-word}", invalidErrs: 1,
		},
		{
			name: "mixed", locale: "en",
			valid: "{name} ran {d, number, ::measure-unit/length-kilometer}" +
				" on {t, date, ::MMMMd} and came {p, ordinal,%digits-ordinal}," +
				" {n, plural, one{# minute}" +
				" other{{n, spellout,%spellout-cardinal} minutes}}" +
				" ahead, {r, number, ::percent .0} faster.",
			invalid: "{name} ran {d, number, ::measure-unit/length-kilometerz}" +
				" on {t, date, ::MMMMd!} and came {p, ordinal, %digits-ordinal}," +
				" {n, plural, one{# minute}" +
				" other{{n, spellout,%spellout-cardinall} minutes}}" +
				" ahead, {r, number, ::percent .0.0} faster.",
			invalidErrs: 5,
		},
	} {
		b.Run(bb.name, func(b *testing.B) {
			if bb.valid != "" {
				b.Run("valid", func(b *testing.B) {
					benchmarkErrors(b, bb.locale, bb.valid, 0)
				})
			}
			if bb.invalid != "" {
				b.Run("invalid", func(b *testing.B) {
					benchmarkErrors(b, bb.locale, bb.invalid, bb.invalidErrs)
				})
			}
		})
	}
}

func benchmarkErrors(b *testing.B, loc, msg string, errs int) {
	test.RequireEqual(b, errs, len(errorsOf(b, loc, msg)), msg)
	tag := locale.MustParse(loc)
	var tokenizer icumsg.Tokenizer
	tokens, err := tokenizer.Tokenize(tag, nil, msg)
	test.RequireNoErr(b, err, msg)
	b.ReportAllocs()
	for b.Loop() {
		for e := range icustyle.Errors(tag, msg, tokens) {
			if e.Err == nil {
				b.Fatal("nil Err")
			}
		}
	}
}

func FuzzErrors(f *testing.F) {
	for _, s := range []string{
		"{n, number, ::compact-short}",
		"{n, number, ::measure-unit/length-meter per-measure-unit/duration-second}",
		"{d, date, ::yMMMd!}",
		"{n, spellout, %spellout-ordinal }",
		"{x, plural, other{{n, ordinal,%digits-ordinal}}}",
		"{n, number, #,##0.00;(#,##0.00)} {n,number,0* } {d, date, yyyy-MM-dd}",
	} {
		f.Add("en", s)
	}
	f.Fuzz(func(t *testing.T, loc, msg string) {
		tag, err := locale.Parse(loc)
		if err != nil {
			return
		}
		var tokenizer icumsg.Tokenizer
		tokens, err := tokenizer.Tokenize(tag, nil, msg)
		if err != nil {
			return
		}
		for e := range icustyle.Errors(tag, msg, tokens) {
			if e.TokenIndex < 1 || e.TokenIndex >= len(tokens) {
				t.Fatalf("token index %d out of range [1, %d)", e.TokenIndex, len(tokens))
			}
		}
	})
}
