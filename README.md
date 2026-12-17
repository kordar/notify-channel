# notify-channel

多渠道通知的**投递契约**（`Channel` / `Job` / `Result`）。框架无关，可被 goadmin-notify 编排层与各渠道实现库共同依赖。

```bash
go get github.com/kordar/notify-channel@v0.1.0
```

## 分层

```text
业务编排（goadmin-notify）──► notify-channel（本库）
                                ▲
渠道实现（dingtalk / wechat / …）┘
站内 inapp 由 goadmin-message 实现，不单独成仓。
```

## 扩展渠道

实现 `Channel`，在宿主 Fx 注入 `group:"notify-channels"`（或等价装配）。勿在本库依赖 goadmin。
