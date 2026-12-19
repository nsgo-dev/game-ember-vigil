<h1 align="center">Ember Vigil</h1>

<p align="center">
  <a href="../../README.md">English</a> |
  <strong>简体中文</strong>
</p>

<p align="center">
  <a href="https://github.com/nsgo-dev/game-ember-vigil/releases/latest"><img alt="版本" src="https://img.shields.io/github/v/release/nsgo-dev/game-ember-vigil"></a>
  <a href="../../LICENSE"><img alt="许可证" src="https://img.shields.io/badge/license-MIT-blue"></a>
</p>

<p align="center">
  <a href="https://nsgo.dev"><img alt="官网" src="https://img.shields.io/badge/%E5%AE%98%E7%BD%91-nsgo.dev-0969da"></a>
  <a href="https://nsgo.dev/sponsors/"><img alt="赞助" src="https://img.shields.io/badge/%E8%B5%9E%E5%8A%A9-nsgo.dev-ea4aaa?logo=githubsponsors&logoColor=white"></a>
</p>

<p align="center">
  一款十二分钟的类幸存者 2D 游戏：在灰烬森林里守住最后一簇余烬，烧尽扑向它的暗影，活到天亮。使用 Go、<a href="https://github.com/nsgo-dev/nsgo">NSGo</a> 和 <a href="https://github.com/nsgo-dev/nsgo-game">nsgo-dev/nsgo-game</a> 构建。
</p>

<p align="center">
  <img alt="余烬守望标题画面：灰烬森林中提灯的兜帽守夜人、最佳记录与开始、设置、退出按钮" src="../screenshot.jpg" width="760">
</p>

## 功能

- 一局十二分钟，暗影生物越聚越多，黎明时直面空洞之王。
- 六件自动攻击的武器（其中两件需在一局中达成挑战解锁）和八种被动，各五级；每次升级从三张卡里选一张。
- 六种敌人、幽卫精英和三阶段 Boss。
- 每个幽卫都会掉落宝箱；首次通关后，满级武器配上对应被动即可在开箱时进化，找到的配方收入图鉴。
- 风格化 2D 手绘精灵动画与灰烬林地场景，由守夜人的提灯照亮。
- 键盘、手柄和触屏操作，界面支持英文和简体中文。
- 每局都赚余烬，可在商店换取小幅永久加成，包括升级卡牌的重抽；余烬、最佳记录和设置都会保存。
- 可构建到 macOS、Windows、Linux 和 Web。

后续计划和已知不足记录在 [GitHub Issues](https://github.com/nsgo-dev/game-ember-vigil/issues)。

## 安装

从[最新发布](https://github.com/nsgo-dev/game-ember-vigil/releases/latest)下载 macOS、Windows 或 Linux 版，或者直接玩 [Web 版](https://nsgo-dev.github.io/game-ember-vigil/)。安装后的游戏会在新版本发布时自动更新。也可以用一行命令安装：

```sh
curl -fsSL https://github.com/nsgo-dev/game-ember-vigil/releases/latest/download/install.sh | sh    # macOS 和 Linux
```

```powershell
irm https://github.com/nsgo-dev/game-ember-vigil/releases/latest/download/install.ps1 | iex         # Windows
```

从源码运行需要 Go 1.27 和 `go.mod` 里锁定的工具链版本：

```sh
git clone https://github.com/nsgo-dev/game-ember-vigil.git
cd game-ember-vigil
go tool nsgo dev
```

窗口以 960×540 打开。在浏览器里运行，或将多平台构建产物打包到 `dist/`：

```sh
go tool nsgo dev -target web
go tool nsgo build
```

## 开始游玩

1. 在标题界面选择「开始」。
2. 用 WASD、方向键、手柄左摇杆或屏幕摇杆移动；武器会自动攻击。
3. 捡起敌人留下的余烬，每次升级从三张卡里选一张。
4. 让余烬烧到 12:00，击败空洞之王。

## 开发

在存储库根目录运行测试和跨目标检查：

```sh
go tool nsgo test ./...
go tool nsgo check -target macos,windows,linux,web
```

改代码前先读 [ARCHITECTURE.md](../../ARCHITECTURE.md)，首版范围见 [docs/requirements.md](../requirements.md)，局外成长设计见 [docs/meta-progression.md](../meta-progression.md)。Agent 还要读 [AGENTS.md](../../AGENTS.md)。

每次推送到 `main`，[`pages.yml`](../../.github/workflows/pages.yml) 都会把 Web 版发布到 GitHub Pages，前提是存储库的 Pages 来源设为 GitHub Actions。发布新版本时，把版本号写进 `nsgo.yaml` 的 `version` 和 `game.yaml` 的 `appVersion`，根据 [`changelog.d/`](../../changelog.d/README.md) 里的片段把 [CHANGELOG.md](../../CHANGELOG.md) 改写成 `## [<版本>] - <日期>` 一节并删除这些片段，再推送 tag `v<版本>`，例如 `v0.1.0`。[`release.yml`](../../.github/workflows/release.yml) 随后测试该提交，构建 macOS、Windows 和 Linux 的签名安装包，并以该段作为说明发布到 GitHub Releases。

## 许可证

Ember Vigil 以 [MIT 许可证](../../LICENSE)发布。占位音频来自 `nsgo-dev/nsgo-game` 占位素材包（Placeholder art and sound: NSGo Game contributors, CC0）。
