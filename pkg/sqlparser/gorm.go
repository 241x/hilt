package sqlparser

import (
	"fmt"
	"strings"

	"github.com/241x/hilt/pkg/codebuf"
)

// GormGen GORM 代码生成器
type GormGen struct {
	buf *codebuf.Builder
}

// NewGormGen 创建一个 GORM 代码生成器
func NewGormGen() *GormGen {
	return &GormGen{buf: codebuf.New()}
}

// Generate 生成 GORM 代码
func (g *GormGen) Generate(tables []*Table) string {
	for _, table := range tables {
		g.addTable(table)
	}
	return g.buf.String()
}

// addTable 添加表结构
func (g *GormGen) addTable(t *Table) {
	structName := underToCamel(t.Name)

	g.buf.AddLine("")
	g.buf.Add(0, "// 定义模型")
	g.buf.Add(0, fmt.Sprintf("type %s struct {", structName))

	codeList := make([]string, 0)
	for _, f := range t.Fields {
		codeList = append(codeList, g.buildField(f, t.PK == f.Name, t.Indexes))
	}
	codeList = formatSpace(codeList)

	for _, code := range codeList {
		g.buf.Add(1, code)
	}

	g.buf.Add(0, "}")
	g.buf.AddLine("")

	g.buf.Add(0, "// TableName 指定数据表名称")
	g.buf.Add(0, fmt.Sprintf("func (m *%s) TableName() string {", structName))
	g.buf.Add(1, fmt.Sprintf("return TableNamePrefix + \"%s\"", t.Name))
	g.buf.Add(0, "}")
	g.buf.AddLine("")

	tableOptions := make([]string, 0)
	if t.Comment != "" {
		tableOptions = append(tableOptions, fmt.Sprintf("COMMENT='%s'", t.Comment))
	}
	if t.Engine != "" {
		tableOptions = append(tableOptions, fmt.Sprintf("ENGINE=%s", t.Engine))
	}

	var optionsCode string
	if len(tableOptions) > 0 {
		optionsCode = fmt.Sprintf("Db.Set(\"gorm:table_options\", \"%s\").AutoMigrate(&%s{})",
			strings.Join(tableOptions, " "), structName)
	} else {
		optionsCode = fmt.Sprintf("Db.AutoMigrate(&%s{})", structName)
	}

	g.buf.Add(0, "// 自动迁移表结构")
	g.buf.Add(0, optionsCode)
	g.buf.AddLine("")

	for _, idx := range t.Indexes {
		if len(idx.Fields) > 1 {
			g.buf.Add(0, fmt.Sprintf("// !!! 请注意检查[%s]索引的字段顺序", idx.Name))
		}
	}

	g.buf.Add(0, "//----------------------------------")
}

// buildField 构建字段
func (g *GormGen) buildField(f Field, isPK bool, indexList []Index) string {
	if isPK {
		pk := underToCamel(f.Name)
		if pk == "Id" {
			pk = "ID"
		}
		return fmt.Sprintf("%s uint32 `json:\"%s\" gorm:\"primaryKey\"`", pk, f.Name)
	}

	tags := make([]string, 0)

	if t := g.fieldTypeTag(f); t != "" {
		tags = append(tags, t)
	}
	if t := g.fieldSizeTag(f); t != "" {
		tags = append(tags, t)
	}
	if t := g.fieldNotNullTag(f); t != "" {
		tags = append(tags, t)
	}
	if t := g.fieldDefaultTag(f); t != "" {
		tags = append(tags, t)
	}
	if t := g.fieldCommentTag(f); t != "" {
		tags = append(tags, t)
	}
	if t := g.fieldSpecialTag(f); t != "" {
		tags = append(tags, t)
	}
	if t := g.fieldIndexTag(f, indexList); t != "" {
		tags = append(tags, t)
	}

	return fmt.Sprintf("%s %s `json:\"%s\" gorm:\"%s\"`",
		underToCamel(f.Name),
		g.fieldDataType(f),
		f.Name,
		strings.Join(tags, ";"),
	)
}

// fieldTypeTag 字段类型标签
func (g *GormGen) fieldTypeTag(f Field) string {
	switch f.Type {
	case "tinyint", "decimal", "date", "time", "datetime", "timestamp", "bigint", "char", "text":
		return "type:" + f.Type
	}
	return ""
}

// fieldSizeTag 字段大小标签
func (g *GormGen) fieldSizeTag(f Field) string {
	switch f.Type {
	case "char", "varchar":
		if len(f.Length) > 0 && f.Length[0] != "" {
			return fmt.Sprintf("size:%s", f.Length[0])
		}
	}
	return ""
}

// fieldNotNullTag 字段非空标签
func (g *GormGen) fieldNotNullTag(f Field) string {
	if f.NotNull {
		return "not null"
	}
	return ""
}

// fieldDefaultTag 字段默认值标签
func (g *GormGen) fieldDefaultTag(f Field) string {
	if f.Name == "created_at" || f.Name == "updated_at" {
		return ""
	}
	if f.HasDefault && len(f.Default) > 0 && f.Default[0] == "2" {
		val := ""
		if len(f.Default) > 1 {
			val = f.Default[1]
		}
		switch f.Type {
		case "int", "tinyint", "smallint", "mediumint", "integer", "bigint":
			if val == "" {
				val = "0"
			}
			return fmt.Sprintf("default:%s", val)
		default:
			return fmt.Sprintf("default:'%s'", val)
		}
	}
	return ""
}

// fieldCommentTag 字段注释标签
func (g *GormGen) fieldCommentTag(f Field) string {
	if f.Comment != "" {
		c := strings.ReplaceAll(f.Comment, ";", "；")
		return "comment:" + c
	}
	return ""
}

// fieldSpecialTag 字段特殊标签
func (g *GormGen) fieldSpecialTag(f Field) string {
	switch f.Name {
	case "created_at":
		return "autoCreateTime"
	case "updated_at":
		return "autoUpdateTime"
	case "deleted_at":
		return "index"
	}
	return ""
}

// fieldIndexTag 字段索引标签
func (g *GormGen) fieldIndexTag(f Field, indexList []Index) string {
	indexTag := make([]string, 0)
	for _, idx := range indexList {
		for _, fieldName := range idx.Fields {
			if fieldName == f.Name {
				if idx.Unique {
					indexTag = append(indexTag, "uniqueIndex:"+idx.Name)
				} else {
					indexTag = append(indexTag, "index:"+idx.Name)
				}
			}
		}
	}
	return strings.Join(indexTag, ";")
}

// fieldDataType 字段数据类型
func (g *GormGen) fieldDataType(f Field) string {
	if f.Name == "deleted_at" {
		return "gorm.DeletedAt"
	}

	switch f.Type {
	case "int":
		if f.Unsigned {
			return "uint32"
		}
		return "int32"
	case "tinyint":
		return "int8"
	case "decimal":
		return "float64"
	case "date", "time", "datetime", "timestamp":
		return "sql.NullTime"
	case "bigint":
		return "int64"
	case "varchar", "char", "text":
		return "string"
	default:
		return "string"
	}
}

// underToCamel 下划线转驼峰
func underToCamel(s string) string {
	parts := strings.Split(s, "_")
	for i, p := range parts {
		if len(p) > 0 {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(parts, "")
}

// formatSpace 格式化代码行间距
func formatSpace(codeList []string) []string {
	if len(codeList) == 0 {
		return codeList
	}

	wordsList := make([][]string, len(codeList))
	maxCols := 0
	for i, code := range codeList {
		wordsList[i] = strings.SplitN(code, " ", 3)
		if len(wordsList[i]) > maxCols {
			maxCols = len(wordsList[i])
		}
	}

	colWidths := make([]int, maxCols)
	for col := 0; col < maxCols; col++ {
		maxW := 0
		for _, words := range wordsList {
			if col < len(words) {
				if len(words[col]) > maxW {
					maxW = len(words[col])
				}
			}
		}
		colWidths[col] = maxW
	}

	result := make([]string, len(codeList))
	for i, words := range wordsList {
		for col := 0; col < len(words); col++ {
			words[col] = padRight(words[col], colWidths[col])
		}
		result[i] = strings.Join(words, " ")
	}

	return result
}

// padRight 右对齐填充
func padRight(s string, width int) string {
	if len(s) >= width {
		return s
	}
	return s + strings.Repeat(" ", width-len(s))
}
