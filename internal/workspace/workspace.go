package workspace

import (
	"context"
	"time"

	"github.com/241x/hilt/pkg/crontab"
	"github.com/241x/hilt/pkg/sqlparser"
)

type TimestampNowResult struct {
	Unix      int64  `json:"unix"`
	Formatted string `json:"formatted"`
}

type Workspace interface {
	Health(ctx context.Context) error
	Shutdown() error

	TimestampNow(ctx context.Context) (*TimestampNowResult, error)
	TimestampToFormatted(ctx context.Context, ts int64) (string, error)
	TimestampToTimestamp(ctx context.Context, formatted string) (int64, error)

	JSONPrettyPrint(ctx context.Context, text string) (string, error)
	JSONMinify(ctx context.Context, text string) (string, error)
	JSONValidate(ctx context.Context, text string) bool
	JSONEscape(ctx context.Context, s string) string
	JSONUnescape(ctx context.Context, s string) (string, error)

	Data2SQLTable(ctx context.Context, text string) [][]string
	Data2SQLInsert(ctx context.Context, text, table string) []string
	Data2SQLUpdate(ctx context.Context, text, table string, whereCols []string) []string

	CrontabAnalyze(ctx context.Context, text string, startTime, endTime time.Time, unit crontab.TimeUnit) (*crontab.Result, error)

	SQLParserParse(ctx context.Context, sql string) []*sqlparser.Table
	SQLParserYii2(ctx context.Context, tables []*sqlparser.Table) string
	SQLParserGorm(ctx context.Context, tables []*sqlparser.Table) string
}
