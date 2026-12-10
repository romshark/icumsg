package icufmt

import (
	"math"
	"reflect"
	"strconv"
	"time"

	"github.com/romshark/cldr/plural"
)

// Arg is a named argument of [Message.Format].
type Arg struct {
	name string
	v    value
}

// String returns an argument for select or an argument without a type.
func String(name, v string) Arg { return Arg{name, value{kind: kindString, str: v}} }

// Int returns a number argument.
func Int(name string, v int) Arg { return Arg{name, value{num: intNum(int64(v))}} }

// Int64 returns a number argument.
func Int64(name string, v int64) Arg { return Arg{name, value{num: intNum(v)}} }

// Uint64 returns a number argument.
func Uint64(name string, v uint64) Arg {
	return Arg{name, value{kind: kindUint, bits: v}}
}

// Float64 returns a number argument.
func Float64(name string, v float64) Arg { return Arg{name, value{num: floatNum(v)}} }

// Time returns an argument for date and time.
func Time(name string, v time.Time) Arg { return Arg{name, timeValue(v)} }

// Any returns an argument of a [time.Time], or of a type whose underlying type
// is an integer, floating-point or string type, such as float32.
// [Message.Format] fails with [ErrArgType] for other types.
func Any(name string, v any) Arg { return Arg{name, anyValue(v)} }

// value is the value of an argument.
type value struct {
	num
	str string
	loc *time.Location // The location of a time.
}

// num is a number. A [value] also keeps its kind and the time of a time in it.
type num struct {
	kind kind
	nsec int32  // The nanoseconds of a time.
	bits uint64 // The number, or the Unix seconds of a time.
}

// kind is the type of a value.
type kind uint8

const (
	kindNone  kind = iota // A type that no argument takes.
	kindInt               // bits holds an int64.
	kindUint              // bits holds a uint64.
	kindFloat             // bits holds a float64.
	kindString
	kindTime
)

func intNum(x int64) num { return num{kind: kindInt, bits: uint64(x)} }

func floatNum(x float64) num { return num{kind: kindFloat, bits: math.Float64bits(x)} }

func timeValue(t time.Time) value {
	return value{
		kind: kindTime, nsec: int32(t.Nanosecond()), bits: uint64(t.Unix()),
		loc: t.Location(),
	}
}

// anyValue returns the value of v, as [Any] takes it.
func anyValue(v any) value {
	if t, ok := v.(time.Time); ok {
		return timeValue(t)
	}
	var n num
	switch rv := reflect.ValueOf(v); rv.Kind() {
	case reflect.String:
		return value{kind: kindString, str: rv.String()}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		n = intNum(rv.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Uintptr:
		n = num{kind: kindUint, bits: rv.Uint()}
	case reflect.Float32:
		// Take the shortest decimal of the float32, such as 0.1 for float32(0.1).
		n = floatNum(parseFloat(strconv.FormatFloat(rv.Float(), 'g', -1, 32)))
	case reflect.Float64:
		n = floatNum(rv.Float())
	}
	return value{num: n}
}

func (v value) time() time.Time {
	return time.Unix(int64(v.bits), int64(v.nsec)).In(v.loc)
}

func (n num) isNum() bool { return kindInt <= n.kind && n.kind <= kindFloat }

func (n num) float() float64 {
	switch n.kind {
	case kindInt:
		return float64(int64(n.bits))
	case kindUint:
		return float64(n.bits)
	}
	return math.Float64frombits(n.bits)
}

// appendTo appends n in the format f.
func (n num) appendTo(dst []byte, f numFormat) ([]byte, plural.Operands) {
	switch n.kind {
	case kindInt:
		return f.AppendInt(dst, int64(n.bits))
	case kindUint:
		return f.AppendUint(dst, n.bits)
	}
	return f.AppendFloat(dst, math.Float64frombits(n.bits))
}
