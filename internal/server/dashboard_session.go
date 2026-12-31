package server

import (
	"fmt"

	"github.com/charmbracelet/ssh"
	"github.com/charmbracelet/wish"
)

// Git requests have already been handled by gitMiddleware.
func dashboardSession(connect string) wish.Middleware {
	return func(next ssh.Handler) ssh.Handler {
		return func(sess ssh.Session) {
			_, _, terminal := sess.Pty()
			if hint := dashboardHint(sess.Command(), terminal, connect); hint != "" {
				wish.Println(sess, hint)
				_ = sess.Exit(1)
				return
			}
			next(sess)
		}
	}
}

func dashboardHint(command []string, terminal bool, connect string) string {
	if len(command) > 0 {
		return fmt.Sprintf("Unknown GitPort command %q. Open the dashboard with %s", command[0], connect)
	}
	if !terminal {
		return "The GitPort dashboard needs an interactive terminal. Open it with " + connect
	}
	return ""
}
