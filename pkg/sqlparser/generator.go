package sqlparser

// Generator SQL 生成器接口
type Generator interface {
	Generate(tables []*Table) string
}

var _ Generator = (*Yii2Gen)(nil)
var _ Generator = (*GormGen)(nil)
