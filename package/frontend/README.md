# 枫糖喵喵 · 配队伤害计算器 · 前端

React 19 + Vite 8 的单页应用。配置一至三名角色的灵子、奇波和装备（一把武器加四件防具），用键盘或按钮编排出招顺序，提交给 Go 后端计算，再逐帧回放整条时间轴。每次计算都记入历史记录，可以收藏，随时恢复。另有一个数值图鉴页，列出计算时使用的全部数值。

## 开发与构建

需要 Node 20.19+ 或 22.12+，以及 `package/backend` 的 Go 服务。

```sh
# 终端一：后端，默认监听 127.0.0.1:6543
cd package/backend
go run ./cmd/server

# 终端二：前端开发服务器，/api 代理到后端
cd package/frontend
npm install
npm run dev
```

后端启动时读取当前工作目录中的 `config.toml`，缺失时自动创建。后端使用自定义端口时，用环境变量指定代理地址，例如 `MAPLE_API=http://127.0.0.1:18080 npm run dev`。

| 命令 | 作用 |
| --- | --- |
| `npm run dev` | 开发服务器 |
| `npm run build` | 生产构建，输出到 `dist/` |
| `npm test` | 数据层单元测试（Vitest，使用后端真实返回的 `src/data/__fixtures__`） |
| `npm run fonts` | 重新裁剪字体，见下文 |
| `node scripts/mascot/build-sprite.mjs` | 由像素网格重新生成吉祥物、木桩、favicon 与后端终端界面的枫糖图案 |
| `node scripts/spirit-icons.mjs` | 同步灵子头像到静态目录并更新 `src/data/spiritIcons.js`（见下文“图片”） |
| `node scripts/item-icons.mjs` | 同步装备图标到静态目录并更新 `src/data/itemIcons.js`（见下文“图片”） |

**和后端一起部署（本地托管模式，默认）。** 后端会把可执行文件同级的 `frontend/` 当作静态站点，并让无扩展名的路径回退到 `index.html`，所以 `/codex/...` 等前端路由可以直接刷新。这种模式下页面右上角有“程序更新”入口：检查 GitHub Releases 上的新版本，一键下载安装，服务重启后页面自动刷新。

```sh
npm run build
cd ../backend
go build -o maple-server ./cmd/server
mkdir -p frontend && cp -r ../frontend/dist/* frontend/
./maple-server            # 或者不复制：go run ./cmd/server -frontend ../frontend/dist
```

**前后端分开部署（API 模式）。** 后端在 `config.toml` 中设 `mode = "api"`，只提供计算接口并允许跨域。前端在 `src/config/backend.js` 中填写后端地址再构建：

```js
export const backendAddress = '192.168.1.20';        // 只写主机时端口取 6543
// '192.168.1.20:9000'、'https://calc.example.com' 也可以
```

构建出的 `dist/` 可以放在任意静态服务器上（需要把无扩展名的路径回退到 `index.html`）。此时所有请求都发往该地址，程序更新入口隐藏。地址留空即本地托管模式。

## 架构：界面与数据分离

```text
src/
├── data/        数据层：唯一与后端通信、解析后端数据、承载业务规则的地方，不依赖 React
│   ├── api.js        HTTP 客户端：catalog / simulate / probe / 程序更新，结构化错误 ApiError
│   ├── endpoint.js   由 config/backend.js 得出请求地址，区分本地托管与 API 模式
│   ├── updates.js    程序更新：检查、安装、等待服务重启（仅本地托管模式）
│   ├── session.js    会话门面：目录、配队、出招序列、校验与计算的状态与操作（含撤销、自动计算、持久化）
│   ├── catalog.js    把 /api/catalog 规范化为排序、索引好的集合；角色临阶表、词条合计、奇波源脉换算等
│   ├── team.js       配队模型（固定 1–3 号位）与纯函数更新、调换顺序；临阶与随之确定的技能等级；木桩等级档；套装件数、灵子被动是否生效；载入保存的配队（loadTeam）
│   ├── sequence.js   出招序列与光标（最多 50 个操作）；谁在出招（performers）、按角色分句（phrases）
│   ├── requests.js   组装请求体，把固定号位映射为后端的紧凑槽位
│   ├── composer.js   把 /api/probe 结果整理成每个操作的时间、状态与下一步可用操作
│   ├── replay.js     把 /api/simulate 结果整理成回放模型：动作轨、效果轨、事件记录、伤害序列、任意时刻的状态
│   ├── library.js    历史记录与收藏：记录每次计算、去重、上限、收藏与改名、删除与撤销、多标签页同步
│   ├── db.js         浏览器数据库（IndexedDB）读写，结果 gzip 压缩保存；不可用时退回只在本页有效的内存存储
│   ├── labels.js     后端键名到界面文字（经由 i18n 词表）
│   └── format.js / assets.js / persist.js / presets.js / store.js
├── bridge/      中间层：React hooks 订阅数据层（useSession、useLibrary、useUpdates…）、回放时钟、路由与界面小工具
├── ui/          界面层：只做展示与交互，通过 bridge 与数据层的公开函数取数
│   ├── kit/          通用控件（按钮、弹层、刻度尺、步进器、星级、标签页、提示…）
│   ├── icons/        项目图标库（24px 网格、1.75 描边），含 9 种属性、5 种职业与各类动作
│   ├── mascot/       像素枫糖与训练人偶（由 scripts/mascot 生成）
│   ├── shell/        顶栏、用前须知、反馈与语言菜单
│   ├── calculator/   配队、排轴、回放
│   ├── library/      历史记录与收藏面板、回放上方的收藏按钮
│   └── codex/        数值图鉴
├── i18n/        语言包与 t()；英文缺失的键自动回退到简体中文
└── config/       site.js：仓库、Issue、许可证与交流群地址；backend.js：API 模式的后端地址
```

拖动配队里的角色卡可以调整 1–3 号位（鼠标在卡片任意处拖动，触屏用卡片右上角的拖动柄；键盘聚焦卡片后按空格拿起、方向键移动、再按空格放下）。排轴里的“切换”操作会跟着角色走，撤销记录一并调整。

角色的临阶在“角色”页的刻度尺上选择，范围 0–12：拖动或点击刻度，聚焦后按方向键逐阶调整，`Home`/`End` 取 0 阶与最高阶。0 阶没有星赐，1–12 阶按当阶五个星赐全部激活计算，刻度尺下方列出该阶给生命、攻击、防御、超限强度的累计加成。技能等级随临阶确定，界面只显示、不能修改，数据来自 `/api/catalog` 的 `characters[id].ascensions`；数值图鉴的角色页列出每一阶的星赐、加成与各组技能等级。请求只提交 `ascension`，0 阶时省略。

展开防具栏位时，角色已穿部件所属的套装排在最前（件数多的在前），其余按图鉴顺序。灵子页的职业筛选默认选中该角色的职业。

**载入保存的配队。** 浏览器里保存的配队（上次编辑的配队、历史记录与收藏）都只经过 `team.js` 的 `loadTeam` 载入：内容必须与当前版本能编辑出的配队完全一致，原样载入，不做任何修补。只要有一项对不上，例如旧版本保存的配队（没有临阶、带有手动设置的技能等级），或者引用了图鉴里已经没有的角色、灵子、奇波、装备，就不载入，并提示“该配置因过期而无法使用，请编写新的配置”。启动时载入失败，编辑器从空配队开始，并用空配队覆盖保存的内容；恢复记录时载入失败，当前的配队与结果保持不变。

约定：`ui/` 不直接 `fetch`，也不导入 `data/api.js`、`data/session.js`、`data/library.js` 或 `data/db.js`。状态和操作从 `bridge/session.js`、`bridge/library.js` 取，纯函数（标签、格式化、`stateAt` 等）直接从 `data/` 导入。`data/` 不导入 React 和 `ui/`。

**排轴的数据流。** 每次修改配队、序列或光标后，会话层防抖调用 `/api/probe`。后端重放整条序列，标出第一个失败的操作，并在光标处逐一试探轻击、重击、星鸣技、星决技、奇波技和切人，返回可否执行、原因，以及会打出的招式名。按钮上的冷却转盘、能量环和“下一招”文字都来自这里：星鸣技和奇波技施放后各自进入冷却（奇波冷却按槽位独立计时，切到后台也继续走），光标处剩余的时间画成转盘并写在按钮下方。原因里的毫秒倒计时换算成秒显示。点“计算伤害”时调用 `/api/simulate`，结果里的 `frames`、`effects`、`casts` 支撑回放的每一帧。

**历史记录与收藏。** 每次计算成功后，会话层把这次的配队、排轴和完整结果记入历史记录（首次打开页面时自动演示的示例配队不记）。同一套配队与排轴只保留最近的一条，最多保留 200 条，超出时删除最早的。回放标题旁的“收藏”把屏幕上的这次结果存为收藏，收藏不受数量限制，也不随历史记录清空。在右上角（手机在“更多”里）或回放标题旁打开面板，点任意一条即恢复它的配队、排轴与结果，不会重新请求后端；恢复后回放标题注明来源，计算按钮变为“重新计算”，提示条里可以撤销。删除、取消收藏同样可以撤销，清空历史记录需要确认。两者只保存在浏览器的 IndexedDB 中（数据库 `maple-mewmew`），不经过后端；同一浏览器的多个标签页会互相同步。浏览器不允许保存时，面板顶部会提示记录只在当前页面有效。

## 多语言

界面文字在 `src/i18n/locales/zh-CN/`：`ui.js` 是界面，`glossary.js` 是游戏数据词表（属性、职业、技能键名、奇波与灵子字段、词条与套装说明、印记效果）。英文写在 `src/i18n/locales/en/index.js`，结构与中文相同，缺哪个键就回退到中文，可以逐条补充。角色、技能、增益等名称来自后端数据，目前只有中文。

## 字体

界面用 Resource Han Rounded 显示中文，Plus Jakarta Sans 显示拉丁字母与数字（带真实字重与等宽数字）。源文件在 `font/`，`npm run fonts` 会扫描前端源码和后端 Go 字符串字面量（角色名、招式名、增益名、错误提示都在那里），只保留用到的字形，输出带哈希的 woff2 到 `src/assets/fonts/`，并生成 `src/ui/styles/fonts.generated.css`。**新增界面文字或后端卡片后请重新运行。** 用户在搜索框输入的生僻字会回退到系统字体。

## 图片

前端从 `public/portraits/` 懒加载头像，Vite 构建时会将这些文件复制到 `dist/portraits/`。添加角色或奇波时，在 `src/data/assets.js` 中补充游戏编号，并将对应的 wiki 原图保存为 `public/portraits/characters/<游戏编号>.webp` 或 `public/portraits/kibo/<游戏编号>.png`。图片加载失败时显示名字首字。

装备的 ID 就是游戏编号，图标同样按编号保存为 `public/portraits/items/<游戏编号>.webp`。新增装备或 wiki 更换图片后，从 `package/frontend` 运行 `node scripts/item-icons.mjs`：脚本读取 `package/backend/items/**/data.go` 中的 ID，在 promilia.wiki 的装备目录中查找图标并下载；已保存且大小与 wiki 一致的图标直接复用，后端已删除的装备的图标随之删除，最后更新 `src/data/itemIcons.js`。wiki 暂未收录的装备会给出提示并显示名字首字。将新增图标和更新后的列表一并提交。界面在金色、紫色底上显示图标，已装备的部件改用其品质颜色。

新增灵子或 wiki 更换图片后，从 `package/frontend` 运行 `node scripts/spirit-icons.mjs`。脚本读取 `package/backend/spirits/<id>/data.go` 注释中的游戏编号，在 promilia.wiki 的灵子目录中查找图标，并将图片保存到 `public/portraits/spirits/<哈希>.webp`。已有的有效 WebP 文件会直接复用，全部图片就绪后才更新 `src/data/spiritIcons.js`。将新增图片和更新后的头像表一并提交。界面裁到卡面插画，并按金色、紫色描边。

## 吉祥物

项目标识是原创的像素枫糖，64×64 像素：`scripts/mascot/maple.grid.txt` 每个字符是一个像素的颜色键（颜色在 `build-sprite.mjs` 的 `PALETTE` 中），画的是睁眼的样子；文件末尾的 `@eyes` 标出左眼的位置，每个 `@frame` 是左眼的另一种表情（右眼自动镜像）。运行生成脚本后，它会切出底图、左右耳、呆毛、铃铛和各表情的眼睛，作为同尺寸的 PNG 图层写进 `src/ui/mascot/mapleSprite.js`，同时生成 `public/favicon.png` 和后端终端界面用的 `package/backend/tui/maple.txt`。`PixelMaple` 按显示尺寸与屏幕像素比选择绘制方式：整数倍时像素锐利，其他尺寸平滑缩放，不会丢失五官的像素。她会眨眼，悬停时耳朵会动，点击时铃铛响、冒出爱心，计算中会跳、呆毛摆动，算完会眨一只眼，出错时冒汗。
