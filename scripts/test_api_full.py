#!/usr/bin/env python3
"""
PlanFlow API 全量测试脚本
覆盖 Auth、Expectations、Tasks、Completed、Report、System、SystemConfig、Internal APIs
需 Backend 已启动，默认 http://localhost:8080
"""
import os
import json
import sys
from datetime import datetime
from typing import Optional

try:
    import requests
except ImportError:
    print("请安装 requests: pip install requests")
    sys.exit(1)

BASE_URL = os.environ.get("BASE_URL", "http://localhost:8080").rstrip("/")
WORKER_KEY = os.environ.get("WORKER_API_KEY", "worker-default-key")

results: list[dict] = []
token: Optional[str] = None
cleanup_ids: dict[str, list] = {"expectation": [], "task": [], "user": [], "role": [], "permission": []}


def run(name: str, method: str, path: str, expect_ok: bool = True, **kwargs) -> Optional[dict]:
    """执行请求并记录结果"""
    url = f"{BASE_URL}{path}"
    headers = kwargs.pop("headers", {})
    if token and "Authorization" not in headers:
        headers["Authorization"] = f"Bearer {token}"
    try:
        r = requests.request(method, url, headers=headers, timeout=10, **kwargs)
        body = r.json() if r.text else {}
        ok = r.status_code in (200, 201, 204) and (
            body.get("code", 200) in (200, 20000) or r.status_code == 204
        )
        status = "PASS" if ok == expect_ok else "FAIL"
        msg = body.get("message", r.reason) if not ok else ""
        results.append({"name": name, "status": status, "code": r.status_code, "msg": msg})
        print(f"  [{status}] {name} (HTTP {r.status_code})")
        if status == "FAIL":
            print(f"       -> {msg or r.text[:200]}")
        return body.get("data", body) if ok else None
    except Exception as e:
        results.append({"name": name, "status": "FAIL", "code": 0, "msg": str(e)})
        print(f"  [FAIL] {name} -> {e}")
        return None


def main():
    global token
    print("=" * 60)
    print("PlanFlow API 全量测试")
    print(f"BASE_URL={BASE_URL}")
    print("=" * 60)

    # T01 健康检查
    run("T01 健康检查", "GET", "/health")
    data = run("T01 健康检查 body", "GET", "/health")
    if data and data.get("status") != "ok":
        results[-1]["status"] = "FAIL"
        results[-1]["msg"] = "status != ok"

    # T02 登录
    login_resp = run("T02 用户登录", "POST", "/api/v1/auth/login", json={
        "email": "admin@workbench.local",
        "password": "Admin123",
    })
    if login_resp and isinstance(login_resp, dict):
        token = login_resp.get("token")
    if not token:
        # 兼容 data 包裹
        r = requests.post(f"{BASE_URL}/api/v1/auth/login", json={
            "email": "admin@workbench.local",
            "password": "Admin123",
        }, timeout=10)
        j = r.json() if r.text else {}
        token = (j.get("data") or j).get("token")
    if not token:
        print("\n登录失败，请确保 Backend 已启动且默认管理员 admin/Admin123 存在")
        print("提示: docker-compose logs backend 查看日志")
        sys.exit(1)
    print("  登录成功，获取 token")

    # T03 错误密码
    run("T03 错误密码拒绝", "POST", "/api/v1/auth/login", expect_ok=False, json={
        "email": "admin@workbench.local",
        "password": "wrong",
    })

    # T04 Profile
    run("T04 获取 Profile", "GET", "/api/v1/auth/profile")
    run("T05 获取 Permissions", "GET", "/api/v1/auth/permissions")
    run("T06 获取 Menus", "GET", "/api/v1/auth/menus")

    # Expectations
    run("T07 期望清单列表", "GET", "/api/v1/expectations?page=1&page_size=5")
    create_exp = run("T08 期望清单创建", "POST", "/api/v1/expectations", json={
        "title": "API测试期望",
        "description": "用于测试",
        "project_name": "test",
    })
    if create_exp and isinstance(create_exp, dict) and create_exp.get("id"):
        cleanup_ids["expectation"].append(create_exp["id"])
        run("T09 期望详情", "GET", f"/api/v1/expectations/{create_exp['id']}")

    # Tasks
    run("T10 任务列表", "GET", "/api/v1/tasks?page=1&page_size=5")
    run("T11 任务日历", "GET", "/api/v1/tasks/calendar?start=2025-01-01&end=2025-12-31")
    create_task = run("T12 任务创建", "POST", "/api/v1/tasks", json={
        "title": "API测试任务",
        "description": "测试",
    })
    if create_task and isinstance(create_task, dict) and create_task.get("id"):
        tid = create_task["id"]
        cleanup_ids["task"].append(tid)
        run("T13 任务详情", "GET", f"/api/v1/tasks/{tid}")
        run("T14 任务完成", "POST", f"/api/v1/tasks/{tid}/complete")
        # 完成后再建一个用于 overdue-review（如需要可先建再测）
    create_task2 = run("T15 任务创建2", "POST", "/api/v1/tasks", json={
        "title": "API测试任务-延期",
        "plan_start_at": "2020-01-01T09:00:00Z",
        "plan_end_at": "2020-01-02T18:00:00Z",
    })
    if create_task2 and isinstance(create_task2, dict) and create_task2.get("id"):
        tid2 = create_task2["id"]
        cleanup_ids["task"].append(tid2)
        run("T16 延期复盘", "POST", f"/api/v1/tasks/{tid2}/overdue-review", json={
            "review": "测试复盘",
            "action": "put_back",
        })

    # Completed
    run("T17 已完成列表", "GET", "/api/v1/completed?page=1&page_size=5")

    # Report
    run("T18 项目工时", "GET", "/api/v1/report/project-hours")
    run("T19 项目工时(日期)", "GET", "/api/v1/report/project-hours?start_date=2025-01-01&end_date=2025-12-31")

    # System Users
    run("T20 用户列表", "GET", "/api/v1/system/users")
    create_user = run("T21 用户创建", "POST", "/api/v1/system/users", json={
        "username": "testuser_api",
        "email": "test_api@test.local",
        "password": "Test123",
        "realName": "测试用户",
        "status": "enabled",
        "roleIds": [],
    })
    if create_user and isinstance(create_user, dict) and create_user.get("id"):
        uid = create_user["id"]
        cleanup_ids["user"].append(uid)
        run("T22 用户详情", "GET", f"/api/v1/system/users/{uid}")
        run("T23 用户更新", "PUT", f"/api/v1/system/users/{uid}", json={
            "username": "testuser_api",
            "email": "test_api@test.local",
            "realName": "测试用户-已改",
            "status": "enabled",
            "roleIds": [],
        })
        # 不测 disable 避免影响后续（若需测可创建临时用户）

    # System Roles
    run("T24 角色列表", "GET", "/api/v1/system/roles")
    create_role = run("T25 角色创建", "POST", "/api/v1/system/roles", json={
        "name": "test_role_api",
        "description": "测试角色",
        "isDefault": False,
    })
    if create_role and isinstance(create_role, dict) and create_role.get("id"):
        rid = create_role["id"]
        cleanup_ids["role"].append(rid)
        run("T26 角色详情", "GET", f"/api/v1/system/roles/{rid}")
        run("T27 角色权限", "GET", f"/api/v1/system/roles/{rid}/permissions")

    # System Permissions
    run("T28 权限列表", "GET", "/api/v1/system/permissions")

    # System Config
    cfg = run("T29 system-config 获取", "GET", "/api/v1/system-config")
    if cfg and isinstance(cfg, dict) and "items" in cfg:
        run("T30 system-config 更新", "PUT", "/api/v1/system-config", json={
            "items": cfg.get("items", [])[:3],
        })

    # Internal APIs (Worker)
    run("T31 internal/jobs/claim", "POST", "/api/v1/internal/jobs/claim",
        headers={"X-Worker-Key": WORKER_KEY},
        json={"type": "status_reminder"},
    )
    run("T32 internal/tasks/stale", "GET", "/api/v1/internal/tasks/stale?days=3",
        headers={"X-Worker-Key": WORKER_KEY},
    )
    run("T33 internal/completed", "GET", "/api/v1/internal/completed?date=2025-03-22",
        headers={"X-Worker-Key": WORKER_KEY},
    )
    run("T34 internal/config/smtp", "GET", "/api/v1/internal/config/smtp",
        headers={"X-Worker-Key": WORKER_KEY},
    )

    # Cleanup（完成任务/延期复盘后任务可能已移走，404 视为正常）
    for eid in cleanup_ids["expectation"]:
        run("清理期望", "DELETE", f"/api/v1/expectations/{eid}")
    for tid in cleanup_ids["task"]:
        try:
            r = requests.delete(f"{BASE_URL}/api/v1/tasks/{tid}", headers={"Authorization": f"Bearer {token}"}, timeout=10)
            ok = r.status_code in (200, 204, 404)
            print(f"  [PASS] 清理任务 {tid}" if ok else f"  [FAIL] 清理任务 {tid} (HTTP {r.status_code})")
            if not ok:
                results.append({"name": f"清理任务 {tid}", "status": "FAIL", "code": r.status_code, "msg": r.text[:100]})
        except Exception as ex:
            print(f"  [FAIL] 清理任务 {tid} -> {ex}")
            results.append({"name": f"清理任务 {tid}", "status": "FAIL", "code": 0, "msg": str(ex)})
    for uid in cleanup_ids["user"]:
        run("清理用户", "DELETE", f"/api/v1/system/users/{uid}")
    for rid in cleanup_ids["role"]:
        run("清理角色", "DELETE", f"/api/v1/system/roles/{rid}")

    # Summary
    passed = sum(1 for r in results if r["status"] == "PASS")
    failed = sum(1 for r in results if r["status"] == "FAIL")
    print("\n" + "=" * 60)
    print(f"通过: {passed}  失败: {failed}  总计: {len(results)}")
    print("=" * 60)

    # Write report
    report_path = f"docs/TEST_REPORT_{datetime.now().strftime('%Y%m%d')}.md"
    try:
        with open(report_path, "w", encoding="utf-8") as f:
            f.write("# PlanFlow 测试报告\n\n")
            f.write(f"**日期**: {datetime.now().strftime('%Y-%m-%d')}\n")
            f.write("**版本**: v1.2.0\n")
            f.write("**执行**: scripts/test_api_full.py\n\n")
            f.write("## 测试环境\n")
            f.write(f"- Backend: {BASE_URL}\n")
            f.write("- 默认管理员: admin@workbench.local / Admin123\n\n")
            f.write("## 测试结果\n\n")
            f.write("| 通过 | 失败 | 总计 |\n")
            f.write("|------|------|------|\n")
            f.write(f"| {passed} | {failed} | {len(results)} |\n\n")
            f.write("## 用例明细\n\n")
            f.write("| 名称 | 结果 | 备注 |\n")
            f.write("|------|------|------|\n")
            for r in results:
                f.write(f"| {r['name']} | {r['status']} | {r.get('msg', '-')} |\n")
        print(f"报告已写入 {report_path}")
    except Exception as e:
        print(f"写入报告失败: {e}")

    sys.exit(1 if failed > 0 else 0)


if __name__ == "__main__":
    main()
