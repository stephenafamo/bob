package pgtypes

import (
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"math"
	"testing"
	"time"

	"github.com/aarondl/opt/null"
	"github.com/lib/pq"
)

type namedString string

// semicolons is an element type with its own delimiter, like box.
type semicolons string

func (semicolons) ArrayDelimiter() string { return ";" }

// Array.Value used to call lib/pq. Each case holds the literal expected from
// Array.Value and the lib/pq value it called before, which must give the same.
func TestArrayValueMatchesLibPQ(t *testing.T) {
	one := 1
	utc := time.Date(2024, 2, 29, 23, 59, 59, 123456789, time.UTC)
	offset := time.Date(2024, 2, 29, 23, 59, 59, 0, time.FixedZone("", -(5*3600+30*60+7)))
	bc := time.Date(-43, 3, 15, 12, 0, 0, 0, time.UTC)

	cases := []struct {
		name string
		val  driver.Valuer
		pq   driver.Valuer
		want driver.Value
	}{
		{"nil", Array[string](nil), pq.GenericArray{A: []string(nil)}, nil},
		{"empty", Array[string]{}, pq.GenericArray{A: []string{}}, "{}"},
		{"int", Array[int]{-1, 0, 42}, pq.GenericArray{A: []int{-1, 0, 42}}, "{-1,0,42}"},
		{
			"float64",
			Array[float64]{1.5, -0.25, 1e21, math.Inf(1), math.NaN()},
			pq.GenericArray{A: []float64{1.5, -0.25, 1e21, math.Inf(1), math.NaN()}},
			"{1.5,-0.25,1000000000000000000000,+Inf,NaN}",
		},
		{"bool", Array[bool]{true, false}, pq.GenericArray{A: []bool{true, false}}, "{true,false}"},
		{
			"string",
			Array[string]{`a"b`, `c\d`, "e,f", "{g}", "NULL", "", " h ", "ż\n"},
			pq.GenericArray{A: []string{`a"b`, `c\d`, "e,f", "{g}", "NULL", "", " h ", "ż\n"}},
			`{"a\"b","c\\d","e,f","{g}","NULL",""," h ","ż` + "\n" + `"}`,
		},
		{
			"named string",
			Array[namedString]{"a", "b"},
			pq.GenericArray{A: []namedString{"a", "b"}},
			`{"a","b"}`,
		},
		{
			"bytea",
			Array[[]byte]{{0xde, 0xad}, {}, nil},
			pq.ByteaArray{{0xde, 0xad}, {}, nil},
			`{"\\xdead","\\x","\\x"}`,
		},
		{
			// only []byte itself is bytea
			"named byte slice is a nested array",
			Array[json.RawMessage]{json.RawMessage(`{}`)},
			pq.GenericArray{A: []json.RawMessage{json.RawMessage(`{}`)}},
			"{{123,125}}",
		},
		{
			"time",
			Array[time.Time]{utc, offset, bc},
			pq.GenericArray{A: []time.Time{utc, offset, bc}},
			"{2024-02-29 23:59:59.123456789Z,2024-02-29 23:59:59-05:30:07,0044-03-15 12:00:00Z BC}",
		},
		{
			"valuer",
			Array[sql.NullString]{{String: "a", Valid: true}, {}},
			pq.GenericArray{A: []sql.NullString{{String: "a", Valid: true}, {}}},
			`{"a",NULL}`,
		},
		{
			"null val",
			Array[null.Val[int32]]{null.From[int32](1), null.FromPtr[int32](nil)},
			pq.GenericArray{A: []null.Val[int32]{null.From[int32](1), null.FromPtr[int32](nil)}},
			"{1,NULL}",
		},
		{"pointer", Array[*int]{&one, nil}, pq.GenericArray{A: []*int{&one, nil}}, "{1,NULL}"},
		{
			"nested slice",
			Array[[]string]{{"a", "b"}, {"c", "d"}},
			pq.GenericArray{A: [][]string{{"a", "b"}, {"c", "d"}}},
			`{{"a","b"},{"c","d"}}`,
		},
		{
			"nested array",
			Array[[2]int]{{1, 2}, {3, 4}},
			pq.GenericArray{A: [][2]int{{1, 2}, {3, 4}}},
			"{{1,2},{3,4}}",
		},
		{
			"delimiter",
			Array[semicolons]{"a", "b"},
			pq.GenericArray{A: []semicolons{"a", "b"}},
			`{"a";"b"}`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.val.Value()
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("got %#v, want %#v", got, tc.want)
			}

			before, err := tc.pq.Value()
			if err != nil {
				t.Fatal(err)
			}
			if before != tc.want {
				t.Fatalf("lib/pq gives %#v, want %#v", before, tc.want)
			}
		})
	}
}

// An element the driver cannot take fails with the error lib/pq returned.
func TestArrayValueErrorMatchesLibPQ(t *testing.T) {
	cases := []struct {
		name string
		val  driver.Valuer
		pq   driver.Valuer
	}{
		{"struct", Array[struct{}]{{}}, pq.GenericArray{A: []struct{}{{}}}},
		{"uint64 high bit", Array[uint64]{1 << 63}, pq.GenericArray{A: []uint64{1 << 63}}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := tc.val.Value()
			_, before := tc.pq.Value()

			if err == nil || before == nil {
				t.Fatalf("got %v, lib/pq gives %v, want an error from both", err, before)
			}
			if err.Error() != before.Error() {
				t.Fatalf("got %q, lib/pq gives %q", err, before)
			}
		})
	}
}
