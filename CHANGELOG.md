# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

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
