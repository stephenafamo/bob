package um

import (
	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/bob/dialect/mysql/dialect"
)

func QBName(name string) bob.Mod[*dialect.UpdateQuery] {
	return dialect.QBName[*dialect.UpdateQuery](name)
}

func SetVar(statement string) bob.Mod[*dialect.UpdateQuery] {
	return dialect.SetVar[*dialect.UpdateQuery](statement)
}

func MaxExecutionTime(n int) bob.Mod[*dialect.UpdateQuery] {
	return dialect.MaxExecutionTime[*dialect.UpdateQuery](n)
}

func ResourceGroup(name string) bob.Mod[*dialect.UpdateQuery] {
	return dialect.ResourceGroup[*dialect.UpdateQuery](name)
}

func BKA(tables ...string) bob.Mod[*dialect.UpdateQuery] {
	return dialect.BKA[*dialect.UpdateQuery](tables...)
}

func NoBKA(tables ...string) bob.Mod[*dialect.UpdateQuery] {
	return dialect.NoBKA[*dialect.UpdateQuery](tables...)
}

func BNL(tables ...string) bob.Mod[*dialect.UpdateQuery] {
	return dialect.BNL[*dialect.UpdateQuery](tables...)
}

func NoBNL(tables ...string) bob.Mod[*dialect.UpdateQuery] {
	return dialect.NoBNL[*dialect.UpdateQuery](tables...)
}

func DerivedConditionPushdown(tables ...string) bob.Mod[*dialect.UpdateQuery] {
	return dialect.DerivedConditionPushdown[*dialect.UpdateQuery](tables...)
}

func NoDerivedConditionPushdown(tables ...string) bob.Mod[*dialect.UpdateQuery] {
	return dialect.NoDerivedConditionPushdown[*dialect.UpdateQuery](tables...)
}

func HashJoin(tables ...string) bob.Mod[*dialect.UpdateQuery] {
	return dialect.HashJoin[*dialect.UpdateQuery](tables...)
}

func NoHashJoin(tables ...string) bob.Mod[*dialect.UpdateQuery] {
	return dialect.NoHashJoin[*dialect.UpdateQuery](tables...)
}

func Merge(tables ...string) bob.Mod[*dialect.UpdateQuery] {
	return dialect.Merge[*dialect.UpdateQuery](tables...)
}

func NoMerge(tables ...string) bob.Mod[*dialect.UpdateQuery] {
	return dialect.NoMerge[*dialect.UpdateQuery](tables...)
}

func Index(table string, indexes ...string) bob.Mod[*dialect.UpdateQuery] {
	return dialect.Index[*dialect.UpdateQuery](table, indexes...)
}

func NoIndex(table string, indexes ...string) bob.Mod[*dialect.UpdateQuery] {
	return dialect.NoIndex[*dialect.UpdateQuery](table, indexes...)
}

func GroupIndex(table string, indexes ...string) bob.Mod[*dialect.UpdateQuery] {
	return dialect.GroupIndex[*dialect.UpdateQuery](table, indexes...)
}

func NoGroupIndex(table string, indexes ...string) bob.Mod[*dialect.UpdateQuery] {
	return dialect.NoGroupIndex[*dialect.UpdateQuery](table, indexes...)
}

func JoinIndex(table string, indexes ...string) bob.Mod[*dialect.UpdateQuery] {
	return dialect.JoinIndex[*dialect.UpdateQuery](table, indexes...)
}

func NoJoinIndex(table string, indexes ...string) bob.Mod[*dialect.UpdateQuery] {
	return dialect.NoJoinIndex[*dialect.UpdateQuery](table, indexes...)
}

func OrderIndex(table string, indexes ...string) bob.Mod[*dialect.UpdateQuery] {
	return dialect.OrderIndex[*dialect.UpdateQuery](table, indexes...)
}

func NoOrderIndex(table string, indexes ...string) bob.Mod[*dialect.UpdateQuery] {
	return dialect.NoOrderIndex[*dialect.UpdateQuery](table, indexes...)
}

func IndexMerge(table string, indexes ...string) bob.Mod[*dialect.UpdateQuery] {
	return dialect.IndexMerge[*dialect.UpdateQuery](table, indexes...)
}

func NoIndexMerge(table string, indexes ...string) bob.Mod[*dialect.UpdateQuery] {
	return dialect.NoIndexMerge[*dialect.UpdateQuery](table, indexes...)
}

func MRR(table string, indexes ...string) bob.Mod[*dialect.UpdateQuery] {
	return dialect.MRR[*dialect.UpdateQuery](table, indexes...)
}

func NoMRR(table string, indexes ...string) bob.Mod[*dialect.UpdateQuery] {
	return dialect.NoMRR[*dialect.UpdateQuery](table, indexes...)
}

func NoICP(table string, indexes ...string) bob.Mod[*dialect.UpdateQuery] {
	return dialect.NoICP[*dialect.UpdateQuery](table, indexes...)
}

func NoRangeOptimazation(table string, indexes ...string) bob.Mod[*dialect.UpdateQuery] {
	return dialect.NoRangeOptimazation[*dialect.UpdateQuery](table, indexes...)
}

func SkipScan(table string, indexes ...string) bob.Mod[*dialect.UpdateQuery] {
	return dialect.SkipScan[*dialect.UpdateQuery](table, indexes...)
}

func NoSkipScan(table string, indexes ...string) bob.Mod[*dialect.UpdateQuery] {
	return dialect.NoSkipScan[*dialect.UpdateQuery](table, indexes...)
}

func Semijoin(strategy ...string) bob.Mod[*dialect.UpdateQuery] {
	return dialect.Semijoin[*dialect.UpdateQuery](strategy...)
}

func NoSemijoin(strategy ...string) bob.Mod[*dialect.UpdateQuery] {
	return dialect.NoSemijoin[*dialect.UpdateQuery](strategy...)
}

func Subquery(strategy string) bob.Mod[*dialect.UpdateQuery] {
	return dialect.Subquery[*dialect.UpdateQuery](strategy)
}

func JoinFixedOrder(name string) bob.Mod[*dialect.UpdateQuery] {
	return dialect.JoinFixedOrder[*dialect.UpdateQuery](name)
}

func JoinOrder(tables ...string) bob.Mod[*dialect.UpdateQuery] {
	return dialect.JoinOrder[*dialect.UpdateQuery](tables...)
}

func JoinPrefix(tables ...string) bob.Mod[*dialect.UpdateQuery] {
	return dialect.JoinPrefix[*dialect.UpdateQuery](tables...)
}

func JoinSuffix(tables ...string) bob.Mod[*dialect.UpdateQuery] {
	return dialect.JoinSuffix[*dialect.UpdateQuery](tables...)
}
