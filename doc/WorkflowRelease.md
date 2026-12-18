# Context

- raylibgo
- golang 1.27

# Question

我的项目需要使用github action自动构建并发布

# Requirements

- 仅在["有git tag时","网页端手动"]触发
  - tag格式固定为 `X.Y.Z` X,Y,Z均为uint类型
- 当前本机构建使用命令为 `go build -ldflags="-s -w -H=windowsgui" -o ./bin/audoduck.exe build.go`
- 推送release时，根据tag新建release
- release note统一使用提交消息(已知提交消息遵守`约定式提交`)
