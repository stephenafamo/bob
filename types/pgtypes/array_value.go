package pgtypes

// The array literal is built the way github.com/lib/pq builds it for
// pq.GenericArray and pq.ByteaArray, which Array.Value called before,
// so that the value handed to the driver does not change.
// The functions in this file are adapted from lib/pq (array.go and
// internal/pqtime/pqtime.go), which is distributed under the MIT License:
//
// Copyright (c) 2011-2013, 'pq' Contributors. Portions Copyright (c) 2011 Blake Mizerany
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

import (
	"database/sql/driver"
	"encoding/hex"
	"fmt"
	"reflect"
	"strconv"
	"time"
)

//nolint:gochecknoglobals
var (
	typeByteSlice    = reflect.TypeFor[[]byte]()
	typeDriverValuer = reflect.TypeFor[driver.Valuer]()
)

// arrayDelimiter is implemented by element types whose array literal does not
// separate elements with a comma, such as box. It has the method set of
// pq.ArrayDelimiter, so types written for lib/pq keep their delimiter.
type arrayDelimiter interface {
	ArrayDelimiter() string
}

// byteaArrayLiteral returns the literal of a non-empty bytea array.
// Each element is hex encoded.
func byteaArrayLiteral(a Array[[]byte]) string {
	// Two curly brackets, 2*N bytes of quotes, 3*N bytes of hex formatting
	// and N-1 bytes of delimiters.
	size := 1 + 6*len(a)
	for _, el := range a {
		size += hex.EncodedLen(len(el))
	}

	b := make([]byte, 0, size)
	b = append(b, '{')

	for i, el := range a {
		if i > 0 {
			b = append(b, ',')
		}

		b = append(b, `"\\x`...)
		b = hex.AppendEncode(b, el)
		b = append(b, '"')
	}

	return string(append(b, '}'))
}

// appendArray appends the literal of the n > 0 elements of rv to b.
// It also returns the delimiter of the elements.
func appendArray(b []byte, rv reflect.Value, n int) ([]byte, string, error) {
	var (
		del string
		err error
	)

	b = append(b, '{')

	if b, del, err = appendArrayElement(b, rv.Index(0)); err != nil {
		return b, del, err
	}

	for i := 1; i < n; i++ {
		b = append(b, del...)
		if b, del, err = appendArrayElement(b, rv.Index(i)); err != nil {
			return b, del, err
		}
	}

	return append(b, '}'), del, nil
}

// appendArrayElement appends the literal of rv to b.
// It also returns the delimiter to use before the next element.
//
// An array or a slice is a nested array, unless it is a []byte or a driver.Valuer.
// Any other element is converted using driver.DefaultParameterConverter,
// and a resulting []byte or string is double-quoted.
//
// See https://www.postgresql.org/docs/current/arrays.html#ARRAYS-IO
func appendArrayElement(b []byte, rv reflect.Value) ([]byte, string, error) {
	if k := rv.Kind(); k == reflect.Array || k == reflect.Slice {
		if t := rv.Type(); t != typeByteSlice && !t.Implements(typeDriverValuer) {
			if n := rv.Len(); n > 0 {
				return appendArray(b, rv, n)
			}

			return b, "", nil
		}
	}

	del := ","
	iv := rv.Interface()

	if ad, ok := iv.(arrayDelimiter); ok {
		del = ad.ArrayDelimiter()
	}

	iv, err := driver.DefaultParameterConverter.ConvertValue(iv)
	if err != nil {
		return b, del, err
	}

	switch v := iv.(type) {
	case nil:
		b = append(b, "NULL"...)
	case []byte:
		b = appendArrayQuoted(b, v)
	case string:
		b = appendArrayQuoted(b, v)
	case int64:
		b = strconv.AppendInt(b, v, 10)
	case float64:
		b = strconv.AppendFloat(b, v, 'f', -1, 64)
	case bool:
		b = strconv.AppendBool(b, v)
	case time.Time:
		b = appendTimestamp(b, v)
	default:
		return b, del, fmt.Errorf("pgtypes: cannot encode %T as an array element", v)
	}

	return b, del, nil
}

// appendArrayQuoted appends v to b in double quotes,
// with a backslash before each double quote and backslash.
func appendArrayQuoted[S string | []byte](b []byte, v S) []byte {
	b = append(b, '"')

	for i := range len(v) {
		if v[i] == '"' || v[i] == '\\' {
			b = append(b, '\\')
		}

		b = append(b, v[i])
	}

	return append(b, '"')
}

// appendTimestamp appends t to b in the text format Postgres reads timestamps in.
func appendTimestamp(b []byte, t time.Time) []byte {
	// Dates before 0001 A.D. are sent with a " BC" suffix instead of the minus
	// sign Go prefers. "0000" in ISO is "1 BC", "-0001" is "2 BC" and so on.
	bc := t.Year() <= 0
	if bc {
		t = t.AddDate((-t.Year())*2+1, 0, 0)
	}

	b = t.AppendFormat(b, "2006-01-02 15:04:05.999999999Z07:00")

	// The layout drops the seconds of a zone offset
	if _, offset := t.Zone(); offset%60 != 0 {
		offset %= 60
		if offset < 0 {
			offset = -offset
		}

		b = append(b, ':')
		if offset < 10 {
			b = append(b, '0')
		}

		b = strconv.AppendInt(b, int64(offset), 10)
	}

	if bc {
		b = append(b, " BC"...)
	}

	return b
}
