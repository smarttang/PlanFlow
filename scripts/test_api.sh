#!/bin/bash
# PlanFlow API 集成测试
BASE_URL="${BASE_URL:-http://localhost:8080}"

echo "=== PlanFlow API 测试 ==="
echo "BASE_URL=$BASE_URL"
echo ""

echo "1. 健康检查"
curl -s "$BASE_URL/health" | head -5
echo -e "\n"

echo "2. 登录"
LOGIN=$(curl -s -X POST "$BASE_URL/api/v1/auth/login" \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@workbench.local","password":"Admin123"}')
echo "$LOGIN" | head -3
TOKEN=$(echo "$LOGIN" | grep -o '"token":"[^"]*"' | cut -d'"' -f4)
echo "Token: ${TOKEN:0:20}..."
echo ""

if [ -z "$TOKEN" ]; then
  echo "登录失败，请确保 Backend 已启动且默认管理员已创建"
  exit 1
fi

echo "3. 获取 Profile"
curl -s "$BASE_URL/api/v1/auth/profile" -H "Authorization: Bearer $TOKEN" | head -3
echo -e "\n"

echo "4. 期望清单列表"
curl -s "$BASE_URL/api/v1/expectations?page=1&page_size=5" -H "Authorization: Bearer $TOKEN" | head -5
echo -e "\n"

echo "5. 执行任务列表"
curl -s "$BASE_URL/api/v1/tasks?page=1&page_size=5" -H "Authorization: Bearer $TOKEN" | head -5
echo -e "\n"

echo "测试完成"
