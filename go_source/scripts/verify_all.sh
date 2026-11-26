#!/usr/bin/env bash
# 无人值守完整验收：后端全测 + 前端类型/单测/构建 + Compose 语法 + 运行冒烟
set -uo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"
FAIL=0
step() { echo; echo "==== $1 ===="; }
ok()   { echo "PASS: $1"; }
bad()  { echo "FAIL: $1"; FAIL=1; }

step "后端 gofmt"
if [ -z "$(gofmt -l $(rg --files -g '*.go' 2>/dev/null) 2>/dev/null)" ]; then ok gofmt; else bad gofmt; fi

step "后端 go vet"
go vet ./... && ok vet || bad vet

step "后端 go test -race"
go test ./... -race && ok test || bad test

step "后端 go build"
go build ./... && ok build || bad build

step "前端 typecheck / unit test / build"
( cd admin-web \
  && npx vue-tsc --noEmit && ok "vue-tsc" \
  && npx vitest run && ok "vitest" \
  && npm run build >/dev/null && ok "vite build" ) || bad "frontend"

step "docker compose config"
DB_ROOT_PASS=r DB_PASS=db JWT_SECRET=12345678901234567890123456789012 \
PAY_SIGN_KEY=p ADMIN_PASSWORD=adm TX_PUSH_DOMAIN=p.com TX_PLAY_DOMAIN=p.com \
TX_PUSH_KEY=k CORS_ALLOW_ORIGINS=https://a.com docker compose config -q \
  && ok compose || bad compose

step "运行冒烟（无库：healthz/readyz/openapi/login/menus/鉴权边界）"
pkill -9 -f 'cmd/main' 2>/dev/null; pkill -9 -f 'exe/main' 2>/dev/null; sleep 1
( ADMIN_USERNAME=admin ADMIN_PASSWORD=admin123 go run cmd/main.go > /tmp/verify_be.log 2>&1 & )
for i in $(seq 1 30); do curl -s http://localhost:8000/healthz >/dev/null 2>&1 && break; sleep 1; done
H=$(curl -s -o /dev/null -w '%{http_code}' http://localhost:8000/healthz); [ "$H" = "200" ] && ok "healthz 200" || bad "healthz $H"
O=$(curl -s -o /dev/null -w '%{http_code}' http://localhost:8000/api/openapi.json); [ "$O" = "200" ] && ok "openapi 200" || bad "openapi $O"
A=$(curl -s http://localhost:8000/api/v1/admin/menus | python3 -c 'import sys,json;print(json.load(sys.stdin)["code"])' 2>/dev/null); [ "$A" = "401" ] && ok "unauth 401" || bad "unauth $A"
TOK=$(curl -s -X POST http://localhost:8000/api/v1/admin/login -H 'Content-Type: application/json' -d '{"username":"admin","password":"admin123"}' | python3 -c 'import sys,json;print(json.load(sys.stdin)["data"]["token"])' 2>/dev/null)
[ -n "$TOK" ] && ok "login token" || bad "login"
M=$(curl -s http://localhost:8000/api/v1/admin/menus -H "Authorization: Bearer $TOK" | python3 -c 'import sys,json;print(len(json.load(sys.stdin)["data"]["menus"]))' 2>/dev/null)
[ "$M" = "9" ] && ok "menus 9" || bad "menus $M"
pkill -9 -f 'cmd/main' 2>/dev/null; pkill -9 -f 'exe/main' 2>/dev/null

echo
if [ "$FAIL" = "0" ]; then echo "==== ALL PASS ===="; else echo "==== SOME FAILED ===="; fi
exit $FAIL
