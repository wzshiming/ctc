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

## 许可证

软包根据MIT License。有关完整的许可证文本，请参阅[LICENSE](https://github.com/wzshiming/ctc/blob/master/LICENSE).
