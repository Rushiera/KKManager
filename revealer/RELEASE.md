# KK Manager by Rushiera — 发布规范（revealer）

> 定位：**发布版（面客产物）的唯一权威**——目录结构 / 命名 / 转换链 / 依赖自包含 / 发布前核验。
> 通用规范：`L2/Job/Release`（铁律 / 结构骨架 / 版本号 / 核验五项 / 台账模板的**跨项目权威**）——本文件只写本项目的具体值与差异，不重抄通用要求。
> 加载：涉及发布 / 打包 / 面客交付时**必读**；调试版（编译版）日常演进不受本文件约束，但**转换按本文件执行**。
> 操作流程：`SKILL.md`——一句「发布」的完整动作链（触发语义 / 变量 / 10 步 / 失败处理 / 提示词）。收到「发布」指令 → 按 `SKILL.md` 全链执行。
> 上级：`ccbp:Project/KKManager/project.md` · 证据明细：`ccbp:Project/KKManager/design-KKManager_log.md`

---

## 一、目录与命名

```
WorkSpace:KKManager/revealer/
  RELEASE.md              本文件（发布规范）
  SKILL.md                发布技能——一句「发布」的完整动作链
  kkmanager<发布版号>/     发布版目录 —— 打包对象就是这个目录
      KMR.exe             ← 主程序（双击即起面板）【1.0.12–1.0.13 包内名 kkgo.exe；1.0.14 起 = KMR.exe】
      清空所有数据.bat     ← 回到初始状态
      readme.txt          ← 面客使用说明
      tools/              ← 二级文件夹：其余内容一律进这里（启动脚本 / 附属工具 / 说明文档）
```

- **主程序名随实现切换**：1.0.11 及以前 = `KMR.exe`（C# · 0.21.5 及更早编译）；**1.0.12–1.0.13 = `kkgo.exe`（Go 全量重写 · 语义基线 C# 0.21.9）**；**1.0.14 起 = `KMR.exe`（Go 实现沿用产品名；`kkgo` 只留作源码目录名）**。历史发布目录原样保留，不回改。

- **发布版号独立编号**——与编译版（0.18.x）**无关**，起始 **1.0.0**，每次发布 +1（整数递增：1.0.0 → 1.0.1 → …）
- 文件夹名 = `kkmanager` + 发布版号（如 `kkmanager1.0.0`）；打包对象 = 该目录整棵
- **打包由 Rushiera 执行**——Agent 只负责把目录整理到可打包状态，不生成压缩包

## 二、四条铁律

| # | 铁律 | 判据 |
|:--:|:--|:--|
| 1 | **只能由编译版转换** | 发布版内容一经生成即**冻结**，不再编辑；更新 = 全量重发 + 发布版号 +1（旧版本目录原样保留，不回改） |
| 2 | **根目录仅三样** | 根目录 = `KMR.exe` + `清空所有数据.bat` + `readme.txt`；**其余内容一律进二级文件夹 `tools/`**（运行时自动生成的 `data/` 除外——见 §六） |
| 3 | **调试专用功能不入发布版** | 不入包清单：双槽命名 `_A/_B`（发布版单 exe `KMR.exe`）· `启动.bat`（杀端口 + 扫 `KMR_*.exe` 双槽逻辑）· 探针工程 `KKManagerProbe`（从不进包）· CLI 诊断子命令**保留但不宣传**（readme 不提） |
| 4 | **发布基线 = 已提交的编译版状态** | 产物只能由该编译版的**已提交源码**编出——工作区非空（含他猫在途改动）时先取 HEAD 快照再自检与发布编译（`git archive --format=zip HEAD` → `Expand-Archive` 解包到 CatTemp——**解包走 zip + Expand-Archive**，bsdtar / tar 对中文名条目报 `Invalid empty pathname` 且不落地），在制改动**不入包**；提交面只列本次发布改动文件，**不 `add -A`**（判例：发布版 1.0.5 · 在途 `Data/Store.cs` +339 行 · 发布版 1.0.9 快照解包复核） |

## 三、发布版专用编译（启动入口）

发布版与调试版的**行为差异只在发布编译中生效**——调试期工作流照旧（`启动.bat` 显式传参起面板），发布版 exe 自带参数（双击即用）。

### 3.1 C# 版（≤ 1.0.11 · `KMR.exe`）

| 项 | 调试版 | 发布版 |
|:--|:--|:--|
| 启动方式 | `启动.bat` → `KMR_A/B.exe serve --port 8539 --open` | **双击 `KMR.exe`**（无参 = `serve --port 8539 --open`） |
| 无参行为 | 打印用法，退出码 2 | 起面板 + 打开浏览器 |
| 版本号 | csproj `<Version>`（编译版号，递增） | 编译时注入 `-p:Version=<发布版号>` |
| 编译开关 | 无 | `-p:ReleasePack=true`（定义 `RELEASEPACK` 条件编译符号） |

- 开关落地：`KKManager.csproj` 在 `ReleasePack=true` 时追加 `DefineConstants` → `Program.Main` 的无参分支按 `#if RELEASEPACK` 分流
- 🔴 **漏传开关 = 静默失败**（产物看起来正常，双击却只打印用法）——发布前核验第 1 条即为此设（§七）

### 3.2 Go 版（≥ 1.0.12 · 主程序 1.0.14 起为 `KMR.exe`）

| 项 | 调试版 | 发布版 |
|:--|:--|:--|
| 启动方式 | `KMR.exe serve --port 8539 --open`（或双击 `dist\启动.bat`） | **双击 `KMR.exe`**（无参 = `serve --open`） |
| 无参行为 | 打印用法，退出码 2 | 起面板 + 打开浏览器 |
| 版本号 | `main.version` 默认 `0.1.0-dev` | 编译时注入 `-ldflags "-X main.version=<发布版号>"` |
| 发布开关 | 无 | `-ldflags "-X main.releasePack=1"`（非空 = 双击即用） |
| 反逆向标记 | 无 | `-ldflags "-X main.anticheatMsg=AUTHORIZED-USE-ONLY-ANTI-REVERSE"`（非空 = `help` / `version` 打印反逆向声明） |

- 开关落地：`main.go` 的 `run()` 在无参且 `releasePack != ""` 时把参数改写成 `serve --open`；`help` / `version` 首行加发布标识 + 反逆向声明（`anticheatMsg` 非空时）
- 🔴 **漏传开关 = 静默失败**（同 C#，同一哨兵：核验第 1 条）

### 3.3 发布版反逆向加固（A 劝离 + B 降级 · 2026-11-19）

> 目标：劝离 agent 主导的逆向 / 反编译；**只做防御，不做对抗**——不投放文件、不污染分析环境、不写任何副作用。判否记录 → `ccbp:L3/KKManager/F-推理现场/2026-11-19_反逆向投放/`。

| 层 | 落点 | 行为 | 触发时机 |
|:--|:--|:--|:--|
| **A 劝离** | `main.go` 的 `anticheatMsg`（`-X` 注入）+ `antiReverseNotice` 常量 | 明显位置的中文声明：`strings <exe>` / 反编译器 / `help` / `version` 一眼可见 | 不检测、恒显示（发布版 `help` / `version`） |
| **B 降级** | `antidebug_windows.go`（`IsDebuggerPresent`）/ `antidebug_other.go` | 检测到调试器附着 → 打印声明 + 退出码 3，**不执行任何副作用** | 仅发布版（`releasePack != ""`）；调试版不拦 |
| **构建硬化** | `-ldflags "-s -w"` + `-trimpath` | 去符号 / 调试信息 / 构建机绝对路径 | 发布编译固定带 |

- **边界（不做）**：不做真实文件投放、不做折叠壳、不往分析者机器写风险文件。理由见判否记录——投放会让 KMR.exe 带 dropper 特征、误报伤面客包，且越出自保护边界。
- **调试版零影响**：`debuggerPresent()` 只在发布编译分支调用；日常 `go build` / 上机调试不触发退出码 3。

## 四、转换链（固定通道）

> 逐步动作链（自检 → 编译 → 核验 → 组装 → 文档 → 报告，含失败处理与提示词）→ `SKILL.md`。

### 4.1 Go 版（≥ 1.0.12 · 现行）

```powershell
go build -trimpath -ldflags "-s -w -X main.version=<发布版号> -X main.releasePack=1 -X main.anticheatMsg=AUTHORIZED-USE-ONLY-ANTI-REVERSE" -o <CatTemp>\KMR.exe .
```

（cwd = `kkgo/`；`CGO_ENABLED=0` 是本机工具链默认值——`go env CGO_ENABLED` 应为 0）

→ 产物 `KMR.exe` 移入 `revealer/kkmanager<发布版号>/` → 复制 `清空所有数据.bat` → 写 `readme.txt` / `tools\命令行用法.txt` → 按 §七 核验。

- 编译前先跑自检：`gofmt -l .` 空 · `go vet ./...` 空 · `go build` 0 错——**自检不过不发布**
- 单文件自包含由 Go 静态链接保证（无 dll 伴随）；`-trimpath` 去掉构建机绝对路径

### 4.2 C# 版（≤ 1.0.11 · 历史通道，保留备查）

```powershell
dotnet restore -r win-x64
dotnet publish -c Release -r win-x64 --self-contained true -p:PublishSingleFile=true -p:IncludeNativeLibrariesForSelfExtract=true -p:DebugType=None -p:ReleasePack=true -p:Version=<发布版号> -o <CatTemp 临时输出>
```

→ 产物 `KMR.exe` 移入 `revealer/kkmanager<发布版号>/` → 复制 `清空所有数据.bat` → 写 `readme.txt` → 按 §七 核验。

- 编译前先跑交付自检（`cs-check` / `cs-build` 0/0 / `cs-format check` 零差异）——**自检不过不发布**
- `dotnet restore -r win-x64` 不可省——`cs-build`（Debug）会刷掉 RID 资产，缺则 `NETSDK1047`
- 运行中的 exe 锁文件不可覆盖 → 输出到 `CatTemp` 再移动入位

## 五、依赖自包含（面客机器不预装任何运行时）

### 5.1 C# 版（≤ 1.0.11）

**面客机器不要求预装 .NET 8 运行时**——一切依赖随 exe：

| 依赖 | 来源 | 随包方式 |
|:--|:--|:--|
| .NET 8 运行时（coreclr / 基础库） | `--self-contained true` + `-r win-x64` | 内嵌单文件 |
| ASP.NET Core（本地面板服务） | `FrameworkReference Microsoft.AspNetCore.App` | 同上 |
| WindowsDesktop（WinForms 文件夹选择框） | `net8.0-windows` + `UseWindowsForms` | 同上 |
| SQLite 原生库（`e_sqlite3`） | `Microsoft.Data.Sqlite` → SQLitePCLRaw | `IncludeNativeLibrariesForSelfExtract=true`（缺则原生库落在 exe 之外——实测单 exe 182.1 MB vs 完整 192.6 MB） |
| 前端资源（`index.html`） | 内嵌资源 | 编译期嵌入 |

**自包含判据（三项全绿才算发布）**：

1. `obj/Release/net8.0-windows/win-x64/KMR.runtimeconfig.json` 含 `includedFrameworks` 段（self-contained 实锤；框架依赖形态此处是 `framework`）
2. 产物体积 **≥150 MB**（框架依赖单文件仅几 MB 量级）
3. 干净目录实跑 `KMR.exe roots-list` 通（SQLite 原生库随单文件解出自证）

### 5.2 Go 版（≥ 1.0.12）

**Go 静态单文件**（`CGO_ENABLED=0`）——SQLite 是纯 Go 实现（`modernc.org/sqlite`），前端 / 模板库走 `embed`，**没有任何伴随 dll / 原生库**。

**自包含判据（三项全绿才算发布）**：

1. 发布目录里 `KMR.exe` 之外**没有 dll / 原生库**（单文件即全部）
2. 干净目录实跑 `KMR.exe roots-list` 通——SQLite / embed 模板库 / 前端资源三件各自自证
3. `KMR.exe version` 输出 = 发布版号（`-X main.version` 注入生效实锤）

## 六、运行时数据目录

- 数据目录 = **exe 同目录** `data\kkmanager.db`（`Program.cs` 取 `AppContext.BaseDirectory`）——首次运行自动创建
- `清空所有数据.bat` 按**自身目录**找 `data`（`%~dp0data`）⇒ 二者**必须同级**，否则清不到
- 「根目录仅三样」= **发布包解压时的形态**；运行后根目录会多出 `data/`（软件自己的数据，非发布内容）

## 七、发布前核验（消费点实锤）

| # | 项 | 判据 |
|:--:|:--|:--|
| 1 | 无参启动 | 无参实跑主程序 → 起面板 + 打开浏览器（不是打印用法）。C# = `KMR.exe`（0.21.9 归档件在 `raw/dist-slots/`）；Go = 包内主程序 `KMR.exe`（Go 版可由 Agent 用 `proc-start` + 端口探测实跑——1.0.12 实测 405 ms 就绪） |
| 1b | 发布标识 | `help` 首行含「发布版（ReleasePack 编译）」——C# 漏 `-p:ReleasePack=true` / Go 漏 `-X main.releasePack=1` 时此处不出声（静默失败哨兵） |
| 1c | 反逆向声明（Go ≥ 加固轮） | `<临时输出>\KMR.exe help` / `version` 打印中文声明块（标题「反逆向 / 反编译声明」）——缺 = 漏传 `-X main.anticheatMsg`（静默失败哨兵）；`strings <exe>` 另能搜到 `AUTHORIZED-USE-ONLY-ANTI-REVERSE`；调试版 `go build` 无此输出 = 正常 |
| 2 | 版本自证 | C#：`file-version KMR.exe` = 发布版号；Go：`KMR.exe version` 输出 `KMR <发布版号>`（Go 产物无 PE 版本资源，`file-version` 不适用）。两者另核面板侧：`GET /api/settings` 的 `version` = 发布版号 |
| 3 | 依赖自包含 | §五 三项判据全绿 |
| 4 | 目录形态 | 根目录仅三样（+ 运行时 `data/`）· `tools/` 承载其余 |
| 5 | 冻结核对 | 生成后发布目录不再编辑——需要改 = 发布版号 +1 全量重发 |
| 6 | 更新记录齐备 | 三处同源齐备且口径一致：`README.md`「版本更新记录」段（置顶含本版）· `readme.txt`【本版更新】段 · §八 台账本行备注 |

## 八、发布台账（每次发布追加一行）

| 发布版号 | 目录 | 编译版号 | 日期 | 产物大小 | 备注 |
|:--|:--|:--|:--|--:|:--|
| 1.0.0 | `kkmanager1.0.0/` | 0.18.5 | 2026-09-27 | 192,605,581 字节 | 首个发布版——双击 exe 即起面板 · 自包含单文件 |
| 1.0.1 | `kkmanager1.0.1/` | 0.18.6 | 2026-09-27 | 192,605,581 字节 | 首用报错修复（换游戏根预置条目处置 + 保存可见性）· 双击 exe 即起面板 |
| 1.0.2 | `kkmanager1.0.2/` | 0.18.13 | 2026-09-27 | 192,617,869 字节 | 含编译版 0.18.7–0.18.13 全部改动（扫描主要 / 追加库扫描 · 重复副本整行点击 + 查看引用关系 · 卡片按大小排序 · 扫描清扫 · 占用失败可执行化）· 首次带更新记录（readme【本版更新】+ README 置顶）· 发布即推 GitHub |
| 1.0.3 | `kkmanager1.0.3/` | 0.18.15 | 2026-09-27 | 192,634,253 字节 | 含编译版 0.18.14–0.18.15 全部改动（卡片编辑：敏感带 + 五项是否接受 · 重复副本信息面：完整路径 + 创建 / 修改时间 + MD5 档案与标红）· 纯发布零源码改动 |
| 1.0.4 | `kkmanager1.0.4/` | 0.18.18 | 2026-09-27 | 192,642,445 字节 | 含编译版 0.18.16–0.18.18 全部改动（「查看引用关系」改叠层 · 组行引用卡片缩略图 · 行紧凑 + 时间标红精确到段）· 纯发布零源码改动 |
| 1.0.5 | `kkmanager1.0.5/` | 0.18.22 | 2026-09-27 | 192,650,637 字节 | 含编译版 0.18.19–0.18.22 全部改动（重复副本提速 · 「展开文件夹」只在卡片页 · 库根「浏览…」修好 + 浏览调试日志收进开关）· 纯发布零源码改动 |
| 1.0.6 | `kkmanager1.0.6/` | 0.18.23 | 2026-09-27 | 192,699,789 字节 | 含编译版 0.18.23 全部改动（按作者整理：勾选范围 → 预览计划 + 冲突清零 + 三重闸门 → 后台搬运 + 清空目录 · 重复副本操作后保持阅读位置）· 纯发布零源码改动 |
| 1.0.7 | `kkmanager1.0.7/` | 0.18.29 | 2026-09-28 | 192,744,845 字节 | 含编译版 0.18.24–0.18.29 全部改动（卡片排序「按文件名 / 按角色名」+ 按钮修复 · 整理冲突「选择保留哪一份」小窗，与重复副本逐列同数据 · 场景卡 sd 识别 + 卡片分析 timeline 长度 · 场景卡专属视图 16:9 + 宽列）· 纯发布零源码改动 |
| 1.0.8 | `kkmanager1.0.8/` | 0.19.7 | 2026-09-29 | 192,802,189 字节 | 含编译版 0.18.30–0.19.7 全部改动（卡片分析 / 编辑卡片拆分 · 概览卡类型配色 · 服装槽位读取 Coordinate 七套 · 场景卡 sd 深度分析 + 逐份内嵌角色数据 + 时间轴轨道组名 · 卡片页场景卡尺寸收敛 · 卡片排序「按 timeline 长度」）· 纯发布零源码改动 |
| 1.0.9 | `kkmanager1.0.9/` | 0.20.5 | 2026-09-29 | 192,920,973 字节 | 含编译版 0.20.0–0.20.5 全部改动（扫描分级步骤编排 + 扫描前配置窗 · mod 库全枚举（`.zip` 等任何扩展名的 zip 容器一并收）· 插件库 BepInEx（预置锁定只读库根 + 插件清单 + 日志体检 + 卡片插件关联）· 待办清单（库已离线 / 卡片 / 手输三类）· 非卡 / 非 mod 清单 + 一键移到缓存库 · 读面会话接线收口 · 三项修复）· 纯发布零源码改动 |
| 1.0.10 | `kkmanager1.0.10/` | 0.21.1 | 2026-10-01 | 192,960,979 字节 | 含编译版 0.20.6–0.21.1 全部改动（时间轴轨道只读视图 · mod 清单引用三列 · unity3d 大条目扫描闸门 · 扫描提速（分片库常驻 / 增量复扫 1.6 秒 / 进度粒度 ×10 / 时间轴 -35%）· 插件清单升级（页签第四位 + 插件分析窗 + 中文说明内嵌 + 行级启动实况标识）· 插件配置值可写回 · 扫描配置取消排序 + 主要库连带插件库 · 插件库根不再预置只读 · 卡片排序按缺失 · 扫描主要库先导段 + 先导段卡死修复）· 本轮含自检修复（Scanner 四处空 catch 出声 → 编译版 0.21.1）· 版本号勘误（2026-10-03）：原误记为跳级号，更正为 1.0.10；产物按 1.0.10 重编（192,960,979 字节 · SHA256 `F2B26331DE74E40AE2E8EF78804CC44D8A1FE2E2BABFC7C616C43E3A8F245E2D`） |
| 1.0.11 | `kkmanager1.0.11/` | 0.21.5 | 2026-10-03 | 193,178,067 字节 | 含编译版 0.21.2–0.21.5 全部改动（打开卡顿修复——已存在的库文件不再重跑建表事务，96 个库文件冷开 101 s → 0.25 s · 建库预置——空结构模板库嵌入 exe，首启一次性备齐全部 db（零 DDL）· 扫描配置改「组勾选单元」+ 并行 worker 与分片数默认 32 · 文件夹视图跨分片重复修复（131 行 → 23 行））· 纯发布零源码改动 · 本轮顺带更正上一版发布版号误记（勘误口径见 1.0.10 行备注） |
| 1.0.12 | `kkmanager1.0.12/` | Go · 基线 C# 0.21.9 | 2026-11-15 | 13,676,032 字节 | **Go 全量重写版（主程序 `kkgo.exe`）**——功能面与 1.0.11 等价：面板端点走查 38 项全绿（含场景卡 timeline 轨道 / structure 场景子对象 / 搬移三件）、命令面 / 扫描链 / 整理链 / 写面逐条与 C# 参照对拍一致 · 单文件 193 MB → 13 MB · 冷启动 405 ms（无解包）· 数据目录兼容（同 schema / 同分片布局，旧库直接打开）· **本版起 C# 程序冻结**（`KMR.exe` 不再更新；源码 0.21.9 原位留作只读参照）· SHA256 `C10B8F91BF1BA442C15B9737076A865C69A3A8A44DB9B6EE8C7C6865FAFE7047` |
| 1.0.13 | `kkmanager1.0.13/` | Go · 基线 C# 0.21.9 | 2026-11-15 | 13,726,208 字节 | 含 Go 收官余项 G10–G15（分片库预热 · `index-import` 四段消费链 · composition 扫描步 · 薄壳化 · 先导段 · 文档收口）+ V16 `help` 补全到 53 条命令（上一版 25 条）+ V17 readme 步骤 3 按钮名按面板实际文案修正 · SHA256 `F0E7793139F5A14B89CCD4AF5ACDB32430BE16061ED4BF21980F2FE81F094A83` |
| 1.0.14 | `kkmanager1.0.14/` | Go · 基线 C# 0.21.9 | 2026-11-18 | 13,787,648 字节 | 主程序恢复产品名 `KMR.exe`（1.0.12–1.0.13 曾为 `kkgo.exe`）+ 2026-11-17~18 三fix：kkc 改独立形态（独立开关 · 不进库根表 · 运行态注入）· 库根口径归并（K3）· 面板写面点通（库根保存落盘 / 编辑留档列表 / purge 删记录 / mod 反查 {guid,total,items}）· 重复副本改主库口径 · 缺失清单批量取数 · K5 索引三列进读面 + `cards --wide`（数据版本 / UAR 块数 / 声明 mod 数）· SHA256 `AA6EB3B25DEC39E7FAEDA948C97BC84CD02381DE5A0B50BB0F4D915CFAE050EA` |
| 1.0.15 | `kkmanager1.0.15/` | Go · 基线 C# 0.21.9 | 2026-11-19 | 13,791,232 字节 | 纯加固发布（当日折叠壳实验已撤销，最终交付 = 1.0.15）：A 劝离字符串（`-X main.anticheatMsg` + 中文声明块，`help`/`version` 首屏可见 · `strings` 命中）· B anti-debug 降级（发布版检测调试器即打印声明并停止，退出码 3 · 零副作用 · 不写库不改文件）· 构建硬化 `-trimpath -s -w` · 功能面同 1.0.14 · 攻防实测（REA + Ghidra 12.2）确认 garble 两档均无法抗静态分析（判否 → `L3/KKManager/F-推理现场/2026-11-19_garble抗Ghidra/`）· SHA256 `4BE9DC724BAD948F44843A7DBCE6D306E0F7F82C7DD6F417154D726F16C5E2FC`（回退折叠壳后重编） |

---

## 九、更新记录与仓库同步（2026-09-27 定）

| 项 | 要求 |
|:--|:--|
| **更新记录必带** | 每次发布都带——三处同源、口径一致：仓库 `README.md`「版本更新记录」段（**置顶**——标题之后第一段，最新版在最上）· 发布包 `readme.txt` 的【本版更新】段 · §八 台账备注列。内容 = **本次发布相对上一发布版做了什么**（按发布版号口径汇总，不是编译版流水） |
| **发布即推 GitHub** | 文档 / 源码改动提交后 `push origin main`——入仓面：源码 · `README.md` · `revealer/*.md` · 发布版文本件（`readme.txt` / `tools/*.txt` / `清空所有数据.bat`）；**exe 与 zip 不入仓**（`.gitignore` 已排除）→ 走 Release 附件 |
| **附件上传** | 本机无 `gh`——zip / exe 的 Release 附件由 Rushiera 在网页上传（报告列为待办） |

动作链（步骤与提示词）→ `SKILL.md`。
