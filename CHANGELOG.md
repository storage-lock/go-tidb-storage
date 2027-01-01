# Changelog

## v0.2.0
_发布日期：2027-01-01_

- feat: 新增显式 `Health` 转发到内嵌 `MysqlStorage`（嵌入的 `*SqlBasedStorage` 也提供，但显式转发能让 nil 的 `MysqlStorage` 返回清晰错误而不是靠基类守卫兜底）；依赖升级到 go-sql-based-storage v0.1.6 / go-mysql-storage v0.1.3。
- test: `health_test.go` 连真实 TiDB 覆盖健康 / 连接管理器 Shutdown 后 / 零值三条路径。

## v0.1.3
_发布日期：2026-12-30_

- build: 依赖对齐到 go-storage v0.2.0 / go-storage-lock v0.3.8

## v0.0.3
_发布日期：2026-10-24_

- build: require published go-events v0.0.5

## v0.0.2
_发布日期：2026-10-12_

- fix: 适配 mysql 存储的构造函数改名并补上零值保护
- 更新 go-tidb-storage
- fix: 修复 NewMySQLStorageOptions 方法名拼写错误; 实现 Capabilities()
- Merge pull request #2 from storage-lock/dev
- 基于mysql实现
- update dependence verison
- fix: peel off mysql base
- fix: storage name
- 完善使用文档
- upgrade storage to v0.0.2
- 增加examples
- 增加CI

## v0.0.1
_发布日期：2023-08-06_

- fix: update helper version & script host

## v0.1.2
_发布日期：2026-12-30_

- chore: 删除误命名的 gitignore（正确文件 .gitignore 已存在）

