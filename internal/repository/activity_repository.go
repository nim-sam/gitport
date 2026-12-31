package repository

import (
	"github.com/gitport-dev/gitport/internal/model"
	orm "github.com/gitport-dev/gitport/pkg/mini_orm"
)

// Activity Repository
var ActivityRepo = orm.Repository[model.Activity]{}
