package repository

import (
	"database/sql"
	"fmt"
	"sort"

	"github.com/gitport-dev/gitport/internal/model"
	orm "github.com/gitport-dev/gitport/pkg/mini_orm"
)

// Commit Repository
var CommitRepo = orm.Repository[model.Commit]{}

// LoadCommitsNewestFirst returns every stored commit, newest first: ordered
// by author date descending, ties broken by descending id (insertion order).
//
// The ordering is derived from the date itself rather than from id order
// because ids do not reliably reflect it: the git walk that populated the
// table historically traversed merged branches out of date order, and a row
// re-inserted after being deleted receives the next unused id regardless of
// its date. Rows whose Date cannot be parsed sort last.
func LoadCommitsNewestFirst() []model.Commit {
	var commits []model.Commit

	result := CommitRepo.DB.Find(&commits)
	if err := result.Error; err != nil {
		panic(err)
	}

	sort.Slice(commits, func(i, j int) bool {
		di, dj := commits[i].Date, commits[j].Date
		if !di.Equal(dj) {
			return di.After(dj)
		}
		return commits[i].ID > commits[j].ID
	})

	return commits
}

// CommitsFingerprint returns a cheap summary of the commits table that
// changes whenever its contents do: the row count and the newest creation
// time. Every push rebuilds the table, giving each row a new creation time, so
// callers can poll it and only load commits, diffs included, on a change.
func CommitsFingerprint() (string, error) {
	var count int64
	var newest sql.NullString
	err := CommitRepo.DB.Model(&model.Commit{}).
		Select("count(*), max(created_at)").
		Row().Scan(&count, &newest)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%d|%s", count, newest.String), nil
}
