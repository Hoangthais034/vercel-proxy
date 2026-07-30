# Vercel Proxy

Simple HTTP proxy for Vercel.

### Deploy

1. Push code lên GitHub repo của bạn.
2. Vào [vercel.com](https://vercel.com) → Import Git Repository → chọn repo → Deploy.
3. Set environment variables (nếu cần):

| Variable | Value | Mô tả |
|----------|-------|-------|
| `FORCE_REFERER` | `true` | Tự động thêm Referer header khi request gốc thiếu |
| `CUSTOM_REFERER` | `https://gelbooru.com/` | Referer value (mặc định lấy origin của URL đích) |
| `SOCKS5_PROXY` | `host:port` | SOCKS5 proxy cho upstream request (nếu cần) |

### Usage

```
curl -L https://project.vercel.app/https://gelbooru.com/index.php?page=post&s=view&id=12345
```

```javascript
fetch("https://project.vercel.app/https://example.com")
  .then(res => res.text())
  .then(console.log)
```

### Docker (self-host)

```bash
docker build -t vercel-proxy .
docker run -d --name vercel-proxy -p 3000:3000 vercel-proxy --config /path/to/config.json
```

### Config file

```json
{
  "forceReferer": true,
  "customReferer": "https://gelbooru.com/"
}
```

### License

MIT