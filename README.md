# ctc - Console Text Colors

[![GoDoc](https://godoc.org/github.com/wzshiming/ctc?status.svg)](https://godoc.org/github.com/wzshiming/ctc)
[![GitHub license](https://img.shields.io/github/license/wzshiming/ctc.svg)](https://github.com/wzshiming/ctc/blob/master/LICENSE)

The non-invasive cross-platform terminal color library does not need to modify the Print method

Virtual unix-like environments on Windows

Cursor related in [github.com/wzshiming/cursor](https://github.com/wzshiming/cursor)

- [English](https://github.com/wzshiming/ctc/blob/master/README.md)
- [简体中文](https://github.com/wzshiming/ctc/blob/master/README_cn.md)

## Support style

- [x] console
  - [x] unix-like (mac & linux)
  - [x] windows

## example

``` golang
package main

import (
	"fmt"

	"github.com/wzshiming/ctc"
)

func main() {
	// No invasion
	fmt.Println(ctc.BackgroundRed|ctc.ForegroundBlue, "Hello world", ctc.Reset)
}

```

## Styles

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

`ctc.Bold`, `ctc.Dim`, `ctc.Italic`, `ctc.Underline`, `ctc.Blink`, `ctc.Negative`, `ctc.Hidden`, `ctc.Strike` combine with each other and with the colors with `|`. Whether a style is rendered depends on the terminal.

The styles are untyped constants, not `ctc.Color` values. To print a style without a color, convert it: `ctc.Color(ctc.Bold)` or `ctc.Color(ctc.Bold | ctc.Underline)`.

More examples: [examples/styles](examples/styles).

## SGR (Select Graphic Rendition)

|   Value | Description       | Behavior                                                          |
| ------: | :---------------- | :---------------------------------------------------------------- |
|       0 | Default           | Returns all attributes to the default state prior to modification |
|       1 | Bold              | Increases intensity (bold)                                        |
|       2 | Dim               | Decreases intensity (faint)                                       |
|       3 | Italic            | Applies italic                                                    |
|       4 | Underline         | Adds underline                                                    |
|       5 | Blink             | Applies blinking                                                  |
|       7 | Negative          | Swaps foreground and background colors                            |
|       8 | Hidden            | Hides text (conceal)                                              |
|       9 | Strike            | Adds strikethrough                                                |
|   30~37 | Foreground        | Applies non-bold/bright color to foreground                       |
|   40~47 | Background        | Applies non-bold/bright color to background                       |
|   90~97 | Bright Foreground | Applies bold/bright color to foreground                           |
| 100~107 | Bright Background | Applies bold/bright color to background                           |

## License

Licensed under the MIT License. See [LICENSE](https://github.com/wzshiming/ctc/blob/master/LICENSE) for the full license text.
