package tidb_storage

import (
	"context"
	"os"
	"testing"

	"github.com/storage-lock/go-storage"
	storage_lock "github.com/storage-lock/go-storage-lock"
	"github.com/stretchr/testify/assert"
)

// 需要真实 TiDB；环境不具备时跳过。
//
// 断言"连接必须成功"会让没有数据库的 CI 永远失败，失败后继续用 nil
// storage 调 Capabilities() 还会 panic——集成测试应当 skip，让没有
// 环境的 CI 保持绿色，同时不掩盖真实回归。
func TestTidbStorageMysqlCompatSmoke(t *testing.T) {
	dsn := os.Getenv("STORAGE_LOCK_TIDB_DSN")
	if dsn == "" {
		dsn = "root:rootpass@tcp(127.0.0.1:13307)/storage_lock_test"
	}
	ctx := context.Background()
	cm := NewTidbConnectionManagerFromDsn(dsn)
	s, err := NewTidbStorage(ctx, NewTidbStorageOptions().SetConnectionManager(cm).SetTableName("tidb_smoke_test"))
	if err != nil {
		t.Skipf("TiDB 不可用，跳过集成测试: %v", err)
	}
	caps := s.Capabilities()
	assert.Contains(t, caps, storage.CapabilityCAS)
	info := &storage.LockInformation{LockId: "smoke-lock", OwnerId: "owner-1", Version: 1}
	_ = s.DeleteWithVersion(ctx, "smoke-lock", 999, info)
	assert.Nil(t, s.CreateWithVersion(ctx, "smoke-lock", 1, info))
	lock, err := storage_lock.NewStorageLock(s, "smoke-lock-2")
	assert.Nil(t, err)
	assert.Nil(t, lock.Lock(ctx, "smoke-owner"))
	assert.Nil(t, lock.UnLock(ctx, "smoke-owner"))
	_ = s.DeleteWithVersion(ctx, "smoke-lock", 1, info)
}
