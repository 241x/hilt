package codebuf

import "strings"

// Builder 代码构建器
type Builder struct {
	lines      [][2]string
	indentSign string
	indentSize int
}

// New 创建一个代码构建器
func New() *Builder {
	return &Builder{
		indentSign: " ",
		indentSize: 4,
	}
}

// SetIndent 设置缩进符号和大小
func (b *Builder) SetIndent(sign string, size int) {
	if size > 0 {
		b.indentSign = sign
		b.indentSize = size
	}
}

// Add 添加代码行
func (b *Builder) Add(indent int, code string) int {
	b.lines = append(b.lines, [2]string{strings.Repeat(b.indentSign, indent*b.indentSize), code})
	return len(b.lines)
}

// AddLine 添加代码行
func (b *Builder) AddLine(code string) int {
	return b.Add(0, code)
}

// AddIndentedLine 添加缩进的代码行
func (b *Builder) AddIndentedLine(indent int, code string) int {
	return b.Add(indent, code)
}

// Edit 编辑代码行
func (b *Builder) Edit(lineIdx int, indent int, code string) bool {
	i := lineIdx - 1
	if i < 0 || i >= len(b.lines) {
		return false
	}
	b.lines[i] = [2]string{strings.Repeat(b.indentSign, indent*b.indentSize), code}
	return true
}

// LineCount 获取代码行数
func (b *Builder) LineCount() int {
	return len(b.lines)
}

// String 获取代码字符串
func (b *Builder) String() string {
	var buf strings.Builder
	for _, line := range b.lines {
		buf.WriteString(line[0])
		buf.WriteString(line[1])
		buf.WriteByte('\n')
	}
	return buf.String()
}
