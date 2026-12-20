// Package icustyle checks the argument styles of [icumsg] messages
// against the locale data of [romshark/cldr].
//
// [Errors] doesn't check:
//   - date and time patterns, such as yyyy-MM-dd, which ICU4C [never rejects]
//   - unit stems, such as unit/kilosecond, because [unit.Parse] lacks
//     many compound units
//   - the type in measure-unit stems, such as mass in mass-meter
//   - skeletons and patterns that cldr can't format, such as currency/XYZ
//     and ¤#,##0 ¤¤
//
// [romshark/cldr]: https://github.com/romshark/cldr
// [never rejects]: https://github.com/unicode-org/icu/blob/release-78.3/icu4c/source/i18n/msgfmt.cpp#L1754
package icustyle
