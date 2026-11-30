#!/usr/bin/env python3
"""Knova Living Product Capability Tree Validator & Renderer.

Single Source of Truth: docs/domain/capabilities.yaml
Rendered View:          docs/domain/capabilities.md

Checks:
1. Valid schema, unique capability IDs, valid statuses, and valid depends_on references.
2. Single-module table ownership (no two domains claim the same SQL table).
3. Cross-module SQL table isolation (no module's internal/repo SQL references another domain's table).
4. Implemented capabilities have existing spec and code_paths in the repo.
5. Every HTTP route registered in backend/app/http/router.go is mapped to a capability node (no wild routes).
6. When --check-rendered is passed, verifies docs/domain/capabilities.md matches rendered output.
"""

from __future__ import annotations

import argparse
import re
import sys
from pathlib import Path
import yaml

ROOT = Path(__file__).resolve().parent.parent
YAML_PATH = ROOT / "docs/domain/capabilities.yaml"
MD_PATH = ROOT / "docs/domain/capabilities.md"
ROUTER_PATH = ROOT / "backend/app/http/router.go"

VALID_STATUSES = {"planned", "spec_ready", "implemented", "verified", "reserved_phase2"}
STATUS_BADGE = {
    "verified": "✅ verified",
    "implemented": "🟢 implemented",
    "spec_ready": "📝 spec_ready",
    "planned": "⬜ planned",
    "reserved_phase2": "🔒 phase-2",
}


def extract_router_routes(router_file: Path) -> set[str]:
    if not router_file.is_file():
        return set()
    text = router_file.read_text(encoding="utf-8")
    routes: set[str] = set()

    # Map group variable names to prefixes, e.g. group := router.Group("/api/v1/workspaces")
    groups: dict[str, str] = {"router": ""}
    for var, parent, prefix in re.findall(r'(\w+)\s*:=\s*(\w+)\.Group\("([^"]+)"\)', text):
        groups[var] = groups.get(parent, "") + prefix

    for target, method, path in re.findall(
        r'(\w+)\.(GET|POST|PUT|PATCH|DELETE)\("([^"]*)"', text
    ):
        if target in groups:
            full_path = groups[target] + path
            routes.add(f"{method} {full_path}")
    return routes


def validate_and_collect(data: dict) -> tuple[list[str], dict]:
    errors: list[str] = []
    cap_ids: set[str] = set()
    table_owners: dict[str, str] = {}
    cap_routes: set[str] = set()
    all_caps: list[dict] = []

    domains = data.get("domains", [])
    if not isinstance(domains, list) or not domains:
        return ["capabilities.yaml must declare a non-empty 'domains' list"], {}

    for dom in domains:
        dom_id = dom.get("id", "")
        owner_mod = dom.get("owner_module", "")
        if not dom_id or not owner_mod:
            errors.append(f"Domain missing id or owner_module: {dom}")
            continue

        for tbl in dom.get("owned_tables", []) or []:
            if tbl in table_owners:
                errors.append(
                    f"Table {tbl!r} claimed by multiple domains: {table_owners[tbl]} and {dom_id}"
                )
            else:
                table_owners[tbl] = owner_mod

        for grp in dom.get("groups", []) or []:
            for cap in grp.get("capabilities", []) or []:
                cid = cap.get("id", "")
                status = cap.get("status", "")
                if not cid:
                    errors.append(f"Capability missing id in domain {dom_id}")
                    continue
                if cid in cap_ids:
                    errors.append(f"Duplicate capability id: {cid}")
                cap_ids.add(cid)

                if status not in VALID_STATUSES:
                    errors.append(f"Capability {cid} has invalid status {status!r}")

                for route in cap.get("routes", []) or []:
                    cap_routes.add(route)

                for tbl in cap.get("tables", []) or []:
                    if tbl not in table_owners:
                        errors.append(
                            f"Capability {cid} references table {tbl!r} not declared in any domain owned_tables"
                        )
                    elif table_owners[tbl] != owner_mod:
                        errors.append(
                            f"Capability {cid} (owner {owner_mod}) references table {tbl!r} owned by {table_owners[tbl]}"
                        )

                if status in {"implemented", "verified"}:
                    code_paths = cap.get("code_paths", []) or []
                    if not code_paths:
                        errors.append(
                            f"Implemented capability {cid} must declare non-empty code_paths"
                        )
                    for rel in code_paths:
                        if not (ROOT / rel).exists():
                            errors.append(
                                f"Capability {cid} code_path does not exist: {rel}"
                            )
                    spec_rel = cap.get("spec")
                    if spec_rel and not (ROOT / spec_rel).exists():
                        errors.append(f"Capability {cid} spec does not exist: {spec_rel}")

                all_caps.append(cap)

    # Check depends_on references
    for cap in all_caps:
        cid = cap.get("id", "")
        for dep in cap.get("depends_on", []) or []:
            if dep not in cap_ids:
                errors.append(f"Capability {cid} depends_on unknown capability {dep!r}")

    # Check HTTP route coverage (no wild/untracked routes)
    router_routes = extract_router_routes(ROUTER_PATH)
    for route in sorted(router_routes):
        if route not in cap_routes:
            errors.append(
                f"Wild HTTP route {route!r} in {ROUTER_PATH.relative_to(ROOT)} is not registered in capabilities.yaml"
            )
    for route in sorted(cap_routes):
        if router_routes and route not in router_routes:
            errors.append(
                f"Capability route {route!r} in capabilities.yaml is not registered in {ROUTER_PATH.relative_to(ROOT)}"
            )

    # Check that every registered external HTTP route has a Mermaid flowchart under docs/api/*.md
    api_docs_dir = ROOT / "docs/api"
    api_docs_text = ""
    if api_docs_dir.is_dir():
        api_docs_text = "\n".join(
            p.read_text(encoding="utf-8") for p in sorted(api_docs_dir.glob("*.md"))
        )
    for route in sorted(router_routes):
        if f"`{route}`" not in api_docs_text:
            errors.append(
                f"External API route {route!r} is missing a flowchart section (`{route}`) in docs/api/*.md"
            )
    if router_routes and "```mermaid" not in api_docs_text:
        errors.append("docs/api/*.md must contain Mermaid flowcharts for external API routes")

    # Check cross-module SQL table isolation inside backend/modules/*/internal/repo
    modules_dir = ROOT / "backend/modules"
    if modules_dir.is_dir():
        for mod_dir in sorted(modules_dir.iterdir()):
            repo_dir = mod_dir / "internal/repo"
            if not repo_dir.is_dir():
                continue
            this_mod = f"backend/modules/{mod_dir.name}"
            for sql_file in list(repo_dir.rglob("*.sql")) + list(repo_dir.rglob("*.go")):
                content = sql_file.read_text(encoding="utf-8")
                for tbl, owner in table_owners.items():
                    if owner == this_mod:
                        continue
                    pattern = rf"\b(?:FROM|JOIN|INTO|UPDATE)\s+(?:public\.)?{re.escape(tbl)}\b"
                    if re.search(pattern, content, flags=re.IGNORECASE):
                        errors.append(
                            f"Cross-module SQL violation: {sql_file.relative_to(ROOT)} references table {tbl!r} owned by {owner}"
                        )

    summary = {
        "total": len(all_caps),
        "implemented": sum(1 for c in all_caps if c.get("status") in {"implemented", "verified"}),
        "planned": sum(1 for c in all_caps if c.get("status") in {"planned", "spec_ready"}),
        "phase2": sum(1 for c in all_caps if c.get("status") == "reserved_phase2"),
        "routes": len(router_routes),
        "tables": len(table_owners),
    }
    return errors, summary


def render_markdown(data: dict, summary: dict) -> str:
    lines: list[str] = [
        "<!-- AUTO-GENERATED from docs/domain/capabilities.yaml by scripts/check-capabilities.py --render. DO NOT EDIT MANUALLY. -->",
        "",
        "# Knova 产品能力树（Living Capability Tree）",
        "",
        "> 唯一事实源：`docs/domain/capabilities.yaml`。每次代码变更或新增接口必须同步更新能力树并通过 `scripts/check-arch.sh` 校验。",
        "",
        "## 进度总览",
        "",
        f"- **总能力数**：`{summary['total']}`（已实现：`{summary['implemented']}`｜一期规划中：`{summary['planned']}`｜二期预留：`{summary['phase2']}`）",
        f"- **已纳管 HTTP 路由**：`{summary['routes']}`｜**已归属数据表**：`{summary['tables']}`",
        "",
        "## 能力域与模块归属全景",
        "",
    ]

    for dom in data.get("domains", []):
        tables = ", ".join(f"`{t}`" for t in (dom.get("owned_tables") or [])) or "—"
        lines.append(f"### {dom['name']} (`{dom['owner_module']}`)")
        lines.append(f"- **阶段**：`{dom['phase']}` ｜ **独占数据表**：{tables}")
        lines.append("")
        for grp in dom.get("groups", []) or []:
            lines.append(f"#### {grp['name']}")
            lines.append("")
            lines.append("| 能力 ID | 能力名称 | 状态 | 对外路由 / 门面 | 依赖能力 |")
            lines.append("|---|---|---|---|---|")
            for cap in grp.get("capabilities", []) or []:
                badge = STATUS_BADGE[cap["status"]]
                interfaces: list[str] = []
                for r in cap.get("routes", []) or []:
                    interfaces.append(f"`{r}`")
                for f in cap.get("facade", []) or []:
                    interfaces.append(f"`{f}`")
                iface_str = "<br>".join(interfaces) if interfaces else "—"
                deps = ", ".join(f"`{d}`" for d in (cap.get("depends_on") or [])) or "—"
                lines.append(f"| `{cap['id']}` | {cap['name']} | {badge} | {iface_str} | {deps} |")
            lines.append("")

    # Render Mermaid capability dependency graph for implemented + Phase 1 planned nodes
    lines.extend([
        "## 能力依赖图（自动生成）",
        "",
        "```mermaid",
        "flowchart LR",
    ])
    for dom in data.get("domains", []):
        for grp in dom.get("groups", []) or []:
            for cap in grp.get("capabilities", []) or []:
                cid = cap["id"].replace("-", "_")
                label = f"{cap['id']}: {cap['name']}"
                lines.append(f'    {cid}["{label}"]')
                for dep in cap.get("depends_on", []) or []:
                    dep_id = dep.replace("-", "_")
                    lines.append(f"    {cid} --> {dep_id}")
    lines.extend(["```", ""])
    return "\n".join(lines)


def main() -> int:
    parser = argparse.ArgumentParser(description="Validate and render Knova Living Capability Tree")
    parser.add_argument("--render", action="store_true", help="Write rendered docs/domain/capabilities.md")
    parser.add_argument("--check-rendered", action="store_true", help="Fail if docs/domain/capabilities.md is out of sync")
    args = parser.parse_args()

    if not YAML_PATH.is_file():
        print(f"[CAP-FAIL] Missing {YAML_PATH}", file=sys.stderr)
        return 1

    data = yaml.safe_load(YAML_PATH.read_text(encoding="utf-8")) or {}
    errors, summary = validate_and_collect(data)
    if errors:
        for err in errors:
            print(f"[CAP-FAIL] {err}", file=sys.stderr)
        return 1

    rendered = render_markdown(data, summary)

    if args.render:
        MD_PATH.write_text(rendered, encoding="utf-8")
        print(f"[CAP-OK]   Rendered {MD_PATH.relative_to(ROOT)} ({summary['total']} capabilities)")
        return 0

    if args.check_rendered:
        if not MD_PATH.is_file() or MD_PATH.read_text(encoding="utf-8") != rendered:
            print(
                "[CAP-FAIL] docs/domain/capabilities.md is out of sync with capabilities.yaml. Run: python3 scripts/check-capabilities.py --render",
                file=sys.stderr,
            )
            return 1

    print(
        f"[CAP-OK]   Capability tree verified ({summary['implemented']}/{summary['total']} implemented, "
        f"{summary['routes']} routes covered, {summary['tables']} tables isolated)"
    )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
