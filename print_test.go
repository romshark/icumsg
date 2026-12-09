package icumsg_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/romshark/cldr/locale"
	"github.com/romshark/icumsg"
	"github.com/romshark/icumsg/internal/test"
)

func TestPrinter(t *testing.T) {
	oneLine := icumsg.Printer{}
	tab := icumsg.Printer{Indent: "\t"}
	sorted := icumsg.Printer{SortOptions: true}

	for _, tt := range []struct {
		name    string
		printer icumsg.Printer
		input   string
		expect  string
	}{
		{"empty", oneLine, ``, ``},
		{"literal", tab, ` a  b `, ` a  b `},
		{"simple", oneLine, `{ n }`, `{n}`},
		{"type", oneLine, "{n\t,number}", `{n, number}`},
		{"style", oneLine, `{ n ,number , integer }`, `{n, number, integer}`},
		{"empty style", oneLine, `{n, number, }`, `{n, number}`},
		{
			"skeleton", oneLine, `{n,number,::currency/EUR  unit-width-narrow }`,
			`{n, number, ::currency/EUR  unit-width-narrow}`,
		},
		{"pattern", oneLine, `{t,time,h 'o''clock' {a}}`, `{t, time, h 'o''clock' {a}}`},
		{
			"quotes", oneLine, `'{a}' it's '#' {n,plural,other{'#' ''}}`,
			`'{a}' it's '#' {n, plural, other {'#' ''}}`,
		},
		{
			"option whitespace", oneLine, `{n,plural,one{ # }other{}}`,
			`{n, plural, one { # } other {}}`,
		},
		{
			"offset", oneLine, `{n,plural,offset: 1 =0{none}other{#}}`,
			`{n, plural, offset:1 =0 {none} other {#}}`,
		},
		{
			"selectordinal", oneLine, `{n,selectordinal,=1{#st}other{#th}}`,
			`{n, selectordinal, =1 {#st} other {#th}}`,
		},
		{
			"select", oneLine, "{g ,select,\n\tmale {he}\n\tother {they}\n}",
			`{g, select, male {he} other {they}}`,
		},
		{
			"indent", tab,
			`{n,plural,offset:1 one{{g,select,male{he}other{they}}} other{#}}`,
			"{n, plural, offset:1\n" +
				"\tone {{g, select,\n" +
				"\t\tmale {he}\n" +
				"\t\tother {they}\n" +
				"\t}}\n" +
				"\tother {#}\n" +
				"}",
		},
		{
			"indent after literal",
			icumsg.Printer{Indent: "  "},
			`a {x,select,other{b}} c {y,select,other{d}}`,
			"a {x, select,\n  other {b}\n} c {y, select,\n  other {d}\n}",
		},
		{
			"sort plural", sorted,
			`{n,plural,other{e} many{d} one{b} =10{c} =9.5{a} two{f}}`,
			`{n, plural, =9.5 {a} =10 {c} one {b} two {f} many {d} other {e}}`,
		},
		{
			"sort select", sorted, `{g,select,other{a} male{b} female{c}}`,
			`{g, select, female {c} male {b} other {a}}`,
		},
		{
			"sort nested", sorted, `{a,select,other{{b,select,y{1}other{2}x{3}}} b{4}}`,
			`{a, select, b {4} other {{b, select, x {3} y {1} other {2}}}}`,
		},
		{
			"sort many", sorted,
			`{s,select,q{}p{}o{}n{}m{}l{}k{}j{}i{}h{}g{}f{}e{}d{}c{}b{}a{}other{}}`,
			`{s, select, a {} b {} c {} d {} e {} f {} g {} h {} i {}` +
				` j {} k {} l {} m {} n {} o {} p {} q {} other {}}`,
		},
		{
			"keep order", oneLine, `{g,select,other{a} male{b} female{c}}`,
			`{g, select, other {a} male {b} female {c}}`,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var tokenizer icumsg.Tokenizer
			// Arabic has all plural categories.
			tokens, err := tokenizer.Tokenize(locale.MustParse("ar"), nil, tt.input)
			test.RequireNoErr(t, err)
			test.RequireEqual(t, tt.expect, tt.printer.Print(tt.input, tokens))

			b := tt.printer.Append(slices.Clip([]byte("prefix")), tt.input, tokens)
			test.RequireEqual(t, "prefix"+tt.expect, string(b))
		})
	}
}

func FuzzPrinter(f *testing.F) {
	f.Add("{n, plural, offset:1 =0{none} one{# item} other{# items}}")
	f.Add("{g, select, male{{n, selectordinal, one{#st} other{#th}}} other{x}}")
	f.Add("{d, date, yyyy-MM-dd} '{literal}' it's {t, time, h 'o''clock' a}")
	f.Add("{n, plural, =1e999{a} =-1{b} =0.5{c} other{d}}")
	f.Add(ReadFile[string](f, "testdata/nested.icu.txt"))
	f.Add(ReadFile[string](f, "testdata/lorem_ipsum_args.icu.txt"))

	locales := []locale.Tag{locale.MustParse("en"), locale.MustParse("ar")}
	printers := []icumsg.Printer{
		{},
		{Indent: "\t"},
		{Indent: "  ", SortOptions: true},
		{SortOptions: true},
	}
	var tokenizer icumsg.Tokenizer

	f.Fuzz(func(t *testing.T, input string) {
		for _, loc := range locales {
			tokens, err := tokenizer.Tokenize(loc, nil, input)
			if err != nil {
				continue
			}
			for _, p := range printers {
				out := p.Print(input, tokens)
				outTokens, err := tokenizer.Tokenize(loc, nil, out)
				if err != nil {
					t.Fatalf("%v %+v: printed %q: %v at %d",
						loc, p, out, err, tokenizer.Pos())
				}
				want := describe(input, tokens, 0, len(tokens), p.SortOptions)
				got := describe(out, outTokens, 0, len(outTokens), p.SortOptions)
				if got != want {
					t.Fatalf("%v %+v: printed %q\nstructure %s\nwant %s",
						loc, p, out, got, want)
				}
				if again := p.Print(out, outTokens); again != out {
					t.Fatalf("%v %+v: printed %q, then %q", loc, p, out, again)
				}
			}
		}
	})
}

// describe returns the structure of the message in tokens[i:end],
// without the whitespace that Tokenize skips. If sorted, it sorts options by name.
func describe(s string, tokens []icumsg.Token, i, end int, sorted bool) string {
	var b strings.Builder
	for i < end {
		t := tokens[i]
		switch t.Type {
		case icumsg.TokenTypeLiteral:
			fmt.Fprintf(&b, "%q ", t.String(s, tokens))
			i++
		case icumsg.TokenTypeSimpleArg:
			b.WriteString("{")
			for i++; i < end && icumsg.TokenTypeArgName <= tokens[i].Type &&
				tokens[i].Type <= icumsg.TokenTypeArgStyleSkeleton; i++ {
				fmt.Fprintf(&b, "%v:%q ", tokens[i].Type, tokens[i].String(s, tokens))
			}
			b.WriteString("} ")
		case icumsg.TokenTypePlural, icumsg.TokenTypeSelect,
			icumsg.TokenTypeSelectOrdinal:
			fmt.Fprintf(&b, "{%v:%q ", t.Type, tokens[i+1].String(s, tokens))
			if tokens[i+2].Type == icumsg.TokenTypePluralOffset {
				fmt.Fprintf(&b, "offset:%q ", tokens[i+2].String(s, tokens))
			}
			var options []string
			for j := range icumsg.Options(tokens, i) {
				name, start := tokens[j].Type.String(), j+1
				if tokens[j].Type == icumsg.TokenTypeOption ||
					tokens[j].Type == icumsg.TokenTypeOptionNumber {
					name, start = tokens[j+1].String(s, tokens), j+2
				}
				options = append(options,
					name+":["+describe(s, tokens, start, tokens[j].IndexEnd, sorted)+"]")
			}
			if sorted {
				slices.Sort(options)
			}
			b.WriteString(strings.Join(options, " "))
			b.WriteString("} ")
			i = t.IndexEnd + 1
		default:
			panic(fmt.Sprintf("unexpected %v at %d", t.Type, i))
		}
	}
	return b.String()
}

func BenchmarkPrinterAppend(b *testing.B) {
	inputs := []struct{ name, msg string }{
		{"text", ReadFile[string](b, "testdata/lorem_ipsum.txt")},
		{"simple", "Good morning {userName}, how are you?"},
		{"args", ReadFile[string](b, "testdata/lorem_ipsum_args.icu.txt")},
		{"nested", ReadFile[string](b, "testdata/nested.icu.txt")},
		{"many_options", manyOptions(1000)},
	}
	printers := []struct {
		name    string
		printer icumsg.Printer
	}{
		{"one_line", icumsg.Printer{}},
		{"indent", icumsg.Printer{Indent: "\t"}},
		{"sort", icumsg.Printer{Indent: "\t", SortOptions: true}},
	}

	var tokenizer icumsg.Tokenizer
	for _, in := range inputs {
		tokens, err := tokenizer.Tokenize(locale.MustParse("en"), nil, in.msg)
		test.RequireNoErr(b, err)
		for _, p := range printers {
			b.Run(in.name+"/"+p.name, func(b *testing.B) {
				b.ReportAllocs()
				dst := make([]byte, 1024)
				for b.Loop() {
					dst = p.printer.Append(dst[:0], in.msg, tokens)
				}
			})
		}
	}
}
