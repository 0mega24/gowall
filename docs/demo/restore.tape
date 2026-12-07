Output docs/demo/restore.gif
Source docs/demo/theme.tape

Hide
Type "source docs/demo/setup.sh" Enter
Type "gowall init --templates alacritty,kitty" Enter
Type "sed -i 's/enabled = .*/enabled = [\"alacritty\", \"kitty\"]/' ~/.config/gowall/config.toml" Enter
Type "gowall apply ~/Pictures/lake.png" Enter
Sleep 1s
Show

Sleep 500ms
Type "gowall restore" Sleep 500ms Enter
Sleep 2s
Sleep 3s
