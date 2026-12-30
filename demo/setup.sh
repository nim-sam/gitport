# Sourced by the demo tapes, from the repository root, to set up a sandbox:
#
#   source demo/setup.sh [empty|seeded]
#
# It builds GitPort, gives the shell a throwaway HOME with its own SSH key, and
# moves into a repository named my-repo:
#
#   empty    a new, empty directory (the init demo runs `git init` itself)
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

if [ "${1:-empty}" = "seeded" ]; then
	git clone -q "$DEMO_ROOT" "$DEMO/my-repo"
	for name in grace linus margaret; do
		ssh-keygen -q -t ed25519 -N "" -C "$name@laptop" -f "$DEMO/$name"
	done
	seed -root "$DEMO/my-repo" -name devbox -port "$DEMO_PORT" \
		-user "ada|owner|$HOME/.ssh/id_ed25519.pub" \
		-user "grace|admin|$DEMO/grace.pub" \
		-user "linus|readwrite|$DEMO/linus.pub" \
		-user "margaret|readonly|$DEMO/margaret.pub" || return 1
else
	mkdir "$DEMO/my-repo"
fi

cd "$DEMO/my-repo" || return 1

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

# demo_cleanup stops the demo server and removes the sandbox.
demo_cleanup() {
	tmux -L gitport-demo kill-server 2>/dev/null
	cd "$DEMO_ROOT" && rm -rf "$DEMO"
}
