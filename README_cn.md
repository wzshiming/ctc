# ctc - 终端文本颜色

[![GoDoc](https://godoc.org/github.com/wzshiming/ctc?status.svg)](https://godoc.org/github.com/wzshiming/ctc)
[![GitHub license](https://img.shields.io/github/license/wzshiming/ctc.svg)](https://github.com/wzshiming/ctc/blob/master/LICENSE)

无侵入的跨平台的终端颜色库不需要修改Print方法

在windows 下靠虚拟成类unix 环境

与光标相关的在 [github.com/wzshiming/cursor](https://github.com/wzshiming/cursor)

- [English](https://github.com/wzshiming/ctc/blob/master/README.md)
- [简体中文](https://github.com/wzshiming/ctc/blob/master/README_cn.md)

## 支持

- [x] 终端
  - [x] 类 unix (mac 和 linux)
  - [x] windows

## 示例

``` golang
package main

import (
	"fmt"

	"github.com/wzshiming/ctc"
)

func main() {
	// 无侵入
	fmt.Println(ctc.BackgroundRed|ctc.ForegroundBlue, "Hello world", ctc.Reset)
}

```

## 样式

``` golang
package main

import (
	"fmt"

	"github.com/wzshiming/ctc"
)

func main() {
	fmt.Println(ctc.Bold|ctc.Underline|ctc.ForegroundGreen, "styled", ctc.Reset)
}

```

`ctc.Bold`, `ctc.Dim`, `ctc.Italic`, `ctc.Underline`, `ctc.Blink`, `ctc.Negative`, `ctc.Hidden`, `ctc.Strike` 之间以及与颜色之间都用 `|` 组合。样式是否生效取决于终端。

样式是无类型常量, 不是 `ctc.Color` 的值。只输出样式不带颜色时需要转换: `ctc.Color(ctc.Bold)` 或 `ctc.Color(ctc.Bold | ctc.Underline)`。

更多示例: [examples/styles](examples/styles)。

## SGR (Select Graphic Rendition)

|   Value | Description | Behavior                 |
| ------: | :---------- | :----------------------- |
|       0 | 恢复默认    | 把所有属性还原到修改之前 |
|       1 | 加粗        | 加粗文字                 |
|       2 | 变暗        | 降低亮度                 |
|       3 | 斜体        | 斜体文字                 |
|       4 | 下划线      | 添加下划线               |
|       5 | 闪烁        | 文字闪烁                 |
|       7 | 交换颜色    | 交换前景和背景的颜色     |
|       8 | 隐藏        | 隐藏文字                 |
|       9 | 删除线      | 添加删除线               |
|   30~37 | 前景        | 非高量的前景颜色         |
|   40~47 | 背景        | 非高量的背景颜色         |
|   90~97 | 高亮前景    | 高量的前景颜色           |
| 100~107 | 高亮背景    | 高量的背景颜色           |

## 许可证

软包根据MIT License。有关完整的许可证文本，请参阅[LICENSE](https://github.com/wzshiming/ctc/blob/master/LICENSE).
