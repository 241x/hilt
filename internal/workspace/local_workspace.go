package workspace

import (
	"context"
	"time"

	"github.com/241x/hilt/internal/service"
	"github.com/241x/hilt/pkg/crontab"
	"github.com/241x/hilt/pkg/sqlparser"
	"github.com/rs/zerolog"
)

type LocalWorkspace struct {
	logger zerolog.Logger
}

func NewLocal(logger zerolog.Logger) *LocalWorkspace {
	return &LocalWorkspace{logger: logger}
}

func (w *LocalWorkspace) Health(ctx context.Context) error {
	return nil
}

func (w *LocalWorkspace) TimestampNow(ctx context.Context) (*TimestampNowResult, error) {
	r := service.TimestampNow()
	return &TimestampNowResult{Unix: r.Unix, Formatted: r.Formatted}, nil
}

func (w *LocalWorkspace) TimestampToFormatted(ctx context.Context, ts int64) (string, error) {
	return service.TimestampToFormatted(ts), nil
}

func (w *LocalWorkspace) TimestampToTimestamp(ctx context.Context, formatted string) (int64, error) {
	return service.TimestampToTimestamp(formatted)
}

func (w *LocalWorkspace) JSONPrettyPrint(ctx context.Context, text string) (string, error) {
	return service.JSONPrettyPrint(text)
}

func (w *LocalWorkspace) JSONMinify(ctx context.Context, text string) (string, error) {
	return service.JSONMinify(text)
}

func (w *LocalWorkspace) JSONValidate(ctx context.Context, text string) bool {
	return service.JSONValidate(text)
}

func (w *LocalWorkspace) JSONEscape(ctx context.Context, s string) string {
	return service.JSONEscape(s)
}

func (w *LocalWorkspace) JSONUnescape(ctx context.Context, s string) (string, error) {
	return service.JSONUnescape(s)
}

func (w *LocalWorkspace) Data2SQLTable(ctx context.Context, text string) [][]string {
	return service.Data2SQLTable(text)
}

func (w *LocalWorkspace) Data2SQLInsert(ctx context.Context, text, table string) []string {
	return service.Data2SQLInsert(text, table)
}

func (w *LocalWorkspace) Data2SQLUpdate(ctx context.Context, text, table string, whereCols []string) []string {
	return service.Data2SQLUpdate(text, table, whereCols)
}

func (w *LocalWorkspace) CrontabAnalyze(ctx context.Context, text string, startTime, endTime time.Time, unit crontab.TimeUnit) (*crontab.Result, error) {
	return service.CrontabAnalyze(text, startTime, endTime, unit)
}

func (w *LocalWorkspace) SQLParserParse(ctx context.Context, sql string) []*sqlparser.Table {
	return service.SQLParserParse(sql)
}

func (w *LocalWorkspace) SQLParserYii2(ctx context.Context, tables []*sqlparser.Table) string {
	return service.SQLParserYii2(tables)
}

func (w *LocalWorkspace) SQLParserGorm(ctx context.Context, tables []*sqlparser.Table) string {
	return service.SQLParserGorm(tables)
}

func (w *LocalWorkspace) Shutdown() error {
	w.logger.Info().Msg("local workspace shutdown")
	return nil
}

var _ Workspace = (*LocalWorkspace)(nil)
