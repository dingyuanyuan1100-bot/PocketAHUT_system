package log

import "gorm.io/gorm"

type LogRepo struct {
	db *gorm.DB
}

var Default LogRepo

func SetDB(db *gorm.DB) {
	Default = *newLogRepo(db)
}

func newLogRepo(db *gorm.DB) *LogRepo {
	return &LogRepo{db}
}

func (r *LogRepo) CreateLoginLog(log *LoginLog) error {
	return r.db.Create(log).Error
}

func (r *LogRepo)BatchCreateLoginLogs(logs []LoginLog) error {
	if len(logs) == 0 {
		return nil
	}
	return r.db.CreateInBatches(logs, 500).Error
}

func (r *LogRepo) CreateOperationLog(log *OperationLog) error {
	return r.db.Create(log).Error
}

func (r *LogRepo) BatchCreateOperationLogs(logs []OperationLog) error {
	if len(logs) == 0 {
		return nil
	}
	return r.db.CreateInBatches(logs, 500).Error
}
