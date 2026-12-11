# Refinery icon

Selected icon: **Hardware hammer** (Google Material Icons, Apache 2.0) on a
circle Brass Foundry gradient background, with padding `16` to match the
Watchbook visual size.

- Source: [`source.svg`](source.svg)
- Generated preview: [`icon.svg`](icon.svg)
- 512px PNG: [`icon-512.png`](icon-512.png)

Regenerate the web and UI icons:

```sh
./generate.sh
```

`generate.sh` uses `luma` from `PATH`, or `LUMA=/path/to/luma`, and falls back to
`nix run github:nanoteck137/luma`.

It writes generated assets to `dist/refinery-icons` (gitignored), then copies
the web icons into `web/static` and the selected UI assets back into this
directory.

Gradient: `#fde68a → #d97706 → #78350f`, angle `45`, circle shape, padding `16`,
shadow.
