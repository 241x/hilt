# hilt

开发小工具集，提供命令行和 Web 界面两种使用方式。

## 安装

```bash
go install github.com/241x/hilt/cmd/hilt@latest
```

或者克隆源码编译：

```bash
git clone https://github.com/241x/hilt.git
cd hilt
go build ./cmd/hilt/
```

## 功能

| 工具 | CLI 命令 | 说明 |
|---|---|---|
| 时间戳转换 | `hilt ts` | Unix 时间戳与格式化时间互转 |
| JSON 格式化 | `hilt json` | JSON 美化/压缩/校验/转义 |
| SQL 代码生成 | `hilt sql` | CREATE TABLE → Yii2 Migration / GORM Model |
| 数据转 SQL | `hilt data2sql` | 管道分隔表格数据 → INSERT / UPDATE |
| Crontab 分析 | `hilt crontab` | 定时任务执行时间分析 |

## 命令行用法

### 时间戳转换

```bash
# 查看当前时间戳
hilt ts

# 时间戳 → 格式化时间
hilt ts to-format 1719504000

# 格式化时间 → 时间戳
hilt ts to-ts "2024-06-28 00:00:00"
```

### JSON 工具

```bash
# 从 stdin 美化 JSON
cat data.json | hilt json pretty

# 从文件读取
hilt json pretty -i data.json

# 压缩 JSON
echo '{"a": 1}' | hilt json minify

# 校验 JSON 合法性
hilt json validate -i data.json

# JSON 转义 / 反转义
echo 'hello "world"' | hilt json escape
```

### SQL 代码生成

```bash
# 解析建表 SQL，输出结构化数据
hilt sql parse -i schema.sql

# 生成 Yii2 Migration 代码
hilt sql yii2 -i schema.sql

# 生成 GORM Model 代码
hilt sql gorm -i schema.sql
```

### 数据转 SQL

支持 MySQL 命令行输出的管道分隔表格数据：

```bash
# 解析表格数据
hilt data2sql table -i data.txt

# 生成 INSERT 语句
hilt data2sql insert -t users -i data.txt

# 生成 UPDATE 语句（默认 WHERE 列为 id）
hilt data2sql update -t users -w "id,name" -i data.txt
```

### Crontab 分析

```bash
# 分析定时任务在未来一段时间的执行计划
hilt crontab analyze -i crontab.txt \
  --start "2024-06-28 00:00:00" \
  --end "2024-06-28 23:59:59" \
  --unit hour
```

## Web 界面

```bash
hilt webui              # 默认 http://127.0.0.1:9490
hilt webui --port 8080  # 自定义端口
```

启动后自动打开浏览器，提供图形化操作界面。

## Client-Server 模式

适用于远程调用场景。服务端在其他机器上启动：

```bash
# 通过 TCP 启动服务端
hilt server --host tcp://0.0.0.0:8080

# 通过 Unix socket 启动（Linux/macOS 自动默认）
hilt server
```

客户端通过环境变量连接：

```bash
# Linux/macOS 客户端连接远程 TCP
HILT_CLIENT_SERVER=1 hilt ts --host tcp://192.168.1.100:8080

# Windows 客户端连接本地 named pipe
HILT_CLIENT_SERVER=1 hilt ts
```

不设置 `HILT_CLIENT_SERVER` 时默认为本地模式，所有计算在进程内完成。

## 开发

```bash
# 构建
go build ./cmd/hilt/

# 测试
go test ./pkg/...
```

项目架构详见 [AGENTS.md](AGENTS.md)。

## License

MIT
