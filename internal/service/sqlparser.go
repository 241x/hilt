package service

import "github.com/241x/hilt/pkg/sqlparser"

func SQLParserParse(sql string) []*sqlparser.Table {
	return sqlparser.Parse(sql)
}

func SQLParserYii2(sql string) string {
	tables := sqlparser.Parse(sql)
	return sqlparser.NewYii2Gen().Generate(tables)
}

func SQLParserGorm(sql string) string {
	tables := sqlparser.Parse(sql)
	return sqlparser.NewGormGen().Generate(tables)
}
