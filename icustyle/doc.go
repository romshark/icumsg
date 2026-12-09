// Package icustyle checks the argument styles of [icumsg] messages
// against the locale data of [romshark/cldr].
//
// [Errors] doesn't check:
//   - patterns, such as #,##0.00 and yyyy-MM-dd
//   - unit stems, such as unit/kilosecond, because [unit.Parse] lacks
//     many compound units
//   - the type in measure-unit stems, such as mass in mass-meter
//   - skeletons that cldr can't format, such as currency/XYZ
//
// [romshark/cldr]: https://github.com/romshark/cldr
package icustyle
