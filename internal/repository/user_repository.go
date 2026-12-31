package repository

import (
	"github.com/gitport-dev/gitport/internal/model"
	orm "github.com/gitport-dev/gitport/pkg/mini_orm"
)

// User Repository
var UserRepo = orm.Repository[model.User]{}
