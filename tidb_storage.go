package tidb_storage

import (
	"context"
	"fmt"
	mysql_storage "github.com/storage-lock/go-mysql-storage"
	"github.com/storage-lock/go-storage"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

type TidbStorage struct {
	*mysql_storage.MysqlStorage
}

var _ storage.Storage = &TidbStorage{}

func NewTidbStorage(ctx context.Context, options *TidbStorageOptions) (*TidbStorage, error) {

	if err := options.Check(); err != nil {
		return nil, err
	}

	mysqlStorage, err := mysql_storage.NewMysqlStorage(ctx, options.toMysqlStorageOptions())
	if err != nil {
		return nil, err
	}

	s := &TidbStorage{
		MysqlStorage: mysqlStorage,
	}

	return s, nil
}

const StorageName = "tidb-storage"

func (x *TidbStorage) GetName() string {
	return StorageName
}

func (x *TidbStorage) Capabilities() []storage.StorageCapability {
	if x.MysqlStorage == nil {
		return []storage.StorageCapability{storage.CapabilityCAS, storage.CapabilityReliableTime, storage.CapabilityWatch}
	}
	return x.MysqlStorage.Capabilities()
}

// Health 实现 storage.HealthCheckable。
//
// TiDB 走 MySQL 协议，所以探活复用 MysqlStorage 的连接池 PingContext。
// 这里显式转发一层而不是依赖"嵌入的方法会被自动带上"：TidbStorage 的零值
// （MysqlStorage 为 nil）直接调用内嵌方法会 nil 解引用，探针请求不该打挂进程。
func (x *TidbStorage) Health(ctx context.Context) error {
	if x.MysqlStorage == nil {
		return fmt.Errorf("tidb storage not initialized (mysql storage is nil), check NewTidbStorage")
	}
	return x.MysqlStorage.Health(ctx)
}

func (x *TidbStorage) Watch(ctx context.Context, lockId string) (<-chan *storage.LockInformation, error) {
	return storage.NewPollingLockWatcher(x, 500*time.Millisecond).Watch(ctx, lockId)
}
