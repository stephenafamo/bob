package parser

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	pg "github.com/pganalyze/pg_query_go/v6"
)

func (w walker) getEnd(start int32) int32 {
	if len(w.tokens) == 0 || start == -1 {
		return -1
	}

	index := sort.Search(len(w.tokens)-1, func(i int) bool {
		return w.tokens[i].Start >= start
	})
	if index < len(w.tokens) {
		return w.tokens[index].End
	}

	return -1
}

func (w walker) findIdentOrUnreserved(pos int32) nodeInfo {
	return w.findTokenAfterFunc(pos, func(_ int, t *pg.ScanToken) bool {
		return t.Token == pg.Token_IDENT || t.KeywordKind == pg.KeywordKind_UNRESERVED_KEYWORD
	})
}

//nolint:unused
func (w walker) findTokenBefore(position int32, tokens ...pg.Token) nodeInfo {
	return w.findTokenBeforeFunc(position, func(t *pg.ScanToken) bool {
		return slices.Contains(tokens, t.Token)
	})
}

//nolint:unused
func (w walker) findTokenBeforeFunc(position int32, f func(*pg.ScanToken) bool) nodeInfo {
	if len(w.tokens) == 0 || position == -1 {
		return newNodeInfo()
	}

	index := sort.Search(len(w.tokens)-1, func(i int) bool {
		return w.tokens[i].Start >= position
	})

	// Index will be the token AT THE position, so we need to go back one
	if index < 1 {
		return newNodeInfo()
	}

	index--

	for i := index; i >= 0; i-- {
		if f(w.tokens[i]) {
			return nodeInfo{
				start: w.tokens[i].Start,
				end:   w.tokens[i].End,
			}
		}
	}

	return newNodeInfo()
}

func (w walker) findTokenAfter(position int32, tokens ...pg.Token) nodeInfo {
	return w.findTokenAfterFunc(position, func(_ int, t *pg.ScanToken) bool {
		return slices.Contains(tokens, t.Token)
	})
}

func (w walker) findTokenAfterFunc(position int32, f func(int, *pg.ScanToken) bool) nodeInfo {
	if len(w.tokens) == 0 || position == -1 {
		return newNodeInfo()
	}

	index := sort.Search(len(w.tokens)-1, func(i int) bool {
		return w.tokens[i].End > position
	})

	for i := index; i < len(w.tokens); i++ {
		if f(i, w.tokens[i]) {
			return nodeInfo{
				start: w.tokens[i].Start,
				end:   w.tokens[i].End,
			}
		}
	}

	return newNodeInfo()
}

func (w walker) getStartOfTokenBefore(start int32, tokens ...pg.Token) int32 {
	if len(w.tokens) == 0 {
		return start
	}

	index := sort.Search(len(w.tokens)-1, func(i int) bool {
		return w.tokens[i].Start >= start
	})

	for i := index; i >= 0; i-- {
		if slices.Contains(tokens, w.tokens[i].Token) {
			return w.tokens[i].Start
		}
	}

	return start
}

func (w walker) getEndOfTokenAfter(end int32, tokens ...pg.Token) int32 {
	if len(w.tokens) == 0 {
		return end
	}

	index := sort.Search(len(w.tokens)-1, func(i int) bool {
		return w.tokens[i].End >= end
	})

	for i := index; i < len(w.tokens); i++ {
		if slices.Contains(tokens, w.tokens[i].Token) {
			return w.tokens[i].End
		}
	}

	return end
}

func (w walker) balanceParenthesis(info nodeInfo) nodeInfo {
	if !info.isValid() {
		return info
	}

	startIndex := sort.Search(len(w.tokens), func(i int) bool {
		return w.tokens[i].Start >= info.start
	})
	endIndex := startIndex
	balance, lowest := 0, 0
	for endIndex < len(w.tokens) && w.tokens[endIndex].End <= info.end {
		switch w.tokens[endIndex].Token {
		case openParToken:
			balance++
		case closeParToken:
			balance--
			lowest = min(lowest, balance)
		}
		endIndex++
	}

	// The first operand's missing '(' and the last operand's missing ')'
	// can cancel out in the net balance. The lowest prefix reveals how
	// many openings the span needs before counting its missing closings.
	missingOpen, missingClose := -lowest, balance-lowest
	start, end := info.start, info.end
	for i := startIndex - 1; i >= 0 && missingOpen > 0; i-- {
		switch w.tokens[i].Token {
		case openParToken:
			missingOpen--
			start = w.tokens[i].Start
		case closeParToken:
			missingOpen++
		}
	}
	for i := endIndex; i < len(w.tokens) && missingClose > 0; i++ {
		switch w.tokens[i].Token {
		case openParToken:
			missingClose++
		case closeParToken:
			missingClose--
			end = w.tokens[i].End
		}
	}
	if missingOpen == 0 && missingClose == 0 {
		info.start, info.end = start, end
	}

	return info
}

func (w walker) getLineCommentBefore(pos int32) string {
	if pos < 1 {
		return ""
	}

	index := sort.Search(len(w.tokens)-1, func(i int) bool {
		return w.tokens[i].Start >= pos
	})

	if index == 0 {
		return ""
	}

	prevToken := w.tokens[index-1]
	if prevToken.GetToken() != pg.Token_SQL_COMMENT {
		return ""
	}

	comment := w.input[prevToken.GetStart()+2 : prevToken.GetEnd()]
	return strings.TrimSpace(comment)
}

func (w walker) getConfigComment(pos int32) string {
	if pos < 1 {
		return ""
	}

	index := sort.Search(len(w.tokens)-1, func(i int) bool {
		return w.tokens[i].End > pos
	})

	if index >= len(w.tokens) {
		return ""
	}

	nextToken := w.tokens[index]
	if nextToken.GetToken() != pg.Token_C_COMMENT {
		return ""
	}

	comment := w.input[nextToken.GetStart()+2 : nextToken.GetEnd()-2]
	return strings.TrimSpace(comment)
}

func (w walker) getQueryComment(pos int32) (string, error) {
	if comment := w.getLineCommentBefore(pos); comment != "" {
		return comment, nil
	}

	return "", fmt.Errorf("no comment before query")
}

func (w walker) getPrefixAnnotation(pos int32) (string, bool) {
	return strings.CutPrefix(w.getLineCommentBefore(pos), "prefix:")
}
