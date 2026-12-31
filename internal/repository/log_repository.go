package repository

import (
	"github.com/gitport-dev/gitport/internal/model"
	orm "github.com/gitport-dev/gitport/pkg/mini_orm"
)

// Logs Repository
var LogRepo = orm.Repository[model.Log]{}

// LogsAfter returns the log entries whose ID is greater than id, oldest first.
// Logs are only ever appended, so polling with the last ID seen yields exactly
// the new entries.
func LogsAfter(id uint) ([]model.Log, error) {
	var logs []model.Log
	err := LogRepo.DB.Where("id > ?", id).Order("id").Find(&logs).Error
	return logs, err
}
