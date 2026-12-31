#!/usr/bin/env bash
set -Eeuo pipefail
if [[ $# != 3 || ! $1 =~ ^[a-zA-Z0-9_][a-zA-Z0-9_.-]*@[a-zA-Z0-9_.-]+$ || ! $2 =~ ^[0-9]+$ || ! $3 =~ ^[a-zA-Z0-9_][a-zA-Z0-9_.-]{0,127}$ ]]; then
  echo "用法: $0 用户名@服务器 SSH端口 镜像版本" >&2
  exit 2
fi
cd "$(dirname "$0")/.."
image=rengar-admin-gin:$3
remote=(ssh -p "$2" "$1")
go test ./...
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags='-s -w' -o bin/server ./cmd/server
docker buildx build --platform linux/amd64 --load -f deploy/Dockerfile -t "$image" .
docker save "$image" | gzip -1 | "${remote[@]}" 'set -o pipefail; gunzip | docker load'
"${remote[@]}" "bash -s -- '$image'" <<'REMOTE'
set -Eeuo pipefail
exec 9>/run/lock/rengar-admin-backend.lock
flock -n 9 || exit 1
image=$1
name=rengar-admin-gin
config=/opt/rengar-admin-gin/env/.env.prod
[[ -r $config ]] || { echo "缺少生产配置 $config" >&2; exit 1; }
for key in DB_HOST DB_DATABASE DB_USERNAME REDIS_HOST; do grep -q "^$key=." "$config"; done
grep -Eq '^(JWT_SECRET|TOKEN_SECRET_KEY)=.' "$config"
for service in mysql8 redis; do
  [[ $(docker inspect -f '{{if index .NetworkSettings.Networks "shared-services"}}{{.State.Running}}{{end}}' "$service") == true ]]
done
old=$name
if ! docker inspect "$old" >/dev/null 2>&1; then old=rengar-admin-python; fi
[[ $(docker port "$old" 8000/tcp) == 127.0.0.1:8000 ]]
run=(docker run -d --network shared-services --env-file "$config" -e APP_ENV=prod -e GIN_MODE=release -e SERVER_PORT=8000 -e SERVER_HOST=0.0.0.0)
check() {
  curl -fsS --max-time 6 -X POST "$1/captcha/generate" | python3 -c '
import json,sys
r=json.load(sys.stdin)
sys.exit(0 if r["code"]=="000000" and all(r["data"].get(k) for k in ("captchaId","backgroundImage","puzzleImage")) else 1)'
}
ready() {
  for i in {1..20}; do
    if check "$1" 2>/dev/null; then return 0; fi
    sleep 1
  done
  return 1
}
probe=$("${run[@]}" -p 127.0.0.1::8000 "$image")
trap 'docker rm -f "$probe" >/dev/null' EXIT
ready "http://$(docker port "$probe" 8000/tcp)" || { echo '预检失败，原服务未切换' >&2; exit 1; }
docker rm -f "$probe" >/dev/null
trap - EXIT
previous=$old
new=
rollback() {
  trap - ERR INT TERM
  if [[ -n $new ]]; then docker rm -f "$new" >/dev/null; fi
  if [[ $previous != "$old" ]]; then docker rename "$previous" "$old"; fi
  docker start "$old" >/dev/null
  echo "已恢复 $old" >&2
  exit 1
}
trap rollback ERR INT TERM
docker stop "$old" >/dev/null
if [[ $old == "$name" ]]; then
  docker rename "$old" "$name-backup-$$"
  previous=$name-backup-$$
fi
new=$("${run[@]}" --restart unless-stopped --name "$name" -p 127.0.0.1:8000:8000 "$image")
ready http://127.0.0.1:8000
check https://rengar-admin-api.rengarjs.cn
trap - ERR INT TERM
if [[ $old == "$name" ]]; then docker rm "$previous" >/dev/null; fi
echo "部署完成 $image"
REMOTE
