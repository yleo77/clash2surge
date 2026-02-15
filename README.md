# clash2surge

把 Shadowrocket(Trojan) 订阅链接转换为 Surge 可用的代理节点列表。

## Surge 兼容性

- 本工具输出的是 `[Proxy]` 段可直接使用的 Trojan 策略行：
  - `节点名 = trojan, server, port, password=..., sni=..., skip-cert-verify=...`
- 推荐版本（已按当前官方文档语法设计）：
  - Surge iOS `5.x+`
  - Surge Mac `5.x+`（`6.x` 同样适用）
- 历史信息（官方更新日志）：
  - Surge Mac `3.4.0` 已引入 Trojan 协议支持。
- 说明：
  - 更老版本可能可用，但本项目未做回归验证，建议优先使用 iOS 5+/Mac 5+。

## 前置条件

- Go 1.22+

## 构建

```bash
go build -o c2s ./cmd/c2s
```

## 使用

```bash
./c2s -u "https://example.com/rss/xxx" -o "/tmp/surge-proxies.list"
```

可选参数：

- `-t, --timeout` 请求超时，默认 `15s`
- `--no-header` 不输出注释头

## 输出示例

```text
# generated-by: clash2surge
# generated-at: 2026-02-14T20:00:00Z
# source: https://example.com/rss/xxx
# total: 2 valid: 2 skipped: 0

HK = trojan, hk.example.com, 443, password=secret, sni=cdn.hk.example.com, skip-cert-verify=false
JP = trojan, jp.example.com, 443, password=secret2, skip-cert-verify=false
```

## 退出码

- `0` 转换成功
- `1` 转换失败（拉取失败、解码失败、无有效节点、写文件失败）
- `2` CLI 参数错误
