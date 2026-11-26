#!/usr/bin/env bash
# 前后端端到端联调：启动后端 + Vite dev，经前端代理验证登录/菜单/健康/鉴权边界
set -uo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
FAIL=0
step() { echo "==== $1 ===="; }
ok()   { echo "PASS: $1"; }
bad()  { echo "FAIL: $1"; FAIL=1; }

step "启动后端 :8000"
pkill -9 -f 'cmd/main' 2>/dev/null; pkill -9 -f 'exe/main' 2>/dev/null; pkill -9 -f 'vite' 2>/dev/null; sleep 1
( ADMIN_USERNAME=admin ADMIN_PASSWORD=admin123 go run "$ROOT/cmd/main.go" > /tmp/e2e_be.log 2>&1 & )
for i in $(seq 1 30); do curl -s http://localhost:8000/healthz >/dev/null 2>&1 && break; sleep 1; done
curl -s http://localhost:8000/healthz >/dev/null 2>&1 && ok "backend healthz" || { bad "backend healthz"; pkill -9 -f 'cmd/main'; exit 1; }

step "启动前端 Vite :5173"
( cd "$ROOT/admin-web" && npm run dev > /tmp/e2e_fe.log 2>&1 & )
for i in $(seq 1 40); do curl -s -o /dev/null http://localhost:5173/ 2>/dev/null && break; sleep 1; done
curl -s -o /dev/null http://localhost:5173/ 2>/dev/null && ok "frontend index" || { bad "frontend index"; pkill -9 -f 'vite'; exit 1; }

step "经前端代理: /healthz"
H=$(curl -s -o /dev/null -w '%{http_code}' http://localhost:5173/healthz); [ "$H" = "200" ] && ok "proxy /healthz $H" || bad "proxy /healthz $H"

step "经前端代理: 登录"
LOGIN=$(curl -s -X POST http://localhost:5173/api/v1/admin/login -H 'Content-Type: application/json' -d '{"username":"admin","password":"admin123"}')
LC=$(echo "$LOGIN" | python3 -c 'import sys,json;print(json.load(sys.stdin)["code"])' 2>/dev/null)
TOKEN=$(echo "$LOGIN" | python3 -c 'import sys,json;print(json.load(sys.stdin)["data"]["token"])' 2>/dev/null)
[ "$LC" = "0" ] && ok "login code=$LC" || bad "login $LOGIN"
[ -n "$TOKEN" ] && ok "login token len=${#TOKEN}" || bad "login token"

step "经前端代理: 菜单"
M=$(curl -s http://localhost:5173/api/v1/admin/menus -H "Authorization: Bearer $TOKEN" | python3 -c 'import sys,json;print(len(json.load(sys.stdin)["data"]["menus"]))' 2>/dev/null)
[ "$M" = "9" ] && ok "menus count=$M" || bad "menus $M"

step "经前端代理: 未鉴权 401"
UA=$(curl -s http://localhost:5173/api/v1/admin/menus | python3 -c 'import sys,json;print(json.load(sys.stdin)["code"])' 2>/dev/null)
[ "$UA" = "401" ] && ok "unauth code=$UA" || bad "unauth $UA"

pkill -9 -f 'cmd/main' 2>/dev/null; pkill -9 -f 'exe/main' 2>/dev/null; pkill -9 -f 'vite' 2>/dev/null; true

echo
if [ "$FAIL" = "0" ]; then echo "==== FULLSTACK E2E PASS ===="; else echo "==== FULLSTACK E2E FAILED ===="; fi
exit $FAIL
