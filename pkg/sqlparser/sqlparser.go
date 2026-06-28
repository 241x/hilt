package sqlparser

import (
	"regexp"
	"strings"
)

// Table 表结构
type Table struct {
	Name    string
	Comment string
	Engine  string
	Charset string
	PK      string
	Fields  []Field
	Indexes []Index
}

// Field 字段结构
type Field struct {
	Name          string
	Type          string
	Length        []string
	Unsigned      bool
	NotNull       bool
	HasDefault    bool
	Default       []string
	Comment       string
	AutoIncrement bool
}

// Index 索引结构
type Index struct {
	Name    string
	Fields  []string
	Comment string
	Unique  bool
	Primary bool
}

var (
	reTableName   = regexp.MustCompile(`(?i)([\w]+) \($`)
	reEngine      = regexp.MustCompile(`(?i) engine = ([\w]+)`)
	reComment     = regexp.MustCompile(`(?i) comment[= ]{1,}'(.*?)'`)
	reCharset     = regexp.MustCompile(`(?i) default charset = ([\w+]+)`)
	reKey         = regexp.MustCompile(`(?i)^key ([\w]+) (\([\w ,]+\))`)
	reUniqueKey   = regexp.MustCompile(`(?i)^unique key ([\w]+) (\([\w ,]+\))`)
	rePrimaryKey  = regexp.MustCompile(`(?i)^primary key \(([\w ]+)\)`)
	reFieldName   = regexp.MustCompile(`^([\w]+) `)
	reFieldLength = regexp.MustCompile(` \((.*?)\) `)
	reDefaultKW   = regexp.MustCompile(`(?i) default ([\w]+)`)
	reDefaultStr  = regexp.MustCompile(`(?i) default '(.*?)'`)
	reSpaces      = regexp.MustCompile(`\s+`)
)

// Parse 解析 SQL 创建表语句并返回表结构
func Parse(sql string) []*Table {
	parts := strings.Split(sql, ";")
	tables := make([]*Table, 0)

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		lower := strings.ToLower(part)
		if !strings.HasPrefix(lower, "create table") {
			continue
		}

		lines := strings.Split(part, "\n")
		table := &Table{}

		for _, line := range lines {
			line = trimLine(line)
			if line == "" {
				continue
			}

			lowerLine := strings.ToLower(line)

			switch {
			case strings.HasPrefix(lowerLine, "create table "):
				table.Name = matchTableName(line)

			case strings.HasPrefix(lowerLine, ")"):
				table.Engine = matchEngine(line)
				table.Comment = matchComment(line)
				table.Charset = matchCharset(line)

			case strings.HasPrefix(lowerLine, "primary key"):
				idx := matchPrimaryKey(line)
				if idx != nil {
					table.PK = idx.Name
					table.Indexes = append(table.Indexes, *idx)
				}

			case strings.HasPrefix(lowerLine, "unique key "):
				idx := matchUniqueKey(line)
				if idx != nil {
					table.Indexes = append(table.Indexes, *idx)
				}

			case strings.HasPrefix(lowerLine, "key "):
				idx := matchKey(line)
				if idx != nil {
					table.Indexes = append(table.Indexes, *idx)
				}

			default:
				table.Fields = append(table.Fields, matchField(line))
			}
		}

		tables = append(tables, table)
	}

	return tables
}

// trimLine 去除行首行尾的空格、逗号、反引号，并将等号周围添加空格
func trimLine(line string) string {
	line = strings.TrimSpace(line)
	line = strings.TrimRight(line, ",")
	line = strings.ReplaceAll(line, "`", "")
	line = strings.ReplaceAll(line, "\"", "'")

	line = strings.ReplaceAll(line, "(", " ( ")
	line = strings.ReplaceAll(line, ")", " ) ")
	line = strings.ReplaceAll(line, "=", " = ")

	line = reSpaces.ReplaceAllString(line, " ")
	return strings.TrimSpace(line)
}

// matchTableName 匹配表名
func matchTableName(s string) string {
	m := reTableName.FindStringSubmatch(s)
	if m != nil {
		return m[1]
	}
	return ""
}

// matchEngine 匹配表引擎
func matchEngine(s string) string {
	m := reEngine.FindStringSubmatch(s)
	if m != nil {
		return strings.ToLower(m[1])
	}
	return ""
}

// matchComment 匹配表注释
func matchComment(s string) string {
	m := reComment.FindStringSubmatch(s)
	if m != nil {
		return m[1]
	}
	return ""
}

// matchCharset 匹配表字符集
func matchCharset(s string) string {
	m := reCharset.FindStringSubmatch(s)
	if m != nil {
		return strings.ToLower(m[1])
	}
	return ""
}

// matchKey 匹配普通索引
func matchKey(s string) *Index {
	m := reKey.FindStringSubmatch(s)
	if m == nil {
		return nil
	}
	name := m[1]
	fields := cleanFieldList(m[2])
	return &Index{
		Name:    name,
		Fields:  fields,
		Comment: matchComment(s),
	}
}

// matchUniqueKey 匹配唯一索引
func matchUniqueKey(s string) *Index {
	m := reUniqueKey.FindStringSubmatch(s)
	if m == nil {
		return nil
	}
	name := m[1]
	fields := cleanFieldList(m[2])
	return &Index{
		Name:    name,
		Fields:  fields,
		Comment: matchComment(s),
		Unique:  true,
	}
}

// matchPrimaryKey 匹配主键
func matchPrimaryKey(s string) *Index {
	m := rePrimaryKey.FindStringSubmatch(s)
	if m == nil {
		return nil
	}
	name := strings.TrimSpace(m[1])
	return &Index{
		Name:    name,
		Comment: matchComment(s),
		Primary: true,
	}
}

// cleanFieldList 清理字段列表
func cleanFieldList(s string) []string {
	s = strings.ReplaceAll(s, "(", "")
	s = strings.ReplaceAll(s, ")", "")
	s = strings.ReplaceAll(s, " ", "")
	return strings.Split(s, ",")
}

// matchField 匹配字段
func matchField(s string) Field {
	f := Field{
		Name:    matchFieldName(s),
		Type:    matchFieldType(s),
		Length:  matchFieldLength(s),
		Comment: matchComment(s),
	}

	f.Unsigned = matchKeyword(s, "unsigned")
	f.NotNull = matchKeyword(s, "not null")
	f.AutoIncrement = matchKeyword(s, "auto_increment")

	if def, ok := matchDefault(s); ok {
		f.HasDefault = true
		f.Default = def
	}

	return f
}

// matchFieldName 匹配字段名
func matchFieldName(s string) string {
	m := reFieldName.FindStringSubmatch(s)
	if m != nil {
		return m[1]
	}
	return ""
}

// matchFieldType 匹配字段类型
func matchFieldType(s string) string {
	s = " " + s + " "
	for _, typ := range typeOrder {
		re := regexp.MustCompile(` ` + typ + ` `)
		if re.MatchString(strings.ToLower(s)) {
			return typ
		}
	}
	return ""
}

var typeOrder = []string{
	"char", "varchar", "text", "tinytext", "bigtext",
	"int", "tinyint", "bigint", "decimal", "float", "double",
	"datetime", "timestamp", "year", "date", "time", "enum",
}

// matchFieldLength 匹配字段长度
func matchFieldLength(s string) []string {
	m := reFieldLength.FindStringSubmatch(" " + s + " ")
	if m == nil {
		return nil
	}
	cleaned := strings.ReplaceAll(m[1], " ", "")
	cleaned = strings.ReplaceAll(cleaned, "'", "")
	parts := strings.Split(cleaned, ",")
	if len(parts) == 0 {
		return nil
	}
	return parts
}

// matchKeyword 匹配关键字
func matchKeyword(s, keyword string) bool {
	re := regexp.MustCompile(`(?i) ` + regexp.QuoteMeta(keyword))
	return re.MatchString(s)
}

// matchDefault 匹配字段默认值
func matchDefault(s string) ([]string, bool) {
	m := reDefaultKW.FindStringSubmatch(s)
	if m != nil {
		return []string{"1", strings.ToUpper(m[1])}, true
	}

	m = reDefaultStr.FindStringSubmatch(s)
	if m != nil {
		return []string{"2", m[1]}, true
	}

	return nil, false
}
