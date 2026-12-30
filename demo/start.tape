# Records img/gitport_start_demo.gif. Run from the repository root:
#   demo/record.sh demo/start.tape img/gitport_start_demo.gif

Output "/tmp/gitport-demo-frames-start/"

Set Width 1250
Set Height 700
Set FontFamily "JetBrainsMono Nerd Font Mono"
Set TypingSpeed 60ms

Hide
Type "source demo/setup.sh seeded && demo_ready"
Enter
Wait+Screen@3m /sandbox is ready/
# Someone clones the repository while the server runs
Type `( (sleep 5; git clone -q "ssh://git@localhost:$DEMO_PORT/my-repo.git" "$DEMO/copy") >/dev/null 2>&1 & )`
Enter
Type "clear"
Enter
Sleep 500ms
Show

Sleep 500ms
Type "gitport start"
Enter
Sleep 10s

# One ctrl+c stops the server
Ctrl+C
Sleep 4s

Hide
Type "demo_cleanup"
Enter
Sleep 1s
