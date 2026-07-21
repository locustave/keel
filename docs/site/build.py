#!/usr/bin/env python3
"""Convert docs/site/*.md → docs/site/*.html with shared navigation."""

import os
import re
import html as html_mod

SITE_DIR = os.path.dirname(os.path.abspath(__file__))

# Navigation structure: (section_title, [(label, href), ...])
NAV = [
    ("Getting Started", [
        ("Overview", "index.html"),
        ("Getting Started", "getting-started.html"),
        ("How Keel Works", "how-keel-works.html"),
        ("Configuration", "configuration.html"),
    ]),
    ("CLI Reference", [
        ("keel init", "cli/init.html"),
        ("keel phase", "cli/phase.html"),
        ("keel plan-phases", "cli/plan-phases.html"),
        ("keel current-phase", "cli/current-phase.html"),
        ("keel verify", "cli/verify.html"),
        ("keel rollback", "cli/rollback.html"),
        ("keel session", "cli/session.html"),
        ("keel report", "cli/report.html"),
        ("keel policy", "cli/policy.html"),
        ("keel merge-feature", "cli/merge-feature.html"),
        ("keel event", "cli/event.html"),
    ]),
    ("Agent Commands", [
        ("/keel-run", "agent-commands/keel-run.html"),
        ("/new-feature", "agent-commands/new-feature.html"),
        ("/approve-feature", "agent-commands/approve-feature.html"),
        ("/rollback-phase", "agent-commands/rollback-phase.html"),
        ("/keel-create", "agent-commands/keel-create.html"),
    ]),
    ("Features", [
        ("Phase System", "features/phases.html"),
        ("Policy Enforcement", "features/policy.html"),
        ("Session Tracking", "features/sessions.html"),
        ("Snapshots & Rollback", "features/snapshots.html"),
        ("Feature Workflow", "features/feature-workflow.html"),
        ("Harness Rules", "features/rules.html"),
        ("Audit Trail", "features/audit.html"),
        ("Tech Stack Detection", "features/tech-stack.html"),
        ("Verification", "features/verification.html"),
    ]),
]


def md_to_html_content(md_text):
    """Minimal markdown to HTML converter — no dependencies."""
    lines = md_text.split('\n')
    out = []
    in_code = False
    code_lang = ''
    code_buf = []
    in_table = False
    table_buf = []
    in_list = False
    list_type = None
    list_buf = []
    in_blockquote = False
    bq_buf = []

    def flush_list():
        nonlocal in_list, list_type, list_buf
        if in_list:
            tag = 'ol' if list_type == 'ol' else 'ul'
            items = ''.join(f'<li>{process_inline(l)}</li>\n' for l in list_buf)
            out.append(f'<{tag}>\n{items}</{tag}>\n')
            in_list = False
            list_buf = []

    def flush_blockquote():
        nonlocal in_blockquote, bq_buf
        if in_blockquote:
            content = ' '.join(bq_buf)
            out.append(f'<blockquote><p>{process_inline(content)}</p></blockquote>\n')
            in_blockquote = False
            bq_buf = []

    def flush_table():
        nonlocal in_table, table_buf
        if in_table:
            out.append(render_table(table_buf))
            in_table = False
            table_buf = []

    def process_inline(text):
        # Code spans first (protect from other processing)
        parts = []
        i = 0
        codes = []
        while '`' in text[i:]:
            start = text.index('`', i)
            end = text.find('`', start + 1)
            if end == -1:
                break
            placeholder = f'\x00CODE{len(codes)}\x00'
            codes.append(text[start+1:end])
            text = text[:start] + placeholder + text[end+1:]
            i = start + len(placeholder)

        # Bold
        text = re.sub(r'\*\*(.+?)\*\*', r'<strong>\1</strong>', text)
        # Italic
        text = re.sub(r'\*(.+?)\*', r'<em>\1</em>', text)
        # Links
        text = re.sub(r'\[([^\]]+)\]\(([^)]+)\)', lambda m: f'<a href="{fix_link(m.group(2))}">{m.group(1)}</a>', text)

        # Restore code spans
        for idx, code in enumerate(codes):
            placeholder = f'\x00CODE{idx}\x00'
            text = text.replace(placeholder, f'<code>{html_mod.escape(code)}</code>')

        return text

    def fix_link(href):
        if href.startswith('http') or href.startswith('#'):
            return href
        return re.sub(r'\.md$', '.html', href)

    def render_table(rows):
        if len(rows) < 2:
            return ''
        headers = [c.strip() for c in rows[0].strip('|').split('|')]
        html = '<table>\n<thead><tr>\n'
        for h in headers:
            html += f'<th>{process_inline(h)}</th>\n'
        html += '</tr></thead>\n<tbody>\n'
        for row in rows[2:]:  # skip separator row
            cells = [c.strip() for c in row.strip('|').split('|')]
            html += '<tr>\n'
            for c in cells:
                html += f'<td>{process_inline(c)}</td>\n'
            html += '</tr>\n'
        html += '</tbody></table>\n'
        return html

    for line in lines:
        # Fenced code blocks
        if line.startswith('```'):
            if not in_code:
                flush_list()
                flush_blockquote()
                flush_table()
                in_code = True
                code_lang = line[3:].strip()
                code_buf = []
            else:
                lang_attr = f' class="language-{code_lang}"' if code_lang else ''
                escaped = html_mod.escape('\n'.join(code_buf))
                out.append(f'<pre><code{lang_attr}>{escaped}</code></pre>\n')
                in_code = False
            continue

        if in_code:
            code_buf.append(line)
            continue

        stripped = line.strip()

        # Blank line
        if not stripped:
            flush_list()
            flush_blockquote()
            flush_table()
            continue

        # Table
        if '|' in stripped and stripped.startswith('|'):
            flush_list()
            flush_blockquote()
            if not in_table:
                in_table = True
                table_buf = []
            table_buf.append(stripped)
            continue
        else:
            flush_table()

        # Blockquote
        if stripped.startswith('>'):
            flush_list()
            if not in_blockquote:
                in_blockquote = True
                bq_buf = []
            bq_buf.append(stripped[1:].strip())
            continue
        else:
            flush_blockquote()

        # Headings
        m = re.match(r'^(#{1,6})\s+(.*)', stripped)
        if m:
            flush_list()
            level = len(m.group(1))
            text = process_inline(m.group(2))
            slug = re.sub(r'[^a-z0-9]+', '-', m.group(2).lower()).strip('-')
            out.append(f'<h{level} id="{slug}">{text}</h{level}>\n')
            continue

        # Horizontal rule
        if re.match(r'^-{3,}$', stripped):
            flush_list()
            out.append('<hr>\n')
            continue

        # Unordered list
        m = re.match(r'^[-*]\s+(.*)', stripped)
        if m:
            if not in_list or list_type != 'ul':
                flush_list()
                in_list = True
                list_type = 'ul'
                list_buf = []
            list_buf.append(m.group(1))
            continue

        # Ordered list
        m = re.match(r'^\d+\.\s+(.*)', stripped)
        if m:
            if not in_list or list_type != 'ol':
                flush_list()
                in_list = True
                list_type = 'ol'
                list_buf = []
            list_buf.append(m.group(1))
            continue

        # Paragraph
        flush_list()
        out.append(f'<p>{process_inline(stripped)}</p>\n')

    flush_list()
    flush_blockquote()
    flush_table()

    return ''.join(out)


def build_sidebar(active_href, depth):
    """Build sidebar HTML. depth = number of ../ needed."""
    prefix = '../' * depth
    html = ''
    for section_title, links in NAV:
        html += f'<div class="sidebar-section">\n'
        html += f'<div class="sidebar-section-title">{section_title}</div>\n'
        for label, href in links:
            full = prefix + href
            cls = ' active' if href == active_href else ''
            html += f'<a class="sidebar-link{cls}" href="{full}">{label}</a>\n'
        html += '</div>\n'
    return html


def build_page(title, body_html, active_href, depth, breadcrumb=None):
    prefix = '../' * depth
    sidebar = build_sidebar(active_href, depth)
    bc_html = ''
    if breadcrumb:
        parts = []
        for label, href in breadcrumb[:-1]:
            parts.append(f'<a href="{prefix}{href}">{label}</a>')
        parts.append(breadcrumb[-1][0])
        bc_html = '<div class="breadcrumb">' + '<span class="sep">/</span>'.join(parts) + '</div>'

    return f'''<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{html_mod.escape(title)} — Keel Documentation</title>
<link rel="preconnect" href="https://fonts.googleapis.com">
<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
<link href="https://fonts.googleapis.com/css2?family=Space+Grotesk:wght@500;600;700&family=IBM+Plex+Sans:wght@400;500;600&family=JetBrains+Mono:wght@400;500;700&display=swap" rel="stylesheet">
<link rel="stylesheet" href="{prefix}style.css">
</head>
<body>
<button class="sidebar-toggle" onclick="document.querySelector('.sidebar').classList.toggle('open')" aria-label="Toggle navigation">&#9776;</button>
<div class="docs-layout">
<nav class="sidebar">
<div class="sidebar-logo">
<a href="{prefix}index.html">
<svg width="27" height="27" viewBox="0 0 32 32" fill="none" aria-hidden="true" style="display:block; flex-shrink:0;">
  <circle cx="16" cy="16" r="13.4" stroke="#e9eef7" stroke-width="1.9"/>
  <path d="M16 6.2 L21 17 L16 14.4 L11 17 Z" fill="#2f6dff"/>
  <path d="M11.2 19 L16 25.8 L20.8 19 L16 21.4 Z" fill="#9fb2d6"/>
</svg>
<span class="logo-text"><span style="color:#2f6dff;">k</span>eel</span>
<span class="logo-tag">docs</span>
</a>
</div>
{sidebar}
</nav>
<main class="content">
<div class="content-inner">
{bc_html}
{body_html}
</div>
</main>
</div>
</body>
</html>
'''


# Map of md path (relative to SITE_DIR) → (nav_href, depth, breadcrumb)
PAGES = {}

# Root pages
for section_title, links in NAV:
    for label, href in links:
        md_path = href.replace('.html', '.md')
        parts = href.split('/')
        depth = len(parts) - 1
        bc = [("Docs", "index.html")]
        if depth > 0:
            bc.append((section_title, links[0][1]))
            bc.append((label, href))
        else:
            bc.append((label, href))
        PAGES[md_path] = (href, depth, bc)


def main():
    count = 0
    for md_rel, (nav_href, depth, breadcrumb) in PAGES.items():
        md_path = os.path.join(SITE_DIR, md_rel)
        if not os.path.exists(md_path):
            print(f'  SKIP (not found): {md_rel}')
            continue

        with open(md_path, 'r') as f:
            md_text = f.read()

        # Extract title from first H1
        m = re.match(r'^#\s+(.*)', md_text)
        title = m.group(1) if m else md_rel

        body_html = md_to_html_content(md_text)
        page_html = build_page(title, body_html, nav_href, depth, breadcrumb)

        html_path = os.path.join(SITE_DIR, nav_href)
        os.makedirs(os.path.dirname(html_path), exist_ok=True)

        with open(html_path, 'w') as f:
            f.write(page_html)

        count += 1
        print(f'  OK: {nav_href}')

    print(f'\nBuilt {count} HTML pages.')


if __name__ == '__main__':
    main()
