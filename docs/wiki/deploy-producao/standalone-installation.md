# Instalação Standalone (sem Docker)

Guia para instalar, compilar e rodar o Evolution GO diretamente no servidor, sem Docker — incluindo **Linux ARM64** (aarch64) e **Linux AMD64** (x86_64).

## Índice

- [Requisitos](#requisitos)
- [Arquiteturas suportadas](#arquiteturas-suportadas)
- [Obter o código](#obter-o-código)
- [Configuração do .env](#configuração-do-env)
- [Build nativo (recomendado)](#build-nativo-recomendado)
- [Build cruzado para ARM64](#build-cruzado-para-arm64)
- [Baixar binário pronto do CI](#baixar-binário-pronto-do-ci)
- [Rodando o binário](#rodando-o-binário)
- [Serviço com Supervisor](#serviço-com-supervisor)
- [Serviço com systemd](#serviço-com-systemd)
- [Troubleshooting ARM64](#troubleshooting-arm64)

---

## Requisitos

### Em tempo de execução

- Linux (glibc ou musl; veja [Troubleshooting ARM64](#troubleshooting-arm64))
- PostgreSQL 12+ (o app cria os bancos automaticamente na primeira execução, se o usuário tiver permissão)
- Porta livre (padrão `8080`, configurável em `SERVER_PORT`)

### Para compilar

- Go 1.26+ (`go version`)
- Compilador C (`gcc`/`clang`) — **obrigatório**, pois a dependência `webp` usa CGO
- Bibliotecas de desenvolvimento: `libwebp-dev`, `libjpeg-turbo-dev` (`build-base` no Alpine)
- `make` (opcional, mas recomendado)

Debian/Ubuntu:

```bash
sudo apt-get update
sudo apt-get install -y build-essential libwebp-dev libjpeg-turbo8-dev git make
```

Alpine:

```bash
sudo apk add --no-cache go build-base libwebp-dev libjpeg-turbo-dev git make
```

Fedora/RHEL:

```bash
sudo dnf install -y gcc make libwebp-devel libjpeg-turbo-devel git
```

---

## Arquiteturas suportadas

| Plataforma | Build nativo | Cross-compile | CI (artifacts) |
|------------|--------------|---------------|----------------|
| linux/amd64 (x86_64) | `make build` | `make build-linux` | `evolution-go-linux-amd64` |
| linux/arm64 (aarch64) | `make build` | `make build-linux-arm64` | `evolution-go-linux-arm64` |
| windows/amd64 | — | `make build-windows` | — |

Confirme a arquitetura do servidor:

```bash
uname -m          # aarch64/arm64 = ARM64 | x86_64 = AMD64
```

---

## Obter o código

```bash
git clone https://github.com/evolution-foundation/evolution-go.git
cd evolution-go

# ou o seu fork:
# git clone https://github.com/silasrm/evolution-go.git
```

---

## Configuração do `.env`

O binário lê automaticamente o arquivo `.env` do diretório de trabalho (`godotenv.Load(".env")`).
A flag `-dev` **não** é mais obrigatória para carregar o `.env`; ela só torna a ausência do arquivo um erro fatal.
Variáveis já presentes no ambiente do processo (systemd/Supervisor/shell) têm precedência sobre o arquivo.

```bash
cp .env.example .env
```

Valores mínimos:

```env
SERVER_PORT=8080
CLIENT_NAME=evolution
GLOBAL_API_KEY=<sua-chave-segura>

POSTGRES_AUTH_DB=postgresql://usuario:senha@localhost:5432/evogo_auth?sslmode=disable
POSTGRES_USERS_DB=postgresql://usuario:senha@localhost:5432/evogo_users?sslmode=disable
DATABASE_SAVE_MESSAGES=false

WADEBUG=INFO
LOGTYPE=console
```

Regras da validação de banco (`pkg/config/config.go`):

- `POSTGRES_USERS_DB` preenchido **ou** todas as variáveis separadas (`POSTGRES_HOST`, `POSTGRES_PORT`, `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB`) preenchidas.
- `DATABASE_SAVE_MESSAGES` e `GLOBAL_API_KEY` são obrigatórios.

> Senhas com caracteres especiais (`@`, `#`, `/`) precisam de URL-encode quando usadas na DSN, ou prefira as variáveis separadas.

---

## Build nativo (recomendado)

Compilar no próprio servidor elimina qualquer problema de arquitetura/loader:

```bash
cd /home/kronn/sites/evolution-go     # ajuste o caminho
make build                            # -> build/evolution-go
```

Sem `make`:

```bash
CGO_ENABLED=1 go build -ldflags "-X main.version=$(cat VERSION)" \
  -o build/evolution-go ./cmd/evolution-go
```

Resultado: binário com a arquitetura do host (`linux/arm64` num servidor ARM64).

---

## Build cruzado para ARM64

O `webp` exige CGO, então o cross-compile precisa de um toolchain C para ARM64. O Makefile detecta o compilador automaticamente (`ARM64_CC`).

### A partir de x86_64 Linux

```bash
sudo apt-get install -y gcc-aarch64-linux-gnu
make build-linux-arm64            # -> build/evolution-go-linux-arm64
```

### A partir de macOS

```bash
brew install messense/macos-cross-toolchains/aarch64-unknown-linux-gnu
make build-linux-arm64 ARM64_CC=aarch64-unknown-linux-gnu-gcc
```

### Em host Linux ARM64

```bash
make build-linux-arm64            # usa o gcc nativo automaticamente
# ou simplesmente:
make build
```

### Via Docker buildx (sem toolchain local)

```bash
docker buildx build --platform linux/arm64 -t evolution-go:arm64 .
# extraia o binário da imagem, se necessário
```

O target também falha com mensagem clara e instruções quando não há cross-compiler instalado:

```bash
make build-linux-arm64
# ❌ Cross-compiler C 'aarch64-linux-gnu-gcc' não encontrado. ...
```

### Verificando o binário gerado

```bash
file build/evolution-go-linux-arm64
# deve mostrar: ELF 64-bit LSB executable, ARM aarch64
```

---

## Baixar binário pronto do CI

O workflow **Build Binaries** (`.github/workflows/build_binaries.yml`) gera automaticamente:

- `evolution-go-linux-amd64`
- `evolution-go-linux-arm64`

Disparos:

- **push de tag `v*`** → artifacts + GitHub Release;
- **Actions → Build Binaries → Run workflow** → artifacts apenas.

```bash
git tag v0.7.3-arm64
git push origin v0.7.3-arm64
```

Depois baixe o artifact/release e copie para o servidor:

```bash
scp evolution-go-linux-arm64 usuario@servidor:/home/kronn/sites/evolution-go/
ssh usuario@servidor
cd /home/kronn/sites/evolution-go
chmod +x evolution-go-linux-arm64
```

> Os binários do CI são linkados dinamicamente: em hosts Alpine/musl prefira o build nativo no servidor (`make build`) ou o build via Docker buildx.

---

## Rodando o binário

```bash
cd /home/kronn/sites/evolution-go
./build/evolution-go
# ou, se copiou para outro nome:
./evolution-go-linux-arm64
```

- O `.env` da pasta atual é lido automaticamente.
- Para logs em arquivo/erro fatal quando faltar `.env`, use `-dev`:

```bash
./evolution-go-linux-arm64 -dev
```

Teste rápido:

```bash
curl -s -o /dev/null -w "HTTP %{http_code}\n" http://localhost:8080/
# 503 antes da ativação da licença é esperado
```

---

## Serviço com Supervisor

`/etc/supervisor/conf.d/evolution-go.conf`:

```ini
[program:evolution-go]
directory=/home/kronn/sites/evolution-go
command=/home/kronn/sites/evolution-go/build/evolution-go
user=kronn
autostart=true
autorestart=true
environment=HOME="/home/kronn"
stdout_logfile=/var/log/supervisor/evolution-go.log
stderr_logfile=/var/log/supervisor/evolution-go.err
```

> Garanta que o `command` aponte para um binário existente e com a arquitetura correta do servidor.

```bash
sudo supervisorctl reread
sudo supervisorctl update
sudo supervisorctl start evolution-go
sudo supervisorctl status evolution-go
sudo tail -f /var/log/supervisor/evolution-go.err
```

---

## Serviço com systemd

`/etc/systemd/system/evolution-go.service`:

```ini
[Unit]
Description=Evolution GO API
After=network.target postgresql.service

[Service]
Type=simple
User=kronn
Group=kronn
WorkingDirectory=/home/kronn/sites/evolution-go
EnvironmentFile=-/home/kronn/sites/evolution-go/.env
ExecStart=/home/kronn/sites/evolution-go/build/evolution-go
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
```

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now evolution-go
sudo systemctl status evolution-go
sudo journalctl -u evolution-go -f
```

---

## Troubleshooting ARM64

### `Could not open '/lib64/ld-linux-x86-64.so.2'` ou `ERROR (no such file)` no Supervisor

O kernel devolve ENOENT quando o interpretador dinâmico do binário não existe. Causas:

1. Binário **x86_64** rodando em host **ARM64** — confirme com `uname -m` e `file`.
2. Binário **glibc** rodando em host **musl/Alpine** — falta `/lib64/ld-linux-...`.

Diagnóstico:

```bash
uname -m
file evolution-go-linux-arm64 build/evolution-go
ldd evolution-go-linux-arm64 || true
```

Soluções:

- Compile nativamente no servidor: `make build`.
- Ou use o artifact `evolution-go-linux-arm64` do CI/release.
- Em Alpine/musl, compile no host (`apk add build-base`) ou via `docker buildx build --platform linux/arm64`.

### `required database configuration variables are missing`

- Confirme que existe um `.env` na pasta atual (ou que as variáveis estão no ambiente do serviço).
- O app precisa de `POSTGRES_USERS_DB` **ou** todas as variáveis separadas `POSTGRES_*`.
- Também são obrigatórios `GLOBAL_API_KEY` e `DATABASE_SAVE_MESSAGES`.

### Porta ocupada

```bash
lsof -iTCP:8080 -sTCP:LISTEN -P
```

Troque `SERVER_PORT` no `.env` ou ajuste o serviço que está na 8080 (ex.: nginx).

### Banco não criado automaticamente

O app tenta criar os bancos `evogo_auth` e `evogo_users`. O usuário do Postgres precisa de permissão de `CREATEDB` (ou crie os bancos manualmente):

```bash
createdb evogo_auth
createdb evogo_users
```
