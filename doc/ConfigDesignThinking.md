# Context

- golang1.27

# Describe

我在设计一个应用，他需要读取和写入config的能力。

# Task

- 提供Config设计思路
- 提供示例代码

# Requirements

- 使用JSON作为配置文件
- CGO = 0
- 纯go标准库
- 不写任何注释，用户会审查代码并自行注释。
- 若你更新后的代码会破坏注释，在原有注释上方添加注释`// TODO-UPDATE-COMMENT: {Reason} ---`。
- 生成`命令式`，`过程式`的代码，便于理解。

# 需要持久保存的内容

- 日出时间
- 日落时间
- 自动模式

其中

时间均为:

```go
type TimeOfDay struct {
	Hour   int
	Minute int
}

```

自动模式为

```go
type AutoMode int

const (
	BasedOnTime AutoMode = iota
	BasedOnPosition
	BasedOnSystem
)

```
