# Go mínimo

Servidor HTTP em Go, só com a biblioteca padrão, pronto para o [Fabroku](https://docs.fabroku.fabricadesoftware.ifc.edu.br).

| Arquivo | Para quê |
|---|---|
| `go.mod` | O Fabroku detecta Go por ele e compila o projeto |
| `Procfile` | `web: bin/go-minimo` (o binário leva o nome do último pedaço do módulo) |

O app escuta na porta da variável `PORT`, que o Fabroku define.

## No Fabroku

**Novo app** → este repositório, branch `main` → **Deploy App**. Não precisa de variável.

## Local

```bash
go run .
# http://localhost:5000
```
