package tidb_storage

import (
	"database/sql"
	"fmt"

	mysql_storage "github.com/storage-lock/go-mysql-storage"

	"github.com/storage-lock/go-storage"
)

// TidbStorageOptions 基于TiDB为存储引擎时的选项
type TidbStorageOptions struct {

	// 存放锁的表的名字，如果未指定的话则使用默认的表
	TableName string

	// 用于获取数据库连接
	ConnectionManager storage.ConnectionManager[*sql.DB]

	// TimeProvider 可选的外部时间源（NTP 等）。设置后 GetTime 不再查询数据库；
	// 不设置则用数据库服务端时间。
	TimeProvider storage.TimeProvider
}

func NewTidbStorageOptions() *TidbStorageOptions {
	return &TidbStorageOptions{
		TableName: storage.DefaultStorageTableName,
	}
}

func (x *TidbStorageOptions) SetConnectionManager(connManager storage.ConnectionManager[*sql.DB]) *TidbStorageOptions {
	x.ConnectionManager = connManager
	return x
}

func (x *TidbStorageOptions) SetTableName(tableName string) *TidbStorageOptions {
	x.TableName = tableName
	return x
}

// SetTimeProvider 注入外部时间源，见字段 TimeProvider 的说明。传 nil 表示用服务端时间。
func (x *TidbStorageOptions) SetTimeProvider(timeProvider storage.TimeProvider) *TidbStorageOptions {
	x.TimeProvider = timeProvider
	return x
}

func (x *TidbStorageOptions) Check() error {
	if x.TableName == "" {
		x.TableName = storage.DefaultStorageTableName
	}
	if x.ConnectionManager == nil {
		return fmt.Errorf("ConnectionManager can not nil")
	}
	return nil
}

func (x *TidbStorageOptions) toMysqlStorageOptions() *mysql_storage.MysqlStorageOptions {
	opts := mysql_storage.NewMySQLStorageOptions().
		SetTableName(x.TableName).
		SetConnectionManager(x.ConnectionManager).
		SetTimeProvider(x.TimeProvider)
	return opts
}
