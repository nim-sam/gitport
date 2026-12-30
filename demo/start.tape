# Records img/gitport_start_demo.gif. Run from the repository root:
#   vhs demo/start.tape

Output img/gitport_start_demo.gif

Set Width 1250
Set Height 700
Set FontFamily "JetBrainsMono Nerd Font Mono"
Set TypingSpeed 60ms

Hide
Type "source demo/setup.sh seeded && clear && echo ready"
Enter
Wait+Screen@3m /ready/
# Someone clones the repository while the server runs
Type `( (sleep 5; git clone -q "ssh://git@localhost:$DEMO_PORT/my-repo.git" "$DEMO/copy") >/dev/null 2>&1 & )`
Enter
Type "clear"
Enter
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
