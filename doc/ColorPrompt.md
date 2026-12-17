https://colors.xiaoxiaodong.ai/colors/ 检查中国传统色网站，为我的autoduck应用选择如下颜色:

```go
type Theme struct {
    Foreground rl.Color
    Background rl.Color
    Buttonr1.Colorr1.Color
    Box
    Accent
    r1.Co1or
}
```

其中Accent会通过系统自己的主题色自动获取，如果没有你可以选一个颜色来代替。

- 使用raylibgo绘图，因此颜色必须是rl.Color类型
- 新建两个变量，一个LightTheme一个DarkTheme
- 没有NewTheme函数!也不需要
- 两个Theme的配色均为偏中性，柔和
