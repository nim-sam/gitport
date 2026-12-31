# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.2.0] - 2026-12-31

### Added
- Install with Homebrew on macOS and Linux: `brew install gitport-dev/tap/gitport` (#39).
- Install with Scoop on Windows: `scoop bucket add gitport-dev https://github.com/gitport-dev/scoop-bucket`, then `scoop install gitport` (#40).
- An end-to-end test that runs GitPort with real `git` and `ssh` on the machine itself, and GitHub Actions running it and the unit tests on Linux, macOS and Windows (#38).
- README instructions for installing with `go install`, and a "Why GitPort?" section.
- A social preview image for links to the repository.

### Changed
- GitPort moved to the [gitport-dev](https://github.com/gitport-dev) organization. Install it with `go install github.com/gitport-dev/gitport/cmd/gitport@latest`; the old `github.com/nim-sam/gitport` path stays at v0.1.5. Links to the old address redirect.
- Windows release archives are `.zip` files instead of `.tar.gz`.

### Fixed
- Unit tests failing on Windows (#38).

## [0.1.5] - 2026-12-30

### Added
- Users connected to the dashboard are told "The GitPort server was stopped." when the server shuts down.
- Demo recordings scripted with VHS in `demo/`, re-recorded with `make demos` in a throwaway sandbox that leaves your own SSH keys and `known_hosts` untouched.
- README sections on adding users with invites, access levels, stopping the server, the dashboard's minimum size and keys, pre-built release downloads, and development.

### Changed
- Quitting `gitport start` closes every connected dashboard, so one `ctrl+c` stops the server at once instead of waiting up to 30 seconds for open sessions. Git operations still in progress keep their grace period.
- The README demo GIFs show the current init wizard, server view and dashboard, including invites, sample users' activity and commit diffs, in JetBrainsMono Nerd Font.

### Fixed
- The init wizard and server view losing their bottom border when quitting, with the next message printed in its place.
- Connected users' terminals being left on the dashboard screen when the server stopped.
- Error messages from the CLI not ending with a newline, which put the shell prompt on the same line.
- The README's `git clone` command missing its URL.

## [0.1.4] - 2026-12-29

### Added
- `gitport init` takes the owner's SSH public key from `~/.ssh` (`id_ed25519`, `id_ecdsa` or `id_rsa`, and their `-sk` variants), so the owner can connect from that machine right away. The review step shows which key is used.
- When the host has no SSH key, `gitport init` creates an ed25519 key pair at `~/.ssh/id_ed25519` once the setup is confirmed, with the permissions `ssh-keygen` uses. Existing key files are never overwritten.
- `gitport start` refuses to run while another server is running for the same repository, naming its PID when known. The lock is held by the operating system, so a crashed server never leaves it behind.

### Changed
- The init wizard only asks for the admin's name and email as credentials.
- Startup errors are shown in the status view and printed once it closes, naming the step that failed.

### Fixed
- Two servers on the same repository crashing with `disk I/O error (5898)` as they deleted each other's database journal, including after `.gitport` was deleted and re-initialized while a server was running.
- Startup failures crashing `gitport start` with a raw panic.
- A failed database write while logging crashing the server.

### Removed
- The SSH key prompt from `gitport init`.

## [0.1.3] - 2026-12-29

### Added
- The dashboard stays up to date while it is open: users, invites, commits and logs are reloaded every 2 seconds, so redeemed invites, pushes and new log entries appear without reconnecting. Selections, filters and open pop-ups are kept.
- "New code" button on the Pending Invite pop-up, which replaces a lost or expired invite's code and resets its expiry to 24 hours. The previous code stops working.
- A message asking for a larger terminal when the dashboard is below 100×30, showing the current and required sizes. Only `ctrl+q` works until the terminal is enlarged.

### Changed
- Invite commands target the address the server announces: its `.local` name, or its LAN IP address when the mDNS announcement fails.
- The invite pop-up is built with `New()` like the other dashboard components.

### Fixed
- Invite commands pointing at an unreachable `.local` name on networks without mDNS.
- Pop-up forms and panels being cut off on small terminals such as 80×24.

## [0.1.2] - 2026-12-28

### Added
- One-time invite codes for adding users. An admin invites a user from the dashboard and sends them the `ssh -p <port> invite-XXXX-XXXX@<host>` command; their first connection registers their SSH key, and later logins need no code.
- `Invite` model storing only the SHA-256 of each code, valid for 24 hours and redeemable once.
- Invite pop-up showing the connection command and code once, right after the invite is created.
- Pending invites in the user list with their expiry. `ctrl+e` on one shows its details and lets admins revoke it.
- Rate limit of 5 failed invite attempts per minute per IP address. Issued, redeemed, rejected and revoked invites are recorded in the Logs tab.
- Unit and integration tests for invite codes, redemption and rate limiting.

### Changed
- The user creation form is now "Invite New User": it takes a name, email and access level, and issues an invite instead of creating the user.
- The SSH key field of the user modification form accepts keys up to 4096 characters and rejects keys that cannot be parsed.
- `golang.org/x/crypto` is now a direct dependency.

### Fixed
- User list not filling the height of its panel.
- RSA SSH keys being silently truncated at 512 characters in the user forms.

### Removed
- SSH key input from the user creation form.
- The "Paste with Ctrl+v" hint, which pasted from the server's clipboard rather than the admin's.

## [0.1.1] - 2026-12-25

### Added
- `Sizable` interface implemented by every TUI model through its `Width()` and `Height()` setters.
- `DimensionSpecs` struct that holds the dimensions of every dashboard component and recalculates them on resize.
- `UserSelectionMsg`, announcing the highlighted user to the user detail panel.
- `InputCaptureMsg`, reported by components while they capture typed input (list filtering, editing the server config).
- `UserFormCancellationMsg`, sent when a user form is closed with `esc`.
- End-to-end test (`make test-e2e`) running two hosts on a shared network that clone, push, pull and open the SSH dashboard.

### Changed
- Standardized model sizing: models keep private `width` and `height` fields set through `Width()` and `Height()` methods.
- The dashboard derives component dimensions from `DimensionSpecs` instead of inline calculations.
- Renamed the server overview component to server settings.
- The server settings panel uses a third of the inner width, capped at 50 columns.
- Standardized message types: one `*_msg.go` file per message, private fields with getters, and private constructors returning a `tea.Cmd`. `NavigatorMsg` is now `TabSelectionMsg` and `dialog.SelectionMsg` is now `ButtonSelectionMsg`.
- The dashboard reacts to selection, input capture and pop-up messages instead of polling its components.
- Selection messages reach their panel whichever tab is open, so the commit diff is shown as soon as the Commit History tab opens.
- All pop-ups close through the same path; `esc` now also closes the delete dialog.

### Fixed
- Commit history scrolling becoming progressively slower, caused by selection messages looping endlessly.
- Commit graph exceeding its allotted height at certain terminal widths.
- List filtering never narrowing the user and commit lists.
- Commit history showing the wrong diff while a filter was applied.
- Pop-ups closing on their own after a list filter had been applied.
- `esc` not clearing the user modification form.
- Graph and user detail panels being sized inconsistently with the rest of the dashboard.

### Removed
- Dashboard polling of list filter states and the server settings `Editing()` query.
- The global `esc` handler that reset the dashboard on every tab.

## [0.1.0] - 2026-10-24

### Added
- Git over SSH server functionality.
- SSH-accessible TUI dashboard for user management, commit browsing, and server logs.
- Server overview tab with server status information.
- Commit activity graph visualization.
- Role and tab-based help restrictions with context-specific key bindings.
- mDNS-based LAN discovery for `.local` hostnames.
- Automatic gitport remote configuration on initialization.
- Initialization wizard (`gitport init`) and server startup (`gitport start`).
- Built-in database for user management.
- Non-invasive bare repository serving.
- Self-contained SSH server with built-in TUI dashboard.
- MIT License.

### Changed
- Improved tab navigation and focus management.
- Enhanced styling with truecolor color profile support.
- Updated dependencies.
- Improved role-based access control.

### Fixed
- Tab switching not locking in create or edit states.
- Commit date handling (converted to `time.Time`).

### Removed
- Legacy global keys handling in favor of context-specific help.
- Long help view.
