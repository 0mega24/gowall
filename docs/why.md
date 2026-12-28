# Why gowall

A theme from gowall keeps its meaning when the wallpaper changes: the red slot gets the colour of
the image that suits red best.

A themer that takes the most common colours of an image and puts them in the slots in order can
give a theme where red is grey, text has no contrast, or two slots look the same. gowall instead
matches colours to slots. Your config sets a reference colour for each slot.

## How the colours are made

1. Extract candidate colours from the image.
2. Merge the candidates that look almost the same.
3. Match each slot to a candidate, with the smallest total distance to the references.
4. Pull each colour towards its reference. A guard keeps the hue of the six hue slots from
   passing into the range of a neighbour in this step.
5. Apply your changes to all slots, then to single slots.
6. Make the bright slots and the named extra colours that derive from a slot.
7. Move lightness until the minimum contrast is met.
8. Set pinned colours exactly.

gowall makes a dark and a light variant. Where it cannot meet a limit, for example contrast or the
distance between two hue slots, it says so in a warning.

## What it does to your files

- `gowall apply` writes the files of all enabled templates in one run, with backups and a journal.
  [`gowall restore`](quick-start.md#undo-it) puts the previous files back.
- [`gowall tui`](workshop.md) shows each change to the config on the wallpaper at once.
- [Plugins](plugins.md) from GitHub are pinned to a commit and a SHA-256. `apply` never downloads.
