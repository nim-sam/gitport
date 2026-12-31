# GitPort

<p align="center"> <img src="img/gitport_logo.png" width="300" alt="GitPort  Logo"> </p>

<p align="center">
  <a href="https://golang.org"><img src="https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go&logoColor=white" alt="Go version"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/nim-sam/gitport" alt="License"></a>
  <a href="https://github.com/nim-sam/gitport/releases"><img src="https://img.shields.io/github/v/release/nim-sam/gitport" alt="Latest release"></a>
  <img src="https://img.shields.io/badge/platform-linux%20%7C%20macOS-lightgrey" alt="Platform">
</p>

<p align=center> 
GitPort is a <b> self-hosted Git server </b> designed for local area networks (LANs), making it easy to share and collaborate on Git repositories <b> without relying on external hosting services. </b>
</p>
 
<!-- > * Point GitPort at a Git repository to serve it over SSH. It includes a built-in terminal UI (TUI) dashboard for managing access, browsing commits, and monitoring server activity.

**No separate web server, database, or DNS configuration required.** GitPort uses mDNS to make your server discoverable on the local network. -->

## Features

| Feature | Description |
| --- | --- |
| **Git over SSH** | Clone, fetch, pull, and push repositories over SSH using standard Git tools. |
| **SSH TUI dashboard** | Connect over SSH to manage user access, browse commits, and monitor server logs. |
| **Automatic LAN discovery** | Announces the server over mDNS, allowing other devices on the local network to discover it using a `.local` hostname. |
| **Non-invasive hosting** | Serves a bare repository, keeping your working tree untouched by remote pushes. |
| **Self-contained setup** | No separate web service, database server, or DNS configuration needed. |

## Why GitPort?

GitPort is for sharing a repository with the people on your network in a minute, without setting up a forge. Run `gitport init` and `gitport start` in the repository, send your teammates an invite command, and they clone from `<name>.local`.

| | GitPort | Soft Serve | Gitea / Forgejo | Bare repo over the system's `sshd` | `git daemon` |
| --- | --- | --- | --- | --- | --- |
| **Setup** | Two commands in the repository | `soft serve`, with the admin key in an environment variable | Web installer, database, usually a reverse proxy | System accounts or a shared account with `authorized_keys` | One command |
| **Per-user access** | Invite codes, four access levels | Yes | Yes | Unix permissions | None |
| **Found on the LAN by name** | Yes, over mDNS | No | No | No | No |
| **Interface** | SSH dashboard | SSH dashboard | Web UI | None | None |
| **Repositories per server** | One | Many | Many | Many | Many |
| **Maintained** | Yes | Archived in October 2026 | Yes | | |

Pick a forge such as Gitea or Forgejo if you need a web UI, pull requests, issues or CI, or many repositories behind one server.

---

## Installation

GitPort needs `git` on the machine running the server. Building it yourself also needs Go 1.26 or later.

### Install with Go

``` bash
go install github.com/nim-sam/gitport/cmd/gitport@latest
```

This puts `gitport` in `$(go env GOPATH)/bin`, which should be on your `PATH`. To serve on port 22 without root, grant it the capability once: `sudo setcap 'cap_net_bind_service=+ep' "$(go env GOPATH)/bin/gitport"`.

### Download a release

Pre-built binaries for Linux, macOS and Windows (amd64 and arm64) are attached to every [release](https://github.com/nim-sam/gitport/releases). Extract the archive and put `gitport` somewhere on your `PATH`.

### Build and install

``` bash
git clone https://github.com/nim-sam/gitport.git
cd gitport
make
```

`make` builds GitPort and installs it to `/usr/local/bin` (override with `PREFIX=...`). It uses `sudo` to install the binary and to let it bind port 22 without running as root.

## Getting Started

GitPort is initialized from the root of the Git repository you want to serve. You can create a new repository or use an existing one.

### 1\. Initialize a repository

For a new repository:

``` bash
mkdir my-repo
cd my-repo
git init
```

If you already have a Git repository, simply navigate to its root directory.

``` bash
cd my-repo
```

### 2\. Initialize GitPort

Run the initialization command:

``` bash
gitport init
```

You'll be prompted to configure the server, including its display name, host, port, and the root administrator's name and email. There is no SSH key to paste: the administrator account uses your own public key from `~/.ssh` (`id_ed25519`, `id_ecdsa` or `id_rsa`), so you can connect from this machine right away. If you have no SSH key yet, `gitport init` creates one at `~/.ssh/id_ed25519` once you confirm the setup.

<p align="center"> <img src="img/gitport_init_demo.gif" width="700" alt="GitPort initialization walkthrough"> </p>

 The `gitport init` command will create a `.gitport/` directory inside your repo, storing server configurations and server data.

> [!Caution] 
> Add `.gitport/` to your `.gitignore`. This directory contains GitPort's private SSH host key and user database. Do not commit or share these files.

### 3\. Start the server

From the repository root, run:

``` bash
gitport start
```

GitPort will start serving the repository over SSH and announce its address on startup.

<p align="center"> <img src="img/gitport_start_demo.gif" width="700" alt="Starting the GitPort server"> </p>

Press `ctrl+c` or `ctrl+q` to stop the server. Anyone connected to the dashboard is disconnected with a notice, and git operations still in progress are given time to finish.

Only one server can run for a repository at a time. Running `gitport start` again while a server is up exits with an error naming the running server's PID.

### 4\. Clone the repository

Use the SSH address displayed at startup to access the repository from another machine on your LAN.

For a server running on port `2222`:

``` bash
git clone ssh://git@<name>.local:2222/<repo>.git
```

For a server running on the default SSH port (`22`):

``` bash
git clone git@<name>.local:<repo>.git
```

Replace `<name>` with your GitPort server's hostname and `<repo>` with the repository name.

Once cloned, use Git as usual to fetch, pull, and push changes.

---

## SSH Dashboard

GitPort includes a terminal UI dashboard accessible through SSH. Connect to your server to manage users, browse repository commits, and monitor server activity.

For a server using the default SSH port:

``` bash
ssh <name>.local
```

For a server running on port `2222`:

``` bash
ssh -p 2222 <name>.local
```

> [!Note]
> mDNS works on the local network. If `<name>.local` does not resolve, connect using the server's IP address instead.

<p align="center"> <img src="img/gitport_ssh_demo.gif" width="1000" alt="GitPort SSH terminal dashboard"> </p>

The dashboard needs a terminal of at least 100 × 30 characters, and refreshes on its own while it is open. Press `tab` to switch tabs, `?` for the keys available on each tab, and `ctrl+q` to disconnect.

### Adding users

Nobody can connect until they have an account. To add someone, open the **User Management** tab and press `ctrl+n`:

1. Enter their name, email and access level, then select **Invite**.
2. GitPort shows a one-time command such as `ssh -p 2222 invite-ABCD-EFGH@<name>.local`. Send it to them.
3. When they run it, GitPort registers the SSH key they connected with to their account. From then on they connect and use git with that key like everyone else.

An invite code works once and expires after 24 hours. Only a hash of it is stored, so the code is shown only when it is created. Select a pending invite and press `ctrl+e` to issue a new code or revoke it.

### Access levels

| Level | Clone and pull | Push | Manage users and server settings |
| --- | :---: | :---: | :---: |
| **Read** | ✓ | | |
| **Write** | ✓ | ✓ | |
| **Admin** | ✓ | ✓ | ✓ |
| **Owner** | ✓ | ✓ | ✓ |

The Owner is the account created by `gitport init`. There is one Owner, and other admins cannot edit or remove it.

---

## Development

``` bash
go test ./...   # unit tests
make test-e2e   # two hosts on a private network clone, push, pull and open the dashboard (needs Docker or Podman)
make demos      # re-record the GIFs in img/ (needs vhs, ffmpeg and tmux)
```

The demo recordings are scripted with [VHS](https://github.com/charmbracelet/vhs) in [`demo/`](demo). They run in a throwaway sandbox under `/tmp/gitport-demo` with its own SSH key, so your own keys and `known_hosts` are not touched.
