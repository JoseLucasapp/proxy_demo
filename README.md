# Proxy Pattern (Go)
Virtual (lazy), Caching e Protection (roles).

## Rodar
go run .
go test -v

## Esperado
- 1ª chamada ~1200 ms, 2ª ~0–10 ms (cache)
- Viewer bloqueado: "acesso negado"