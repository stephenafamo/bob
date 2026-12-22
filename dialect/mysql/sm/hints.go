package sm

import (
	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/bob/dialect/mysql/dialect"
)

func QBName(name string) bob.Mod[*dialect.SelectQuery] {
	return dialect.QBName[*dialect.SelectQuery](name)
}

func SetVar(statement string) bob.Mod[*dialect.SelectQuery] {
	return dialect.SetVar[*dialect.SelectQuery](statement)
}

func MaxExecutionTime(n int) bob.Mod[*dialect.SelectQuery] {
	return dialect.MaxExecutionTime[*dialect.SelectQuery](n)
}

func ResourceGroup(name string) bob.Mod[*dialect.SelectQuery] {
	return dialect.ResourceGroup[*dialect.SelectQuery](name)
}

func BKA(tables ...string) bob.Mod[*dialect.SelectQuery] {
	return dialect.BKA[*dialect.SelectQuery](tables...)
}

func NoBKA(tables ...string) bob.Mod[*dialect.SelectQuery] {
	return dialect.NoBKA[*dialect.SelectQuery](tables...)
}

func BNL(tables ...string) bob.Mod[*dialect.SelectQuery] {
	return dialect.BNL[*dialect.SelectQuery](tables...)
}

func NoBNL(tables ...string) bob.Mod[*dialect.SelectQuery] {
	return dialect.NoBNL[*dialect.SelectQuery](tables...)
}

func DerivedConditionPushdown(tables ...string) bob.Mod[*dialect.SelectQuery] {
	return dialect.DerivedConditionPushdown[*dialect.SelectQuery](tables...)
}

func NoDerivedConditionPushdown(tables ...string) bob.Mod[*dialect.SelectQuery] {
	return dialect.NoDerivedConditionPushdown[*dialect.SelectQuery](tables...)
}

func HashJoin(tables ...string) bob.Mod[*dialect.SelectQuery] {
	return dialect.HashJoin[*dialect.SelectQuery](tables...)
}

func NoHashJoin(tables ...string) bob.Mod[*dialect.SelectQuery] {
	return dialect.NoHashJoin[*dialect.SelectQuery](tables...)
}

func Merge(tables ...string) bob.Mod[*dialect.SelectQuery] {
	return dialect.Merge[*dialect.SelectQuery](tables...)
}

func NoMerge(tables ...string) bob.Mod[*dialect.SelectQuery] {
	return dialect.NoMerge[*dialect.SelectQuery](tables...)
}

func Index(table string, indexes ...string) bob.Mod[*dialect.SelectQuery] {
	return dialect.Index[*dialect.SelectQuery](table, indexes...)
}

func NoIndex(table string, indexes ...string) bob.Mod[*dialect.SelectQuery] {
	return dialect.NoIndex[*dialect.SelectQuery](table, indexes...)
}

func GroupIndex(table string, indexes ...string) bob.Mod[*dialect.SelectQuery] {
	return dialect.GroupIndex[*dialect.SelectQuery](table, indexes...)
}

func NoGroupIndex(table string, indexes ...string) bob.Mod[*dialect.SelectQuery] {
	return dialect.NoGroupIndex[*dialect.SelectQuery](table, indexes...)
}

func JoinIndex(table string, indexes ...string) bob.Mod[*dialect.SelectQuery] {
	return dialect.JoinIndex[*dialect.SelectQuery](table, indexes...)
}

func NoJoinIndex(table string, indexes ...string) bob.Mod[*dialect.SelectQuery] {
	return dialect.NoJoinIndex[*dialect.SelectQuery](table, indexes...)
}

func OrderIndex(table string, indexes ...string) bob.Mod[*dialect.SelectQuery] {
	return dialect.OrderIndex[*dialect.SelectQuery](table, indexes...)
}

func NoOrderIndex(table string, indexes ...string) bob.Mod[*dialect.SelectQuery] {
	return dialect.NoOrderIndex[*dialect.SelectQuery](table, indexes...)
}

func IndexMerge(table string, indexes ...string) bob.Mod[*dialect.SelectQuery] {
	return dialect.IndexMerge[*dialect.SelectQuery](table, indexes...)
}

func NoIndexMerge(table string, indexes ...string) bob.Mod[*dialect.SelectQuery] {
	return dialect.NoIndexMerge[*dialect.SelectQuery](table, indexes...)
}

func MRR(table string, indexes ...string) bob.Mod[*dialect.SelectQuery] {
	return dialect.MRR[*dialect.SelectQuery](table, indexes...)
}

func NoMRR(table string, indexes ...string) bob.Mod[*dialect.SelectQuery] {
	return dialect.NoMRR[*dialect.SelectQuery](table, indexes...)
}

func NoICP(table string, indexes ...string) bob.Mod[*dialect.SelectQuery] {
	return dialect.NoICP[*dialect.SelectQuery](table, indexes...)
}

func NoRangeOptimazation(table string, indexes ...string) bob.Mod[*dialect.SelectQuery] {
	return dialect.NoRangeOptimazation[*dialect.SelectQuery](table, indexes...)
}

func SkipScan(table string, indexes ...string) bob.Mod[*dialect.SelectQuery] {
	return dialect.SkipScan[*dialect.SelectQuery](table, indexes...)
}

func NoSkipScan(table string, indexes ...string) bob.Mod[*dialect.SelectQuery] {
	return dialect.NoSkipScan[*dialect.SelectQuery](table, indexes...)
}

func Semijoin(strategy ...string) bob.Mod[*dialect.SelectQuery] {
	return dialect.Semijoin[*dialect.SelectQuery](strategy...)
}

func NoSemijoin(strategy ...string) bob.Mod[*dialect.SelectQuery] {
	return dialect.NoSemijoin[*dialect.SelectQuery](strategy...)
}

func Subquery(strategy string) bob.Mod[*dialect.SelectQuery] {
	return dialect.Subquery[*dialect.SelectQuery](strategy)
}

func JoinFixedOrder(name string) bob.Mod[*dialect.SelectQuery] {
	return dialect.JoinFixedOrder[*dialect.SelectQuery](name)
}

func JoinOrder(tables ...string) bob.Mod[*dialect.SelectQuery] {
	return dialect.JoinOrder[*dialect.SelectQuery](tables...)
}

func JoinPrefix(tables ...string) bob.Mod[*dialect.SelectQuery] {
	return dialect.JoinPrefix[*dialect.SelectQuery](tables...)
}

func JoinSuffix(tables ...string) bob.Mod[*dialect.SelectQuery] {
	return dialect.JoinSuffix[*dialect.SelectQuery](tables...)
}
