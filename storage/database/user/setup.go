package user

import "gorm.io/gorm"

// 包级默认实例，InitDB 后可用
var (
	DefaultUserRepo           UserRepo
	DefaultUserSessionRepo    UserSessionRepo
	DefaultUserTaskConfigRepo UserTaskConfigRepo
)

// SetDB 设置本包所有默认仓库的数据库连接
func SetDB(db *gorm.DB) {
	DefaultUserRepo = newUserRepo(db)
	DefaultUserSessionRepo = newUserSessionRepo(db)
	DefaultUserTaskConfigRepo = newUserTaskConfigRepo(db)
}
