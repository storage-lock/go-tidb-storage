package tidb_storage

import (
	"context"
	"os"
	"testing"

	"github.com/storage-lock/go-storage"
	"github.com/stretchr/testify/assert"
)

// TestTidbStorageHealth 连真实 TiDB 验证 HealthCheckable：
// 连得上时返回 nil；连接池 Shutdown 之后必须报错；零值不得 panic。
//
// 注意 TableName 用独立值：探活只 Ping，不碰表，但独立表名避免与同库的
// 语义套件互相干扰。
func TestTidbStorageHealth(t *testing.T) {
	dsn := os.Getenv("STORAGE_LOCK_TIDB_DSN")
	if dsn == "" {
		dsn = "root:@tcp(127.0.0.1:14000)/storage_lock_test"
	}
	ctx := context.Background()
	cm := NewTidbConnectionManagerFromDsn(dsn)
	s, err := NewTidbStorage(ctx, NewTidbStorageOptions().
		SetConnectionManager(cm).
		SetTableName("health_probe"))
	if err != nil {
		t.Skipf("TiDB 不可用，跳过：%v", err)
	}
	var health storage.HealthCheckable = s
	assert.Nil(t, health.Health(ctx))

	// 连接池被 Shutdown 后探活必须翻成不健康。
	assert.Nil(t, cm.Shutdown(ctx))
	assert.NotNil(t, health.Health(ctx))

	var zero TidbStorage
	assert.NotNil(t, zero.Health(ctx))
}
