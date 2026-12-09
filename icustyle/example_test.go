package icustyle_test

import (
	"fmt"

	"github.com/romshark/cldr/locale"
	"github.com/romshark/icumsg"
	"github.com/romshark/icumsg/icustyle"
)

func ExampleErrors() {
	en := locale.MustParse("en")
	msg := `{n, number, ::compact-shrt} {n, spellout, %spellout-ordinal}` +
		` {n,ordinal,%digits-ordinal-feminine}`

	var tokenizer icumsg.Tokenizer
	tokens, err := tokenizer.Tokenize(en, nil, msg)
	if err != nil {
		panic(err)
	}

	for e := range icustyle.Errors(en, msg, tokens) {
		fmt.Printf("%s: %v\n", tokens[e.TokenIndex].String(msg, tokens), e)
	}

	// Output:
	// ::compact-shrt: invalid skeleton
	// %spellout-ordinal: ignored rule set
	// %digits-ordinal-feminine: unknown rule set
}
