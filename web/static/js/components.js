// components.js — 可复用的 UI 片段构建器。
import { el, escapeHTML, fmtDate, copy, toast } from './util.js';

// commandCard 返回一个指令列表项卡片。
export function commandCard(cmd) {
  const card = el('div', { class: 'card cmd-card' });
  const header = el('div', { class: 'flex-between' }, [
    el('a', { href: `#/commands/${cmd.id}`, style: 'text-decoration:none;color:inherit' }, [
      el('strong', {}, [cmd.title]),
    ]),
    el('div', {}, [
      el('span', { class: 'badge badge-muted' }, [`${cmd.use_count || 0} 次`]),
    ]),
  ]);
  card.appendChild(header);

  if (cmd.description) {
    card.appendChild(el('div', { class: 'desc' }, [cmd.description]));
  }

  const codeBlock = el('div', { class: 'code-block' }, []);
  codeBlock.textContent = cmd.content;
  const btn = el('button', {
    class: 'btn btn-sm copy-btn',
    onclick: async (e) => {
      e.stopPropagation();
      const ok = await copy(cmd.content);
      toast(ok ? '已复制到剪贴板' : '复制失败', ok ? 'success' : 'error');
    },
  }, ['复制']);
  codeBlock.appendChild(btn);
  card.appendChild(codeBlock);

  const meta = el('div', { class: 'meta' }, []);
  if (cmd.category && cmd.category.name) {
    meta.appendChild(el('span', { class: 'cat' }, [
      cmd.category.icon || '📁', ' ', cmd.category.name,
    ]));
  }
  if (cmd.sensitive) {
    meta.appendChild(el('span', { class: 'badge badge-warn' }, ['⚠ 含敏感信息']));
  }
  if (cmd.author && cmd.author.name) {
    meta.appendChild(el('span', {}, ['👤 ' + cmd.author.name]));
  }
  meta.appendChild(el('span', {}, ['🕐 ' + fmtDate(cmd.created_at)]));
  (cmd.tags || []).forEach(t => {
    meta.appendChild(el('span', { class: 'tag' }, [t.name]));
  });
  card.appendChild(meta);
  return card;
}

// pagination 返回分页控件。
export function pagination(page, totalPages, go) {
  if (totalPages <= 1) return el('div', { class: 'pagination' }, []);
  const wrap = el('div', { class: 'pagination' });
  const mkBtn = (label, target, disabled) => {
    const b = el('button', {
      class: 'btn btn-sm' + (target === page ? ' btn-primary' : ''),
      disabled: disabled ? 'disabled' : null,
      onclick: () => go(target),
    }, [label]);
    wrap.appendChild(b);
  };
  mkBtn('上一页', page - 1, page <= 1);
  // 省略号
  const start = Math.max(1, page - 2);
  const end = Math.min(totalPages, page + 2);
  if (start > 1) wrap.appendChild(el('span', { class: 'muted' }, ['…']));
  for (let i = start; i <= end; i++) mkBtn(i, i, false);
  if (end < totalPages) wrap.appendChild(el('span', { class: 'muted' }, ['…']));
  mkBtn('下一页', page + 1, page >= totalPages);
  return wrap;
}

// renderCommandGrid 把指令列表渲染进容器。
export function renderCommandList(container, items) {
  if (!items || items.length === 0) {
    container.innerHTML = '';
    container.appendChild(el('div', { class: 'empty' }, [
      el('div', { class: 'icon' }, ['🔍']),
      el('div', {}, ['没有找到匹配的指令']),
    ]));
    return;
  }
  container.innerHTML = '';
  items.forEach(cmd => container.appendChild(commandCard(cmd)));
}
