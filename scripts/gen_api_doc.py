# -*- coding: utf-8 -*-
"""从 swagger.json 生成 Markdown API 文档"""

import json
import sys
from collections import OrderedDict

def resolve_ref(ref, definitions):
    """解析 $ref 引用"""
    if not ref.startswith('#/definitions/'):
        return {}
    name = ref.replace('#/definitions/', '')
    return definitions.get(name, {})

def get_type_str(schema, definitions):
    """获取类型描述字符串"""
    if '$ref' in schema:
        name = schema['$ref'].replace('#/definitions/', '')
        return f'`{name}`'
    t = schema.get('type', '')
    if t == 'array':
        items = schema.get('items', {})
        inner = get_type_str(items, definitions)
        return f'array[{inner}]'
    if t == 'object':
        return 'object'
    if t == 'integer':
        return 'integer'
    if t == 'number':
        return 'number'
    if t == 'boolean':
        return 'boolean'
    if t == 'string':
        return 'string'
    return 'any'

def schema_to_table_rows(schema, definitions, prefix=''):
    """递归展开 schema 为表格行 [(字段, 类型, 必填, 描述)]"""
    rows = []
    if '$ref' in schema:
        ref_name = schema['$ref'].replace('#/definitions/', '')
        resolved = definitions.get(ref_name, {})
        props = resolved.get('properties', {})
        required_fields = resolved.get('required', [])
        for fname, fschema in props.items():
            full_name = f'{prefix}{fname}' if prefix else fname
            ftype = get_type_str(fschema, definitions)
            freq = '是' if fname in required_fields else '否'
            fdesc = fschema.get('description', '')
            rows.append((full_name, ftype, freq, fdesc))
    elif schema.get('type') == 'object':
        props = schema.get('properties', {})
        required_fields = schema.get('required', [])
        for fname, fschema in props.items():
            full_name = f'{prefix}{fname}' if prefix else fname
            ftype = get_type_str(fschema, definitions)
            freq = '是' if fname in required_fields else '否'
            fdesc = fschema.get('description', '')
            rows.append((full_name, ftype, freq, fdesc))
    elif schema.get('type') == 'array' and 'items' in schema:
        rows.extend(schema_to_table_rows(schema['items'], definitions, prefix))
    return rows

def format_params(params, definitions):
    """格式化参数为 Markdown 表格"""
    if not params:
        return ''
    lines = ['| 参数名 | 位置 | 类型 | 必填 | 描述 |', '| --- | --- | --- | --- | --- |']
    for p in params:
        name = p.get('name', '')
        loc = p.get('in', '')
        ptype = p.get('type', '')
        required = '是' if p.get('required') else '否'
        desc = p.get('description', '')
        if not ptype and 'schema' in p:
            ptype = get_type_str(p['schema'], definitions)
        lines.append(f'| `{name}` | {loc} | `{ptype}` | {required} | {desc} |')
    return '\n'.join(lines)

def format_body_schema(params, definitions):
    """格式化请求体为表格"""
    for p in params:
        if p.get('in') == 'body' and 'schema' in p:
            rows = schema_to_table_rows(p['schema'], definitions)
            if rows:
                lines = ['| 字段 | 类型 | 必填 | 描述 |', '| --- | --- | --- | --- |']
                for r in rows:
                    lines.append(f'| `{r[0]}` | {r[1]} | {r[2]} | {r[3]} |')
                return '\n'.join(lines)
    return ''

def format_response_schema(responses, definitions):
    """格式化响应 schema"""
    resp = responses.get('200', {})
    schema = resp.get('schema', {})
    if not schema:
        return ''

    # 处理 allOf（common.Response + data）
    if 'allOf' in schema:
        parts = schema['allOf']
        data_schema = None
        for part in parts:
            if '$ref' in part and 'Response' in part.get('$ref', ''):
                continue
            if 'properties' in part and 'data' in part['properties']:
                data_schema = part['properties']['data']
        if data_schema:
            rows = schema_to_table_rows(data_schema, definitions)
            if rows:
                lines = ['| 字段 | 类型 | 描述 |', '| --- | --- | --- |']
                for r in rows:
                    lines.append(f'| `{r[0]}` | {r[1]} | {r[3]} |')
                return '\n'.join(lines)
    elif '$ref' in schema:
        rows = schema_to_table_rows(schema, definitions)
        if rows:
            lines = ['| 字段 | 类型 | 描述 |', '| --- | --- | --- |']
            for r in rows:
                lines.append(f'| `{r[0]}` | {r[1]} | {r[3]} |')
            return '\n'.join(lines)
    return ''

def main():
    swagger_path = sys.argv[1] if len(sys.argv) > 1 else 'docs/swagger.json'
    output_path = sys.argv[2] if len(sys.argv) > 2 else 'API.md'

    with open(swagger_path, 'r', encoding='utf-8') as f:
        data = json.load(f)

    definitions = data.get('definitions', {})
    paths = data.get('paths', {})

    # 按 tag 分组
    tag_order = [
        '用户', '邮箱验证', '宿舍', '电费', '教务系统',
        '空教室', '洗衣房', '新闻', '通知管理',
        '食堂', '食堂管理', '投票排名',
        '系统监控'
    ]

    tags = OrderedDict()
    for path, methods in sorted(paths.items()):
        for method, spec in methods.items():
            if method not in ['get', 'post', 'put', 'delete', 'patch']:
                continue
            tag_list = spec.get('tags', ['未分类'])
            tag = tag_list[0] if tag_list else '未分类'
            if tag not in tags:
                tags[tag] = []
            tags[tag].append({
                'method': method.upper(),
                'path': path,
                'summary': spec.get('summary', ''),
                'description': spec.get('description', ''),
                'security': bool(spec.get('security')),
                'params': spec.get('parameters', []),
                'responses': spec.get('responses', {}),
            })

    # 重新排序
    sorted_tags = OrderedDict()
    for t in tag_order:
        if t in tags:
            sorted_tags[t] = tags[t]
    for t in tags:
        if t not in sorted_tags:
            sorted_tags[t] = tags[t]

    # 生成 Markdown
    md = []
    md.append('# AHUT Campus API 文档\n')
    md.append('> 自动生成自 Swagger 注解，基于 `swag init` 生成的 `swagger.json`\n')
    md.append('## 基础信息\n')
    md.append('- **Base URL**: `/api/v1`')
    md.append('- **认证方式**: JWT Bearer Token（通过 `Authorization` header 传递）')
    md.append('- **管理员认证**: 需要管理员角色的 JWT Token\n')
    md.append('## 通用响应格式\n')
    md.append('所有接口返回统一的 JSON 结构：\n')
    md.append('```json')
    md.append('{')
    md.append('    "code": 0,       // 业务状态码，0 表示成功')
    md.append('    "message": "ok", // 提示信息')
    md.append('    "data": {}       // 返回数据，具体结构见各接口')
    md.append('}')
    md.append('```\n')
    md.append('## 目录\n')
    for tag in sorted_tags:
        anchor = tag.lower().replace(' ', '-')
        md.append(f'- [{tag}](#{anchor})')
    md.append('')

    for tag, endpoints in sorted_tags.items():
        md.append(f'---\n')
        md.append(f'## {tag}\n')

        for ep in endpoints:
            method = ep['method']
            path = ep['path']
            summary = ep['summary']
            desc = ep['description']
            auth = '🔐 需要管理员权限' if 'admin' in path.lower() else ('🔑 需要登录' if ep['security'] else '🌐 公开接口')

            md.append(f'### {method} `{path}`\n')
            md.append(f'**{summary}**\n')
            if desc and desc != summary:
                md.append(f'{desc}\n')
            md.append(f'**认证**: {auth}\n')

            # 参数
            query_params = [p for p in ep['params'] if p.get('in') == 'query']
            path_params = [p for p in ep['params'] if p.get('in') == 'path']
            body_params = [p for p in ep['params'] if p.get('in') == 'body']

            if path_params:
                md.append('**路径参数**:\n')
                md.append(format_params(path_params, definitions))
                md.append('')

            if query_params:
                md.append('**查询参数**:\n')
                md.append(format_params(query_params, definitions))
                md.append('')

            if body_params:
                md.append('**请求体**:\n')
                body_table = format_body_schema(body_params, definitions)
                if body_table:
                    md.append(body_table)
                md.append('')

            # 响应
            resp_table = format_response_schema(ep['responses'], definitions)
            if resp_table:
                md.append('**响应数据**:\n')
                md.append(resp_table)
                md.append('')

            md.append('')

    with open(output_path, 'w', encoding='utf-8') as f:
        f.write('\n'.join(md))

    print(f'Generated: {output_path}')
    print(f'Total endpoints: {sum(len(v) for v in sorted_tags.values())}')
    print(f'Total tags: {len(sorted_tags)}')

if __name__ == '__main__':
    main()
