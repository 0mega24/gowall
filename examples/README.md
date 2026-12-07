# Examples

Example templates and configs for gowall. Packages install this folder to
`/usr/share/gowall/examples`. `gowall init` copies the ones you pick into
`$XDG_CONFIG_HOME/gowall`; from then on they are your files, and deleting one removes it.

Nothing here is built into the binary. `templates/` has colour files for Alacritty, kitty,
Ghostty, foot, rofi, Waybar, GTK 3/4, and POSIX shells. Each template header gives a suggested
target and the line to add to the app config. Plugin targets must come from your config.

GTK uses one colour file for both versions: import `gtk-3.0/gowall.css` from GTK 3 and 4.
The shell file exports `GOWALL_BG`, `GOWALL_FG`, and `GOWALL_COLOR0` through `GOWALL_COLOR15`.
