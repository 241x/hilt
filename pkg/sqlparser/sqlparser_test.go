package sqlparser

import (
	"reflect"
	"testing"
)

func TestParse_CreateTable(t *testing.T) {
	sql := `CREATE TABLE user (
  uid INT UNSIGNED NOT NULL auto_increment,
  username VARCHAR( 64 ) DEFAULT '' COMMENT '姓名',
  age TINYINT UNSIGNED DEFAULT '0' COMMENT '年龄',
  money DECIMAL( 10, 2 ) DEFAULT '0.00' COMMENT '现金',
  breif text,
  PRIMARY KEY ( uid ),
  KEY idx_name ( username ) 
) ENGINE = INNODB DEFAULT charset = utf8mb4 COMMENT '用户表';`

	tables := Parse(sql)
	if len(tables) != 1 {
		t.Fatalf("Parse() returned %d tables, want 1", len(tables))
	}

	table := tables[0]

	if table.Name != "user" {
		t.Errorf("Name = %q, want %q", table.Name, "user")
	}
	if table.Engine != "innodb" {
		t.Errorf("Engine = %q, want %q", table.Engine, "innodb")
	}
	if table.Charset != "utf8mb4" {
		t.Errorf("Charset = %q, want %q", table.Charset, "utf8mb4")
	}
	if table.Comment != "用户表" {
		t.Errorf("Comment = %q, want %q", table.Comment, "用户表")
	}
	if table.PK != "uid" {
		t.Errorf("PK = %q, want %q", table.PK, "uid")
	}

	if len(table.Fields) != 5 {
		t.Fatalf("len(Fields) = %d, want 5", len(table.Fields))
	}

	f := table.Fields[0]
	if f.Name != "uid" {
		t.Errorf("Fields[0].Name = %q", f.Name)
	}
	if f.Type != "int" {
		t.Errorf("Fields[0].Type = %q, want int", f.Type)
	}
	if !f.Unsigned {
		t.Error("Fields[0].Unsigned should be true")
	}
	if !f.NotNull {
		t.Error("Fields[0].NotNull should be true")
	}
	if !f.AutoIncrement {
		t.Error("Fields[0].AutoIncrement should be true")
	}

	f = table.Fields[1]
	if f.Name != "username" {
		t.Errorf("Fields[1].Name = %q", f.Name)
	}
	if f.Type != "varchar" {
		t.Errorf("Fields[1].Type = %q, want varchar", f.Type)
	}
	if len(f.Length) != 1 || f.Length[0] != "64" {
		t.Errorf("Fields[1].Length = %v, want [64]", f.Length)
	}
	if !f.HasDefault {
		t.Error("Fields[1].HasDefault should be true")
	}
	if f.Default[0] != "2" || f.Default[1] != "" {
		t.Errorf("Fields[1].Default = %v, want [2 '']", f.Default)
	}
	if f.Comment != "姓名" {
		t.Errorf("Fields[1].Comment = %q, want 姓名", f.Comment)
	}

	f = table.Fields[3]
	if f.Name != "money" {
		t.Errorf("Fields[3].Name = %q", f.Name)
	}
	if f.Type != "decimal" {
		t.Errorf("Fields[3].Type = %q, want decimal", f.Type)
	}
	if len(f.Length) != 2 || f.Length[0] != "10" || f.Length[1] != "2" {
		t.Errorf("Fields[3].Length = %v, want [10 2]", f.Length)
	}

	if len(table.Indexes) != 2 {
		t.Fatalf("len(Indexes) = %d, want 2", len(table.Indexes))
	}

	pk := table.Indexes[0]
	if !pk.Primary {
		t.Error("Indexes[0] should be primary")
	}
	if pk.Name != "uid" {
		t.Errorf("PK.Name = %q, want uid", pk.Name)
	}

	idx := table.Indexes[1]
	if idx.Name != "idx_name" {
		t.Errorf("Indexes[1].Name = %q, want idx_name", idx.Name)
	}
	if len(idx.Fields) != 1 || idx.Fields[0] != "username" {
		t.Errorf("Indexes[1].Fields = %v, want [username]", idx.Fields)
	}
}

func TestParse_MultipleTables(t *testing.T) {
	sql := `CREATE TABLE users (
  id INT UNSIGNED NOT NULL auto_increment,
  name VARCHAR(128) DEFAULT '' COMMENT '名称',
  PRIMARY KEY (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT '用户表';

CREATE TABLE orders (
  id INT UNSIGNED NOT NULL auto_increment,
  user_id INT UNSIGNED DEFAULT '0' COMMENT '用户ID',
  total DECIMAL(12,2) DEFAULT '0.00' COMMENT '总额',
  PRIMARY KEY (id),
  KEY idx_user (user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT '订单表';`

	tables := Parse(sql)
	if len(tables) != 2 {
		t.Fatalf("Parse() returned %d tables, want 2", len(tables))
	}
	if tables[0].Name != "users" {
		t.Errorf("tables[0].Name = %q", tables[0].Name)
	}
	if tables[1].Name != "orders" {
		t.Errorf("tables[1].Name = %q", tables[1].Name)
	}
}

func TestParse_NonCreateTable(t *testing.T) {
	sql := `SELECT * FROM users;
INSERT INTO users VALUES (1, 'test');
DROP TABLE IF EXISTS old_table;`

	tables := Parse(sql)
	if len(tables) != 0 {
		t.Errorf("Parse() should return 0 tables for non-CREATE-TABLE SQL, got %d", len(tables))
	}
}

func TestParse_EmptySQL(t *testing.T) {
	tables := Parse("")
	if len(tables) != 0 {
		t.Errorf("Parse(\"\") should return empty, got %d", len(tables))
	}

	tables = Parse(";;;")
	if len(tables) != 0 {
		t.Errorf("Parse(\";;;\") should return empty, got %d", len(tables))
	}
}

func TestParse_BackticksRemoved(t *testing.T) {
	sql := "CREATE TABLE `user` (\n  `id` INT NOT NULL auto_increment,\n  PRIMARY KEY (`id`)\n) ENGINE=InnoDB;"

	tables := Parse(sql)
	if len(tables) != 1 {
		t.Fatalf("Parse() returned %d tables, want 1", len(tables))
	}
	if tables[0].Name != "user" {
		t.Errorf("Name = %q, want user", tables[0].Name)
	}
	if tables[0].Fields[0].Name != "id" {
		t.Errorf("Fields[0].Name = %q, want id", tables[0].Fields[0].Name)
	}
}

func TestParse_UniqueIndex(t *testing.T) {
	sql := `CREATE TABLE users (
  id INT UNSIGNED NOT NULL auto_increment,
  email VARCHAR(255) DEFAULT '' COMMENT '邮箱',
  PRIMARY KEY (id),
  UNIQUE KEY idx_email (email) COMMENT '邮箱唯一'
) ENGINE=InnoDB;`

	tables := Parse(sql)
	if len(tables) != 1 {
		t.Fatalf("Parse() returned %d tables, want 1", len(tables))
	}

	for _, idx := range tables[0].Indexes {
		if idx.Name == "idx_email" {
			if !idx.Unique {
				t.Error("idx_email should be unique")
			}
			if idx.Comment != "邮箱唯一" {
				t.Errorf("idx_email.Comment = %q", idx.Comment)
			}
			return
		}
	}
	t.Error("unique index idx_email not found")
}

func TestParse_NotNull(t *testing.T) {
	sql := `CREATE TABLE t (
  col1 VARCHAR(64) NOT NULL,
  col2 VARCHAR(64)
) ENGINE=InnoDB;`

	tables := Parse(sql)
	if len(tables) != 1 {
		t.Fatalf("Parse() returned %d tables, want 1", len(tables))
	}
	if !tables[0].Fields[0].NotNull {
		t.Error("col1 should be NOT NULL")
	}
	if tables[0].Fields[1].NotNull {
		t.Error("col2 should not be NOT NULL")
	}
}

func TestParse_DefaultKeyword(t *testing.T) {
	sql := `CREATE TABLE t (
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间'
) ENGINE=InnoDB;`

	tables := Parse(sql)
	if len(tables) != 1 {
		t.Fatalf("Parse() returned %d tables, want 1", len(tables))
	}
	f := tables[0].Fields[0]
	if !f.HasDefault {
		t.Error("created_at should have default")
	}
	if f.Default[0] != "1" || f.Default[1] != "CURRENT_TIMESTAMP" {
		t.Errorf("Default = %v, want [1 CURRENT_TIMESTAMP]", f.Default)
	}
}

func TestParse_NoEngineComment(t *testing.T) {
	sql := `CREATE TABLE minimal (
  id INT NOT NULL auto_increment,
  PRIMARY KEY (id)
);`

	tables := Parse(sql)
	if len(tables) != 1 {
		t.Fatalf("Parse() returned %d tables, want 1", len(tables))
	}
	if tables[0].Engine != "" {
		t.Errorf("Engine should be empty, got %q", tables[0].Engine)
	}
	if tables[0].Comment != "" {
		t.Errorf("Comment should be empty, got %q", tables[0].Comment)
	}
}

func TestParse_MultiColumnIndex(t *testing.T) {
	sql := `CREATE TABLE t (
  a INT,
  b INT,
  c INT,
  KEY idx_abc (a, b, c)
) ENGINE=InnoDB;`

	tables := Parse(sql)
	if len(tables) != 1 {
		t.Fatalf("Parse() returned %d tables, want 1", len(tables))
	}
	idx := tables[0].Indexes[0]
	if idx.Name != "idx_abc" {
		t.Errorf("idx.Name = %q", idx.Name)
	}
	if len(idx.Fields) != 3 {
		t.Errorf("idx.Fields len = %d, want 3", len(idx.Fields))
	}
}

func TestTrimLine(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"  `uid` INT UNSIGNED NOT NULL auto_increment,  ", "uid INT UNSIGNED NOT NULL auto_increment"},
		{"`name` VARCHAR(64) DEFAULT '' COMMENT '姓名',", "name VARCHAR ( 64 ) DEFAULT '' COMMENT '姓名'"},
		{") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户表'", ") ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COMMENT = '用户表'"},
		{"PRIMARY KEY (`id`)", "PRIMARY KEY ( id )"},
	}

	for _, tt := range tests {
		got := trimLine(tt.input)
		if got != tt.want {
			t.Errorf("trimLine(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestParse_RealWorldExample(t *testing.T) {
	sql := `CREATE TABLE product (
  id INT UNSIGNED NOT NULL auto_increment,
  name VARCHAR(256) DEFAULT '' COMMENT '商品名称',
  price DECIMAL(10,2) UNSIGNED DEFAULT '0.00' COMMENT '价格',
  stock INT UNSIGNED DEFAULT '0' COMMENT '库存',
  status TINYINT UNSIGNED DEFAULT '0' COMMENT '状态:0下架1上架',
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (id),
  KEY idx_status (status),
  UNIQUE KEY idx_name (name)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='商品表';`

	tables := Parse(sql)
	if len(tables) != 1 {
		t.Fatalf("Parse() returned %d tables, want 1", len(tables))
	}
	tbl := tables[0]

	if len(tbl.Fields) != 7 {
		t.Errorf("len(Fields) = %d, want 7", len(tbl.Fields))
	}
	if len(tbl.Indexes) != 3 {
		t.Errorf("len(Indexes) = %d, want 3 (PK + idx_status + idx_name)", len(tbl.Indexes))
	}

	for _, f := range tbl.Fields {
		switch f.Name {
		case "price":
			if !f.Unsigned {
				t.Errorf("%s should be unsigned", f.Name)
			}
		case "created_at", "updated_at":
			if !f.HasDefault || f.Default[0] != "1" {
				t.Errorf("%s default = %v, want keyword default", f.Name, f.Default)
			}
		}
	}
}

func TestMatchFieldType_AllKnownTypes(t *testing.T) {
	for _, typ := range typeOrder {
		s := "col " + typ + " "
		got := matchFieldType(s)
		if got != typ {
			t.Errorf("matchFieldType(%q) = %q, want %q", s, got, typ)
		}
	}

	if got := matchFieldType("col unknown_type "); got != "" {
		t.Errorf("matchFieldType for unknown type = %q, want empty", got)
	}
}

func TestMatchDefault(t *testing.T) {
	tests := []struct {
		input   string
		want    []string
		wantOK  bool
	}{
		{"col INT DEFAULT 0", []string{"1", "0"}, true},
		{"col VARCHAR(64) DEFAULT ''", []string{"2", ""}, true},
		{"col TIMESTAMP DEFAULT CURRENT_TIMESTAMP", []string{"1", "CURRENT_TIMESTAMP"}, true},
		{"col INT", nil, false},
		{"col VARCHAR(64) DEFAULT 'hello world' COMMENT 'test'", []string{"2", "hello world"}, true},
	}

	for _, tt := range tests {
		got, ok := matchDefault(tt.input)
		if ok != tt.wantOK {
			t.Errorf("matchDefault(%q) ok = %v, want %v", tt.input, ok, tt.wantOK)
		}
		if ok && !reflect.DeepEqual(got, tt.want) {
			t.Errorf("matchDefault(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}
