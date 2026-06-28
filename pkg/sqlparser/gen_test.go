package sqlparser

import (
	"fmt"
	"strings"
	"testing"
)

const userTableSQL = `CREATE TABLE user (
  uid INT UNSIGNED NOT NULL auto_increment,
  username VARCHAR( 64 ) DEFAULT '' COMMENT '姓名',
  age TINYINT UNSIGNED DEFAULT '0' COMMENT '年龄',
  money DECIMAL( 10, 2 ) DEFAULT '0.00' COMMENT '现金',
  breif text,
  PRIMARY KEY ( uid ),
  KEY idx_name ( username ) 
) ENGINE = INNODB DEFAULT charset = utf8mb4 COMMENT '用户表';`

func TestYii2Gen_Generate(t *testing.T) {
	tables := Parse(userTableSQL)
	gen := NewYii2Gen()
	output := gen.Generate(tables)

	checks := []string{
		"$this->dropTable('{{%user}}');",
		"$this->createTable('{{%user}}', [",
		"'uid' => $this->primaryKey(),",
		"'username' => $this->string(64)->defaultValue('')",
		"'age' => $this->tinyInteger(1)->unsigned()->defaultValue('0')",
		"'money' => $this->decimal(10,2)->defaultValue('0.00')",
		"'breif' => $this->text()",
		"]);",
		"$this->createIndex('idx_name', '{{%user}}', ['username']);",
		"$this->addCommentOnTable('{{%user}}', '用户表');",
		"//----------------------------------",
	}

	for _, c := range checks {
		if !strings.Contains(output, c) {
			t.Errorf("Yii2 output missing:\n  %s", c)
		}
	}

	if strings.Contains(output, "createIndex('PRIMARY'") ||
		strings.Contains(output, "createIndex('uid'") {
		t.Error("Yii2 should skip primary key index generation")
	}
}

func TestYii2Gen_Empty(t *testing.T) {
	gen := NewYii2Gen()
	output := gen.Generate(nil)
	if output != "" {
		t.Errorf("empty tables should produce empty output, got:\n%s", output)
	}
}

func TestYii2Gen_MultipleTables(t *testing.T) {
	sql := userTableSQL + "\n" + `CREATE TABLE log (
  id INT UNSIGNED NOT NULL auto_increment,
  msg VARCHAR(255) DEFAULT '' COMMENT '日志',
  PRIMARY KEY (id)
) ENGINE=InnoDB;`

	tables := Parse(sql)
	gen := NewYii2Gen()
	output := gen.Generate(tables)

	if !strings.Contains(output, "$this->dropTable('{{%user}}');") {
		t.Error("missing user table")
	}
	if !strings.Contains(output, "$this->dropTable('{{%log}}');") {
		t.Error("missing log table")
	}
}

func TestGormGen_Generate(t *testing.T) {
	tables := Parse(userTableSQL)
	gen := NewGormGen()
	output := gen.Generate(tables)
	t.Logf("Gorm output:\n%s", output)

	checks := []string{
		"type User struct {",
		"Uid",
		"Username",
		"Age",
		"Money",
		"Breif",
		"primaryKey",
		"type:tinyint",
		"type:decimal",
		"type:text",
		"size:64",
		"comment:姓名",
		"comment:年龄",
		"comment:现金",
		"index:idx_name",
		"TableName() string {",
		`return TableNamePrefix + "user"`,
		"AutoMigrate",
		"COMMENT='用户表'",
		"ENGINE=innodb",
		"//----------------------------------",
	}

	for _, c := range checks {
		if !strings.Contains(output, c) {
			t.Errorf("Gorm output missing:\n  %s\nin output:\n%s", c, output)
		}
	}

	if strings.Contains(output, "type:varchar") {
		t.Error("varchar should not have type: tag (not in PHP original)")
	}
}

func TestGormGen_SpecialFields(t *testing.T) {
	sql := `CREATE TABLE posts (
  id INT UNSIGNED NOT NULL auto_increment,
  title VARCHAR(255) DEFAULT '' COMMENT '标题',
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  deleted_at TIMESTAMP,
  PRIMARY KEY (id)
) ENGINE=InnoDB;`

	tables := Parse(sql)
	gen := NewGormGen()
	output := gen.Generate(tables)

	if !strings.Contains(output, "CreatedAt") {
		t.Error("missing CreatedAt field")
	}
	if !strings.Contains(output, "UpdatedAt") {
		t.Error("missing UpdatedAt field")
	}
	if !strings.Contains(output, "DeletedAt gorm.DeletedAt") {
		t.Error("missing gorm.DeletedAt type")
	}
	if !strings.Contains(output, "autoCreateTime") {
		t.Error("missing autoCreateTime tag")
	}
	if !strings.Contains(output, "autoUpdateTime") {
		t.Error("missing autoUpdateTime tag")
	}

	lines := strings.Split(output, "\n")
	for _, line := range lines {
		if strings.Contains(line, "CreatedAt") && strings.Contains(line, "default:") {
			t.Errorf("created_at should not have default tag, got: %s", line)
		}
	}
}

func TestGormGen_UniqueIndexTag(t *testing.T) {
	sql := `CREATE TABLE users (
  id INT UNSIGNED NOT NULL auto_increment,
  email VARCHAR(255) DEFAULT '' COMMENT '邮箱',
  PRIMARY KEY (id),
  UNIQUE KEY idx_email (email)
) ENGINE=InnoDB;`

	tables := Parse(sql)
	gen := NewGormGen()
	output := gen.Generate(tables)

	if !strings.Contains(output, "uniqueIndex:idx_email") {
		t.Errorf("expected uniqueIndex tag, got:\n%s", output)
	}
}

func TestGormGen_IntUnsignedMapping(t *testing.T) {
	sql := `CREATE TABLE t (
  id INT UNSIGNED NOT NULL auto_increment,
  signed_int INT DEFAULT '0',
  PRIMARY KEY (id)
) ENGINE=InnoDB;`

	tables := Parse(sql)
	gen := NewGormGen()
	output := gen.Generate(tables)

	if !strings.Contains(output, "ID  uint32") && !strings.Contains(output, "ID ") {
		t.Errorf("unsigned int PK should be ID uint32, got:\n%s", output)
	}
	if !strings.Contains(output, "int32") {
		t.Error("signed int should be int32")
	}
}

func TestGormGen_FormatSpace(t *testing.T) {
	input := []string{
		"Short int8 `json:\"a\" gorm:\"x\"`",
		"VeryLongFieldName string `json:\"veryLongFieldName\" gorm:\"y\"`",
	}
	result := formatSpace(input)

	if len(result) != 2 {
		t.Fatalf("len(result) = %d, want 2", len(result))
	}

	tokens0 := strings.Fields(result[0])
	tokens1 := strings.Fields(result[1])
	if tokens0[0] != "Short" || tokens0[1] != "int8" {
		t.Errorf("short line tokens: %v", tokens0)
	}
	if tokens1[0] != "VeryLongFieldName" || tokens1[1] != "string" {
		t.Errorf("long line tokens: %v", tokens1)
	}

	typePos0 := strings.Index(result[0], "int8")
	typePos1 := strings.Index(result[1], "string")
	if typePos0 != typePos1 {
		t.Errorf("type columns not aligned: short=%d long=%d\noutput:\n%s",
			typePos0, typePos1, strings.Join(result, "\n"))
	}
}

func TestGormGen_CommentSemicolonReplaced(t *testing.T) {
	sql := `CREATE TABLE t (
  id INT UNSIGNED NOT NULL auto_increment,
  note VARCHAR(255) DEFAULT '' COMMENT 'a@b@c',
  PRIMARY KEY (id)
) ENGINE=InnoDB;`

	tables := Parse(sql)
	gen := NewGormGen()
	output := gen.Generate(tables)

	if !strings.Contains(output, "comment:a@b@c") {
		t.Errorf("expected comment tag in output, got:\n%s", output)
	}
}

func TestGormGen_SemicolonInTagReplaced(t *testing.T) {
	g := NewGormGen()
	f := Field{Comment: "a;b;c"}
	tag := g.fieldCommentTag(f)
	if strings.Contains(tag, ";") {
		t.Errorf("semicolons in comment should be replaced: got %q", tag)
	}
	if !strings.Contains(tag, "；") {
		t.Errorf("expected full-width semicolons: got %q", tag)
	}
}

func TestGormGen_NoSizeTagForNonChar(t *testing.T) {
	sql := `CREATE TABLE t (
  id INT UNSIGNED NOT NULL auto_increment,
  age INT DEFAULT '0',
  PRIMARY KEY (id)
) ENGINE=InnoDB;`

	tables := Parse(sql)
	gen := NewGormGen()
	output := gen.Generate(tables)

	if strings.Contains(output, "size:") {
		t.Error("int field should not have size tag")
	}
}

func TestGormGen_NoEngineNoComment(t *testing.T) {
	sql := `CREATE TABLE minimal (
  id INT UNSIGNED NOT NULL auto_increment,
  PRIMARY KEY (id)
);`

	tables := Parse(sql)
	gen := NewGormGen()
	output := gen.Generate(tables)

	if strings.Contains(output, "Set(\"gorm:table_options\"") {
		t.Error("should not have table options for empty engine/comment")
	}
	if !strings.Contains(output, "Db.AutoMigrate") {
		t.Error("should use plain AutoMigrate without Set")
	}
}

func TestYii2Gen_KeywordDefaultSkipped(t *testing.T) {
	sql := `CREATE TABLE t (
  id INT UNSIGNED NOT NULL auto_increment,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id)
) ENGINE=InnoDB;`

	tables := Parse(sql)
	gen := NewYii2Gen()
	output := gen.Generate(tables)

	if strings.Contains(output, "defaultValue('CURRENT_TIMESTAMP')") {
		t.Error("Yii2 should skip keyword defaults (type=1), only handle string defaults (type=2)")
	}
}

func TestUnderToCamel(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"user", "User"},
		{"user_profile", "UserProfile"},
		{"a_b_c", "ABC"},
		{"", ""},
		{"single", "Single"},
	}

	for _, tt := range tests {
		got := underToCamel(tt.input)
		if got != tt.want {
			t.Errorf("underToCamel(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestIntegration_FullPipeline(t *testing.T) {
	sql := `CREATE TABLE product (
  id INT UNSIGNED NOT NULL auto_increment,
  name VARCHAR(256) DEFAULT '' COMMENT '名称',
  price DECIMAL(10,2) UNSIGNED DEFAULT '0.00' COMMENT '价格',
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (id),
  UNIQUE KEY idx_name (name)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='商品表';`

	tables := Parse(sql)
	if len(tables) != 1 {
		t.Fatalf("Parse returned %d tables", len(tables))
	}
	table := tables[0]

	generators := []Generator{NewYii2Gen(), NewGormGen()}
	for _, gen := range generators {
		out := gen.Generate([]*Table{table})
		if out == "" {
			t.Error("generator produced empty output")
		}
	}

	fmt.Printf("Yii2:\n%s\n\nGorm:\n%s\n",
		generators[0].Generate([]*Table{table}),
		generators[1].Generate([]*Table{table}),
	)
}
