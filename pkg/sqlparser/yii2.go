package sqlparser

import (
	"fmt"
	"strings"

	"github.com/241x/hilt/pkg/codebuf"
)

// Yii2Gen Yii2 代码生成器
type Yii2Gen struct {
	buf *codebuf.Builder
}

// NewYii2Gen 创建一个 Yii2 代码生成器
func NewYii2Gen() *Yii2Gen {
	return &Yii2Gen{buf: codebuf.New()}
}

// Generate 生成 Yii2 代码
func (g *Yii2Gen) Generate(tables []*Table) string {
	for _, table := range tables {
		g.addTable(table)
	}
	return g.buf.String()
}

// addTable 添加表结构
func (g *Yii2Gen) addTable(t *Table) {
	g.buf.AddLine("")
	g.buf.Add(0, fmt.Sprintf("$this->dropTable('{{%%%s}}');", t.Name))
	g.buf.Add(0, fmt.Sprintf("$this->createTable('{{%%%s}}', [", t.Name))

	for _, f := range t.Fields {
		g.addField(f, t.PK == f.Name)
	}

	g.buf.Add(0, "]);")
	g.buf.AddLine("")

	for _, idx := range t.Indexes {
		if idx.Primary {
			continue
		}
		g.addIndex(idx, t.Name)
	}

	if t.Comment != "" {
		g.buf.Add(0, fmt.Sprintf("$this->addCommentOnTable('{{%%%s}}', '%s');", t.Name, t.Comment))
	}

	g.buf.AddLine("")
	g.buf.Add(0, "//----------------------------------")
}

// addField 添加字段
func (g *Yii2Gen) addField(f Field, isPK bool) {
	var code string
	if isPK {
		code = "primaryKey()"
	} else {
		code = g.dataType(f)
		if u := g.unsigned(f); u != "" {
			code += "->" + u
		}
		if dv := g.defaultValue(f); dv != "" {
			code += "->" + dv
		}
		if c := g.yiiComment(f); c != "" {
			code += "->" + c
		}
	}
	g.buf.Add(1, fmt.Sprintf("'%s' => $this->%s,", f.Name, code))
}

// addIndex 添加索引
func (g *Yii2Gen) addIndex(idx Index, tableName string) {
	cols := make([]string, len(idx.Fields))
	for i, f := range idx.Fields {
		cols[i] = "'" + f + "'"
	}
	column := strings.Join(cols, ", ")

	if idx.Unique {
		g.buf.Add(0, fmt.Sprintf("$this->createIndex('%s', '{{%%%s}}', [%s], true);", idx.Name, tableName, column))
	} else {
		g.buf.Add(0, fmt.Sprintf("$this->createIndex('%s', '{{%%%s}}', [%s]);", idx.Name, tableName, column))
	}
}

// dataType 字段数据类型
func (g *Yii2Gen) dataType(f Field) string {
	var length0 string
	if len(f.Length) > 0 {
		length0 = f.Length[0]
	}
	var length1 string
	if len(f.Length) > 1 {
		length1 = f.Length[1]
	}

	switch f.Type {
	case "varchar":
		n := "255"
		if length0 != "" {
			n = length0
		}
		return "string(" + n + ")"
	case "char":
		n := "128"
		if length0 != "" {
			n = length0
		}
		return "char(" + n + ")"
	case "int":
		n := "10"
		if length0 != "" {
			n = length0
		}
		return "integer(" + n + ")"
	case "tinyint":
		n := "1"
		if length0 != "" {
			n = length0
		}
		return "tinyInteger(" + n + ")"
	case "decimal":
		n0 := "10"
		if length0 != "" {
			n0 = length0
		}
		n1 := "2"
		if length1 != "" {
			n1 = length1
		}
		return "decimal(" + n0 + "," + n1 + ")"
	case "date":
		return "date()"
	case "time":
		return "time()"
	case "datetime":
		return "dateTime()"
	case "text":
		return "text()"
	case "timestamp":
		return "timestamp()"
	case "bigint":
		return "bigInteger()"
	default:
		return "string()"
	}
}

// unsigned 无符号
func (g *Yii2Gen) unsigned(f Field) string {
	if f.Unsigned {
		return "unsigned()"
	}
	return ""
}

// defaultValue 默认值
func (g *Yii2Gen) defaultValue(f Field) string {
	if f.HasDefault && len(f.Default) > 0 && f.Default[0] == "2" {
		val := ""
		if len(f.Default) > 1 {
			val = f.Default[1]
		}
		return "defaultValue('" + val + "')"
	}
	return ""
}

// yiiComment Yii2 注释
func (g *Yii2Gen) yiiComment(f Field) string {
	if f.Comment != "" {
		return "comment('" + f.Comment + "')"
	}
	return ""
}
