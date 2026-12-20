package icufmt_test

import (
	"errors"
	"maps"
	"math"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/romshark/cldr/datetime"
	"github.com/romshark/cldr/locale"
	"github.com/romshark/cldr/number"
	"github.com/romshark/icumsg"
	"github.com/romshark/icumsg/icufmt"
	"github.com/romshark/icumsg/icustyle"
	"github.com/romshark/icumsg/internal/test"
)

func compile(tb testing.TB, loc, msg string) (*icufmt.Message, []icumsg.Token, error) {
	tb.Helper()
	tag := locale.MustParse(loc)
	var tokenizer icumsg.Tokenizer
	tokens, err := tokenizer.Tokenize(tag, nil, msg)
	test.RequireNoErr(tb, err, msg)
	m, err := icufmt.Compile(tag, msg, tokens)
	return m, tokens, err
}

type (
	gender string
	count  uint8
)

// argsOf returns args as [icufmt.Any] arguments, sorted by name.
// The tests write args as maps for brevity.
func argsOf(args map[string]any) []icufmt.Arg {
	var list []icufmt.Arg
	for _, name := range slices.Sorted(maps.Keys(args)) {
		list = append(list, icufmt.Any(name, args[name]))
	}
	return list
}

func TestFormat(t *testing.T) {
	t.Parallel()

	f := func(t *testing.T, loc, msg string, args map[string]any, expect string) {
		t.Helper()
		m, _, err := compile(t, loc, msg)
		test.RequireNoErr(t, err, "%s: %s", loc, msg)
		s, err := m.Format(argsOf(args)...)
		test.RequireNoErr(t, err, "%s: %s", loc, msg)
		test.RequireEqual(t, expect, s, "%s: %s %v", loc, msg, args)
		b, err := m.Append([]byte("prefix:"), argsOf(args)...)
		test.RequireNoErr(t, err, "%s: %s", loc, msg)
		test.RequireEqual(t, "prefix:"+expect, string(b), "%s: %s %v", loc, msg, args)
	}
	n := func(v any) map[string]any { return map[string]any{"n": v} }
	d := time.UnixMilli(1765000000000).UTC()

	f(t, "en", "", nil, "")
	f(t, "en", "Hello, world!", nil, "Hello, world!")
	f(t, "en", "It''s '{n}' {n} a'b '#' #", n(3), "It's {n} 3 a'b '#' #")
	f(t, "en", "{n, plural, other{'#' # '{'#'}' '' a'b}}", n(3), "# 3 {3} ' a'b")

	f(t, "en", "{name}", map[string]any{"name": "Ann"}, "Ann")
	f(t, "en", "{name}", map[string]any{"name": gender("female")}, "female")
	f(t, "en", "{n}", n(1234.5), "1,234.5")
	f(t, "en", "{n}", n(float32(0.1)), "0.1")
	f(t, "en", "{n}", n(count(200)), "200")
	f(t, "en", "{n}", n(int64(math.MinInt64)), "-9,223,372,036,854,775,808")
	f(t, "en", "{n}", n(uint64(math.MaxUint64)), "18,446,744,073,709,551,615")
	f(t, "en", "{0} and {1}", map[string]any{"0": "a", "1": 2}, "a and 2")

	f(t, "en", "{n, number}", n(1234.5678), "1,234.568")
	f(t, "de", "{n, number}", n(1234.5), "1.234,5")
	f(t, "en", "{n, number, integer} {m, number, integer}",
		map[string]any{"n": 2.5, "m": 3.5}, "2 4")
	f(t, "en", "{n, number, percent}", n(0.25), "25%")
	f(t, "en-US", "{n, number, currency}", n(3), "$3.00")
	f(t, "de-CH", "{n, number, currency}", n(3), "CHF\u00a03.00")
	f(t, "en-u-cu-eur", "{n, number, currency}", n(3), "€3.00")
	f(t, "en", "{n, number, ::compact-short}", n(1234567), "1.2M")
	f(t, "en", "{n, number, ::measure-unit/length-meter unit-width-full-name}",
		n(5), "5 meters")
	f(t, "en", "{n, number, ::currency/EUR}", n(3), "€3.00")
	f(t, "en", "{n,number,#,##0.00} | {n,number,0.###E0} | {n,number,#%}", n(1234.5),
		"1,234.50 | 1.234E3 | 123450%")
	f(t, "de", "{n,number,#,##0.00 'kg'}", n(1234.5), "1.234,50 kg")
	f(t, "es", "{n,number,#,##0}", n(1234), "1.234")
	f(t, "en-US", "{n,number,¤#,##0.00} | {n,number,#,##0 ¤¤¤}", n(1),
		"$1.00 | 1 US dollar")
	f(t, "en", "{n,number,¤#,##0.00}", n(3), "¤3.00")
	// Patterns keep the whitespace around them.
	f(t, "en", "[{n, number, 0.0 }] [{n,number,0.0}]", n(2), "[ 2.0 ] [2.0]")
	// Keywords ignore case. Those of the other type are patterns.
	f(t, "en", "{n, number, INTEGER} | {d, date, Short} | {n,number,short}",
		map[string]any{"n": 1234.5, "d": d}, "1,234 | 12/6/25 | short1234")

	f(t, "en", "{d, date} | {d, time} | {d, date, short} | {d, time, full}"+
		" | {d, date, ::yMMMd}", map[string]any{"d": d},
		"Dec 6, 2025 | 5:46:40\u202fAM | 12/6/25"+
			" | 5:46:40\u202fAM Coordinated Universal Time | Dec 6, 2025")
	f(t, "en", "{d, date, long} {d, time, full}",
		map[string]any{"d": d.In(time.FixedZone("", -8*3600))},
		"December 5, 2025 9:46:40\u202fPM GMT-08:00")
	f(t, "en", "{d, date, ::yQQQQ} | {d, date, ::yMMMdw} | {d, time, ::hmB}",
		map[string]any{"d": d},
		"4th quarter 2025 | Dec 6, 2025 (week: 49) | 5:46 in the morning")
	f(t, "en", "{d,date,yyyy-MM-dd} | {d,time,h 'o''clock' a}", map[string]any{"d": d},
		"2025-12-06 | 5 o'clock AM")
	f(t, "de", "{d,date,EEEE, d. MMMM y}", map[string]any{"d": d},
		"Samstag, 6. Dezember 2025")

	f(t, "en", "{n, spellout} | {n,spellout,%spellout-ordinal} | {n, ordinal}"+
		" | {n, duration} | {n,duration,%with-words}", n(62),
		"sixty-two | sixty-second | 62nd | 1:02 | 1 minute, 2 seconds")
	f(t, "en", "{n, spellout}", n(3.5), "three point five")
	f(t, "fr", "{n,ordinal,%digits-ordinal-feminine}", n(1), "1re")

	pl := "{n, plural, =0{none} one{# item} other{# items}}"
	f(t, "en", pl, n(0), "none")
	f(t, "en", pl, n(0.0), "none")
	f(t, "en", pl, n(1), "1 item")
	f(t, "en", pl, n(1234), "1,234 items")
	f(t, "en", pl, n(1.5), "1.5 items")
	f(t, "en", "{n, plural, =1.5{exactly #} other{# items}}", n(1.5), "exactly 1.5")

	off := "{n, plural, offset:1 =0{nobody} =1{only you}" +
		" one{you and # other} other{you and # others}}"
	f(t, "en", off, n(0), "nobody")
	f(t, "en", off, n(1), "only you")
	f(t, "en", off, n(2), "you and 1 other")
	f(t, "en", off, n(3), "you and 2 others")

	ord := "{n, selectordinal, one{#st} two{#nd} few{#rd} other{#th}}"
	f(t, "en", ord, n(1), "1st")
	f(t, "en", ord, n(2), "2nd")
	f(t, "en", ord, n(3), "3rd")
	f(t, "en", ord, n(11), "11th")
	f(t, "en", ord, n(22), "22nd")

	ru := "{n, plural, one{# файл} few{# файла} many{# файлов} other{# файла}}"
	f(t, "ru", ru, n(1), "1 файл")
	f(t, "ru", ru, n(2), "2 файла")
	f(t, "ru", ru, n(5), "5 файлов")
	f(t, "ru", ru, n(21), "21 файл")
	f(t, "ru", ru, n(1.5), "1,5 файла")

	// # stands for the innermost plural, and not in select options.
	f(t, "en",
		"{a, plural, one{{b, plural, one{# and one} other{# and many}}} other{# x}}",
		map[string]any{"a": 1, "b": 2}, "2 and many")
	f(t, "en", "{n, plural, other{{g, select, other{# literal}} #}}",
		map[string]any{"n": 3, "g": "x"}, "# literal 3")

	// The first argument n in other selects by its format, unless # comes first.
	f(t, "en-US", "{n, plural, one{one} other{{n, number, currency}}}", n(1), "$1.00")
	f(t, "en", "{n, plural, one{one #} other{{n, number, percent}}}", n(0.01), "one 0.01")
	f(t, "en", "{n, plural, one{one #} other{{n, number, integer}}}", n(1.2), "one 1.2")
	f(t, "en", "{n, plural, one{one #} other{# {n, number, integer}}}", n(1.2), "1.2 1")
	f(t, "en", "{n, plural, one{one #} other{{m, number, integer} {n, number, integer}}}",
		map[string]any{"n": 1.2, "m": 5}, "one 1.2")
	f(t, "en", "{n, plural, one{one #} other{{n}}}", n(1.0004), "one 1")
	// Skeletons select by the number.
	f(t, "en", "{n, plural, one{one #} other{{n, number, ::.00}}}", n(1.0004), "1.00")
	f(t, "en", "{n, plural, one{one #} other{{n, number, ::.00}}}", n(1), "one 1")
	// Patterns select by the formatted number.
	f(t, "en", "{n, plural, one{one #} other{{n,number,0.00}}}", n(1), "1.00")
	f(t, "en", "{n, plural, one{one #} other{{n,number,0.##}}}", n(1.0004), "one 1")
	f(t, "en", "{n, plural, offset:1 one{one # {n}} other{other # {n, number, integer}}}",
		n(2.2), "other 1.2 2")

	sel := "{g, select, male{He} female{She} other{They}}"
	f(t, "en", sel, map[string]any{"g": "female"}, "She")
	f(t, "en", sel, map[string]any{"g": gender("male")}, "He")
	f(t, "en", sel, map[string]any{"g": "x"}, "They")
	f(t, "en", sel, map[string]any{"g": ""}, "They")
	f(t, "en", "{g, select, other{They} other2{O2}}",
		map[string]any{"g": "other"}, "They")

	// Differences from ICU.
	f(t, "en", "{n, number, currency}", n(3), "$3.00")
	f(t, "es", "{n}", n(1234), "1234")
	f(t, "en", "{a, ordinal} {b, ordinal} {c, ordinal} {d, ordinal}",
		map[string]any{"a": 2.5, "b": 2.7, "c": 3.5, "d": -2.75}, "2nd 3rd 4th \u22123rd")
	f(t, "en", "{a, ordinal} {b, ordinal}",
		map[string]any{"a": math.NaN(), "b": 1e20}, "NaN 100,000,000,000,000,000,000")
}

func TestArgs(t *testing.T) {
	t.Parallel()

	f := func(t *testing.T, msg, expect string, args ...icufmt.Arg) {
		t.Helper()
		m, _, err := compile(t, "en", msg)
		test.RequireNoErr(t, err, msg)
		s, err := m.Format(args...)
		test.RequireNoErr(t, err, msg)
		test.RequireEqual(t, expect, s, msg)
	}
	d := time.UnixMilli(1765000000000).In(time.FixedZone("", -8*3600))

	f(t, "{name} {g, select, female{she} other{they}}", "Ann she",
		icufmt.String("name", "Ann"), icufmt.String("g", "female"))
	f(t, "{n} {n, plural, one{# item} other{# items}}", "1 1 item", icufmt.Int("n", 1))
	f(t, "{n, number}", "-9,223,372,036,854,775,808", icufmt.Int64("n", math.MinInt64))
	f(t, "{n, ordinal}", "18,446,744,073,709,551,615th",
		icufmt.Uint64("n", math.MaxUint64))
	f(t, "{n, number, percent} {n, spellout}", "25% zero point two five",
		icufmt.Float64("n", 0.25))
	f(t, "{d, date, long} {d, time, full}", "December 5, 2025 9:46:40\u202fPM GMT-08:00",
		icufmt.Time("d", d))
	f(t, "{n} {g, select, male{he} other{they}}", "0.1 he",
		icufmt.Any("n", float32(0.1)), icufmt.Any("g", gender("male")))
	f(t, "{n}", "1", icufmt.Int("n", 1), icufmt.Int("n", 2))
	f(t, "{n}", "1", icufmt.String("m", "x"), icufmt.Int("n", 1))

	e := func(t *testing.T, msg string, expect icufmt.ArgError, args ...icufmt.Arg) {
		t.Helper()
		m, _, err := compile(t, "en", msg)
		test.RequireNoErr(t, err, msg)
		_, err = m.Format(args...)
		var ae icufmt.ArgError
		test.RequireTrue(t, errors.As(err, &ae), msg)
		test.RequireEqual(t, expect, ae, msg)
	}
	missing := icufmt.ArgError{Name: "n", Err: icufmt.ErrMissingArg}
	wrongType := icufmt.ArgError{Name: "n", Err: icufmt.ErrArgType}

	e(t, "{n}", missing)
	e(t, "{n}", missing, icufmt.Int("m", 1))
	e(t, "{n}", wrongType, icufmt.Time("n", d))
	e(t, "{n}", wrongType, icufmt.Any("n", true))
	e(t, "{n, number}", wrongType, icufmt.String("n", "1"))
	e(t, "{n, date}", wrongType, icufmt.Int("n", 1))
	e(t, "{n, plural, other{#}}", wrongType, icufmt.String("n", "1"))
	e(t, "{n, select, other{x}}", wrongType, icufmt.Int("n", 1))
	e(t, "{n, spellout}", wrongType, icufmt.Any("n", []byte("1")))
}

func TestCompileErrors(t *testing.T) {
	t.Parallel()

	f := func(t *testing.T, msg, style string, expect error) {
		t.Helper()
		m, tokens, err := compile(t, "en", msg)
		test.RequireTrue(t, m == nil, msg)
		test.RequireErrIs(t, expect, err, msg)
		var se icustyle.StyleError
		test.RequireTrue(t, errors.As(err, &se), msg)
		test.RequireEqual(t, style, tokens[se.TokenIndex].String(msg, tokens), msg)
	}

	// The first error of icustyle.Errors.
	f(t, "{n, number, #,##0} {n, number, ::compact-shrt} {n, spellout, %nonexistent}",
		"::compact-shrt", icustyle.ErrInvalidSkeleton)
	f(t, "{n,spellout,%spellout-cardinal-feminine}", "%spellout-cardinal-feminine",
		icustyle.ErrUnknownRuleSet)
	f(t, "{x, plural, other{{n, spellout, %spellout-ordinal}}}", "%spellout-ordinal",
		icustyle.ErrIgnoredRuleSet)
	f(t, "{d, date, y-ii} {n, number, 0#}", "0#", icustyle.ErrInvalidPattern)

	// Patterns that cldr can't format.
	f(t, "{n, number, ¤#,##0 ¤¤}", "¤#,##0 ¤¤", number.ErrUnsupported)
	f(t, "{n, number, ¤#,##0 ¤¤}", "¤#,##0 ¤¤", icufmt.ErrUnsupported)
	// ICU writes date patterns up to the first letter that's no field.
	f(t, "{d, date, y-ii}", "y-ii", datetime.ErrSyntax)
	f(t, "{d, date, y-ii}", "y-ii", icufmt.ErrUnsupported)
	f(t, "{d, date, percent}", "percent", icufmt.ErrUnsupported)
	f(t, "{t, time, OO}", "OO", icufmt.ErrUnsupported)
	f(t, "{d, date, ddd}", "ddd", datetime.ErrUnsupported)

	// Skeletons that cldr can't format.
	f(t, "{n, number, ::currency/XYZ}", "::currency/XYZ", number.ErrUnsupported)
	f(t, "{n, number, ::currency/XYZ}", "::currency/XYZ", icufmt.ErrUnsupported)
	f(t, "{n, number, ::unit/kilosecond}", "::unit/kilosecond", icufmt.ErrUnsupported)
	f(t, "{n, number, ::rounding-mode-unnecessary}", "::rounding-mode-unnecessary",
		icufmt.ErrUnsupported)
	f(t, "{x, select, other{{t, time, ::Cmm}}}", "::Cmm", datetime.ErrUnsupported)
}

func TestFormatErrors(t *testing.T) {
	t.Parallel()

	f := func(t *testing.T, msg string, args map[string]any, expect icufmt.ArgError) {
		t.Helper()
		m, _, err := compile(t, "en", msg)
		test.RequireNoErr(t, err, msg)
		s, err := m.Format(argsOf(args)...)
		test.RequireEqual(t, "", s, msg)
		var e icufmt.ArgError
		test.RequireTrue(t, errors.As(err, &e), msg)
		test.RequireEqual(t, expect, e, msg)
		test.RequireErrIs(t, expect.Err, err, msg)

		// Append leaves dst as it was, even after writing part of the message.
		dst := make([]byte, len("prefix:"), 64)
		copy(dst, "prefix:")
		b, err := m.Append(dst, argsOf(args)...)
		test.RequireErrIs(t, expect.Err, err, msg)
		test.RequireEqual(t, "prefix:", string(b), msg)
		test.RequireEqual(t, cap(dst), cap(b), msg)
	}
	missing := func(name string) icufmt.ArgError {
		return icufmt.ArgError{Name: name, Err: icufmt.ErrMissingArg}
	}
	wrongType := func(name string) icufmt.ArgError {
		return icufmt.ArgError{Name: name, Err: icufmt.ErrArgType}
	}

	f(t, "{n}", nil, missing("n"))
	f(t, "{n, number}", map[string]any{"m": 1}, missing("n"))
	f(t, "{n, plural, other{#}}", nil, missing("n"))
	f(t, "{g, select, other{x}}", nil, missing("g"))
	f(t, "{g, select, other{{n, plural, other{{m}}}}}",
		map[string]any{"g": "x", "n": 1}, missing("m"))

	d := time.Now()
	f(t, "{n}", map[string]any{"n": d}, wrongType("n"))
	f(t, "{n}", map[string]any{"n": nil}, wrongType("n"))
	f(t, "{n}", map[string]any{"n": true}, wrongType("n"))
	f(t, "{n, number}", map[string]any{"n": "3"}, wrongType("n"))
	f(t, "{n, number, ::compact-short}", map[string]any{"n": d}, wrongType("n"))
	f(t, "{n, spellout}", map[string]any{"n": "3"}, wrongType("n"))
	f(t, "{n, ordinal}", map[string]any{"n": "3"}, wrongType("n"))
	f(t, "{n, duration}", map[string]any{"n": d}, wrongType("n"))
	f(t, "{d, date}", map[string]any{"d": 1765000000000}, wrongType("d"))
	f(t, "{d, time, ::jm}", map[string]any{"d": "now"}, wrongType("d"))
	f(t, "{n, plural, other{#}}", map[string]any{"n": "1"}, wrongType("n"))
	f(t, "{n, selectordinal, other{#}}", map[string]any{"n": d}, wrongType("n"))
	f(t, "{g, select, other{x}}", map[string]any{"g": 1}, wrongType("g"))
	f(t, "{g, select, other{x}}", map[string]any{"g": []byte("x")}, wrongType("g"))
}

// TestAppendAllocs isn't parallel, because AllocsPerRun counts the
// allocations of all goroutines.
func TestAppendAllocs(t *testing.T) {
	m, _, err := compile(t, "en",
		"Hi {name}, {n, plural, one{# message} other{# messages}}"+
			" {d, number, ::measure-unit/length-kilometer} on {t, date, ::MMMMd},"+
			" {p, ordinal}, {p, spellout}, {g, select, female{she} other{they}}"+
			" {n, plural, other{{n,number,#,##0.00 ¤¤¤}}} {t,time,HH:mm}")
	test.RequireNoErr(t, err)
	name, n, d, tm, p, g := "Ann", 1234, 42.195, time.UnixMilli(1765000000000).UTC(), 3,
		"female"
	buf := make([]byte, 0, 256)
	allocs := testing.AllocsPerRun(100, func() {
		buf, err = m.Append(buf[:0],
			icufmt.String("name", name), icufmt.Int("n", n), icufmt.Float64("d", d),
			icufmt.Time("t", tm), icufmt.Int("p", p), icufmt.String("g", g))
	})
	test.RequireNoErr(t, err)
	test.RequireEqual(t, 0.0, allocs)
}

func TestFormatConcurrent(t *testing.T) {
	t.Parallel()

	m, _, err := compile(t, "en",
		"{n, plural, one{# item} other{{n, number, integer} items}}"+
			" {d, date, ::yMMMd} {n, spellout}")
	test.RequireNoErr(t, err)
	d := time.UnixMilli(1765000000000).UTC()
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 100 {
				s, err := m.Format(icufmt.Int("n", 1), icufmt.Time("d", d))
				test.RequireNoErr(t, err)
				test.RequireEqual(t, "1 item Dec 6, 2025 one", s)
			}
		})
	}
	wg.Wait()
}

func BenchmarkFormat(b *testing.B) {
	for _, bb := range []struct {
		name, locale, msg string
		args              map[string]any
	}{
		{
			name: "literal", locale: "en", msg: "Hello, world!",
		},
		{
			name: "plural", locale: "en",
			msg:  "Hi {name}, {n, plural, one{# message} other{# messages}}",
			args: map[string]any{"name": "Ann", "n": 1234},
		},
		{
			name: "mixed", locale: "en",
			msg: "{name} ran {d, number, ::measure-unit/length-kilometer}" +
				" on {t, date, ::MMMMd} and came {p, ordinal}," +
				" {g, select, female{she} other{they}} said.",
			args: map[string]any{
				"name": "Ann", "d": 42.195, "t": time.UnixMilli(1765000000000).UTC(),
				"p": 3, "g": "female",
			},
		},
	} {
		m, _, err := compile(b, bb.locale, bb.msg)
		test.RequireNoErr(b, err)
		args := argsOf(bb.args)
		b.Run(bb.name+"/Format", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := m.Format(args...); err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run(bb.name+"/Append", func(b *testing.B) {
			b.ReportAllocs()
			var buf []byte
			for b.Loop() {
				if buf, err = m.Append(buf[:0], args...); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func FuzzFormat(f *testing.F) {
	for _, s := range []string{
		"It''s '{n}' {n}",
		"{n, plural, offset:1 =1{#} one{# {n, number, integer}}" +
			" other{# {g, select, other{#}}}}",
		"{n, selectordinal, one{#st} other{#th}}",
		"{n, number, ::compact-short} {n, spellout} {n, ordinal} {n, duration}",
		"{d, date, ::yMMMd} {d, time, short}",
		"{n, number, #,##0.00 ¤¤¤} {n,number,Integer} {d, date, yyyy-MM-dd 'at' HH:mm}",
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
		m, err := icufmt.Compile(tag, msg, tokens)
		if err != nil {
			return
		}
		// Give every argument a value of each type in turn.
		for _, v := range []any{3, -1.5, "x", time.UnixMilli(0).UTC()} {
			var args []icufmt.Arg
			for _, tok := range tokens {
				if tok.Type == icumsg.TokenTypeArgName {
					args = append(args, icufmt.Any(tok.String(msg, tokens), v))
				}
			}
			_, err := m.Format(args...)
			var e icufmt.ArgError
			if err != nil && !errors.As(err, &e) {
				t.Fatalf("Format: %v", err)
			}
		}
	})
}
