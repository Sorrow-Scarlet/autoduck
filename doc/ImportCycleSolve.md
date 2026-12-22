<!-- 基于ConfigDesign会话 -->

# Question

lsp和编译器均提示，我的themechanger和persistence两个包出现了import cycle的问题。

# Detail

- themechanger保存着 TimeOfDay和AutoMode
- persistence.Init() return Config type
- themechanger.Init(cfg persistence.Config)

此问题最优解应是什么? 是否应该将themechanger的两个类型移动到persistence中
