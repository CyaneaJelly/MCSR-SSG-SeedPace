# MCSR SSG PaceTracker

Live split times for Minecraft 1.16.1 set-seed speedruns, written to plain `.txt` files for OBS.

It reads SpeedRunIGT's local files and writes each stage to its own file. No server, no web.

## Files

| File | Stage |
| --- | --- |
| `enter_nether.txt` | Enter nether |
| `enter_bastion.txt` | Enter bastion |
| `enter_stronghold.txt` | Enter stronghold |
| `enter_end.txt` | Enter end |
| `finish.txt` | Credits |
| `seed.txt` | Current seed |

Times default to IGT (`M:SS.mmm`). Resetting into a new world clears the five stage files; the seed file only changes when the seed changes.

## Usage

Download `seedpace-windows-amd64.exe` from [Releases](../../releases) and run it. It finds your current instance from `latest_world.json`, so it works across instances with no config.

To change defaults, copy `config.example.json` to `config.json`:

| Key | Default | Notes |
| --- | --- | --- |
| `speedrunigt_dir` | `~/speedrunigt` | Where `latest_world.json` lives |
| `atum_config` | auto | Atum config path |
| `setspawn_config` | auto | SetSpawn config path |
| `output_dir` | `output` | Where the txt files go |
| `time_mode` | `igt` | `igt` or `rta` |
| `clear_on_reset` | `true` | Clear stage files on reset |

## OBS

One Text (GDI+) source per stage, "Read from file", point it at the matching `.txt`.

## Seed names

`seed_names_zh.json` maps seed values to Chinese names; those take priority over the English names in `setspawn.json`.

## Build

```
go build -o seedpace.exe .
```

`build.sh` and `build.bat` cross-compile for the three platforms.

## License

[MIT](LICENSE)

---

中文版见 [README.zh-CN.md](README.zh-CN.md)。
