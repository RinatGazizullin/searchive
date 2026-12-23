# Progress: agent6-devops-ci

- **Status:** `done`
- **Branch:** `feature/agent6-devops-ci` (от `develop`, Git Flow; готово к интеграции координатором)
- **Last commit:** uncommitted in isolated worktree (по инструкции координатора `git checkout` и `git commit` не выполнялись)
- **Updated at:** `2026-12-21 17:15`

## Чек-лист
- [x] 6.1. Скрипты деплоя для `helios` (FreeBSD 14.5-STABLE amd64):
  - `deploy/helios/service.sh` (POSIX `/bin/sh`, загрузка `$HOME/searchive/.env`, принудительные права `chmod 700` на каталог и `chmod 600` на `.env`/логи, `start|stop|restart|status|logs` через `/usr/sbin/daemon -f -r -R 3 -P "$SUPERVISOR_PID" -p "$SERVER_PID" -o "$LOG_FILE"`)
  - `deploy/helios/deploy.sh` (POSIX `/bin/sh`, `./searchive-server.new migrate up` → бэкап `.prev` → атомарный `mv` → `service.sh restart` → цикл healthcheck `/usr/local/bin/curl -sf "http://127.0.0.1:${HTTP_PORT}/healthz"` → автооткат на `.prev` при сбое)
  - `deploy/helios/push-local.sh` (резервная кросс-компиляция `CGO_ENABLED=0 GOOS=freebsd GOARCH=amd64`, сборка `frontend` при наличии, `rsync` на `se.ifmo.ru:2222` и запуск удалённого `deploy.sh`)
  - `deploy/helios/.env.example` (все переменные окружения из `backend/internal/infrastructure/config/config.go`)
- [x] 6.2. Инфраструктура узла хранения и обработки (`deploy/worker-node/`):
  - `deploy/worker-node/compose.prod.yaml` (`minio` с healthcheck, `minio-init` для бакета/доступа/CORS, `caddy`, `ssh-tunnel`, `worker` из `ghcr.io/rinatgazizullin/searchive-worker:latest`)
  - `deploy/worker-node/Caddyfile` (HTTPS Let's Encrypt, CORS для `GET`/`PUT`/`HEAD`/`OPTIONS` presigned URLs, сохранение оригинального `Host` для AWS SigV4)
  - `deploy/worker-node/tunnel/Dockerfile` (Alpine + `autossh` + `openssh-client`, `StrictHostKeyChecking=yes`, форвардинг локального gRPC-порта на `127.0.0.1:<HELIOS_GRPC_PORT>` через `se.ifmo.ru:2222`)
  - `deploy/worker-node/.env.example` (настройки MinIO, Caddy, Worker, SSH-туннеля)
- [x] 6.3. GitHub Actions CI (`.github/workflows/ci.yml`):
  - Триггеры Git Flow: `push` (`develop`, `main`, `release/**`, `hotfix/**`) и `pull_request` (`develop`, `main`)
  - Джобы: `commits` (`cog check`), `database` (`postgres:18` + `goose` migrations + `sqlc compile/vet/diff`), `backend` (`go vet` + `golangci-lint` + `go test -race` + FreeBSD amd64 cross-compile), `frontend` (условный при наличии `frontend/package.json`: `tsc --noEmit`, `lint`, `build`), `worker` (условный при наличии `worker/go.mod` / `worker/Dockerfile`: Go tests + Docker build check)
- [x] 6.4. GitHub Actions CD (`.github/workflows/deploy.yml`):
  - Триггеры: теги `v*` и `workflow_dispatch` с boolean-флагами `deploy_helios` и `deploy_vps`
  - Сборка `frontend/dist` → `backend/web/dist`, кросс-компиляция `searchive-server-freebsd-amd64` + SHA-256, публикация GitHub Release, условный деплой на `helios` (`rsync` + `deploy.sh`), сборка/публикация `worker` в GHCR, условный деплой на VPS (`rsync` + `docker compose pull && up -d --build --remove-orphans`)
- [x] 6.5. Корневой `Makefile` (`db-up`, `db-down`, `migrate-up`, `migrate-down`, `migrate-status`, `sqlc`, `proto`, `test`, `test-backend`, `test-worker`, `build-helios`, `lint`) и полная верификация.

## Текущий шаг (чтобы следующий запуск продолжил без потерь)
- Все задачи 6.1–6.5 выполнены полностью; рабочая копия готова к интеграции координатором в `feature/agent6-devops-ci` и слиянию в `develop`.

## Принятые решения и важные детали
- Для ограничения SSH-ключа туннеля на `helios` (`~/.ssh/authorized_keys`) использовать префикс:
  `restrict,port-forwarding,permitopen="127.0.0.1:39090" ssh-ed25519 <PUBKEY> searchive-worker-tunnel`
- В `deploy/worker-node/Caddyfile` не переопределяется `header_up Host`, чтобы сохранять оригинальный внешний `Host` для корректной проверки подписи AWS SigV4 presigned URLs в MinIO; дублирующие upstream CORS-заголовки сбрасываются через `header_down -Access-Control-*`.
- В `deploy/worker-node/compose.prod.yaml` переменные внутри shell-команды `minio-init` экранированы через `$$`, чтобы Docker Compose передавал их контейнеру во время выполнения, а не подставлял пароли в аргументы команды.
- В `.github/workflows/ci.yml` и `.github/workflows/deploy.yml` контекст сборки `worker/Dockerfile` автоопределяется (`.` vs `worker`) в зависимости от путей в `Dockerfile`, а джобы `frontend` и `worker` безопасно проверяют наличие соответствующих модулей.
- Для всех 11 созданных файлов кода и конфигураций соблюдено правило нулевых комментариев (`docs/plan.md` §1.4; только `#!/bin/sh` в скриптах).

## Блокеры / запросы на изменение общих контрактов
- Нет. Note: `shellcheck` не установлен в локальном окружении (`which shellcheck` отсутствует), вместо него выполнены `sh -n`, автоматическая проверка отсутствия bash-измов и smoke-тест прав/статуса `service.sh`.

## Последняя верификация
- Команды:
  - `sh -n deploy/helios/service.sh deploy/helios/deploy.sh deploy/helios/push-local.sh`
  - `python3` (`yaml.safe_load` для `.github/workflows/ci.yml`, `.github/workflows/deploy.yml`, `deploy/worker-node/compose.prod.yaml`; проверка 0 комментариев и 0 bash-измов)
  - `docker compose -f deploy/worker-node/compose.prod.yaml --env-file deploy/worker-node/.env.example config`
  - `make -n` для всех 12 целей `Makefile`
  - `make test-backend && make lint && make build-helios`
  - Smoke-тест `service.sh status` (проверка `chmod 700`, `chmod 600`, код возврата `3`)
- Результат: PASS (все проверки зелёные, FreeBSD amd64 ELF-бинарник успешно собран, 0 комментариев в коде).
