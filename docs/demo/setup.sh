# Sourced (hidden) at the start of each tape, from the repo root. A scratch HOME and XDG folders,
# so a recording never reads or writes the real config.
export HOME=/tmp/gowall-demo
rm -rf "$HOME"
mkdir -p "$HOME/Pictures"
export XDG_CONFIG_HOME="$HOME/.config" XDG_CACHE_HOME="$HOME/.cache"
export XDG_STATE_HOME="$HOME/.local/state" XDG_DATA_HOME="$HOME/.local/share"
cp docs/demo/wallpapers/*.png "$HOME/Pictures/"
mkdir -p "$XDG_DATA_HOME/gowall" && cp -r examples "$XDG_DATA_HOME/gowall/examples" # as a package installs them
cd "$HOME" || return
unset PROMPT_COMMAND
PS1='\[\e[34m\]~\[\e[0m\] $ '
clear
