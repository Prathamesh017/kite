# Run from the repository root with VHS, Python 3 and a working .env.
# The demo build lowers the compaction settings without changing production.
Output assets/demo-v2.gif

Require go
Set Shell "bash"
Set Width 1800
Set Height 1100
Set FontSize 18
Set Padding 10
Set TypingSpeed 35ms

Hide
Type "export KITE_DEMO_DIR=$(mktemp -d /private/tmp/kite-demo.XXXXXX); unset NO_COLOR; export COLORTERM=truecolor; bash assets/demo-v2/build.sh $KITE_DEMO_DIR; export PATH=$KITE_DEMO_DIR:$PATH; export PS1='kite $ '; clear"
Enter
Sleep 5s
Show

Type "kite"
Enter
Wait+Screen@60s /Ask KITE anything/
Type "I'm planning a Japan trip. Which cities would you recommend? Keep it brief."
Enter
Wait+Screen@120s /> kite/
Sleep 2s
Type "Let's choose Tokyo, Kyoto and Osaka."
Enter
Wait+Screen@120s /> kite[\s\S]*> kite/
Sleep 2s
Type "Thanks, that's all for now."
Enter
Wait+Screen@180s /> kite[\s\S]*> kite[\s\S]*> kite/
Sleep 3s
Ctrl+C
Wait+Screen@60s /kite \$\s*$/
Sleep 3s
Type "kite"
Enter
Wait+Screen@60s /Ask KITE anything/
Type "What cities did we choose for my Japan trip?"
Enter
Wait+Screen@120s /> kite/
Sleep 7s
