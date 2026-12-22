package dm

import (
	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/bob/dialect/mysql/dialect"
)

func QBName(name string) bob.Mod[*dialect.DeleteQuery] {
	return dialect.QBName[*dialect.DeleteQuery](name)
}

func SetVar(statement string) bob.Mod[*dialect.DeleteQuery] {
	return dialect.SetVar[*dialect.DeleteQuery](statement)
}

func MaxExecutionTime(n int) bob.Mod[*dialect.DeleteQuery] {
	return dialect.MaxExecutionTime[*dialect.DeleteQuery](n)
}

func ResourceGroup(name string) bob.Mod[*dialect.DeleteQuery] {
	return dialect.ResourceGroup[*dialect.DeleteQuery](name)
}

func BKA(tables ...string) bob.Mod[*dialect.DeleteQuery] {
	return dialect.BKA[*dialect.DeleteQuery](tables...)
}

func NoBKA(tables ...string) bob.Mod[*dialect.DeleteQuery] {
	return dialect.NoBKA[*dialect.DeleteQuery](tables...)
}

func BNL(tables ...string) bob.Mod[*dialect.DeleteQuery] {
	return dialect.BNL[*dialect.DeleteQuery](tables...)
}

func NoBNL(tables ...string) bob.Mod[*dialect.DeleteQuery] {
	return dialect.NoBNL[*dialect.DeleteQuery](tables...)
}

func DerivedConditionPushdown(tables ...string) bob.Mod[*dialect.DeleteQuery] {
	return dialect.DerivedConditionPushdown[*dialect.DeleteQuery](tables...)
}

func NoDerivedConditionPushdown(tables ...string) bob.Mod[*dialect.DeleteQuery] {
	return dialect.NoDerivedConditionPushdown[*dialect.DeleteQuery](tables...)
}

func HashJoin(tables ...string) bob.Mod[*dialect.DeleteQuery] {
	return dialect.HashJoin[*dialect.DeleteQuery](tables...)
}

func NoHashJoin(tables ...string) bob.Mod[*dialect.DeleteQuery] {
	return dialect.NoHashJoin[*dialect.DeleteQuery](tables...)
}

func Merge(tables ...string) bob.Mod[*dialect.DeleteQuery] {
	return dialect.Merge[*dialect.DeleteQuery](tables...)
}

func NoMerge(tables ...string) bob.Mod[*dialect.DeleteQuery] {
	return dialect.NoMerge[*dialect.DeleteQuery](tables...)
}

func Index(table string, indexes ...string) bob.Mod[*dialect.DeleteQuery] {
	return dialect.Index[*dialect.DeleteQuery](table, indexes...)
}

func NoIndex(table string, indexes ...string) bob.Mod[*dialect.DeleteQuery] {
	return dialect.NoIndex[*dialect.DeleteQuery](table, indexes...)
}

func GroupIndex(table string, indexes ...string) bob.Mod[*dialect.DeleteQuery] {
	return dialect.GroupIndex[*dialect.DeleteQuery](table, indexes...)
}

func NoGroupIndex(table string, indexes ...string) bob.Mod[*dialect.DeleteQuery] {
	return dialect.NoGroupIndex[*dialect.DeleteQuery](table, indexes...)
}

func JoinIndex(table string, indexes ...string) bob.Mod[*dialect.DeleteQuery] {
	return dialect.JoinIndex[*dialect.DeleteQuery](table, indexes...)
}

func NoJoinIndex(table string, indexes ...string) bob.Mod[*dialect.DeleteQuery] {
	return dialect.NoJoinIndex[*dialect.DeleteQuery](table, indexes...)
}

func OrderIndex(table string, indexes ...string) bob.Mod[*dialect.DeleteQuery] {
	return dialect.OrderIndex[*dialect.DeleteQuery](table, indexes...)
}

func NoOrderIndex(table string, indexes ...string) bob.Mod[*dialect.DeleteQuery] {
	return dialect.NoOrderIndex[*dialect.DeleteQuery](table, indexes...)
}

func IndexMerge(table string, indexes ...string) bob.Mod[*dialect.DeleteQuery] {
	return dialect.IndexMerge[*dialect.DeleteQuery](table, indexes...)
}

func NoIndexMerge(table string, indexes ...string) bob.Mod[*dialect.DeleteQuery] {
	return dialect.NoIndexMerge[*dialect.DeleteQuery](table, indexes...)
}

func MRR(table string, indexes ...string) bob.Mod[*dialect.DeleteQuery] {
	return dialect.MRR[*dialect.DeleteQuery](table, indexes...)
}

func NoMRR(table string, indexes ...string) bob.Mod[*dialect.DeleteQuery] {
	return dialect.NoMRR[*dialect.DeleteQuery](table, indexes...)
}

func NoICP(table string, indexes ...string) bob.Mod[*dialect.DeleteQuery] {
	return dialect.NoICP[*dialect.DeleteQuery](table, indexes...)
}

func NoRangeOptimazation(table string, indexes ...string) bob.Mod[*dialect.DeleteQuery] {
	return dialect.NoRangeOptimazation[*dialect.DeleteQuery](table, indexes...)
}

func SkipScan(table string, indexes ...string) bob.Mod[*dialect.DeleteQuery] {
	return dialect.SkipScan[*dialect.DeleteQuery](table, indexes...)
}

func NoSkipScan(table string, indexes ...string) bob.Mod[*dialect.DeleteQuery] {
	return dialect.NoSkipScan[*dialect.DeleteQuery](table, indexes...)
}

func Semijoin(strategy ...string) bob.Mod[*dialect.DeleteQuery] {
	return dialect.Semijoin[*dialect.DeleteQuery](strategy...)
}

func NoSemijoin(strategy ...string) bob.Mod[*dialect.DeleteQuery] {
	return dialect.NoSemijoin[*dialect.DeleteQuery](strategy...)
}

func Subquery(strategy string) bob.Mod[*dialect.DeleteQuery] {
	return dialect.Subquery[*dialect.DeleteQuery](strategy)
}

func JoinFixedOrder(name string) bob.Mod[*dialect.DeleteQuery] {
	return dialect.JoinFixedOrder[*dialect.DeleteQuery](name)
}

func JoinOrder(tables ...string) bob.Mod[*dialect.DeleteQuery] {
	return dialect.JoinOrder[*dialect.DeleteQuery](tables...)
}

func JoinPrefix(tables ...string) bob.Mod[*dialect.DeleteQuery] {
	return dialect.JoinPrefix[*dialect.DeleteQuery](tables...)
}

func JoinSuffix(tables ...string) bob.Mod[*dialect.DeleteQuery] {
	return dialect.JoinSuffix[*dialect.DeleteQuery](tables...)
}
