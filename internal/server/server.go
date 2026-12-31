package server

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/ssh"
	"github.com/charmbracelet/wish"
	"github.com/charmbracelet/wish/activeterm"
	wishbubbletea "github.com/charmbracelet/wish/bubbletea"
	"github.com/charmbracelet/wish/logging"
	"github.com/charmbracelet/wish/recover"
	"github.com/go-git/go-git/v5"
	"github.com/muesli/termenv"

	"github.com/gitport-dev/gitport/internal/config"
	"github.com/gitport-dev/gitport/internal/logger"
	"github.com/gitport-dev/gitport/internal/mdns"
	"github.com/gitport-dev/gitport/internal/repository"
	"github.com/gitport-dev/gitport/internal/util"
	"github.com/gitport-dev/gitport/ui/ssh_tui/dashboard"
)

const (
	// Defaults used when Host and/or Port are left empty on the Server
	defaultHost = "0.0.0.0"
	defaultPort = "22"

	// Number of most recent commits handed to the dashboard
	commitLimit = 30

	// Grace period for in-flight sessions on shutdown
	shutdownTimeout = 30 * time.Second

	// Terminal geometry assumed when a session reports no usable PTY
	fallbackWidth  = 80
	fallbackHeight = 24
)

type Server struct {
	Root string
	Name string
	Repo *git.Repository
	Host string
	Port string

	// dialHost is the address clients reach the server at: the announced
	// mDNS name, or the LAN IP when announcing failed. Run sets it before
	// wiring the dashboard, which builds invite commands from it.
	dialHost string

	// stopping is closed when the server begins shutting down, so open
	// dashboards can quit instead of holding the shutdown open.
	stopping <-chan struct{}

	// Ready, when non-nil, is closed once the TCP listener is bound and the
	// server is accepting connections. It lets a caller (such as the start TUI)
	// tell "listening" apart from "still starting". Run closes it at most once,
	// so a Server is intended to be served a single time.
	Ready chan struct{}
}

// New builds a Server for the repository rooted at root from persisted
// configuration.
//
// Opening git is best-effort: a repository without commits, or a directory
// with no .git at all, still yields a usable server, it simply has no history
// to display. The display name falls back to the repository directory's name
// so an unset config still announces something meaningful over mDNS.
func New(root string, cfg config.Config) Server {
	repo, err := git.PlainOpen(root)
	if err != nil {
		repo = nil
	}

	name := cfg.DisplayName
	if name == "" {
		name = filepath.Base(root)
	}

	return Server{
		Root: root,
		Repo: repo,
		Name: name,
		Host: cfg.Host,
		Port: cfg.Port,
	}
}

// Start runs the server until the process receives SIGINT/SIGTERM. It is a
// convenience wrapper around Run for callers that do not manage a context.
func (s Server) Start() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	return s.Run(ctx)
}

// Run serves GitPort over ssh via Wish until ctx is cancelled or the listener
// fails. The server is also announced on the local network via mDNS as
// <repo>.local.
//
// Blocks until the listener exits or ctx is done, at which point in-flight
// sessions are given shutdownTimeout to drain. Ready, when set, is closed after
// the listener binds successfully.
func (s Server) Run(ctx context.Context) error {

	// Enforcing truecolor profileeeee
	lipgloss.SetColorProfile(termenv.TrueColor)

	host, port := s.Host, s.Port
	if host == "" {
		host = defaultHost
	}
	if port == "" {
		port = defaultPort
	}

	hostKeyPath, err := s.hostKeyPath()
	if err != nil {
		return err
	}

	address := net.JoinHostPort(host, port)

	// mDNS needs a concrete IP to publish. "0.0.0.0" is a bind address, not
	// something a client can dial, and a hostname can't be announced as an
	// A record, so fall back to the detected LAN address in both cases.
	announceIP := host
	if announceIP == defaultHost || net.ParseIP(announceIP) == nil {
		announceIP = util.GetLocalIP()
	}

	// Announce <repo>.local. Failure is non-fatal: the server still works by
	// IP. On error Announce returns no-op refresh/cleanup funcs, so the defer
	// is safe either way.
	dialHost, refreshMDNS, stopMDNS, err := mdns.Announce(s.Name, port, announceIP)
	if err != nil {
		logger.Warn("mDNS announce failed, serving by IP only", "err", err)
		dialHost = announceIP
		refreshMDNS = func() {}
	}
	defer stopMDNS()

	// Re-announce on every client connection. zeroconf never answers host
	// lookups, so refreshing on activity (alongside the keepalive inside
	// Announce) keeps the alias resolvable. It is added last so it runs before
	// any other middleware and thus for git sessions as well as the TUI.
	refreshOnConnect := func(next ssh.Handler) ssh.Handler {
		return func(sess ssh.Session) {
			refreshMDNS()
			next(sess)
		}
	}

	s.dialHost = dialHost
	s.stopping = ctx.Done()

	// A dashboard never ends on its own, so a graceful shutdown would wait out
	// its full timeout. Tell the user why their dashboard closed.
	stoppedNotice := func(next ssh.Handler) ssh.Handler {
		return func(sess ssh.Session) {
			next(sess)
			select {
			case <-s.stopping:
				// The client terminal is raw, so the line ends with \r\n
				wish.Print(sess, "The GitPort server was stopped.\r\n")
			default:
			}
		}
	}

	connect := "ssh " + dialHost
	if port != "22" {
		connect = fmt.Sprintf("ssh -p %s %s", port, dialHost)
	}

	srv, err := wish.NewServer(
		wish.WithAddress(address),
		wish.WithHostKeyPath(hostKeyPath),
		wish.WithVersion("GitPort"),
		wish.WithPublicKeyAuth(s.authorize),
		wish.WithBanner(fmt.Sprintf("GitPort is served over ssh. Connect with: %s. Type 'exit' to disconnect.", connect)),
		wish.WithMiddleware(
			wishbubbletea.MiddlewareWithProgramHandler(s.dashboardProgram, termenv.Ascii),
			stoppedNotice,
			activeterm.Middleware(), // Bubble Tea apps usually require a PTY.
			s.gitMiddleware(),       // Serve git over the same endpoint; non-git sessions fall through to the TUI.
			s.inviteMiddleware(),    // Register the key of a client that connected with an invite code.
			logging.Middleware(),
			recover.Middleware(), // Keep a panicking session from taking the server down.
			refreshOnConnect,     // Re-announce mDNS for every inbound session.
		),
	)
	if err != nil {
		return fmt.Errorf("could not start server: %w", err)
	}

	// Bind explicitly rather than through ListenAndServe so callers can observe
	// the moment the listener is up.
	ln, err := net.Listen("tcp", address)
	if err != nil {
		if errors.Is(err, syscall.EACCES) {
			return fmt.Errorf("cannot bind %s: permission denied. Grant CAP_NET_BIND_SERVICE "+
				"(systemd AmbientCapabilities or `setcap 'cap_net_bind_service=+ep' <binary>`), "+
				"or redirect 22 to a high port: %w", address, err)
		}
		if errors.Is(err, syscall.EADDRINUSE) {
			return fmt.Errorf("%s is already in use (is the system sshd still on port %s?): %w", address, port, err)
		}
		return fmt.Errorf("could not start server: %w", err)
	}

	if s.Ready != nil {
		close(s.Ready)
	}

	logger.Info("Starting GitPort server",
		"listen", address,
		"connect", connect,
		"clone", s.CloneAddress(),
		"host_key", hostKeyPath,
	)

	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.Serve(ln)
	}()

	select {
	case err := <-errCh:
		if err != nil && !errors.Is(err, ssh.ErrServerClosed) {
			return fmt.Errorf("could not start server: %w", err)
		}
		return nil

	case <-ctx.Done():

		logger.Info("Stopping GitPort server")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()

		if err := srv.Shutdown(shutdownCtx); err != nil && !errors.Is(err, ssh.ErrServerClosed) {
			return fmt.Errorf("could not stop server: %w", err)
		}
		return nil
	}
}

// dashboardProgram runs a dashboard for the session, and quits it when the
// server stops so the user gets their terminal back cleanly and the shutdown
// only waits on git operations still in progress.
func (s Server) dashboardProgram(sess ssh.Session) *tea.Program {
	m, opts := s.dashboardHandler(sess)
	p := tea.NewProgram(m, append(opts, wishbubbletea.MakeOptions(sess)...)...)

	go func() {
		select {
		case <-s.stopping:
			p.Quit()
		case <-sess.Context().Done():
		}
	}()

	return p
}

// dashboardHandler wires a freshly loaded dashboard to every inbound ssh
// session. A new model per session is required: tea.Model is a value type and
// bubbletea mutates no shared state across programs.
//
// The session's PTY dimensions are passed down explicitly. Bubble Tea cannot
// detect the size of a remote terminal, and wish's middleware only emits
// tea.WindowSizeMsg for resizes that happen *after* the program starts, so
// without this the first frame would be laid out at zero size.
func (s Server) dashboardHandler(sess ssh.Session) (tea.Model, []tea.ProgramOption) {

	pty, _, ok := sess.Pty()

	width, height := fallbackWidth, fallbackHeight
	if ok && pty.Window.Width > 0 && pty.Window.Height > 0 {
		width, height = pty.Window.Width, pty.Window.Height
	}

	// Reload per session so the dashboard always reflects current repo and
	// database state rather than a snapshot taken at startup. Commits (with
	// their diffs) are read from the database populated by InitCommits.
	users := repository.UserRepo.Load()
	invites := repository.OpenInvites()
	commits := repository.LoadCommitsNewestFirst()
	logs := repository.LogRepo.Load()

	// The authorized user drives what the dashboard lets this session do. When
	// the key cannot be resolved, the zero user is passed so the dashboard fails
	// closed to read-only.
	current, ok := s.authenticatedUser(sess)
	logger.Info("ssh session opened", "user", userName(current, ok))
	if ok {
		recordLogin(current)
	}

	d := dashboard.New(users, invites, commits, logs, width, height, current)

	port := s.Port
	if port == "" {
		port = defaultPort
	}
	d.SetEndpoint(s.inviteHost(), port)

	return d, []tea.ProgramOption{tea.WithAltScreen()}
}

// inviteHost returns the host invite commands should target: the address Run
// announced (the mDNS name, or the LAN IP when mDNS failed), falling back to
// the mDNS name before Run has set it.
func (s Server) inviteHost() string {
	if s.dialHost != "" {
		return s.dialHost
	}
	return mdns.Label(s.Name) + ".local"
}

// hostKeyPath returns the path to the server's SSH host key. The containing
// directory is created if absent, since wish only generates the key itself and
// fails outright when the parent directory does not exist.
func (s Server) hostKeyPath() (string, error) {
	dir := filepath.Join(s.Root, ".gitport")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", fmt.Errorf("could not create %s: %w", dir, err)
	}
	return filepath.Join(dir, "id_ed25519"), nil
}
