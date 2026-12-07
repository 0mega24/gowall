Output docs/demo/apply.gif
Source docs/demo/theme.tape

Hide
Type "source docs/demo/setup.sh" Enter
Type "gowall init --templates alacritty,kitty" Enter
Type "sed -i 's/enabled = .*/enabled = [\"alacritty\", \"kitty\"]/' ~/.config/gowall/config.toml" Enter
Sleep 1s
Show

Sleep 500ms
Type "gowall apply -n ~/Pictures/lake.png" Sleep 500ms Enter
Sleep 2s
Type "gowall apply ~/Pictures/lake.png" Sleep 500ms Enter
Sleep 2s
Sleep 3s
