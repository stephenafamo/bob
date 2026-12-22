package im

import (
	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/bob/dialect/mysql/dialect"
)

func QBName(name string) bob.Mod[*dialect.InsertQuery] {
	return dialect.QBName[*dialect.InsertQuery](name)
}

func SetVar(statement string) bob.Mod[*dialect.InsertQuery] {
	return dialect.SetVar[*dialect.InsertQuery](statement)
}

func MaxExecutionTime(n int) bob.Mod[*dialect.InsertQuery] {
	return dialect.MaxExecutionTime[*dialect.InsertQuery](n)
}

func ResourceGroup(name string) bob.Mod[*dialect.InsertQuery] {
	return dialect.ResourceGroup[*dialect.InsertQuery](name)
}

func BKA(tables ...string) bob.Mod[*dialect.InsertQuery] {
	return dialect.BKA[*dialect.InsertQuery](tables...)
}

func NoBKA(tables ...string) bob.Mod[*dialect.InsertQuery] {
	return dialect.NoBKA[*dialect.InsertQuery](tables...)
}

func BNL(tables ...string) bob.Mod[*dialect.InsertQuery] {
	return dialect.BNL[*dialect.InsertQuery](tables...)
}

func NoBNL(tables ...string) bob.Mod[*dialect.InsertQuery] {
	return dialect.NoBNL[*dialect.InsertQuery](tables...)
}

func DerivedConditionPushdown(tables ...string) bob.Mod[*dialect.InsertQuery] {
	return dialect.DerivedConditionPushdown[*dialect.InsertQuery](tables...)
}

func NoDerivedConditionPushdown(tables ...string) bob.Mod[*dialect.InsertQuery] {
	return dialect.NoDerivedConditionPushdown[*dialect.InsertQuery](tables...)
}

func HashJoin(tables ...string) bob.Mod[*dialect.InsertQuery] {
	return dialect.HashJoin[*dialect.InsertQuery](tables...)
}

func NoHashJoin(tables ...string) bob.Mod[*dialect.InsertQuery] {
	return dialect.NoHashJoin[*dialect.InsertQuery](tables...)
}

func Merge(tables ...string) bob.Mod[*dialect.InsertQuery] {
	return dialect.Merge[*dialect.InsertQuery](tables...)
}

func NoMerge(tables ...string) bob.Mod[*dialect.InsertQuery] {
	return dialect.NoMerge[*dialect.InsertQuery](tables...)
}

func Index(table string, indexes ...string) bob.Mod[*dialect.InsertQuery] {
	return dialect.Index[*dialect.InsertQuery](table, indexes...)
}

func NoIndex(table string, indexes ...string) bob.Mod[*dialect.InsertQuery] {
	return dialect.NoIndex[*dialect.InsertQuery](table, indexes...)
}

func GroupIndex(table string, indexes ...string) bob.Mod[*dialect.InsertQuery] {
	return dialect.GroupIndex[*dialect.InsertQuery](table, indexes...)
}

func NoGroupIndex(table string, indexes ...string) bob.Mod[*dialect.InsertQuery] {
	return dialect.NoGroupIndex[*dialect.InsertQuery](table, indexes...)
}

func JoinIndex(table string, indexes ...string) bob.Mod[*dialect.InsertQuery] {
	return dialect.JoinIndex[*dialect.InsertQuery](table, indexes...)
}

func NoJoinIndex(table string, indexes ...string) bob.Mod[*dialect.InsertQuery] {
	return dialect.NoJoinIndex[*dialect.InsertQuery](table, indexes...)
}

func OrderIndex(table string, indexes ...string) bob.Mod[*dialect.InsertQuery] {
	return dialect.OrderIndex[*dialect.InsertQuery](table, indexes...)
}

func NoOrderIndex(table string, indexes ...string) bob.Mod[*dialect.InsertQuery] {
	return dialect.NoOrderIndex[*dialect.InsertQuery](table, indexes...)
}

func IndexMerge(table string, indexes ...string) bob.Mod[*dialect.InsertQuery] {
	return dialect.IndexMerge[*dialect.InsertQuery](table, indexes...)
}

func NoIndexMerge(table string, indexes ...string) bob.Mod[*dialect.InsertQuery] {
	return dialect.NoIndexMerge[*dialect.InsertQuery](table, indexes...)
}

func MRR(table string, indexes ...string) bob.Mod[*dialect.InsertQuery] {
	return dialect.MRR[*dialect.InsertQuery](table, indexes...)
}

func NoMRR(table string, indexes ...string) bob.Mod[*dialect.InsertQuery] {
	return dialect.NoMRR[*dialect.InsertQuery](table, indexes...)
}

func NoICP(table string, indexes ...string) bob.Mod[*dialect.InsertQuery] {
	return dialect.NoICP[*dialect.InsertQuery](table, indexes...)
}

func NoRangeOptimazation(table string, indexes ...string) bob.Mod[*dialect.InsertQuery] {
	return dialect.NoRangeOptimazation[*dialect.InsertQuery](table, indexes...)
}

func SkipScan(table string, indexes ...string) bob.Mod[*dialect.InsertQuery] {
	return dialect.SkipScan[*dialect.InsertQuery](table, indexes...)
}

func NoSkipScan(table string, indexes ...string) bob.Mod[*dialect.InsertQuery] {
	return dialect.NoSkipScan[*dialect.InsertQuery](table, indexes...)
}

func Semijoin(strategy ...string) bob.Mod[*dialect.InsertQuery] {
	return dialect.Semijoin[*dialect.InsertQuery](strategy...)
}

func NoSemijoin(strategy ...string) bob.Mod[*dialect.InsertQuery] {
	return dialect.NoSemijoin[*dialect.InsertQuery](strategy...)
}

func Subquery(strategy string) bob.Mod[*dialect.InsertQuery] {
	return dialect.Subquery[*dialect.InsertQuery](strategy)
}

func JoinFixedOrder(name string) bob.Mod[*dialect.InsertQuery] {
	return dialect.JoinFixedOrder[*dialect.InsertQuery](name)
}

func JoinOrder(tables ...string) bob.Mod[*dialect.InsertQuery] {
	return dialect.JoinOrder[*dialect.InsertQuery](tables...)
}

func JoinPrefix(tables ...string) bob.Mod[*dialect.InsertQuery] {
	return dialect.JoinPrefix[*dialect.InsertQuery](tables...)
}

func JoinSuffix(tables ...string) bob.Mod[*dialect.InsertQuery] {
	return dialect.JoinSuffix[*dialect.InsertQuery](tables...)
}
