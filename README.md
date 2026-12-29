# MCSR SSG PaceTracker

面向 Minecraft 1.16.1 固定种子（Set Seed / SSG）速通的**实时分段时间输出器**。

它在后台监听 SpeedRunIGT 的本地数据，把每个阶段的时间实时写进**独立的 `.txt` 文件**，供 OBS 文本源直接采集，无需任何网页或后端。

## 功能

- 实时输出五个阶段的时间，每个阶段一个独立 txt：
  | 输出文件 | 含义 | 对应事件 |
  |---|---|---|
  | `enter_nether.txt` | 进入地狱 | `rsg.enter_nether` |
  | `enter_bastion.txt` | 进入猪灵堡垒 | `rsg.enter_bastion` |
  | `enter_stronghold.txt` | 进入末地要塞 | `rsg.enter_stronghold` |
  | `enter_end.txt` | 进入末地 | `rsg.enter_end` |
  | `finish.txt` | 完成（出字幕） | `rsg.credits` |
- 识别当前种子并单独输出到 `seed.txt`，优先显示中文译名、其次英文名。
- **实时覆盖、不堆积**：每次 reset 进入新世界时，所有阶段时间自动清空；种子值变化时才更新 `seed.txt`。

## 原理

数据全部来自本地文件，不联网：

| 数据 | 来源 |
|---|---|
| 当前世界 | `~/speedrunigt/latest_world.json` 的 `world_path` 字段 |
| 分段时间 | 该世界 `speedrunigt/events.log`（每行 `事件名 RTA IGT`，毫秒） |
| 当前种子 | Atum 的 `config/mcsr/atum.json` 的 `seed` 字段 |
| 种子名称 | SetSpawn 的 `config/setspawn.json`（`seed -> seed_name`） |
| 中文译名 | 可执行文件旁的 `seed_names_zh.json`（`seed -> 中文名`） |

默认显示 **IGT（游戏内时间）**，可在配置里切换为 RTA。

> **自动定位实例**：`atum_config` 与 `setspawn_config` 默认留空。程序会从
> `latest_world.json` 的 `world_path`（例如 `.../instances/clock/.minecraft/saves/Set Speedrun #1`）
> 反推出当前实例的 `.minecraft` 目录，再定位其下的 `config/mcsr/atum.json` 与
> `config/setspawn.json`。因此**换实例无需改任何配置**，程序会自动跟随当前打开的世界。

## 快速开始

1. 从 [Releases](../../releases) 下载 `seedpace-windows-amd64.exe`（或按下方「构建」自行编译）。
2. （可选）复制 `config.example.json` 为 `config.json`。通常只需确认 `speedrunigt_dir`
   指向 `latest_world.json` 所在目录；`atum_config` / `setspawn_config` 留空即可自动定位。
3. 双击 `seedpace.exe`（或命令行运行）。程序会显示输出目录。
4. 启动 Minecraft，进入固定种子世界。到阶段时，`output/` 下对应 txt 会实时更新。

## OBS 配置

以「进入地狱」为例：

1. 添加一个「文本（GDI+）」来源。
2. 勾选「从文件读取」，选择 `output/enter_nether.txt`。
3. 触发条件：当文件内容为空时隐藏（或直接显示空内容），有值即显示时间。

其余阶段同理，各建一个文本源指向对应 txt。

## 构建

需要 [Go](https://go.dev/dl/) 1.22 及以上。

```bash
# Windows（build.bat）
build.bat

# 交叉编译三平台（build.sh，在 Git Bash / Linux / macOS 下）
./build.sh
```

构建得到单文件可执行程序，无需安装任何运行时。

## 配置项

| 键 | 默认 | 说明 |
|---|---|---|
| `speedrunigt_dir` | `~/speedrunigt` | `latest_world.json` 所在目录 |
| `atum_config` | 空（自动定位） | Atum 配置文件；留空则按当前实例自动定位 |
| `setspawn_config` | 空（自动定位） | SetSpawn 配置文件；留空则按当前实例自动定位 |
| `zh_names_file` | `seed_names_zh.json` | 中文译名映射文件 |
| `output_dir` | `output` | txt 输出目录 |
| `time_mode` | `igt` | `igt` 或 `rta` |
| `poll_interval_ms` | `100` | 轮询间隔 |
| `clear_on_reset` | `true` | reset 时清空阶段时间 |
| `empty_placeholder` | `""` | 清空时写入的占位文本 |
| `show_raw_seed_fallback` | `true` | 无名称时回退显示原始种子值 |

## 中文译名

`seed_names_zh.json` 的格式为「种子值 -> 中文译名」，例如：

```json
{
  "2984198431426858954": "时钟种",
  "8398967436125155523": "缠怨藤种",
  "-6405782700478242821": "烤肉种"
}
```

有中文译名的种子会优先显示中文，否则回退到 `setspawn.json` 里的英文名。

## 许可证

[MIT](LICENSE)
