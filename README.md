# Serve Me Up

```bash
go build && ./serve-me-up
```

```bash
curl -X POST -d 'Hello' localhost:8000
```

## Query Parameters

### status

Pass this to return a specific status code of the request.

```bash
curl 'localhost:8000?status=401'
```

### content

Pass this to return a content body.

```bash
curl 'localhost:8000?content=Hello'
```

### stall

Pass this (milliseconds) to let the server stall for a time until responding.

```bash
curl 'localhost:8000?stall=5000'
```
