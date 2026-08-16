# go-dnslookup

`nslookup` 在不同机器上不一定装，`dig` 更是 Unix 专属。go-dnslookup 是个单文件 DNS 查询工具，纯标准库，跨平台：

```bash
go-dnslookup example.com
go-dnslookup -type MX example.com
go-dnslookup -type AAAA example.com
go-dnslookup -server 8.8.8.8:53 example.com
```

支持类型：`A` / `AAAA` / `CNAME` / `MX` / `TXT` / `NS`。`-server` 不填就用系统默认 DNS。

## License

MIT
