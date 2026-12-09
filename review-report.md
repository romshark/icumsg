# Repository review report

Date: 2026-07-29 (findings 1–7); follow-ups on 2026-10-08 (findings 8–19) and 2026-10-11 (findings 20–32)

## Summary

The review found seven actionable issues: four high-severity correctness bugs, two medium-severity compatibility/correctness bugs, and one low-severity maintenance hazard. The existing tests, race detector, vet checks, and fuzz target all pass, but they do not cover the failing cases below.

A follow-up review on 2026-10-08 (findings 8–19) looked for behavior that the tests run but never check. Statement coverage had reached 98.1% for the main package, yet the review found one high-severity bug, three medium-severity issues, three low-severity behavior or API issues, and five gaps in the tests themselves. All existing tests pass, but none of them exercises findings 8–14.

A second follow-up review on 2026-10-11 (findings 20–32) compared the package with ICU4C 78.3, the reference implementation, by differential fuzzing: random, near-valid messages went to both, and each disagreement was minimized automatically. Wherever both accept a message, the tokens match the structure of ICU's `MessagePattern` exactly, in all 155,624 messages compared. The two disagree, in both directions, about which messages are valid. The review found three medium-severity issues, nine low-severity issues and five potentially missing features. All tests, the race detector, golangci-lint, govulncheck and a 60-second fuzz run pass. None of them catches findings 20–31, and some tests expect the behavior that findings 23 and 26 describe.

| # | Severity | Finding | Status |
|---|---|---|---|
| 1 | High | [Ordinary apostrophes make valid messages fail tokenization](#1-high--ordinary-apostrophes-make-valid-messages-fail-tokenization) | Done (`02a289a`) |
| 2 | High | [`Options` omits exact-number plural branches and leaks their nested options](#2-high--options-omits-exact-number-plural-branches-and-leaks-their-nested-options) | Done (`2457484`) |
| 3 | High | [`Analyze` ignores all nested choices under an unconfigured `select`](#3-high--analyze-ignores-all-nested-choices-under-an-unconfigured-select) | Done (`b3ebd09`) |
| 4 | High | [Duplicate-option validation compares options across nesting boundaries](#4-high--duplicate-option-validation-compares-options-across-nesting-boundaries) | Done (`16b6e70`) |
| 5 | Medium | [Adjacent complex arguments are skipped by semantic analysis](#5-medium--adjacent-complex-arguments-are-skipped-by-semantic-analysis) | Done (`d3e6684`) |
| 6 | Medium | [Valid ICU number/date string patterns are rejected](#6-medium--valid-icu-numberdate-string-patterns-are-rejected) | Done (`7c8839c`) |
| 7 | Low | [The CLDR generator truncates its output before generation succeeds](#7-low--the-cldr-generator-truncates-its-output-before-generation-succeeds) | Done |
| 8 | High | [Select options drop leading whitespace from their message text](#8-high--select-options-drop-leading-whitespace-from-their-message-text) | Done (`eb7080b`) |
| 9 | Medium | [Listing `other` or a duplicate in `selectOptions` makes the select incomplete](#9-medium--listing-other-or-a-duplicate-in-selectoptions-makes-the-select-incomplete) | Done (`764ffe7`) |
| 10 | Medium | [Locales without CLDR plural data report every plural as incomplete](#10-medium--locales-without-cldr-plural-data-report-every-plural-as-incomplete) | Done (`a2ab2f3`) |
| 11 | Medium | [Tokens appended to a non-empty buffer break `Analyze` and `Errors`](#11-medium--tokens-appended-to-a-non-empty-buffer-break-analyze-and-errors) | Done (`d0216d3`) |
| 12 | Low | [Non-ASCII pattern whitespace inside arguments is rejected](#12-low--non-ascii-pattern-whitespace-inside-arguments-is-rejected) | Done (`480672b`) |
| 13 | Low | [`Pos()` after success depends on whether the message has braces](#13-low--pos-after-success-depends-on-whether-the-message-has-braces) | Done (`44cbc12`) |
| 14 | Low | [`OptionsPresencePolicy` constants are untyped](#14-low--optionspresencepolicy-constants-are-untyped) | Done (`e4d3f6b`) |
| 15 | Low | [The fuzz target checks only for panics in `Tokenize`](#15-low--the-fuzz-target-checks-only-for-panics-in-tokenize) | Done (`1afb3e1`) |
| 16 | Low | [Error returns from `Analyze` callbacks are untested](#16-low--error-returns-from-analyze-callbacks-are-untested) | Done (`75e8c00`) |
| 17 | Low | [Plural rules are checked for 11 of 224 CLDR locales](#17-low--plural-rules-are-checked-for-11-of-224-cldr-locales) | Done |
| 18 | Low | [`TestGenerateErrKeepsFile` never exercises the temporary-file cleanup](#18-low--testgenerateerrkeepsfile-never-exercises-the-temporary-file-cleanup) | Done (`eb284f9`) |
| 19 | Low | [Several supported inputs have no test](#19-low--several-supported-inputs-have-no-test) | Done (`e3751df`) |
| 20 | Medium | [Deeply nested messages crash the process](#20-medium--deeply-nested-messages-crash-the-process) | Done (`3da1113`) |
| 21 | Medium | [Empty argument names and zero-padded argument numbers are accepted](#21-medium--empty-argument-names-and-zero-padded-argument-numbers-are-accepted) | Done (`9bf7f14`) |
| 22 | Medium | [Empty options are rejected although ICU accepts them](#22-medium--empty-options-are-rejected-although-icu-accepts-them) | Done (`87005e3`) |
| 23 | Low | [Malformed plural offsets are accepted](#23-low--malformed-plural-offsets-are-accepted) | Done (`b67afba`) |
| 24 | Low | [Duplicate-option validation takes quadratic time](#24-low--duplicate-option-validation-takes-quadratic-time) | Done (`53df364`) |
| 25 | Low | [Style keywords are classified regardless of the argument type](#25-low--style-keywords-are-classified-regardless-of-the-argument-type) | Open |
| 26 | Low | [Some valid ICU syntax is rejected](#26-low--some-valid-icu-syntax-is-rejected) | Done (`f600944`) |
| 27 | Low | [Most deviations from ICU are undocumented](#27-low--most-deviations-from-icu-are-undocumented) | Open |
| 28 | Low | [`und` tags with a region or script get another language's plural rules](#28-low--und-tags-with-a-region-or-script-get-another-languages-plural-rules) | Done (`4448741`) |
| 29 | Low | [`Tokenize` leaves unlinked tokens in the buffer after an error](#29-low--tokenize-leaves-unlinked-tokens-in-the-buffer-after-an-error) | Done (`6be8ec5`) |
| 30 | Low | [Public API documentation is incomplete](#30-low--public-api-documentation-is-incomplete) | Done |
| 31 | Low | [No test compares the tokenizer with ICU](#31-low--no-test-compares-the-tokenizer-with-icu) | Open |
| 32 | Feature | [Potentially missing features](#32-feature--potentially-missing-features) | Open |

## Findings

### 1. High — Ordinary apostrophes make valid messages fail tokenization

Status: Done — fixed in `02a289a`.

Location: `icumsg.go:265-267`, `icumsg.go:1108-1119`

`consumeLiteral` treats every unmatched ASCII apostrophe as the start of quoted syntax. Current ICU MessageFormat behavior starts a quote only when the apostrophe immediately precedes syntax that needs quoting; apostrophes in ordinary prose remain literal. See the ICU documentation on [quoting and escaping](https://unicode-org.github.io/icu/userguide/format_parse/messages/#quotingescaping).

Minimal reproduction:

```go
var tokenizer icumsg.Tokenizer
_, err := tokenizer.Tokenize(language.English, nil, "This isn't obvious")
// Actual: tokenizer.Pos() == 8, err == icumsg.ErrUnclosedQuote
// Expected: successful tokenization as literal text
```

This rejects common contractions and possessives in otherwise syntax-free messages. It can also accidentally quote following braces instead of recognizing arguments.

Recommendation: implement ICU's syntax-aware apostrophe handling while preserving doubled-apostrophe escaping, and add tests for contractions both with and without following arguments.

### 2. High — `Options` omits exact-number plural branches and leaks their nested options

Status: Done — fixed in `2457484`.

Location: `icumsg.go:190-218`

The iterator's type switch includes categorical and select options but omits `TokenTypeOptionNumber`. As a result, a direct `=n` option is not yielded. Because the iterator then walks through that option's contents instead of skipping them, nested options can be incorrectly returned as if they belonged to the outer plural.

Minimal reproductions:

```text
Input:  {n,plural,=0{zero} one{one} other{other}}
Actual Options:  one{one}, other{other}
Expected Options: =0{zero}, one{one}, other{other}

Input:  {n,plural,=0{{g,select,male{x} other{y}}} one{x} other{y}}
Actual outer Options: male{x}, other{y}, one{x}, other{y}
Expected outer Options: =0{{g,select,...}}, one{x}, other{y}
```

The public iterator is incorrect, and `Analyze`/`Errors` also depend on it, so nested choices inside exact-number branches are not analyzed correctly. Exact-number branches are a standard ICU plural feature and appear prominently in the [ICU complex-argument examples](https://unicode-org.github.io/icu/userguide/format_parse/messages/#complex-argument-types).

Recommendation: include `TokenTypeOptionNumber` in the option switch and skip its contents using its linked terminator, just like every other option type. Add direct and nested `=n` iterator/analyzer tests.

### 3. High — `Analyze` ignores all nested choices under an unconfigured `select`

Status: Done — fixed in `b3ebd09`.

Location: `analyze.go:240-272`

The traversal of a select's branches is entirely guarded by `if len(opts) != 0`. Returning `nil` from `selectOptions` is the documented/example pattern for arguments with no custom policy, but doing so also prevents recursion into that select's submessages.

Minimal reproduction:

```text
Input: {g,select,male{{n,plural,other{x}}} other{x}}
selectOptions result: nil, Optional, Ignore
Actual:   totalChoices=1, no incomplete callback
Expected: totalChoices=2, and the nested English plural reported missing "one"
```

The same condition conflates a nil slice with a non-nil empty slice. Consequently, a caller cannot declare that only `other` is valid:

```text
Input: {g,select,male{x} other{y}}
selectOptions result: []string{}, Required, Reject
Actual: no rejected callback
Expected: "male" rejected as unknown
```

Recommendation: always traverse every select branch. Apply presence/unknown-option policy separately, distinguishing `nil` (no policy) from a non-nil empty allowed-option set.

### 4. High — Duplicate-option validation compares options across nesting boundaries

Status: Done — fixed in `16b6e70`.

Location: `icumsg.go:940-1015`

For named select options and exact-number plural options, `validateOptions` scans the entire remaining token buffer for another token of the same type. It does not skip nested complex arguments during that inner scan, so a nested selector that reuses an option name is mistaken for a duplicate sibling.

Minimal reproductions:

```text
{a,select,x{{b,select,x{ok} other{ok}}} other{ok}}
Actual: ErrDuplicateOption at the nested "x"

{a,plural,=0{{b,plural,=0{ok} other{ok}}} other{ok}}
Actual: ErrDuplicateOption at the nested "=0"
```

Both messages have unique options within each individual argument and should tokenize successfully. Nesting select outside plural is explicitly recommended by ICU, so this can reject realistic messages.

Recommendation: validate only direct sibling options. Walk the current argument's linked option nodes and skip every option body, or build a per-argument set while parsing options.

### 5. Medium — Adjacent complex arguments are skipped by semantic analysis

Status: Done — fixed in `d3e6684`.

Location: `analyze.go:273`, `analyze.go:307`, `analyze.go:341`

After processing a complex argument, `analyze` assigns `i = t.IndexEnd + 1`; the `for` loop then increments `i` again. This deliberately/accidentally skips the token immediately after the terminator. A literal between arguments hides the defect, but an adjacent complex argument is skipped.

Minimal reproduction:

```text
Input: {a,plural,one{x} other{y}}{b,plural,one{x} other{y}}
Actual totalChoices: 1
Expected totalChoices: 2
```

The skipped argument also receives no completeness or rejected-option checks.

Recommendation: assign `i = t.IndexEnd` and let the loop increment advance to the next token. Add top-level and nested adjacent-choice tests.

### 6. Medium — Valid ICU number/date string patterns are rejected

Status: Done — fixed in `7c8839c`.

Location: `icumsg.go:455-511`, especially `icumsg.go:500-508`

Custom argument styles are scanned with `indexOfArgNameEnd`, which applies argument-name syntax. It therefore stops at punctuation that is normal in ICU number and date patterns. ICU permits such string patterns (although it recommends skeletons instead); see [String patterns](https://unicode-org.github.io/icu/userguide/format_parse/messages/#string-patterns-discouraged).

Minimal reproductions:

```text
{n,number,#,##0.00}  -> ErrExpectBracketClose at byte 10
{d,date,yyyy-MM-dd}  -> ErrExpectBracketClose at byte 12
```

Recommendation: tokenize `argStyle` using style/message syntax rather than the argument-name scanner, including correct apostrophe handling. If string patterns are intentionally unsupported, document the supported subset prominently instead of advertising the package as a general ICU Message Format tokenizer.

### 7. Low — The CLDR generator truncates its output before generation succeeds

Status: Done.

Location: `internal/cmd/gencldr/main.go:75-95`

The generator opens the target with `O_TRUNC` before rendering and formatting the new source. Invalid embedded data, an invalid package name, or any generator regression that makes `format.Source` fail leaves the existing generated file empty.

Recommendation: render and format first, then write a temporary file and atomically rename it over the target. Add a generator test for failure preservation.

### 8. High — Select options drop leading whitespace from their message text

Status: Done — fixed in `eb7080b`.

Location: `icumsg.go:647-648`; compare `icumsg.go:786-799`

`consumeOption` calls `skipWhitespaces()` right after the opening `{` of a select option, before the empty-option lookahead saves its position. The lookahead then reverts to the position after the whitespace, so the whitespace never becomes part of a literal token. `consumeOptionPlural` doesn't make this call, so plural and selectordinal options keep the same text. In ICU, whitespace inside a sub-message is message text.

Minimal reproduction:

```text
Input:  {g, select, other{  hi}}
Actual literal token:   "hi"
Expected literal token: "  hi"   (as produced for {n, plural, other{  hi}})
```

Any consumer that renders or translates a message from its tokens loses this text. Multi-line messages are the common case: in the repository's own `testdata/nested.icu.txt`, the newline and indentation at the start of each outer select option are dropped. No test checks the tokens of a select option whose text starts with whitespace; the inputs that contain one only check error positions.

Recommendation: remove the `skipWhitespaces()` call at `icumsg.go:648` so that the lookahead reverts to the position right after `{`, as `consumeOptionPlural` does. Add token-level tests for select options with leading whitespace, including a multi-line message.

### 9. Medium — Listing `other` or a duplicate in `selectOptions` makes the select incomplete

Status: Done — fixed in `764ffe7`.

Location: `analyze.go:246-258`, `analyze.go:269-273`

`analyze` sets `reqCount := len(opts)` and decrements it once for each listed option the message contains, skipping the message's `other` option. A listed `other` therefore never matches, and a name listed twice matches only once. Either way `reqCount` stays above zero, so `onIncomplete` fires although every listed option is present. `Errors` then reports an empty list, because `ErrorSelectMissingOption.MissingOptions` compares names instead of counting them.

Minimal reproductions:

```text
Input: {g, select, male{m} female{f} other{o}}
selectOptions result: []string{"male", "female", "other"}, Required, Reject
Actual:   select reported incomplete; Errors yields "missing select options []"
Expected: complete, no errors

Input: {g, select, male{m} other{o}}
selectOptions result: []string{"male", "male"}, Required, Reject
Actual:   select reported incomplete; Errors yields "missing select options []"
Expected: complete, no errors
```

The examples say `other` "doesn't need to be included", but a caller that builds the list from a gender enum such as male/female/other gets a false error for every gender select. No test puts `other` or a duplicate in the list.

Recommendation: decide completeness from the set of listed names, ignoring `other`, with the same comparison `MissingOptions` uses, so that `Analyze` and `Errors` always agree. Add tests for both inputs.

### 10. Medium — Locales without CLDR plural data report every plural as incomplete

Status: Done — fixed in `a2ab2f3`.

Location: `cldr/cldr.go:20-27`, `icumsg.go:256-262`, `analyze.go:237`, `analyze.go:303`, `analyze.go:337`

When neither the tag nor its base language has CLDR plural data, `cldr.LocalePluralRules` returns zero-value rules in which even `Other` is false. `Tokenize` gets the same zero-value rules from its own copy of the lookup, but accepts `other` and `=n` options regardless, which matches the `und` rules. `analyze` instead compares the options it finds with the all-false rules, so every plural and selectordinal is reported incomplete.

Minimal reproduction:

```text
Locale: la (Latin, which has no CLDR plural data)
Input:  {n, plural, other{x}}
Tokenize: succeeds
Analyze:  reports the plural incomplete
Errors:   "missing cardinal plural options []"
```

No test uses a locale outside CLDR.

Recommendation: fall back to the `und` rules (`Other` only) when the base language is unknown, in a single lookup that `Tokenize`, `Analyze` and `Errors` all use. Add tests with such a locale. See also finding 17.

### 11. Medium — Tokens appended to a non-empty buffer break `Analyze` and `Errors`

Status: Done — fixed in `d0216d3`.

Location: `icumsg.go:250-253`, `analyze.go:214-226`

`Tokenize` is documented to append to `buffer`, but every test passes an empty buffer. Complex tokens link to their terminators by absolute index into the whole buffer, so the tokens of an appended message only work with functions that take the whole buffer plus an absolute index, such as `Token.String` and `Options`. `Analyze` and `Errors` take no start index. Given the whole buffer, they also walk the earlier message's tokens and read them out of the wrong source string. Given a sub-slice, they panic.

Minimal reproduction:

```go
var tz icumsg.Tokenizer
m1 := "{a, plural, one{x} other{y}} and a long tail of text"
m2 := "{b, select, other{z}}"
buf, _ := tz.Tokenize(language.English, nil, m1)
n1 := len(buf) // 10
buf, _ = tz.Tokenize(language.English, buf, m2)
// buf[n1].IndexEnd == 15: links are absolute indexes.
// icumsg.Options(buf, n1) yields m2's option correctly.
// icumsg.Analyze(language.English, m2, buf, ...) counts 2 choices; m2 has 1.
// icumsg.Analyze and icumsg.Errors with buf[n1:] panic: index out of range [6] with length 6.
// icumsg.Options(buf[n1:], 0) panics: index out of range [14] with length 6.
```

Recommendation: decide the contract and test it. Either document that `buffer` must be empty (reused as `buffer[:0]`), or make an appended message usable on its own, for example by linking tokens relative to the message's first token or by passing `Analyze` and `Errors` the message's token range.

### 12. Low — Non-ASCII pattern whitespace inside arguments is rejected

Status: Done — fixed in `480672b`.

Location: `icumsg.go:1056-1058`, `icumsg.go:715-722`; compare `icumsg.go:314-328`

`isWhitespace`, which `skipWhitespaces` uses, accepts only space, tab, CR and LF, and the plural keyword scan recognizes only those four as whitespace. ICU skips every Pattern_White_Space character between syntax elements: U+0009–U+000D, U+0020, U+0085, U+200E, U+200F, U+2028 and U+2029. `indexOfArgNameEnd` already ends argument names at Pattern_White_Space, so the tokenizer stops at such a character but can't skip it.

Minimal reproductions:

```text
{x\u200e}               -> ErrUnexpectedToken at byte 2
{x\f}                   -> ErrUnexpectedToken at byte 2
{x,\u2028number}        -> ErrUnexpectedToken at byte 3
{n,plural,other\f{a}}   -> ErrInvalidOption at byte 10
```

The direction marks U+200E and U+200F can end up next to placeholders when right-to-left translations are edited. No test uses whitespace other than those four ASCII characters.

Recommendation: treat all of Pattern_White_Space as whitespace in `skipWhitespaces` and in the plural keyword scan, and add tests. `isWhitespace` also trims argument styles (`icumsg.go:496`), so a change there affects style trimming too.

### 13. Low — `Pos()` after success depends on whether the message has braces

Status: Done — fixed in `44cbc12`.

Location: `icumsg.go:154-155`, `icumsg.go:267-277`

The fast path for messages without braces returns without advancing the position, while the full parser ends at `len(s)`.

Minimal reproduction:

```text
"no braces"   -> err == nil, Pos() == 0
"{x} braces"  -> err == nil, Pos() == 10
```

No test checks `Pos()` after a successful call.

Recommendation: set the position to `len(s)` on the fast path, or document that `Pos()` is meaningful only after an error. Add a test either way.

### 14. Low — `OptionsPresencePolicy` constants are untyped

Status: Done — fixed in `e4d3f6b`.

Location: `icumsg.go:223-234`

`OptionsPresencePolicyOptional = iota` declares an untyped integer constant, unlike `OptionUnknownPolicyIgnore OptionUnknownPolicy = iota` just below it. `go doc` lists both presence constants apart from their type, and a variable initialized from one has type `int`:

```go
p := icumsg.OptionsPresencePolicyRequired // p is an int, not an OptionsPresencePolicy
```

Such a variable can't be returned from a `SelectOptions` function without a conversion. The tests didn't catch this because they always pass the constants directly where the type is expected, and untyped constants convert implicitly there.

Recommendation: declare `OptionsPresencePolicyOptional OptionsPresencePolicy = iota`.

### 15. Low — The fuzz target checks only for panics in `Tokenize`

Status: Done — fixed in `1afb3e1`.

Location: `icumsg_test.go:1604-1624`

`Fuzz` tokenizes with English only and discards the result. It never runs `Token.String`, `Options`, `Analyze` or `Errors`, which all follow token links without validating them. English also rejects the `zero`, `two`, `few` and `many` plural options, so the fuzzer never gets past them.

A version that checks invariants after every successful tokenization failed on the existing seed `testdata/nested.icu.txt` (finding 8). It checked that:

- the tokens cover every byte of the input at each nesting level, without gaps or overlaps;
- every complex argument and option links to its terminator, and the terminator links back;
- `Options` yields exactly the options found by walking the token tree;
- `Analyze` counts exactly the complex arguments, and neither it nor `Errors` panics;
- after an error, `Pos()` lies within the input.

With finding 8 tolerated, it ran about 83 million inputs across six locales (en, cy, ar, uk, ja and la) without finding anything else.

Recommendation: add these checks to `Fuzz` and run them under several locales, including ones that allow every plural category, such as `cy` and `ar`, and one without CLDR data.

### 16. Low — Error returns from `Analyze` callbacks are untested

Status: Done — fixed in `75e8c00`.

Location: `analyze.go:213`; untested returns at `analyze.go:254-256`, `analyze.go:264-266`, `analyze.go:270-272`, `analyze.go:298-300`, `analyze.go:332-334`, `analyze.go:338-340`; `analyze.go:21-50`, `analyze.go:75-85`, `analyze.go:157-165`

The doc comment of `Analyze` says that an error from `onIncomplete` or `onRejected` is "returned immediately". The callbacks in `TestAnalyze` always return nil, and the only early return that runs is the one for an incomplete plural, reached through `Errors` in `TestCompletenessErrorsBreak`. Six early returns never run: after a rejected option, after an incomplete select or selectordinal, and after an error inside a select, plural or selectordinal branch. No test calls `MissingOptions` directly or stops it early, and no test stops `Errors` right after an `ErrorSelectInvalidOption`. These account for all 13 uncovered blocks in `analyze.go`.

A probe of the six early returns found each one correct: the callback ran once and `Analyze` returned its error. These are missing tests, not bugs.

Recommendation: add a table test in which the callbacks return a sentinel error, asserting `errors.Is` and a single callback call for each case. Add tests that stop `MissingOptions` early for both error types, and that stop `Errors` after an `ErrorSelectInvalidOption`.

### 17. Low — Plural rules are checked for 11 of 224 CLDR locales

Status: Done. The lookup is shared since `a2ab2f3` (finding 10).

Location: `icumsg.go:256-262`, `cldr/cldr.go:20-27`, `cldr/cldr_test.go`, `internal/cldr/cldr_test.go`

The tests check plural rules for 11 languages: ar, cy, de, en, fr, ja, kk, pt, ru, uk and zh. `Tokenize` resolves a locale's rules with its own copy of the lookup instead of calling `cldr.LocalePluralRules`, which `Analyze` and `Errors` use, and no test checks that the tokenizer accepts exactly the categories that the analysis requires. Finding 10 is a case where they already disagree.

Recommendation: share one lookup, and test every tag in `internal/cldr.PluralRulesByTag`: a plural and a selectordinal with exactly the locale's categories should tokenize and analyze as complete, and every other category should fail with `ErrUnsupportedPluralRule`.

### 18. Low — `TestGenerateErrKeepsFile` never exercises the temporary-file cleanup

Status: Done — fixed in `eb284f9`.

Location: `internal/cmd/gencldr/main_test.go:25-43`, `internal/cmd/gencldr/main.go:93-103`

The test makes `format.Source` fail with an invalid package name. That happens before the temporary file is written, so the test's "temporary file left behind" check can't fail. The code that removes the temporary file after a failed write or rename never runs.

Recommendation: add a case where the rename fails, for example by pointing `path` at an existing directory, and assert that the directory is unchanged and no `.tmp` file remains. Add a case where the write fails, for example because the parent directory is missing.

### 19. Low — Several supported inputs have no test

Status: Done — fixed in `e3751df`.

Location: `icumsg_test.go`

Each of these inputs works today, but no test covers it:

- `{n, number, currency}`: no test produces `TokenTypeArgStyleCurrency`; only `TestTokenTypeString` names it.
- Skeletons with several stems, such as `{n, number, ::compact-short currency/USD}`, which is the common real-world form. Only single-stem skeletons are tested.
- A plural with `offset:` passed to `Options` or `Analyze`. The offset token sits where the options begin and has to be skipped.
- `OptionsPresencePolicyOptional` combined with `OptionUnknownPolicyReject`. Every test that uses Reject also uses Required, and every test that uses Optional also uses Ignore.

Recommendation: add these inputs to `TestTokenize`, `TestOptions` and `TestAnalyze`.

### 20. Medium — Deeply nested messages crash the process

Status: Done — fixed in `3da1113`.

Location: `icumsg.go:311-330`, `icumsg.go:348-451`, `icumsg.go:631-706`, `icumsg.go:708-846`; `analyze.go:247-364`

`Tokenize` recurses through `consumeExpr`, `consumeArgument` and `consumeOption` once per nesting level, and `analyze` calls itself once per level (`analyze.go:276`, `analyze.go:311`, `analyze.go:345`). Neither limits the depth. When a goroutine's stack reaches 1 GB, the Go runtime aborts the whole process with `fatal error: stack overflow`, which `recover` can't catch. Each level costs 18 bytes of input:

```text
Input: strings.Repeat("{a,select,other{", d) + "x" + strings.Repeat("}}", d)

d =   100,000 (1.8 MB):  Tokenize 46 ms; the stack grows to 64 MiB, 128 MiB with Analyze
d = 1,000,000 (18 MB):   Tokenize 435 ms; Analyze: fatal error: stack overflow
d = 2,000,000 (36 MB):   Tokenize: fatal error: stack overflow
```

`Errors` runs `Analyze` and crashes on the same input. Below the crash depth, stack memory still grows to 30–70 times the size of the input, so concurrent requests to a service that checks user-submitted messages can exhaust its memory. ICU limits nesting to `MAX_NESTED_LEVELS` (0x3ff, in `unicode/messagepattern.h`) and rejects this input from d = 1,024 on with `U_INDEX_OUTOFBOUNDS_ERROR`. The Go standard library limits nesting in its own parsers for the same reason, for example in `encoding/json` and `go/parser`.

Recommendation: count the nesting depth in the tokenizer and return a new error, such as `ErrNestingTooDeep`, at the `{` that exceeds the limit. ICU's limit of 1,023 levels rejects nothing that ICU accepts. `Analyze` and `Errors` then recurse no deeper than that on tokens from `Tokenize`. Add tests at the limit and one level beyond it.

### 21. Medium — Empty argument names and zero-padded argument numbers are accepted

Status: Done — fixed in `9bf7f14`.

Location: `icumsg.go:348-451`, especially `icumsg.go:367-369`; `icumsg.go:334-346`

`consumeArgument` rejects an empty argument name only when a `}` follows it. After a `,` it accepts the empty name and emits a zero-length `TokenTypeArgName`. ICU rejects every empty name. It also treats a name made of ASCII digits as an argument number, which can't have a leading zero or exceed 32767, while the tokenizer accepts any digits. Verified against ICU4C 78.3:

```text
{,number}                                Tokenize: ok, empty name   ICU: U_PATTERN_SYNTAX_ERROR at 1
{, plural, one{# item} other{# items}}   Tokenize: ok, empty name   ICU: U_PATTERN_SYNTAX_ERROR at 1
{01}                                     Tokenize: ok               ICU: U_PATTERN_SYNTAX_ERROR at 1
{32768}                                  Tokenize: ok               ICU: U_INDEX_OUTOFBOUNDS_ERROR at 1
```

A translator who deletes an argument name by accident gets a message that passes `Tokenize`, `Analyze` and `Errors`, then fails to parse at runtime. For an unnamed select, `Analyze` calls `selectOptions("")`.

Recommendation: reject an empty name after `,` with `ErrUnexpectedToken`, as the `}` branch does, and reject all-digit names that have a leading zero or exceed 32767. Add the inputs to `TestsErrors`.

### 22. Medium — Empty options are rejected although ICU accepts them

Status: Done — fixed in `87005e3`, which removes `ErrEmptyOption`.

Location: `icumsg.go:669-680`, `icumsg.go:809-820`; `ErrEmptyOption` at `icumsg.go:174`

`consumeOption` and `consumeOptionPlural` return `ErrEmptyOption` when the message of an option is empty or holds only Pattern_White_Space. In ICU, an empty sub-message is valid and formats as nothing, and whitespace formats as itself. Empty branches are a common idiom:

```text
{name}{count, plural, =0{} one{ and one other} other{ and # others}} liked this
    Tokenize: ErrEmptyOption at byte 24     ICU: valid
{n, select, other{ }}
    Tokenize: ErrEmptyOption at byte 17     ICU: valid
{n, select, other{\u200e}}
    Tokenize: ErrEmptyOption at byte 17     ICU: valid
```

Because Pattern_White_Space includes U+200E and U+200F (finding 12), an option that holds only a direction mark, which matters in right-to-left text, is rejected as empty. The check runs during tokenization, so a caller can't tokenize such a message at all, and the README doesn't list this among the deviations from ICU.

Recommendation: accept empty options in `Tokenize`. If a warning is useful, report it from `Errors` as a new semantic error type, so that callers can decide. Otherwise, document the rejection as a deviation (see finding 27).

### 23. Low — Malformed plural offsets are accepted

Status: Done — fixed in `b67afba`.

Location: `icumsg.go:933-959`

ICU recognizes a plural offset only as `offset:` with nothing between `offset` and the colon, and the first selector must follow the value. The tokenizer skips whitespace before the colon (`icumsg.go:935`) and consumes an optional comma after the value (`icumsg.go:955-958`):

```text
{n, plural, offset:1, other{#}}   Tokenize: ok   ICU: U_PATTERN_SYNTAX_ERROR at 11
{n, plural, offset :1 other{#}}   Tokenize: ok   ICU: U_PATTERN_SYNTAX_ERROR at 12
```

Such messages pass validation and then fail in ICU. Two cases in `TestTokenize` expect these forms to succeed: `{x,plural,offset:3,other{o}}` and `{ x , plural , offset : 3 other{o}}`. Whitespace after the colon is valid in ICU.

Recommendation: require `offset:` and drop the optional comma. Turn the two cases into `TestsErrors` entries.

### 24. Low — Duplicate-option validation takes quadratic time

Status: Done — fixed in `53df364`.

Location: `icumsg.go:1039-1065`

For each named select option and each `=n` option, `validateOptions` scans all sibling options again, so an argument with n such options takes O(n²) time to tokenize:

```text
select with 10,000 options (77 KiB):       264 ms
select with 40,000 options (340 KiB):      4.0 s
plural with 40,000 =n options (340 KiB):   4.1 s
```

The 1.8 MB message of finding 20 tokenizes in 46 ms. A single message of a few hundred kilobytes keeps a CPU busy for seconds.

Recommendation: check the names in one pass with a map from name to position. The categorical options already use one flag each.

### 25. Low — Style keywords are classified regardless of the argument type

Status: Open.

Location: `icumsg.go:532-548`; token types at `icumsg.go:38-48`

`consumeArgStyle` recognizes `short`, `medium`, `long`, `full`, `integer`, `currency` and `percent` after any argument type, and only in lowercase. ICU's `MessageFormat` recognizes `integer`, `currency` and `percent` only after `number`, and `short`, `medium`, `long` and `full` only after `date` and `time`, in any case. Any other style is a pattern (after `number`, `date` and `time`) or a rule set name (after `spellout`, `ordinal` and `duration`). So the token types misdescribe what ICU does. Formatted with ICU4C 78.3 for en-US:

```text
{0, number, short}     TokenTypeArgStyleShort     ICU: pattern " short"; 1234.5 formats as " short1234"
{0, date, integer}     TokenTypeArgStyleInteger   ICU: pattern " integer"; a date formats as " "
{0, number, INTEGER}   TokenTypeArgStyleCustom    ICU: the integer keyword; 1234.5 formats as "1,234"
```

A linter or formatter built on the token types can't flag `{n, number, short}`, an easy mistake when a compact number is meant, because it gets a recognized style.

Recommendation: classify a keyword as such only after the argument types for which ICU recognizes it, and compare without regard to case, as ICU does. Classify every other style as `TokenTypeArgStyleCustom`, and document which keywords apply to which types.

### 26. Low — Some valid ICU syntax is rejected

Status: Done — fixed in `f600944`. Argument types stay lowercase, as ICU's documented grammar writes them, although ICU's parser accepts any case; finding 27 should list that as a deviation.

Location: `icumsg.go:850-903`, `icumsg.go:713-732`, `icumsg.go:1086-1116`, `icumsg.go:432-445`, `icumsg.go:453-477`

ICU4C 78.3 accepts each of the following, but the tokenizer rejects them, and the README doesn't list them as deviations:

- `offset:` in a `selectordinal`, which has the same plural style as `plural` in ICU's grammar. `{n, selectordinal, offset:1 one{#st} two{#nd} few{#rd} other{#th}}` fails with `ErrInvalidOption` at byte 19.
- Explicit values and offsets other than non-negative integers without leading zeros. ICU parses them as doubles. `=1.5`, `=-1`, `=+1`, `=01`, `=1e3`, `offset:-1`, `offset:1.5` and `offset:01` fail with `ErrInvalidOption`, `ErrExpectBracketOpen` or `ErrInvalidOffset`.
- Type keywords that aren't all lowercase. ICU compares `plural`, `select`, `selectordinal` and the simple types without regard to case. `{n, NUMBER}`, `{d, Date, Short}` and `{n, Plural, other{x}}` fail with `ErrUnexpectedToken` at byte 4.

All three forms are rare. `TestsErrors` expects `=01` and `offset:-1` to fail.

Recommendation: accept these forms, or list them as deviations (see finding 27). If explicit values become doubles, duplicate detection should compare their numeric values, because `=1` and `=1.0` match the same numbers in ICU.

### 27. Low — Most deviations from ICU are undocumented

Status: Open.

Location: `README.md:81-86`

The README lists two deviations from ICU: `choice` arguments and unclosed quotes. ICU4C 78.3 also accepts each of the following, which the tokenizer rejects on purpose:

```text
a } b                                    ErrUnexpectedToken at byte 2         ICU: a '}' outside any argument is text
{n, plural, one{a} one{b} other{c}}      ErrDuplicateOption at byte 19        ICU: the first match wins
{n, plural, foo{x} other{y}}             ErrInvalidOption at byte 12          ICU: a keyword that never matches
{n, plural, few{x} other{y}}  (en)       ErrUnsupportedPluralRule at byte 12  ICU: a category English never selects
```

With findings 21–23 and 26, the package is stricter than ICU in some places and more lenient in others, and only the error-handling example in the README hints at it. A user who needs to know whether ICU will accept a message can't tell from the documentation which messages the package rejects.

Recommendation: list every intentional difference under "Deviations from ICU", with the error it produces, and say where the package is stricter than ICU by design.

### 28. Low — `und` tags with a region or script get another language's plural rules

Status: Done — fixed in `4448741`.

Location: `internal/cldr/cldr.go:9-18`, especially `internal/cldr/cldr.go:13`

`Lookup` falls back to `locale.Base()`. For a tag whose language is `und`, `Base` doesn't return `und` but infers a language from CLDR's likely subtags (`und-RU` gives `ru` with High confidence). The tag then gets that language's plural rules. That contradicts the doc comment, which promises the root rules ("other" only) when there are no rules for the base language, and it contradicts ICU, which uses the root rules for all of these:

```text
Tag             icumsg: cardinal (ordinal)                  ICU: cardinal (ordinal)
und-RU          one, few, many, other (other)               other (other)
und-Arab        zero, one, two, few, many, other (other)    other (other)
und-US          one, other (one, two, few, other)           other (other)
und-u-nu-latn   one, other (one, two, few, other)           other (other)
```

`Tokenize` accepts, and `Analyze` requires, categories that ICU never selects for these locales. All 224 CLDR locales otherwise match ICU, including regional, script and extension variants and deprecated codes such as `iw`, `mo` and `sh`.

Recommendation: fall back to the base language only when `Base` reports `language.Exact` confidence. Add `und-RU` and `und-u-nu-latn` to `TestLookup`.

### 29. Low — `Tokenize` leaves unlinked tokens in the buffer after an error

Status: Done — fixed in `6be8ec5`.

Location: `icumsg.go:293-301`

On error, `Tokenize` returns `buffer` with every token it produced before the error appended. The complex tokens among them aren't linked to terminators yet (`IndexEnd` is 0), so `Token.String`, `Options` and `Analyze` misbehave on them:

```go
msg := "{a, select, other{{n, plural, other{x}"
buf, err := tz.Tokenize(language.English, nil, msg) // err == ErrUnexpectedEOF, len(buf) == 8
_ = buf[3].String(msg, buf)                         // panics: slice bounds out of range [18:0]
```

The doc comment doesn't say what the result means after an error. A caller who tokenizes many messages into one buffer, as finding 11 made possible, has to know to truncate `buffer` to its previous length after a failure. Otherwise the next message lands after the broken tokens.

Recommendation: on error, return `buffer` truncated to its original length, or document that the result is invalid.

### 30. Low — Public API documentation is incomplete

Status: Done, except for enabling revive in CI.

Location: `icumsg.go:17`, `icumsg.go:50`, `icumsg.go:147`, `icumsg.go:154`, `icumsg.go:165-178`, `icumsg.go:257`, `icumsg.go:629`, `analyze.go:13`, `analyze.go:70`, `analyze.go:101`, `analyze.go:233-245`, `cldr/cldr.go:1-17`

- The comment on `TokenTypeOptionName` says it "Always follows [TokenTypeOption]", but it also follows every `TokenTypeOptionNumber`.
- The message of `ErrInvalidOption` is "invalid plural option", but select options produce it too, as in `{x, select, other{a} =1{b}}`. It's declared by itself before `consumeOption` instead of with the other errors.
- `TokenType`, `Token`, `Tokenizer`, `SelectOptions`, the three error types and their `MissingOptions` methods, and all `Err*` variables have no doc comments. The public package `cldr` has no package comment, and `cldr.PluralRules` and the `Rule*` constants have no doc comments. revive's `exported` and `package-comments` rules list all of them, but the CI runs golangci-lint without revive.
- `Analyze` declares its `selectOptions` parameter with an anonymous function type instead of `SelectOptions`, which `Errors` uses. It doesn't say that `selectOptions`, `onIncomplete` and `onRejected` must not be nil; each one panics when first needed.

Recommendation: correct the two comments, change the message to "invalid option", and document the remaining exported identifiers, including that a `Tokenizer` must not be used concurrently. Consider enabling revive in CI.

### 31. Low — No test compares the tokenizer with ICU

Status: Open.

Location: `icumsg_test.go`

The tests compare the tokenizer with expectations written by hand, and some of these encode deviations from ICU: `TestTokenize` expects `offset:3,` and `offset : 3` to work (finding 23), and `TestsErrors` expects `=01` and `offset:-1` to fail (finding 26). Nothing checks the expectations against ICU. Findings 21–23 and 25–28 all came from comparing the package with ICU4C.

Recommendation: check in a corpus of messages together with ICU's verdict for each (valid, or the error), generated by a small ICU4C or ICU4J program outside the module, and test that `Tokenize` agrees, except for the deviations listed in the README. A corpus keeps CI free of a C++ or Java toolchain. The minimized disagreements behind findings 21–23, 26 and 27 would make a good start.

### 32. Feature — Potentially missing features

Status: Open.

These aren't defects, but each would help the tools that check or render translations, which are the package's main users:

- **A token for `#`.** In a `plural` or `selectordinal` option, ICU replaces an unquoted `#` with the formatted number (its `REPLACE_NUMBER` part). The tokenizer leaves `#` inside literal tokens, so a caller who needs it has to re-implement the apostrophe rules, because `'#'` is a literal `#`.
- **Unescaped literal text.** Literal tokens include the quoting apostrophes. A helper that returns the text ICU outputs for a literal token would spare renderers and translation tools from re-implementing `DOUBLE_OPTIONAL` quoting, which depends on whether the enclosing argument is a plural.
- **Style validation.** The tokenizer accepts any skeleton or pattern. ICU rejects, for example, `{n, number, ::p}` (`U_NUMBER_SKELETON_SYNTAX_ERROR`) and `{n, number, 0#}` (`U_UNEXPECTED_TOKEN`) when it builds the message's formatters, so such messages pass `Tokenize` and fail at runtime.
- **An ICU-compatible mode.** An option to accept what ICU accepts (unknown plural keywords, categories the locale doesn't use, duplicate and empty options) would let callers validate messages exactly as ICU will parse them, with the stricter checks reported by `Errors`.
- **Consistency checks between messages.** Translation tools commonly check that a translation uses the same arguments, with the same types, as its source message. That would fit beside `Analyze`.

Recommendation: start with the `#` token and unescaped literal text. Both are small, and they remove the most re-implementation from callers.

## Verification performed

### Original review (2026-07-29)

- `go test ./...` — passed
- `go test -race ./...` — passed
- `go vet ./...` — passed
- `go test -cover ./...` — passed; main package statement coverage was 97.7%
- `go test -run '^$' -fuzz '^Fuzz' -fuzztime=15s` — passed after about 14.1 million executions
- `go mod verify` — passed
- Regenerated CLDR source to a temporary path and compared it with `internal/cldr/cldr_gen.go` — identical

The pre-existing uncommitted `README.md` change was not modified by this review.

### Follow-up review (2026-10-08)

- `go test -coverprofile=cover.out ./...` — passed; statement coverage was 98.1% for the main package, 100% for `cldr`, 99.6% for `internal/cldr` and 95.8% for `internal/cmd/gencldr`
- Each reproduction and claim in findings 8–19 was checked against `fc84b5a` with tests in a scratch module outside the repository, which imported the package through a `replace` directive
- The invariant fuzz target described in finding 15 ran for 2 minutes, about 83 million executions, with finding 8 tolerated
- The remaining uncovered code needs no test: `icumsg.go:673-675` and `icumsg.go:811-813` are unreachable because `consumeExpr` returns only at `}` or at the end of input; the `panic` calls at `internal/cldr/cldr_gen.go:37` and `internal/cmd/gencldr/main.go:220` can't be reached with the embedded CLDR data; `main` in `internal/cmd/gencldr` only parses flags and calls `generate`; and `internal/test` is a test-helper package

No repository file other than this report was modified by this review.

### Second follow-up review (2026-10-11)

- `go test ./...`, `go test -race ./...` and `go vet ./...` — passed; statement coverage was 99.7% for the main package, 100% for `cldr`, 99.6% for `internal/cldr` and 91.0% for `internal/cmd/gencldr`
- `go test ./...` with Go 1.26.0 and 1.26.5 — passed. `go.mod` declares `go 1.26.0`, but CI tests only Go 1.27.1
- `golangci-lint run ./...` (v2.14.0) — no issues; `govulncheck ./...` — no vulnerabilities found
- `go test -run '^$' -fuzz '^Fuzz$' -fuzztime=60s` — passed after about 16.7 million executions
- Differential testing against ICU4C 78.3 (Homebrew `icu4c@78`): small C++ programs reported whether `MessagePattern` (in `UMSGPAT_APOS_DOUBLE_OPTIONAL` mode) and `MessageFormat` accept a message, and printed `MessagePattern`'s parts with UTF-8 byte offsets. A Go generator fed them about 800,000 random, near-valid messages, and each disagreement was minimized by deleting characters for as long as the disagreement remained. For the 155,624 messages that both accepted, arguments, names, types, styles, selectors, sub-messages and offsets were at the same positions in both.
- The plural categories of 929 tags were compared with ICU's `PluralRules`: all 224 CLDR locales, every base language also with an unknown region, an extension and a private-use subtag, regional and script variants, and deprecated codes. Only the `und` tags of finding 28 differ.
- `plurals.json` and `ordinals.json` are both from CLDR 48, and every locale with ordinal rules also has cardinal rules, so the generator, which iterates over the cardinal locales, drops no data
- Each reproduction in findings 20–32 was checked against `d0c9d24` with programs in a scratch module outside the repository, which imported the package through a `replace` directive
- The third reproduction of finding 12 had lost its non-ASCII whitespace character and read `{x,number}`, which tokenizes successfully. It's restored as `{x,\u2028number}`, which fails at byte 3 with the code before `480672b`, as the finding says.

No repository file other than this report was modified by this review.
