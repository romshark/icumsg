package icufmt_test

import (
	"fmt"

	"github.com/romshark/cldr/locale"
	"github.com/romshark/icumsg"
	"github.com/romshark/icumsg/icufmt"
)

func ExampleMessage_Format() {
	en := locale.MustParse("en")
	msg := `{name} came {place, selectordinal, one{#st} two{#nd} few{#rd} other{#th}}` +
		` of {n, plural, one{# runner} other{# runners}}.`

	var tokenizer icumsg.Tokenizer
	tokens, err := tokenizer.Tokenize(en, nil, msg)
	if err != nil {
		panic(err)
	}
	m, err := icufmt.Compile(en, msg, tokens)
	if err != nil {
		panic(err)
	}

	for _, place := range []int{1, 2, 23} {
		s, err := m.Format(icufmt.String("name", "Ann"),
			icufmt.Int("place", place), icufmt.Int("n", 1234))
		if err != nil {
			panic(err)
		}
		fmt.Println(s)
	}

	// Output:
	// Ann came 1st of 1,234 runners.
	// Ann came 2nd of 1,234 runners.
	// Ann came 23rd of 1,234 runners.
}

func ExampleMessage_Append() {
	en := locale.MustParse("en")
	msg := `{name} came {place, selectordinal, one{#st} two{#nd} few{#rd} other{#th}}` +
		` of {n, plural, one{# runner} other{# runners}}.`

	var tokenizer icumsg.Tokenizer
	tokens, err := tokenizer.Tokenize(en, nil, msg)
	if err != nil {
		panic(err)
	}
	m, err := icufmt.Compile(en, msg, tokens)
	if err != nil {
		panic(err)
	}

	var b []byte
	for _, place := range []int{1, 2, 23} {
		// Once b has grown, Append doesn't allocate.
		b, err = m.Append(b[:0],
			icufmt.String("name", "Ann"),
			icufmt.Int("place", place),
			icufmt.Int("n", 1234))
		if err != nil {
			panic(err)
		}
		fmt.Printf("%s\n", b)
	}

	// Output:
	// Ann came 1st of 1,234 runners.
	// Ann came 2nd of 1,234 runners.
	// Ann came 23rd of 1,234 runners.
}
