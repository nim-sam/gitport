package cli

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/go-git/go-git/v5"

	"github.com/gitport-dev/gitport/internal/config"
	"github.com/gitport-dev/gitport/internal/database"
	"github.com/gitport-dev/gitport/internal/model"
	"github.com/gitport-dev/gitport/internal/repository"
	"github.com/gitport-dev/gitport/internal/server"
	"github.com/gitport-dev/gitport/internal/userkey"
	initprompter "github.com/gitport-dev/gitport/ui/inline_tui/init_prompter"
)

// initHandler captures the server's starter configuration through the inline
// init prompter, then creates the .gitport directory with the persisted config
// and an initialized database seeded with the admin account.
func initHandler(_ []string) error {
	root, err := os.Getwd()
	if err != nil {
		return err
	}

	if _, err := git.PlainOpen(root); err != nil {
		return fmt.Errorf("not a git repository: %w", err)
	}

	if config.Exists(root) {
		return fmt.Errorf("%s is already initialized; run `gitport start`", config.Dir(root))
	}

	// The Owner logs in with the host user's own SSH key, so the wizard does
	// not ask for one. Without a key, one is created once the wizard is
	// confirmed; whether that is possible is checked first, so a problem is
	// reported before any question is asked.
	sshDir, err := userkey.Dir()
	if err != nil {
		return err
	}
	key, err := userkey.Find(sshDir)
	createKey := errors.Is(err, userkey.ErrNotFound)
	keySource := userkey.Display(key.Path)
	if createKey {
		if err := userkey.CheckCreate(sshDir); err != nil {
			return fmt.Errorf("no usable SSH public key in %s, and a new one cannot be created: %w", userkey.Display(sshDir), err)
		}
		keySource = "New key at " + userkey.Display(userkey.NewKeyPath(sshDir))
	}

	p := tea.NewProgram(initprompter.New(60, 15, keySource))

	final, err := p.Run()
	if err != nil {
		return err
	}

	result := final.(initprompter.Model).Result()
	if result == nil {
		fmt.Println("Initialization cancelled. No changes were made.")
		return nil
	}

	// Create the Owner's key first, so a failure leaves nothing half
	// initialized
	if createKey {
		if key, err = userkey.Create(sshDir, ""); err != nil {
			return fmt.Errorf("could not create an SSH key: %w", err)
		}
		fmt.Printf("Created a new SSH key at %s\n", userkey.Display(userkey.NewKeyPath(sshDir)))
	}

	cfg := result.GetConfig()
	if err := config.Save(root, cfg); err != nil {
		return err
	}

	if err := database.Init(root); err != nil {
		return err
	}
	repository.Migrate()

	// The wizard always creates exactly one account, which becomes the server
	// Owner regardless of the selected access level, so the configuration is
	// guaranteed to be usable and the Owner role is never assignable through
	// the dashboard.
	admin := result.GetAdmin()
	admin.AccessLevel = model.Owner
	admin.SshKey = key.AuthorizedKey
	repository.UserRepo.Save(admin)

	// Add a "gitport" remote to the working repository so a push reaches the
	// served bare repository as `git push gitport <branch>`. A remote that
	// already exists is repointed rather than left stale.
	url := strings.TrimPrefix(server.New(root, cfg).CloneAddress(), "git clone ")
	if _, err := exec.Command("git", "-C", root, "remote", "add", "gitport", url).CombinedOutput(); err != nil {
		// A remote from an earlier init is repointed rather than left stale.
		if out, err := exec.Command("git", "-C", root, "remote", "set-url", "gitport", url).CombinedOutput(); err != nil {
			fmt.Printf("Could not add the gitport remote: %v: %s\n", err, out)
		}
	}

	fmt.Printf("Initialized %s\n", config.Dir(root))
	fmt.Printf("The owner account logs in with %s.\n", userkey.Display(key.Path))
	fmt.Println("Run `gitport start` to launch the server.")

	return nil
}
