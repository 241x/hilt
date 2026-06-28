package service

import "github.com/241x/hilt/pkg/sqlparser"

func SQLParserParse(sql string) []*sqlparser.Table {
	return sqlparser.Parse(sql)
}

func SQLParserYii2(tables []*sqlparser.Table) string {
	return sqlparser.NewYii2Gen().Generate(tables)
}

func SQLParserGorm(tables []*sqlparser.Table) string {
	return sqlparser.NewGormGen().Generate(tables)
}
