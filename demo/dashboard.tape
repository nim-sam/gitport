# Records img/gitport_ssh_demo.gif. Run from the repository root:
#   demo/record.sh demo/dashboard.tape img/gitport_ssh_demo.gif

Output "/tmp/gitport-demo-frames-dashboard/"

Set Width 1500
Set Height 1000
Set FontSize 18
Set FontFamily "JetBrainsMono Nerd Font Mono"
Set Framerate 25
Set TypingSpeed 60ms

Hide
# The sample users clone, push and pull before the recording starts
Type "source demo/setup.sh seeded && demo_server_start && demo_activity && demo_ready"
Enter
Wait+Screen@3m /sandbox is ready/
Type "clear"
Enter
Sleep 500ms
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

# Commit history: open grace's commit and scroll through its diff
Tab
Sleep 2s
Down
Sleep 1.2s
Enter
Sleep 1s
Down@250ms 14
Sleep 1.5s
Up@250ms 4
Sleep 1s
Enter
Sleep 1s
Down@500ms 3
Sleep 2s

# Logs
Tab
Sleep 3s

Ctrl+Q
Sleep 2s

Hide
Type "demo_cleanup"
Enter
Sleep 1s
