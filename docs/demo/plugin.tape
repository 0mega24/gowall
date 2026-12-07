Output docs/demo/plugin.gif
Source docs/demo/theme.tape

Hide
Type "source docs/demo/setup.sh" Enter
Type "gowall init" Enter
Sleep 1s
Show

Sleep 500ms
Type "gowall plugin add https://github.com/0mega24/gowall/blob/rewrite/examples/templates/waybar.tmpl --target '$HOME/.config/waybar/gowall.css'" Sleep 500ms Enter
Sleep 3s
Type "gowall plugin list" Sleep 500ms Enter
Sleep 2s
Type "gowall plugin update waybar" Sleep 500ms Enter
Sleep 3s
