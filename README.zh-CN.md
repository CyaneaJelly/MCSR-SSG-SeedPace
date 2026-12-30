# MCSR SSG SeedPace

Minecraft 固定种子（SSG）速通的实时分段时间输出，用于 OBS 叠加显示。

读取 SpeedRunIGT 的本地文件。两种输出方式：独立 `.txt` 文件，或内置网页界面。

## 功能

- 五个分段：进入地狱 / 猪灵堡垒 / 末地要塞 / 末地 / 完成
- 显示当前种子，含数值和名称
- 种子和每个分段都带 Minecraft 物品图标
- 内置网页界面 `http://127.0.0.1:8787`，半透明深色背景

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

- `seedpace-windows-amd64.exe`：英文
- `seedpace-windows-amd64-zh.exe`：中文（种子名和控制台文字）

需要改默认值时，复制 `config.example.json` 为 `config.json`：

| 键 | 默认 | 说明 |
| --- | --- | --- |
| `speedrunigt_dir` | `~/speedrunigt` | latest_world.json 所在目录 |
| `atum_config` | 自动 | Atum 配置路径 |
| `setspawn_config` | 自动 | SetSpawn 配置路径 |
| `output_dir` | `seedpace` | txt 输出目录 |
| `time_mode` | `igt` | igt 或 rta |
| `clear_on_reset` | `true` | reset 时清空阶段文件 |
| `web_enabled` | `true` | 启动网页界面 |
| `web_port` | `8787` | 网页界面端口 |

## OBS 叠加

两种方式：

**浏览器源（推荐）。** 添加一个「浏览器」来源，URL 填 `http://127.0.0.1:8787`，尺寸设为 **480×510**，并保持来源缩放为 100%（避免模糊）。界面自带半透明深色背景，无需抠色。

**文本来源。** 每个阶段加一个文本（GDI+）来源，勾选「从文件读取」，指向对应 txt。

## 种子名称

种子数值从 Atum 读取，显示在名称旁。英文名来自 `setspawn.json`。中文版（`-zh`）把 `seed_names_zh.json` 的中文译名直接编译进了 exe，中文名优先显示。

## 构建

```
go build -o seedpace.exe .                  # 英文版
go build -tags zh -o seedpace-zh.exe .      # 中文版
```

需要 Go 1.22+。`build.sh` / `build.bat` 可交叉编译三平台。

## 许可证

[MIT](LICENSE)

游戏物品图标为 Minecraft 纹理（© Mojang Studios）。

---

English: [README.md](README.md)
