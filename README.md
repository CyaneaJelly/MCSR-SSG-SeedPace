# MCSR SSG SeedPace

Live split times for Minecraft set-seed (SSG) speedruns, for OBS overlays.

Reads SpeedRunIGT's local files. Two output options: per-stage `.txt` files, or a built-in web overlay.

## Features

- Five split stages: enter nether / bastion / stronghold / end / finish
- Current seed, shown with its numeric value and name
- Minecraft item icon for the seed and every stage
- Built-in web overlay at `http://127.0.0.1:8787` with a translucent dark background

## Files

On first run it creates a `seedpace/` folder next to the exe:

| File | Stage |
| --- | --- |
| `seed.txt` | Current seed |
| `enter_nether.txt` | Enter nether |
| `enter_bastion.txt` | Enter bastion |
| `enter_stronghold.txt` | Enter stronghold |
| `enter_end.txt` | Enter end |
| `finish.txt` | Credits |

Times default to IGT (`M:SS.mmm`). Resetting into a new world clears the five stage files; the seed file only changes when the seed changes.

## Usage

Download the exe from [Releases](../../releases) and run it. No Go or any runtime needed — the exe is self-contained. It finds your current instance from `latest_world.json`, so it works across instances with no config.

Two Windows builds:

- `seedpace-windows-amd64.exe` — English
- `seedpace-windows-amd64-zh.exe` — Chinese (seed names and console text)

To change defaults, copy `config.example.json` to `config.json`:

| Key | Default | Notes |
| --- | --- | --- |
| `speedrunigt_dir` | `~/speedrunigt` | Where `latest_world.json` lives |
| `atum_config` | auto | Atum config path |
| `setspawn_config` | auto | SetSpawn config path |
| `output_dir` | `seedpace` | Where the txt files go |
| `time_mode` | `igt` | `igt` or `rta` |
| `clear_on_reset` | `true` | Clear stage files on reset |
| `web_enabled` | `true` | Start the web overlay |
| `web_port` | `8787` | Web overlay port |

## OBS overlay

Two options:

**Browser source (recommended).** Add a Browser source pointing to `http://127.0.0.1:8787`, set its size to **480×510**, and keep it at 100% scale to avoid blur. The overlay has a translucent dark background, so no chroma key is needed.

**Text sources.** One Text (GDI+) source per stage, "Read from file", point it at the matching `.txt`.

## Seed names

The numeric seed value is read from Atum and shown next to the name. The English name comes from `setspawn.json`. The `-zh` build has Chinese names from `seed_names_zh.json` compiled into the exe, and they take priority.

## Build

```
go build -o seedpace.exe .                  # English
go build -tags zh -o seedpace-zh.exe .      # Chinese
```

Requires Go 1.22+. `build.sh` and `build.bat` cross-compile for the three platforms.

## License

[MIT](LICENSE)

The in-game item icons are Minecraft textures (© Mojang Studios).

---

中文版见 [README.zh-CN.md](README.zh-CN.md)。
