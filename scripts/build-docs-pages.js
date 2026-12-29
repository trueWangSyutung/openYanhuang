#!/usr/bin/env node
const fs = require('node:fs');
const path = require('node:path');

const root = path.resolve(__dirname, '..');
const source = path.join(root, 'docs-site');
const output = path.join(root, 'dist', 'docs-pages');
const basePath = process.env.YANHUANG_DOCS_BASE_PATH || '/openYanhuang/';

async function main() {
  const { marked } = await import('marked');
  const config = JSON.parse(fs.readFileSync(path.join(source, 'docs.json'), 'utf8'));
  fs.rmSync(output, { recursive: true, force: true });
  fs.mkdirSync(output, { recursive: true });

  const pages = [];
  for (const group of config.navigation.groups) {
    for (const page of group.pages) {
      pages.push({ group: group.group, page });
    }
  }

  const markdownFiles = [
    { page: 'README', file: 'README.md' },
    ...pages.map((item) => ({ page: item.page, file: `${item.page}.md` })),
  ];

  for (const item of markdownFiles) {
    const input = path.join(source, item.file);
    if (!fs.existsSync(input)) continue;
    const markdown = fs.readFileSync(input, 'utf8');
    const html = marked.parse(markdown);
    const outputPath = path.join(output, `${item.page}.html`);
    fs.mkdirSync(path.dirname(outputPath), { recursive: true });
    fs.writeFileSync(outputPath, renderPage(config, item.page, html, pages, basePath));
  }

  fs.copyFileSync(path.join(root, 'assets/logo/yanhuang-logo-256.png'), path.join(output, 'logo.png'));
  fs.copyFileSync(path.join(root, 'assets/logo/yanhuang-logo-64.png'), path.join(output, 'favicon.png'));
  fs.writeFileSync(path.join(output, 'styles.css'), css);
  fs.writeFileSync(path.join(output, 'app.js'), `document.querySelectorAll('a[href$=".md"]').forEach((a)=>{a.href=a.getAttribute('href').replace(/\\.md$/,'.html')});`);
  fs.writeFileSync(path.join(output, 'index.html'), fs.readFileSync(path.join(output, 'README.html')));
}

function renderPage(config, currentPage, content, pages, basePath) {
  const nav = config.navigation.groups.map((group) => {
    const items = group.pages.map((page) => {
      const href = `${basePath}${page}.html`;
      const label = pageLabel(page);
      return `<a class="nav-item ${page === currentPage ? 'active' : ''}" href="${href}">${label}</a>`;
    }).join('');
    return `<div class="nav-group"><div class="nav-title">${group.group}</div>${items}</div>`;
  }).join('');

  return `<!doctype html>
<html lang="zh-CN">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>${config.title}</title>
  <meta name="description" content="${escapeHtml(config.description || '')}" />
  <link rel="icon" href="${basePath}favicon.png" type="image/png" />
  <link rel="stylesheet" href="${basePath}styles.css" />
</head>
<body>
  <div class="layout">
    <aside class="sidebar">
      <a class="brand" href="${basePath}index.html"><img src="${basePath}logo.png" alt="YanHuang logo" /><span>炎黄文档</span></a>
      ${nav}
    </aside>
    <main class="content">
      <article>${content}</article>
      <footer>${escapeHtml(config.title)} · ${new Date().getFullYear()}</footer>
    </main>
  </div>
  <script src="https://cdn.jsdelivr.net/npm/mermaid@11/dist/mermaid.min.js"></script>
  <script>
    if (window.mermaid) {
      document.querySelectorAll('pre code.language-mermaid').forEach((block) => {
        const holder = document.createElement('div');
        holder.className = 'mermaid';
        holder.textContent = block.textContent;
        block.closest('pre').replaceWith(holder);
      });
      mermaid.initialize({ startOnLoad: true, theme: 'default' });
    }
  </script>
  <script src="${basePath}app.js"></script>
</body>
</html>`;
}

function pageLabel(page) {
  const labels = {
    README: '开始',
    introduction: '平台简介',
    quickstart: '快速开始',
    architecture: '系统架构',
    'features/configuration': '云配置',
    'features/experiments': 'AB 实验',
    'features/devices': '设备与埋点',
    'features/analytics': '数据分析',
    'features/ai': 'AI 助手与成本治理',
    'features/security': '安全与合规',
    'sdk/overview': 'SDK 总览',
    'sdk/interfaces': 'SDK 接口',
    'sdk/permissions': 'SDK 权限',
    'sdk/ios': 'iOS SDK',
    'sdk/android': 'Android SDK',
    'sdk/flutter': 'Flutter SDK',
    'sdk/kmp': 'KMP SDK',
    'sdk/android-demo': 'Android Demo',
    'legal/user-agreement': '用户协议',
    'legal/privacy': '隐私政策',
    'legal/compliance': '合规开发',
    'legal/integration-agreement': '接入协议',
    'deployment/docker': 'Docker 部署',
    'deployment/binary': '二进制部署',
    'deployment/kubernetes': 'Kubernetes 部署',
    'deployment/sql-analytics': 'SQL 分析库',
    'project/roadmap': '路线图',
    'project/ui-redesign': 'CRM 界面方案',
    'project/ai-skills': 'AI 用户技能',
    'project/contributing': '贡献指南',
    'project/security': '安全策略',
  };
  return labels[page] || page;
}

function escapeHtml(value) {
  return String(value).replace(/[&<>"']/g, (char) => ({
    '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;',
  }[char]));
}

const css = `
:root { --brand:#1769AA; --text:#1F2933; --muted:#667085; --border:#E4E7EC; --bg:#F5F7FA; }
* { box-sizing:border-box }
body { margin:0; color:var(--text); background:var(--bg); font-family:Inter,-apple-system,BlinkMacSystemFont,'Segoe UI','PingFang SC','Microsoft YaHei',sans-serif }
.layout { display:grid; grid-template-columns:280px minmax(0,1fr); min-height:100vh }
.sidebar { background:#101828; color:#fff; padding:20px 14px; position:sticky; top:0; height:100vh; overflow:auto }
.brand { display:flex; align-items:center; gap:10px; color:#fff; text-decoration:none; font-weight:700; font-size:18px; padding:8px 10px 18px }
.brand img { width:32px;height:32px;object-fit:contain }
.nav-group { margin:16px 0 }
.nav-title { color:#98A2B3; font-size:12px; text-transform:uppercase; letter-spacing:.08em; padding:8px 10px }
.nav-item { display:block; color:#D1D5DB; text-decoration:none; padding:9px 10px; border-radius:8px; margin:2px 0 }
.nav-item:hover,.nav-item.active { background:var(--brand); color:#fff }
.content { padding:36px 48px; max-width:1100px }
article { background:#fff; border:1px solid var(--border); border-radius:12px; padding:34px 40px; box-shadow:0 1px 2px rgba(16,24,40,.05) }
h1 { margin-top:0 }
h2 { margin-top:34px; padding-bottom:8px; border-bottom:1px solid var(--border) }
code { background:#F2F4F7; padding:2px 5px; border-radius:4px }
pre { background:#0F172A; color:#E2E8F0; padding:16px; border-radius:10px; overflow:auto }
pre code { background:transparent; color:inherit; padding:0 }
table { width:100%; border-collapse:collapse; margin:16px 0 }
th,td { border:1px solid var(--border); padding:10px; text-align:left }
th { background:#F8FAFC }
blockquote { margin:16px 0; padding:12px 16px; border-left:4px solid var(--brand); background:#F8FAFC; color:var(--muted) }
footer { color:var(--muted); padding:20px 2px }
@media(max-width:900px){.layout{grid-template-columns:1fr}.sidebar{position:relative;height:auto}.content{padding:18px}article{padding:22px}}
`;

main().catch((error) => {
  console.error(error);
  process.exitCode = 1;
});
