package cursor

import (
	"context"
	"os"
	"testing"
	"time"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/v2/database/gdb"
)

func TestMySQLCursorRepoIntegration(t *testing.T) {
	dsn := os.Getenv("PLUS_CORE_MYSQL_TEST_DSN")
	if dsn == "" {
		t.Fatal("PLUS_CORE_MYSQL_TEST_DSN is required; run tests/puller/run-integration.sh")
	}
	db, err := gdb.New(gdb.ConfigNode{Type: "mysql", Link: dsn})
	if err != nil {
		t.Fatalf("create MySQL connection: %v", err)
	}
	t.Cleanup(func() { _ = db.Close(context.Background()) })
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if _, err = db.Exec(ctx, `CREATE TABLE IF NOT EXISTS pull_cursor (vendor VARCHAR(20) PRIMARY KEY, pull_time DATETIME NOT NULL) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		t.Fatalf("create pull_cursor table: %v", err)
	}
	if _, err = db.Exec(ctx, `DELETE FROM pull_cursor WHERE vendor = ?`, "TEST_INTEGRATION"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(context.Background(), `DELETE FROM pull_cursor WHERE vendor = ?`, "TEST_INTEGRATION")
	})
	repo := NewMysqlCursorRepo(db)
	initial, err := repo.GetLastPullTime(ctx, "TEST_INTEGRATION")
	if err != nil {
		t.Fatalf("read missing cursor: %v", err)
	}
	if age := time.Since(initial); age < 47*time.Hour || age > 49*time.Hour {
		t.Fatalf("missing cursor fallback age = %s, want about 48h", age)
	}
	first := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	if err := repo.UpdatePullTime(ctx, "TEST_INTEGRATION", first); err != nil {
		t.Fatalf("insert cursor: %v", err)
	}
	got, err := repo.GetLastPullTime(ctx, "TEST_INTEGRATION")
	if err != nil {
		t.Fatalf("read cursor: %v", err)
	}
	if !got.Equal(first) {
		t.Fatalf("cursor=%s, want %s", got, first)
	}
	second := first.Add(15 * time.Minute)
	if err := repo.UpdatePullTime(ctx, "TEST_INTEGRATION", second); err != nil {
		t.Fatalf("upsert cursor: %v", err)
	}
	got, err = repo.GetLastPullTime(ctx, "TEST_INTEGRATION")
	if err != nil {
		t.Fatalf("read updated cursor: %v", err)
	}
	if !got.Equal(second) {
		t.Fatalf("updated cursor=%s, want %s", got, second)
	}
}
