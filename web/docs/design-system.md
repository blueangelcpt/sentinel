# Design system

## Principles

1. **Healthy is quiet.** Normal readings are neutral text on neutral meters. Amber and red appear only when someone should act.
2. **Every temperature carries its own limits.** The small scale under a temperature ends at that sensor's critical limit, with a notch at its warning limit. A 70 °C processor sits mid-scale; a 70 °C mechanical disk is off the end.
3. **Same place, every card.** Label, value, meter, trace, detail, temperature. The temperature column lines up down the page.
4. **Three questions, three signals.** Can we reach it (connectivity), is it within limits (health), can this be measured (availability).
5. **Never colour alone.** Warning is a triangle, critical an octagon, offline a cross, stale a half disc, sleeping a moon, maintenance a diamond.

## Brand

The Prismatic Fold, supplied artwork in `src/assets/brand/`. The owner's guide is `docs/brand-guide.md`; it wins over this file.

| Where | Artwork |
| --- | --- |
| Navigation, expanded | Horizontal, 168px wide |
| Navigation, collapsed | Fold, 30px |
| Full-screen monitor | Flat mark, 24px |
| First run | Horizontal, 300px, with the tagline |
| Loading | Fold, 72px |
| Browser tab, touch and app icons | `public/` |

`BrandMark` picks the flat drawing at 24px and below. The glass stays in the logo: interface surfaces are flat.

## Colour

Source: `src/styles/tokens.scss`. Ratios are against `--surface` / `--surface-3`, the lightest background text sits on.

| Token | Value | Use | Contrast |
| --- | --- | --- | --- |
| `--bg`, `--nav` | `#02081b` midnight | App background, navigation, behind the logo | |
| `--surface` | `#101927` | Panels, cards | |
| `--surface-2` | `#16233a` | Table headers, hover | |
| `--surface-3` | `#1c2b41` | Menus, selected items | |
| `--line` | `#24344c` | Hairlines | decorative |
| `--line-strong` | `#68809c` | Field outlines | 4.33 / 3.50 |
| `--text` | `#f9fcff` frost | Values, names | 17.13 / 13.86 |
| `--text-2` | `#abbbd0` muted | Labels | 9.03 / 7.31 |
| `--text-3` | `#8c9db4` | Units, notes | 6.38 / 5.16 |
| `--accent` | `#19affa` sky | Selection, links, traces | 7.19 / 5.81 |
| `--focus` | `#a6e8ff` ice | Keyboard focus | above 10 |
| `--action` | `#124fff` cobalt | Primary buttons, white text | 5.85 |
| `--ok` | `#34d399` | Small marks only | 9.18 / 7.42 |
| `--warn` | `#fbbf24` | Warning | 10.57 / 8.55 |
| `--crit` | `#f87171` | Critical text and marks | 6.38 / 5.16 |
| `--crit-solid` | `#b4232a` | Critical temperature fill, white text | 6.53 |
| `--off` | `#9eadc3` | Unreachable machines | 7.74 / 6.27 |
| `--maint` | `#c4a7ff` | Maintenance | 8.67 / 7.01 |

Chart series use `--s1` to `--s6` in fixed order. Neighbouring pairs were checked for colour-vision deficiency on `--surface`. Six series is the limit per chart.

## Type

Inter for words, IBM Plex Mono for measurements, both bundled. Weights 400, 500 and 600.

| Token | Size | Use |
| --- | --- | --- |
| `--fs-xs` | 11px | Secondary notes, axis labels |
| `--fs-s` | 12px | Labels, table headers |
| `--fs-m` | 13px | Body, readings |
| `--fs-l` | 15px | Machine names, key figures |
| `--fs-xl` | 18px | Page subject |

Units are smaller and dimmer than values. Numbers reserve a fixed width, so updates never move neighbours.

## Space, shape, motion

- 8px grid with 4px steps: `--sp1` 4, `--sp2` 8, `--sp3` 12, `--sp4` 16, `--sp5` 24.
- Radii 4, 6 and 8px. Meters stay square.
- 1px borders. No shadows, no gradients.
- 150ms for hover and disclosure. Readings never animate. Reduced motion removes the rest.

## Scale

Write px in SCSS; the build converts it to rem (`pxToRem` in `vite.config.ts`). At 3200px and wider the root grows to 137.5 %, so a 4K panel at 100 % scaling stays readable.

| Width | Overview |
| --- | --- |
| 3840 and 2560 | 4 or 5 columns, with fleet trends below |
| 1920 | 3 columns comfortable, 4 compact |
| 1366 | 2 columns, icon-only navigation, narrower table columns |
| under 700 | 1 column, bottom navigation |

## States

| State | How it looks |
| --- | --- |
| Offline, sleeping, stale | Dashed outline, dimmed values, time of last contact |
| Not supported, no permission, missing dependency, read error | Em dash with a short reason and a broken scale. Never `0` |
| A real zero | `0` with its unit |
| Server connection lost | Amber banner, colour drained, time struck through, values held |
| Missing history | A gap in the line |
