// Command seed initializes a repository as a GitPort server without the
// interactive `gitport init` wizard, so the end-to-end test can provision a
// server host non-interactively. It writes the same artifacts init does: the
// .gitport config and a migrated database holding the given user accounts.
//
// Usage:
//
//	seed -root /work/project -name alpha -port 2222 \
//	     -user 'alice|owner|/keys/alice.pub' -user 'bob|readwrite|/keys/bob.pub'
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/gitport-dev/gitport/internal/config"
	"github.com/gitport-dev/gitport/internal/database"
	"github.com/gitport-dev/gitport/internal/model"
	"github.com/gitport-dev/gitport/internal/repository"
	"github.com/gitport-dev/gitport/internal/sshkey"
)

// userFlags collects repeated -user flags.
type userFlags []string

func (u *userFlags) String() string     { return strings.Join(*u, ",") }
func (u *userFlags) Set(v string) error { *u = append(*u, v); return nil }

var levels = map[string]model.AccessLevel{
	"readonly":  model.ReadOnly,
	"readwrite": model.ReadWrite,
	"admin":     model.Admin,
	"owner":     model.Owner,
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "seed:", err)
		os.Exit(1)
	}
}

func run() error {
	var users userFlags
	root := flag.String("root", "", "repository root to initialize")
	name := flag.String("name", "", "server display name")
	port := flag.String("port", "2222", "ssh port to serve on")
	flag.Var(&users, "user", "account as 'name|level|pubkey-file' (repeatable)")
	flag.Parse()

	if *root == "" || len(users) == 0 {
		return fmt.Errorf("-root and at least one -user are required")
	}

	if err := config.Save(*root, config.Config{DisplayName: *name, Host: "0.0.0.0", Port: *port}); err != nil {
		return err
	}
	if err := database.Init(*root); err != nil {
		return err
	}
	repository.Migrate()

	for _, spec := range users {
		parts := strings.Split(spec, "|")
		if len(parts) != 3 {
			return fmt.Errorf("bad -user %q: want 'name|level|pubkey-file'", spec)
		}
		level, ok := levels[parts[1]]
		if !ok {
			return fmt.Errorf("bad access level %q", parts[1])
		}
		key, err := os.ReadFile(parts[2])
		if err != nil {
			return err
		}
		if _, err := sshkey.Parse(string(key)); err != nil {
			return fmt.Errorf("invalid public key in %s: %w", parts[2], err)
		}
		repository.UserRepo.Save(model.User{
			Name:        parts[0],
			Email:       parts[0] + "@example.com",
			SshKey:      strings.TrimSpace(string(key)),
			AccessLevel: level,
		})
	}
	return nil
}
