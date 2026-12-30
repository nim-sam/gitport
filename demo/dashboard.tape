# Records img/gitport_ssh_demo.gif. Run from the repository root:
#   vhs demo/dashboard.tape

Output img/gitport_ssh_demo.gif

Set Width 1500
Set Height 1000
Set FontSize 18
Set FontFamily "JetBrainsMono Nerd Font Mono"
Set TypingSpeed 60ms

Hide
Type "source demo/setup.sh seeded && demo_server_start && clear && echo ready"
Enter
Wait+Screen@3m /ready/
# Some activity for the dashboard to show
Type `git clone -q "ssh://git@localhost:$DEMO_PORT/my-repo.git" "$DEMO/copy" && clear`
Enter
Sleep 3s
Show

Sleep 500ms
Type "ssh -p 2323 localhost"
Enter
Sleep 4s

# User management
Tab
Sleep 2s
Down
Sleep 600ms
Down
Sleep 600ms
Down
Sleep 1.5s

# Invite a new user
Ctrl+N
Sleep 1.2s
Type "alan"
Sleep 400ms
Down
Type "alan@example.com"
Sleep 400ms
Down
Sleep 500ms
Right
Sleep 800ms
Down
Sleep 800ms
Enter
Sleep 5s
Enter
Sleep 1.5s

# Commit history
Tab
Sleep 2s
Down@500ms 6
Sleep 2.5s

# Logs
Tab
Sleep 3s

Ctrl+Q
Sleep 2s

Hide
Type "demo_cleanup"
Enter
Sleep 1s
