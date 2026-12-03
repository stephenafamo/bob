package parser

import (
	"fmt"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"
	pgparse "github.com/wasilibs/go-pgquery"
)

func TestBoolExprWhereSpan(t *testing.T) {
	t.Parallel()

	for _, where := range []string{
		"(NOT $1 OR w.colour = $2) AND (NOT $3 OR w.shelf_code = $4)",
		"((w.colour = $1 OR w.colour = $2)) AND ((w.shelf_code = $3 OR w.shelf_code = $4))",
		"w.colour = $1 AND (w.shelf_code = $2 OR w.shelf_code = $3)",
		"(w.colour = $1 OR w.colour = $2) AND w.shelf_code = $3",
		"w.colour = $1 AND w.shelf_code = $2",
	} {
		t.Run(where, func(t *testing.T) {
			t.Parallel()
			input := "SELECT w.sku FROM widget w WHERE " + where + " ORDER BY w.sku"
			scan, err := pgparse.Scan(input)
			if err != nil {
				t.Fatal(err)
			}

			parsed, err := pgparse.Parse(input)
			if err != nil {
				t.Fatal(err)
			}

			w := walker{
				input:       input,
				tokens:      scan.GetTokens(),
				mods:        &strings.Builder{},
				names:       make(map[position]string),
				nullability: make(map[position]nullable),
				groups:      make(map[argPos]struct{}),
				multiple:    make(map[[2]int]struct{}),
				atom:        &atomic.Int64{},
				paramIdxMap: make(map[int64]int64),
			}
			stmt := parsed.Stmts[0].Stmt
			info := w.walk(stmt)
			w.modSelectStatement(stmt.Node.(*pg.Node_SelectStmt), info.children["SelectStmt"])

			formatted, err := w.formattedQuery()
			if err != nil {
				t.Fatal(err)
			}

			for _, m := range subExprRe.FindAllStringSubmatch(w.mods.String(), -1) {
				if m[1] != "AppendWhere" {
					continue
				}
				start, _ := strconv.Atoi(m[2])
				end, _ := strconv.Atoi(m[3])
				got := formatted[start:end]
				if got != where {
					t.Fatalf("WHERE modifier = %q, want %q", got, where)
				}
				if _, err := pgparse.Parse(fmt.Sprintf("SELECT w.sku FROM widget w WHERE %s", got)); err != nil {
					t.Fatal(err)
				}
				return
			}

			t.Fatal("missing WHERE modifier")
		})
	}
}
