# BMW 字体文件放置目录

请将 **BMW Type** 或 **BMW Type Next** 的 Web 字体文件放置于此目录，以便平台使用本地字体、避免每次联网加载。

## 建议文件名（与 `src/styles/index.css` 中 @font-face 一致）

| 文件名 | 字重 | 说明 |
|--------|------|------|
| `BMWType-Light.woff2` | 300 | 细体 |
| `BMWType-Regular.woff2` | 400 | 常规 |
| `BMWType-Bold.woff2` | 700 | 粗体 |

若仅有 `.woff` 或 `.ttf`，可重命名为上述名称并相应修改 `src/styles/index.css` 中的 `format()`（woff 或 truetype）。

## 字体来源与授权

BMW Type 为宝马集团品牌字体，使用前请确保已获得相应授权。官方资源可向 BMW 品牌或 IT 部门申请。

放置完成后刷新页面即可生效；未放置时将自动回退到系统无衬线字体。
