# repo-tree

Turn any local repository into a deterministic, pure-CSS animated Christmas tree SVG (or terminal ASCII art).

- **Zero third-party dependencies** — Go standard library only, single flat `package main` binary.
- **100% offline** — never calls the GitHub API or any network service.
- **Pure CSS SVG** — zero `<script>`, zero external fonts or images, built-in `prefers-reduced-motion` support.
- **Deterministic** — FNV-1a + Mulberry32 PRNG guarantees byte-for-byte identical output for the same repository.

![repo-tree demo](./demo.svg)

Live interactive simulator (GitHub Pages): **https://yuterigele.github.io/repo-tree/**

## What It Visualizes

| Repository signal | Visual element |
| --- | --- |
| `-stars` | Logarithmic night sky star density (`-min-sky` .. `-max-sky`) |
| `git rev-list --count HEAD` | 3-layer depth snowfall intensity |
| File count | Pine tree tiers (5–7) and ornament density |
| Language breakdown | Colored ornaments embedded inside the boughs + footer pill Top 3 |
| Top directories (up to 5) | Gift crates carried by Santa's sleigh (or placed under the tree when `-sleigh hidden`) |
| `TODO` | Amber diamond tags |
| `FIXME` / `HACK` / `XXX` | Blinking red beacons + coal chunks on the snow mound |
| File modification age | Branch snow coverage (`-branch-snow` to override) |

## Add to Your README

### Option 1: Web Simulator (Zero Setup)

1. Open **https://yuterigele.github.io/repo-tree/**
2. Pick a local folder to scan offline in your browser (nothing is uploaded), or adjust the sliders.
3. Click **下载 SVG**, save it as `repo-tree.svg` in your repository, and embed it:

```markdown
![repo-tree](./repo-tree.svg)
```

### Option 2: Install & Run Locally

```bash
go install github.com/yuterigele/repo-tree@latest
repo-tree -out repo-tree.svg -stars 128 -theme auto .
```

Or build from source / cross-compile release binaries to `dist/`:

```bash
go build -o repo-tree .
make dist
```

## Usage

```bash
# Scan current repo and write repo-tree.svg
./repo-tree

# Customize stars, theme, garland, sleigh, and output path
./repo-tree -out demo.svg -stars 128 -theme auto -garland warm -sleigh cruise -reindeer 3 .

# Print SVG to stdout
./repo-tree -out - .

# Terminal ASCII preview (respects NO_COLOR and non-TTY stdout)
./repo-tree -format ascii .
```

### Flags

| Flag | Default | Description |
| --- | --- | --- |
| `-out` | `repo-tree.svg` | Output SVG path (`-` for stdout) |
| `-format` | `svg` | `svg`, `ascii`, or `both` |
| `-theme` | `auto` | `auto`, `dark`, or `light` |
| `-title` | directory name | Override repository title |
| `-stars` | `0` | Star count mapped to sky density (offline) |
| `-min-sky` | `20` | Minimum sky stars |
| `-max-sky` | `120` | Maximum sky stars |
| `-star-text` | `★ Star me?` | Callout bubble text beside the top star |
| `-no-callout` | `false` | Hide the callout bubble |
| `-snow` | `auto` | `auto`, `clear`, `light`, `heavy`, or `blizzard` |
| `-branch-snow` | `-1` (auto) | Override branch snow coverage (`0`–`100`) |
| `-wind` | `0.30` | Wind slant (`-1.0` to `1.0`) |
| `-garland` | `warm` | `warm`, `vintage`, `champagne`, or `off` |
| `-sleigh` | `cruise` | `cruise`, `hover`, `static`, or `hidden` |
| `-reindeer` | `3` | Number of reindeer (`1`–`3`) |
| `-no-penguins` | `false` | Hide the two sliding emperor penguins |
| `-no-footer` | `false` | Hide the 4-zone frosted footer pill |
| `-no-anim` | `false` | Disable all CSS animations (static SVG) |

## GitHub Actions (Auto-Update)

> **Important:** Set `fetch-depth: 0` on `actions/checkout` so `git rev-list --count HEAD` reports the real total commit count instead of `1`.

Create `.github/workflows/repo-tree.yml` in your repository:

```yaml
name: Update repo-tree

on:
  push:
    branches: [main]
  schedule:
    - cron: "0 0 * * *"
  workflow_dispatch:

permissions:
  contents: write

jobs:
  update-tree:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0

      - uses: actions/setup-go@v5
        with:
          go-version: "1.22"

      - name: Install repo-tree
        run: go install github.com/yuterigele/repo-tree@latest

      - name: Get GitHub stars
        id: meta
        env:
          GH_TOKEN: ${{ github.token }}
        run: |
          stars=$(gh api "repos/${{ github.repository }}" --jq '.stargazers_count // 0')
          echo "stars=$stars" >> "$GITHUB_OUTPUT"

      - name: Generate SVG
        run: |
          repo-tree -out repo-tree.svg -theme auto -stars "${{ steps.meta.outputs.stars }}" .

      - name: Commit if changed
        run: |
          git config user.name "github-actions[bot]"
          git config user.email "41898282+github-actions[bot]@users.noreply.github.com"
          git add repo-tree.svg
          git diff --cached --quiet || git commit -m "chore: update repo-tree.svg"
          git push
```

Then embed it in your `README.md`:

```markdown
![repo-tree](./repo-tree.svg)
```

<details>
<summary>中文说明</summary>

`repo-tree` 是一个零第三方依赖、纯 Go 标准库实现的单二进制 CLI 工具，将本地代码仓库离线渲染为纯 CSS 动画的圣诞树 SVG（或终端 ASCII 艺术）。

- **100% 离线**：不调用 GitHub API 或任何网络请求，`-stars` 默认为 `0`。
- **确定性输出**：严格使用 FNV-1a + Mulberry32，同一仓库多次运行输出字节完全一致。
- **安全兼容**：生成的 SVG 无 `<script>`、无外部字体或图片，内置 `prefers-reduced-motion`；支持 `-no-anim` 生成静态 SVG。
- **GitHub Actions 提示**：使用 `actions/checkout` 时请设置 `fetch-depth: 0`，否则 `git rev-list --count HEAD` 只会返回 `1`。

示例：

```bash
go build -o repo-tree .
./repo-tree -out demo.svg -stars 128 .
./repo-tree -format ascii .
```

</details>

## License

[MIT](LICENSE)
