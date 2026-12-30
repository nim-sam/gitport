# Sourced by the demo tapes, from the repository root, to set up a sandbox:
#
#   source demo/setup.sh [empty|seeded]
#
# It builds GitPort, gives the shell a throwaway HOME with its own SSH key, and
# moves into a repository named my-repo:
#
#   empty    a new, empty git repository, as the init demo needs
#   seeded   a clone of this repository, initialized as a GitPort server on
#            DEMO_PORT with a few accounts, the demo key being the owner's
#
# Nothing outside the sandbox is touched: ssh and git use the sandbox key and
# never record the demo server's host key.

DEMO_ROOT=$(pwd)
# A fixed, short path, since GitPort prints it in the recordings
DEMO=/tmp/gitport-demo
rm -rf "$DEMO" && mkdir -p "$DEMO" || return 1
DEMO_PORT=2323
export DEMO DEMO_PORT

go build -o "$DEMO/bin/gitport" ./cmd/gitport &&
	go build -o "$DEMO/bin/seed" ./test/e2e/seed || return 1

export HOME="$DEMO/home"
export PATH="$DEMO/bin:$PATH"
export GIT_CONFIG_GLOBAL="$DEMO/gitconfig"
git config --global user.name "Ada"
git config --global user.email "ada@example.com"
git config --global init.defaultBranch main

mkdir -p -m 700 "$HOME/.ssh"
ssh-keygen -q -t ed25519 -N "" -C "ada@devbox" -f "$HOME/.ssh/id_ed25519"

cat >"$DEMO/ssh_config" <<EOF
Host *
	IdentityFile $HOME/.ssh/id_ed25519
	IdentitiesOnly yes
	StrictHostKeyChecking no
	UserKnownHostsFile /dev/null
	LogLevel ERROR
EOF
alias ssh='ssh -F "$DEMO/ssh_config"'
export GIT_SSH_COMMAND="ssh -F $DEMO/ssh_config"

# demo_commit commits the staged and tracked changes as the given user.
demo_commit() {
	git -c user.name="$1" -c user.email="$1@example.com" commit -q -a -m "$2"
}

if [ "${1:-empty}" = "seeded" ]; then
	git clone -q "$DEMO_ROOT" "$DEMO/my-repo"
	for name in grace linus margaret; do
		ssh-keygen -q -t ed25519 -N "" -C "$name@laptop" -f "$DEMO/$name"
	done

	# History the sample users wrote before the server was set up. The
	# dashboard ties commits to accounts by author name.
	(
		cd "$DEMO/my-repo" || exit 1
		mkdir -p docs
		cat >docs/FAQ.md <<'FAQ'
# FAQ

## Does GitPort need internet access?

No. Everything stays on your local network: clients find the server
through mDNS and talk to it over SSH.

## Can I serve more than one repository?

Run one GitPort server per repository, each on its own port.
FAQ
		git add docs/FAQ.md
		demo_commit margaret "Added an FAQ"

		sed -i 's/^## Can I serve more than one repository?$/## Can several repositories be served at once?/' docs/FAQ.md
		demo_commit margaret "Reworded the FAQ"

		cat >>docs/FAQ.md <<'FAQ'

## How do I add someone?

Open the dashboard, go to User Management and press ctrl+n. Send them
the invite command GitPort shows.
FAQ
		demo_commit ada "Explained invites in the FAQ"
	) || return 1
	seed -root "$DEMO/my-repo" -name devbox -port "$DEMO_PORT" \
		-user "ada|owner|$HOME/.ssh/id_ed25519.pub" \
		-user "grace|admin|$DEMO/grace.pub" \
		-user "linus|readwrite|$DEMO/linus.pub" \
		-user "margaret|readonly|$DEMO/margaret.pub" || return 1
else
	git init -q "$DEMO/my-repo" || return 1
fi

cd "$DEMO/my-repo" || return 1

# demo_as runs a git command as a sample user, connecting with their key.
demo_as() {
	local name=$1
	shift
	GIT_SSH_COMMAND="ssh -F /dev/null -i $DEMO/$name -o IdentitiesOnly=yes -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null -o LogLevel=ERROR" "$@"
}

# demo_activity has the sample users use the running server: grace and linus
# each push a commit, and everyone fetches.
demo_activity() {
	local url="ssh://git@localhost:$DEMO_PORT/my-repo.git" dir

	for name in grace linus margaret; do
		demo_as "$name" git clone -q "$url" "$DEMO/$name-copy" || return 1
	done

	dir="$DEMO/grace-copy"
	cat >"$dir/CONTRIBUTING.md" <<'GUIDE'
# Contributing

Thanks for helping out! A few things make reviews quicker.

## Before you start

- Open an issue describing the change, unless it is a small fix.
- Check the open issues and milestones so work is not duplicated.

## Making changes

1. Branch from `main`.
2. Keep each commit to one change, with a short message that says what
   it does.
3. Run `gofmt`, `go vet ./...` and `go test ./...` before pushing.
4. For changes to the dashboard, check it at the minimum terminal size
   of 100 x 30.

## Testing across machines

`make test-e2e` starts two hosts on a private network and has them
clone, push, pull and open the dashboard. It needs Docker or Podman.

## Recording the demos

The GIFs in `img/` come from the tapes in `demo/`. Run `make demos`
after changing anything they show.

## Releases

Releases are cut from `main` by the maintainers. Each one has a
milestone, and its changes are listed in `CHANGELOG.md`.
GUIDE
	git -C "$dir" add CONTRIBUTING.md &&
		(cd "$dir" && demo_commit grace "Added a contributing guide") &&
		demo_as grace git -C "$dir" push -q origin HEAD || return 1

	dir="$DEMO/linus-copy"
	demo_as linus git -C "$dir" pull -q --rebase &&
		sed -i 's/clients find the server/clients find the server automatically/' "$dir/docs/FAQ.md" &&
		(cd "$dir" && demo_commit linus "Clarified server discovery in the FAQ") &&
		demo_as linus git -C "$dir" push -q origin HEAD || return 1

	demo_as margaret git -C "$DEMO/margaret-copy" pull -q
}

# demo_server_start runs `gitport start` in a detached tmux session, which
# gives it the terminal it needs, and waits until it accepts connections.
demo_server_start() {
	tmux -L gitport-demo new-session -d -x 120 -y 40 "gitport start"
	for _ in $(seq 50); do
		(exec 3<>"/dev/tcp/127.0.0.1/$DEMO_PORT") 2>/dev/null && return 0
		sleep 0.2
	done
	return 1
}

# demo_ready clears the screen and says the sandbox is ready. The tapes wait
# for that message, which is never part of a command they type.
demo_ready() {
	clear
	echo "The sandbox is ready."
}

# demo_cleanup stops the demo server and removes the sandbox.
demo_cleanup() {
	tmux -L gitport-demo kill-server 2>/dev/null
	cd "$DEMO_ROOT" && rm -rf "$DEMO"
}
