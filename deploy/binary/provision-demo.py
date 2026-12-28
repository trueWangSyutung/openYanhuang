#!/usr/bin/env python3
"""Idempotently provision YanHuang demo resources and write local Android Demo config.

The admin password is read from YANHUANG_ADMIN_PASSWORD or a macOS secure prompt.
The generated App Key is written only to sdk/android-demo/demo.properties, which is ignored by Git.
"""

from __future__ import annotations

import argparse
import json
import os
import subprocess
import sys
import urllib.error
import urllib.request
from pathlib import Path


DEFAULT_BASE = "http://43.155.171.192/api/v1"
PACKAGE_NAME = "com.yanhuang.sdk.demo"


def read_password() -> str:
    value = os.environ.get("YANHUANG_ADMIN_PASSWORD", "")
    if value:
        return value
    if sys.stdin.isatty():
        return input("YanHuang admin password: ").strip()
    result = subprocess.run(
        [
            "osascript",
            "-e",
            'text returned of (display dialog "请输入 YanHuang admin API 登录密码" default answer "" with hidden answer)',
        ],
        check=True,
        capture_output=True,
        text=True,
    )
    return result.stdout.strip()


class Api:
    def __init__(self, base: str, token: str):
        self.base = base
        self.token = token

    def call(self, method: str, path: str, payload=None):
        body = None
        headers = {"Accept": "application/json", "Authorization": f"Bearer {self.token}"}
        if payload is not None:
            body = json.dumps(payload, ensure_ascii=False).encode("utf-8")
            headers["Content-Type"] = "application/json"
        request = urllib.request.Request(self.base + path, data=body, headers=headers, method=method)
        try:
            with urllib.request.urlopen(request, timeout=20) as response:
                raw = response.read().decode("utf-8")
                return json.loads(raw) if raw else {}
        except urllib.error.HTTPError as error:
            raw = error.read().decode("utf-8", errors="replace")
            try:
                parsed = json.loads(raw) if raw else {}
            except json.JSONDecodeError:
                parsed = {"error": raw}
            raise RuntimeError(f"{method} {path} -> HTTP {error.code}: {parsed.get('error', raw)}") from error


def login(base: str, password: str) -> Api:
    request = urllib.request.Request(
        base + "/auth/login",
        data=json.dumps({"username": "admin", "password": password}).encode("utf-8"),
        headers={"Content-Type": "application/json", "Accept": "application/json"},
        method="POST",
    )
    with urllib.request.urlopen(request, timeout=20) as response:
        payload = json.loads(response.read().decode("utf-8"))
    data = payload.get("data") or {}
    token = data.get("token")
    if not token:
        raise RuntimeError("登录需要额外步骤，请先在管理端完成密码修改或两步验证")
    return Api(base, token)


def items(api: Api, path: str):
    return (api.call("GET", path).get("data") or {}).get("items") or []


def first(items_value, predicate):
    return next((item for item in items_value if predicate(item)), None)


def ensure_project(api: Api):
    existing = first(items(api, "/projects?page=1&page_size=100"), lambda x: x.get("code") == "demo")
    if existing:
        return existing["id"]
    return ((api.call("POST", "/projects", {
        "name": "YanHuang Demo",
        "code": "demo",
        "description": "Android SDK、配置下发、AB 实验与埋点演示项目",
    }).get("data") or {})["id"])


def ensure_environments(api: Api, project_id: str):
    existing = {x.get("code") for x in items(api, f"/projects/{project_id}/environments?page=1&page_size=100")}
    definitions = [
        ("production", "生产环境", 100),
        ("staging", "预发布环境", 200),
        ("dev", "开发环境", 300),
    ]
    for code, name, sort in definitions:
        if code in existing:
            continue
        try:
            api.call("POST", f"/projects/{project_id}/environments", {
                "code": code,
                "name": name,
                "sort": sort,
                "status": "active",
                "description": f"{name}演示环境",
                "is_default": code == "production",
            })
        except RuntimeError as error:
            if "already exists" not in str(error):
                raise


def ensure_group(api: Api, project_id: str):
    existing = first(items(api, f"/projects/{project_id}/config-groups?page=1&page_size=100"), lambda x: x.get("code") == "demo_config")
    if existing:
        return existing["id"]
    return ((api.call("POST", f"/projects/{project_id}/config-groups", {
        "project_id": project_id,
        "name": "Demo 配置",
        "code": "demo_config",
        "description": "Android Demo App 默认读取的配置组",
        "tags": ["demo"],
    }).get("data") or {})["id"])


def ensure_items(api: Api, project_id: str, group_id: str):
    existing = {x.get("key") for x in items(api, f"/projects/{project_id}/config-items?page=1&page_size=200")}
    definitions = [
        ("welcome_title", "string", "欢迎使用炎黄配置平台", "Demo 首页标题"),
        ("max_retry", "number", "3", "网络请求最大重试次数"),
        ("enable_cache", "boolean", "true", "是否启用本地配置缓存"),
        ("theme", "string", "dark", "默认主题"),
        ("demo_feature_enabled", "boolean", "true", "演示功能开关"),
    ]
    for key, value_type, value, description in definitions:
        if key in existing:
            continue
        try:
            api.call("POST", f"/config-groups/{group_id}/config-items", {
                "project_id": project_id,
                "group_id": group_id,
                "key": key,
                "value_type": value_type,
                "default_value": value,
                "description": description,
                "tags": ["demo"],
            })
        except RuntimeError as error:
            if "already exists" not in str(error):
                raise


def ensure_app(api: Api, project_id: str):
    existing = first(items(api, f"/projects/{project_id}/apps?page=1&page_size=100"), lambda x: x.get("package_name") == PACKAGE_NAME)
    if existing:
        return existing["id"], existing.get("app_key")
    data = api.call("POST", "/apps", {
        "project_id": project_id,
        "name": "Android Demo App",
        "package_name": PACKAGE_NAME,
        "description": "YanHuang Android SDK 演示应用",
    }).get("data") or {}
    return data["id"], data.get("app_key")


def ensure_ip_group(api: Api, project_id: str):
    if first(items(api, f"/projects/{project_id}/ip-groups?page=1&page_size=100"), lambda x: x.get("code") == "demo_local"):
        return
    try:
        api.call("POST", f"/projects/{project_id}/ip-groups", {
            "name": "本地测试地址",
            "code": "demo_local",
            "description": "服务器与模拟器测试地址",
            "status": "active",
            "addresses": [
                {"cidr": "127.0.0.1", "comment": "服务器本机"},
                {"cidr": "10.0.2.0/24", "comment": "Android 模拟器网段"},
            ],
        })
    except RuntimeError as error:
        if "already exists" not in str(error):
            raise


def ensure_experiment(api: Api, project_id: str, group_id: str):
    existing = first(items(api, f"/projects/{project_id}/experiments?page=1&page_size=100"), lambda x: x.get("name") == "Demo 首页标题实验")
    if existing:
        experiment_id = existing["id"]
        status = existing.get("status")
    else:
        data = api.call("POST", f"/projects/{project_id}/experiments", {
            "name": "Demo 首页标题实验",
            "project_id": project_id,
            "config_group_id": group_id,
            "environment": "production",
            "description": "对比默认标题与实验标题",
            "hypothesis": "实验标题可提升 Demo 指标上报活跃度",
            "variants": [
                {"name": "A", "is_control": True, "traffic_weight": 50, "config_values": {"welcome_title": "欢迎使用炎黄配置平台"}},
                {"name": "B", "is_control": False, "traffic_weight": 50, "config_values": {"welcome_title": "配置驱动，实验增长"}},
            ],
            "metrics": [
                {"name": "demo_conversion", "type": "counter", "unit": "higher", "aggregation": "avg", "is_primary": True},
                {"name": "demo_screen_view", "type": "counter", "unit": "higher", "aggregation": "sum", "is_primary": False},
            ],
        }).get("data") or {}
        experiment_id = data["id"]
        status = data.get("status")
    if status != "running":
        try:
            api.call("POST", f"/experiments/{experiment_id}/start", {})
        except RuntimeError as error:
            if "invalid status" not in str(error):
                raise
    return experiment_id


def write_properties(root: Path, values: dict[str, str]):
    path = root / "sdk" / "android-demo" / "demo.properties"
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text("".join(f"{key}={value}\n" for key, value in values.items()), encoding="utf-8")
    os.chmod(path, 0o600)
    return path


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--base-url", default=DEFAULT_BASE)
    parser.add_argument("--root", default=".")
    args = parser.parse_args()

    api = login(args.base_url, read_password())
    project_id = ensure_project(api)
    ensure_environments(api, project_id)
    group_id = ensure_group(api, project_id)
    ensure_items(api, project_id, group_id)
    app_id, app_key = ensure_app(api, project_id)
    ensure_ip_group(api, project_id)
    experiment_id = ensure_experiment(api, project_id, group_id)
    if not app_key:
        raise RuntimeError("App Key 未返回")

    write_properties(Path(args.root), {
        "yanhuang.serverUrl": args.base_url.removesuffix("/api/v1"),
        "yanhuang.projectId": project_id,
        "yanhuang.environment": "production",
        "yanhuang.groupCode": "demo_config",
        "yanhuang.appKey": app_key,
        "yanhuang.packageName": PACKAGE_NAME,
        "yanhuang.appId": app_id,
        "yanhuang.experimentId": experiment_id,
    })
    print("DEMO_RESOURCES_READY")
    print(f"PROJECT_ID={project_id}")
    print(f"GROUP_ID={group_id}")
    print(f"APP_ID={app_id}")
    print(f"EXPERIMENT_ID={experiment_id}")
    print("APP_KEY_STORED_LOCALLY=true")


if __name__ == "__main__":
    main()
