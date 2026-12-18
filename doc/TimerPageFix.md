# Context

- Raylib-go
- golang 1.27

# Question

下列代码存在问题

- 时间输入框, 期望: 存在两个, 实际:存在一个
- 函数过于庞大，需要拆分负责绘制`时间输入框`的函数

修复

- 两个时间输入框, 一个用于Sunrise time 一个用于Sunset time
- 拆分函数

```go
func drawTimer(container components.Box, theme *Theme) {
	rl.DrawRectangleRec(container.Rectangle, theme.Box)

	inner := container.Pad(14)
	title := inner.Top(22, 10)
	rl.DrawTextEx(font, "Target Time (24h)", rl.NewVector2(title.X, title.Y), 18, 0, theme.Foreground)

	row := inner.Top(34, 10)
	label := row.Left(55, 8)
	rl.DrawTextEx(font, "SunRise Time:", rl.NewVector2(label.X, label.Y), 16, 0, theme.Foreground)

	hourBox := row.Left(56, 3)

	if rg.TextBox(hourBox.Rectangle, &hourText, 3, editHour) != 0 {
		editHour = !editHour
	}

	colon := row.Left(12, 6)
	rl.DrawTextEx(font, ":", rl.NewVector2(colon.X+2, colon.Y+6), 20, 0, theme.Foreground)

	minBox := row.Left(56, 14)
	if rg.TextBox(minBox.Rectangle, &minText, 3, editMin) != 0 {
		editMin = !editMin
	}

	hourText = keepDigits(hourText, 2)
	minText = keepDigits(minText, 2)

	h, errH := strconv.Atoi(hourText)
	m, errM := strconv.Atoi(minText)
	hourValid := errH == nil && h >= 0 && h <= 24
	minValid := errM == nil && m >= 0 && m <= 59
	if h == 24 && m > 0 {
		minValid = false
	}

	if !hourValid {
		rl.DrawRectangleLinesEx(hourBox.Rectangle, 2, rl.Red)
	}
	if !minValid {
		rl.DrawRectangleLinesEx(minBox.Rectangle, 2, rl.Red)
	}

	// validate and set time, with hints
	if hourValid && minValid {
		if h != themechanger.GetHour() {
			themechanger.SetHour(h)
		}
		if m != themechanger.GetMinute() {
			themechanger.SetMinute(m)
		}
		hint := fmt.Sprintf("Valid (%02d:%02d), saved!", h, m)
		rl.DrawTextEx(font, hint, rl.NewVector2(row.X, row.Y), 16, 0, theme.Foreground)
	}
}

```
