# MCSR SSG SeedPace

Minecraft 1.16.1 固定种子（SSG）速通的实时分段时间输出，写入独立 txt 供 OBS 采集。

读取 SpeedRunIGT 的本地文件，每个阶段写一个文件。不联网、无后端。

## 输出文件

首次运行会在 exe 旁自动创建 `seedpace/` 文件夹：

| 文件 | 阶段 |
| --- | --- |
| `seed.txt` | 当前种子 |
| `enter_nether.txt` | 进入地狱 |
| `enter_bastion.txt` | 进入猪灵堡垒 |
| `enter_stronghold.txt` | 进入末地要塞 |
| `enter_end.txt` | 进入末地 |
| `finish.txt` | 完成 |

默认 IGT（`M:SS.mmm`）。reset 进新世界会清空五个阶段文件；种子文件只在种子变化时更新。

## 使用

从 [Releases](../../releases) 下载 exe 直接运行。**无需安装 Go 或任何运行时**，exe 已包含全部依赖。它会从 `latest_world.json` 自动识别当前实例，换实例无需配置。

Windows 有两个版本：

- `seedpace-windows-amd64.exe`：英文种子名
- `seedpace-windows-amd64-zh.exe`：中文种子名（已内置）

需要改默认值时，复制 `config.example.json` 为 `config.json`：

| 键 | 默认 | 说明 |
| --- | --- | --- |
| `speedrunigt_dir` | `~/speedrunigt` | latest_world.json 所在目录 |
| `atum_config` | 自动 | Atum 配置路径 |
| `setspawn_config` | 自动 | SetSpawn 配置路径 |
| `output_dir` | `seedpace` | txt 输出目录 |
| `time_mode` | `igt` | igt 或 rta |
| `clear_on_reset` | `true` | reset 时清空阶段文件 |

## OBS

每个阶段加一个文本（GDI+）来源，勾选「从文件读取」，指向对应 txt。

## 种子名称

英文名来自 `setspawn.json`。中文版（`-zh`）把 `seed_names_zh.json` 的中文译名直接编译进了 exe，中文名优先显示。

## 构建

```
go build -o seedpace.exe .                  # 英文版
go build -tags zh -o seedpace-zh.exe .      # 中文版
```

需要 Go 1.22+。`build.sh` / `build.bat` 可交叉编译三平台。

## 许可证

[MIT](LICENSE)

---

English: [README.md](README.md)
