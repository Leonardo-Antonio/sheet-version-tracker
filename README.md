# Excel Repo Versions

A CLI tool written in Go to fetch and format Google Sheets data containing version deployments of repositories.

## Configuración y Variables de Entorno

Toda la información sensible está centralizada en variables de entorno. Para ejecutar el proyecto localmente, debes crear un archivo `.env` en el directorio raíz.

1. Instala las dependencias del proyecto de Go:
   ```bash
   go mod tidy
   ```
2. Crea el archivo `.env` en la raíz de tu proyecto:
   ```env
   SHEET_ID=1KGdgndLSTuwgacey3oFuz_sssjtrwpKQHWQAmrqN7xs
   SHEET_GID=2136901111
   ```

## Ejecución

```bash
go run main.go [flags] <repo>...

Flags:
  --last       cantidad de versiones más recientes a mostrar por repo (por defecto: 1)
  --sheet      ID del Google Sheet (por defecto obtenido de .env -> SHEET_ID)
  --gid        GID de la pestaña del Google Sheet (por defecto obtenido de .env -> SHEET_GID)
  --no-color   deshabilita la salida con color
```

Ejemplo de ejecución:

```bash
go run main.go ms-users ms-promotions --last=2


# output
➜  excelversion ms-users  --last=1
Repo Versions · fetching sheet...

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  ms-users                                 v1.0.313
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  Version     v1.0.313 (latest)
  Developer   Leonardo Nolasco
  Sprint      S81
  Branch      GEN4-4411
  Task        Login error Google Apps Script
  Done        —
```
