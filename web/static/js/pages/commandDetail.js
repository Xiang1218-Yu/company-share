// pages/commandDetail.js — 指令详情：复制、执行参数表单、收藏。
import { el, escapeHTML, fmtDate, copy, toast } from '../util.js';
import { api, isLoggedIn } from '../api.js';
import { navigate } from '../router.js';

const view = () => document.getElementById('view');

export async function commandDetailPage(params) {
  view().innerHTML = '<div class="empty"><div class="icon">⏳</div><div>加载中…</div></div>';
  let cmd;
  try {
    cmd = await api.get('/commands/' + params.id);
  } catch (err) {
    view().innerHTML = `<div class="alert alert-error">加载失败：${escapeHTML(err.message)}</div>`;
    return;
  }

  view().innerHTML = '';
  const card = el('div', { class: 'card' }, []);
  card.appendChild(el('div', { class: 'flex-between' }, [
    el('div', { class: 'card-title' }, [cmd.title]),
    el('div', {}, [
      el('a', { class: 'btn btn-sm', href: '#/' }, ['返回']),
    ]),
  ]));

  if (cmd.sensitive) {
    card.appendChild(el('div', { class: 'alert alert-warn' },
      ['⚠ 该指令疑似包含敏感信息（密码/密钥/token），复制执行前请确认环境与安全。']));
  }

  if (cmd.description) {
    card.appendChild(el('div', { class: 'card-sub mt-3' }, [cmd.description]));
  }

  // 命令代码块
  const codeBlock = el('div', { class: 'code-block' }, []);
  codeBlock.id = 'cmd-code';
  codeBlock.textContent = cmd.content;
  const copyBtn = el('button', {
    class: 'btn btn-sm copy-btn',
    onclick: async () => {
      const ok = await copy(cmd.content);
      toast(ok ? '已复制原始指令' : '复制失败', ok ? 'success' : 'error');
    },
  }, ['复制原文']);
  codeBlock.appendChild(copyBtn);
  card.appendChild(codeBlock);

  // 占位符参数表单（若有）
  if (cmd.placeholders && cmd.placeholders.length) {
    card.appendChild(el('div', { class: 'card-sub mt-3' }, ['⚙ 参数填写（{{key}} 将被替换）']));
    const form = el('div', { id: 'param-form', class: 'mt-2' }, []);
    cmd.placeholders.forEach(p => {
      const f = el('div', { class: 'field' }, []);
      f.appendChild(el('label', {}, [p.label || p.key]));
      let input;
      if (p.type === 'select') {
        input = el('select', { class: 'select', 'data-key': p.key }, []);
        (p.options || []).forEach(opt => {
          input.appendChild(el('option', {
            value: opt,
            selected: opt === p.default_value ? 'selected' : null,
          }, [opt]));
        });
      } else {
        input = el('input', {
          class: 'input',
          'data-key': p.key,
          'data-type': p.type,
          value: p.default_value || '',
          type: p.type === 'number' ? 'number' : 'text',
        });
      }
      f.appendChild(input);
      form.appendChild(f);
    });
    card.appendChild(form);
    card.appendChild(el('button', {
      class: 'btn btn-primary mt-2',
      onclick: () => renderAndCopy(cmd),
    }, ['渲染并复制']));
  }

  // 元信息
  const meta = el('div', { class: 'meta mt-3', style: 'display:flex;gap:12px;flex-wrap:wrap;font-size:13px;color:var(--muted)' }, []);
  if (cmd.category) meta.appendChild(el('span', { class: 'cat' }, [cmd.category.icon || '📁', ' ', cmd.category.name]));
  meta.appendChild(el('span', {}, ['👤 ' + (cmd.author ? cmd.author.name : '未知')]));
  meta.appendChild(el('span', {}, ['使用 ' + (cmd.use_count || 0) + ' 次']));
  meta.appendChild(el('span', {}, ['创建 ' + fmtDate(cmd.created_at)]));
  (cmd.tags || []).forEach(t => meta.appendChild(el('span', { class: 'tag' }, [t.name])));
  card.appendChild(meta);

  // 操作按钮（需登录）
  if (isLoggedIn()) {
    const actions = el('div', { class: 'mt-3', style: 'display:flex;gap:8px;flex-wrap:wrap' }, []);
    actions.appendChild(el('button', {
      class: 'btn',
      onclick: async () => {
        try {
          await api.post('/commands/' + cmd.id + '/use', { status: 'success' });
          toast('已记录使用', 'success');
          // 重新加载刷新计数
          commandDetailPage(params);
        } catch (e) { toast(e.message, 'error'); }
      },
    }, ['✓ 标记已使用']));
    actions.appendChild(el('button', {
      class: 'btn',
      id: 'fav-btn',
      onclick: async () => {
        try {
          const res = await api.post('/commands/' + cmd.id + '/favorite', {});
          toast(res.favorited ? '已收藏' : '已取消收藏', 'success');
          document.getElementById('fav-btn').textContent = res.favorited ? '★ 取消收藏' : '☆ 收藏';
        } catch (e) { toast(e.message, 'error'); }
      },
    }, ['☆ 收藏']));
    actions.appendChild(el('a', { class: 'btn', href: `#/commands/${cmd.id}/edit` }, ['编辑']));
    actions.appendChild(el('button', {
      class: 'btn btn-danger',
      onclick: async () => {
        if (!confirm('确定删除该指令？')) return;
        try {
          await api.del('/commands/' + cmd.id);
          toast('已删除', 'success');
          navigate('/');
        } catch (e) { toast(e.message, 'error'); }
      },
    }, ['删除']));
    card.appendChild(actions);
  }

  view().appendChild(card);
}

// renderAndCopy 根据表单填写值渲染命令并复制。
async function renderAndCopy(cmd) {
  const inputs = document.querySelectorAll('#param-form [data-key]');
  const params = {};
  inputs.forEach(i => { params[i.getAttribute('data-key')] = i.value; });
  let rendered = cmd.content;
  for (const [k, v] of Object.entries(params)) {
    rendered = rendered.replaceAll(`{{${k}}}`, v);
  }
  const ok = await copy(rendered);
  if (ok) {
    document.getElementById('cmd-code').textContent = rendered;
    toast('已渲染并复制', 'success');
    // 记录一次使用
    try { await api.post('/commands/' + cmd.id + '/use', { params, status: 'success' }); } catch (_) {}
  } else {
    toast('复制失败', 'error');
  }
}
