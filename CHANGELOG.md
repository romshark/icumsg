# Changelog

This file records the notable changes of each release in the format of
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/). The release
workflow publishes the section of a version as its GitHub release notes.

## [Unreleased]

## [0.8.1] - 2026-12-30

A security fix for number skeletons and locale fixes with github.com/romshark/cldr v0.6.2.

### Fixed

- Upgrade github.com/romshark/cldr to [v0.6.2](https://github.com/romshark/cldr/releases/tag/v0.6.2), whose fixes change the output of `icufmt.Message.Format` in some locales, such as times in de-US.

### Security

- Fail with `icufmt.ErrUnsupported` in `icufmt.Compile` for skeletons such as ::scale/1E9999999, which made every call of `icufmt.Message.Format` write 13 MB of text. This affects v0.7.0 through v0.8.0 in applications that compile messages from untrusted text, such as translations. Upgrade to v0.8.1, or require github.com/romshark/cldr [v0.6.1](https://github.com/romshark/cldr/releases/tag/v0.6.1) or later.

## [0.8.0] - 2026-12-20

Number and date patterns, more date skeleton fields, and number pattern checks.

### Added

- Format date and time skeletons with the fields Q, q, w, W, Y, D, F, b, Z, X, x, V, g, A, e and c, and with fields longer than TR35 defines, such as GGGGGG, in `icufmt.Compile` with github.com/romshark/cldr v0.6.0, such as 4th quarter 2025 for ::yQQQQ in en. They used to fail with `icufmt.ErrUnsupported`.
- Format number, date and time patterns, such as {n, number, #,##0.00} and {d, date, yyyy-MM-dd}, in `icufmt.Compile` with github.com/romshark/cldr v0.6.0. They used to fail with `icufmt.ErrUnsupported`, and still do for patterns that cldr can't format, such as ¤#,##0 ¤¤ and y-ii. A pattern includes the whitespace around it, so {n, number, 0.0} writes " 2.0" for 2. Number patterns select plural options by their output, as the style integer does.
- Match style keywords regardless of case in `icufmt.Compile`, such as INTEGER in {n, number, INTEGER}.
- Add `icustyle.ErrInvalidPattern`, which `icustyle.Errors` reports for number patterns that ICU4C rejects, such as 0# and #,##0,.

## [0.7.1] - 2026-12-13

Faster tokenization and style checks with github.com/romshark/cldr v0.3.1.

### Changed

- Speed up `icumsg.Tokenizer.Tokenize` by up to 48% for short messages and `icustyle.Errors` by up to 21%, and drop the work at init of the github.com/romshark/cldr packages that `icufmt` imports, which took about 40 µs and 49 allocations.

## [0.7.0] - 2026-12-10

Message formatting, pretty-printing and a faster tokenizer.

### Added

- Add the package `icufmt`, whose `icufmt.Compile`, `icufmt.Message.Format` and `icufmt.Message.Append` format messages with the locale data of github.com/romshark/cldr. They take typed arguments, such as `icufmt.Int("n", 3)`, and `icufmt.Message.Append` doesn't allocate once its buffer has grown.
- Add `icumsg.Printer`, whose `icumsg.Printer.Print` and `icumsg.Printer.Append` pretty-print messages. `Indent` puts each option on its own line, and `SortOptions` sorts the options. Literal text stays as written.

### Changed

- Speed up `icumsg.Tokenizer.Tokenize` by up to 60%. A reused `icumsg.Tokenizer` no longer allocates for arguments with more than 8 options, so it must not be copied after first use.

## [0.6.0] - 2026-12-09

Locales and plural rules of github.com/romshark/cldr, and style checks.

### Added

- Add the package `icustyle`, whose `icustyle.Errors` reports invalid number, date and time skeletons, such as ::compact-shrt, and `spellout`, `ordinal` and `duration` rule sets that the locale lacks or that whitespace surrounds, such as %spellout-ordinal in {n, spellout, %spellout-ordinal}, which ICU4C silently replaces with the default rule set.

### Changed

- Take a `locale.Tag` of github.com/romshark/cldr instead of a `language.Tag` of golang.org/x/text in `icumsg.Tokenizer.Tokenize`, `icumsg.Analyze` and `icumsg.Errors`, and drop the dependency on golang.org/x/text. Replace `language.MustParse(s)` with `locale.MustParse(s)`, `language.Parse(s)` with `locale.Parse(s)`, and constants such as `language.English` with `locale.MustParse("en")`.
- Update the plural rules to CLDR 49, which github.com/romshark/cldr v0.3.0 provides.
- Require Go 1.27.5.

## [0.5.0] - 2026-10-11

Tokenization closer to ICU, hardened against deeply nested and very large messages.

### Changed

- Take an `icumsg.SelectOptions` as the `selectOptions` parameter of `icumsg.Analyze`. Function literals still work; convert other named function types to `icumsg.SelectOptions`.
- Change the text of `icumsg.ErrInvalidOption` to "invalid option", as it also applies to select options.

### Removed

- Remove `icumsg.ErrEmptyOption`, as empty and whitespace-only option messages are valid. Drop the checks for it.

### Fixed

- Limit the nesting of option messages to `icumsg.MaxNestingLevel` (1023), as ICU does. Deeper nesting fails with `icumsg.ErrNestingTooDeep`.
- Detect duplicate options in linear time, so messages with 40,000 options tokenize in milliseconds instead of seconds.
- Accept double values in explicit options and offsets, such as =1.5, =-1 and offset:01. Equal values, such as =1 and =1.0, are duplicates.
- Allow offsets in `selectordinal` arguments.
- Reject malformed offsets, such as offset :1 and offset:1,.
- Reject empty argument names with `icumsg.ErrUnexpectedToken`, and argument numbers with leading zeros or above 32767 with `icumsg.ErrInvalidArgNumber`.
- Use the root plural rules for tags without a language, such as und-UA.
- Leave the buffer unchanged when `icumsg.Tokenizer.Tokenize` fails.

## [0.4.0] - 2026-10-10

Closer ICU MessageFormat compatibility, plural rules of CLDR 48 and fixes of the tokenizer and the analysis.

### Changed

- Follow ICU's default DOUBLE_OPTIONAL apostrophe mode: a single apostrophe starts quoted text only right before a syntax character, so `It's {n}` no longer fails with `icumsg.ErrUnclosedQuote`.
- Link tokens by their index among the tokens of their message, so the tokens appended to a non-empty buffer can be passed on their own to `icumsg.Token.String`, `icumsg.Options`, `icumsg.Analyze` and `icumsg.Errors`. Pass the tokens of the message, such as `buffer[len(prefix):]`, instead of the whole buffer.
- Type `icumsg.OptionsPresencePolicyOptional` and `icumsg.OptionsPresencePolicyRequired` as `icumsg.OptionsPresencePolicy`.
- Update the plural rules to CLDR 48.
- Require Go 1.26.

### Fixed

- Accept ICU string patterns as argument styles, such as #,##0.00 and yyyy-MM-dd.
- Skip all Pattern_White_Space between syntax elements, as ICU does.
- Keep the leading whitespace of the message text of select options.
- Let nested arguments reuse the option names of the enclosing argument.
- Make `icumsg.Options` yield =n options, and not the options of nested arguments.
- Check the choices nested in selects without expected options in `icumsg.Analyze`, and choices that directly follow another one.
- Treat an empty non-nil slice of expected select options in `icumsg.Analyze` as allowing only other, and stop treating a select that lists other or a name twice as incomplete.
- Use the root plural rules, which have only other, for locales without CLDR plural data.
- Make `icumsg.Tokenizer.Pos` return the end of the input after a successful `icumsg.Tokenizer.Tokenize`.

## [0.3.3] - 2026-04-11

Dependency upgrade.

### Changed

- Upgrade golang.org/x/text to v0.36.0.

## [0.3.2] - 2026-02-17

Go 1.25.

### Changed

- Require Go 1.25.
- Upgrade golang.org/x/text to v0.34.0.

## [0.3.1] - 2025-07-22

Dependency upgrade.

### Changed

- Upgrade golang.org/x/text to v0.27.0.

## [0.3.0] - 2025-06-23

Semantic errors.

### Added

- Add `icumsg.Errors`, which yields the semantic errors `icumsg.ErrorPluralMissingOption`, `icumsg.ErrorSelectMissingOption` and `icumsg.ErrorSelectInvalidOption`, and the function type `icumsg.SelectOptions`.

### Changed

- Replace `icumsg.Completeness` with `icumsg.Analyze`, which takes the locale first and stops at the first error of its callbacks: `icumsg.Completeness(src, buffer, locale, selectOptions, onIncomplete, onRejected)` -> `icumsg.Analyze(locale, src, buffer, selectOptions, onIncomplete, onRejected)`, which returns `(totalChoices int, err error)`. `onIncomplete` and `onRejected` return an error, and `onRejected` receives the indexes of the argument and the option.

### Fixed

- Fix the analysis of arguments nested in `select` arguments.

## [0.2.0] - 2025-06-15

Renamed plural rule error.

### Changed

- Rename `icumsg.ErrUnsupportedPluralForm` to `icumsg.ErrUnsupportedPluralRule`.
- Upgrade golang.org/x/text to v0.26.0.

## [0.1.1] - 2025-06-06

Skeleton token type name.

### Fixed

- Name `icumsg.TokenTypeArgStyleSkeleton` in `icumsg.TokenType.String`.

## [0.1.0] - 2025-06-05

First release, with plural rules generated from CLDR 47.

### Added

- Add `icumsg.Tokenizer`, which splits ICU messages into tokens and checks plural options against the plural rules of the locale, `icumsg.Options`, which iterates over the options of an argument, and `icumsg.Completeness`, which reports incomplete and rejected select, plural and selectordinal options.

[Unreleased]: https://github.com/romshark/icumsg/compare/v0.8.1...HEAD
[0.8.1]: https://github.com/romshark/icumsg/compare/v0.8.0...v0.8.1
[0.8.0]: https://github.com/romshark/icumsg/compare/v0.7.1...v0.8.0
[0.7.1]: https://github.com/romshark/icumsg/compare/v0.7.0...v0.7.1
[0.7.0]: https://github.com/romshark/icumsg/compare/v0.6.0...v0.7.0
[0.6.0]: https://github.com/romshark/icumsg/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/romshark/icumsg/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/romshark/icumsg/compare/v0.3.3...v0.4.0
[0.3.3]: https://github.com/romshark/icumsg/compare/v0.3.2...v0.3.3
[0.3.2]: https://github.com/romshark/icumsg/compare/v0.3.1...v0.3.2
[0.3.1]: https://github.com/romshark/icumsg/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/romshark/icumsg/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/romshark/icumsg/compare/v0.1.1...v0.2.0
[0.1.1]: https://github.com/romshark/icumsg/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/romshark/icumsg/commits/v0.1.0
