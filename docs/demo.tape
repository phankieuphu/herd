# Record a 20-second demo GIF for herd using Charm's VHS:
#   brew install vhs
#   vhs docs/demo.tape
#
# Tip: Run this inside a throwaway git repo with a couple of presets or
# real agent CLIs installed so the sidebar lights up naturally.

Output docs/images/demo.gif

Set FontSize 14
Set Width 1280
Set Height 760
Set Theme "Catppuccin Mocha"
Set Padding 16
Set TypingSpeed 45ms

# 1. Start a multi-agent race on the same prompt
Type "herd race -a claude,codex,gemini -n fix-auth 'fix login race condition'"
Enter
Sleep 2.5s

# 2. Open the herd command center
Type "herd"
Enter
Sleep 2.5s

# 3. Navigate the sidebar and preview agents
Down
Sleep 1s
Down
Sleep 1s

# 4. Jump to the next agent that needs approval and approve in one key
Tab
Sleep 1.2s
Type "a"
Sleep 1.5s

# 5. Review the diff popup
Type "d"
Sleep 2s
Type "q"
Sleep 1s

# 6. Detach cleanly (all agents keep running in tmux)
Type "q"
Sleep 1.5s
