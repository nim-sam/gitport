# Records img/gitport_init_demo.gif. Run from the repository root:
#   demo/record.sh demo/init.tape img/gitport_init_demo.gif

Output "/tmp/gitport-demo-frames-init/"

Set Width 1100
Set Height 680
Set FontFamily "JetBrainsMono Nerd Font Mono"
Set TypingSpeed 60ms

Hide
Type "source demo/setup.sh empty && demo_ready"
Enter
Wait+Screen@3m /sandbox is ready/
Type "clear"
Enter
Sleep 500ms
Show

Sleep 500ms
Type "gitport init"
Enter
Sleep 2s

# Display name
Type "devbox"
Sleep 600ms
Enter
Sleep 1.2s

# Bind address keeps its default
Enter
Sleep 1.2s

# Port
Type "2222"
Sleep 600ms
Enter
Sleep 1.2s

# Admin name and email: the admin's SSH key is taken from ~/.ssh
Type "Ada"
Sleep 600ms
Enter
Sleep 1s
Type "ada@example.com"
Sleep 600ms
Enter

# Review, then save
Sleep 4s
Enter
Sleep 5s

Hide
Type "demo_cleanup"
Enter
Sleep 1s
