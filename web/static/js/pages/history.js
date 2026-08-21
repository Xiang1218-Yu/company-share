// pages/history.js — 个人使用历史。
import { el, escapeHTML } from '../util.js';
import { api } from '../api.js';

const view = () => document.getElementById('view');

export async function historyPage() {
  view().innerHTML = '';
  const card = el('div', { class: 'card' }, [
    el('div', { class: 'card-title' }, ['🕑 使用历史']),
    el('div', { class: 'card-sub' }, ['你最近的指令执行记录']),
  ]);
  const wrap = el('div', { id: 'hist' }, []);
  card.appendChild(wrap);
  view().appendChild(card);

  wrap.innerHTML = '<div class="empty"><div class="icon">⏳</div><div>加载中…</div></div>';
  try {
    const stats = await api.get('/stats/my');
    const recent = stats.recent_usage || [];
    if (recent.length === 0) {
      wrap.innerHTML = '';
      wrap.appendChild(el('div', { class: 'empty' }, [
        el('div', { class: 'icon' }, ['📋']),
        el('div', {}, ['还没有使用记录，去首页复制一个指令试试吧']),
      ]));
      return;
    }
    wrap.innerHTML = '';
    recent.forEach(u => {
      const item = el('div', { class: 'list-item flex-between' }, [
        el('div', {}, [
          el('a', { href: `#/commands/${u.command_id}` }, [u.command || u.command_id]),
        ]),
        el('div', { style: 'display:flex;gap:10px;align-items:center;font-size:13px;color:var(--muted)' }, [
          el('span', { class: 'badge ' + (u.status === 'success' ? 'badge-success' : 'badge-warn') },
            [u.status === 'success' ? '成功' : '失败']),
          el('span', {}, [u.created_at]),
        ]),
      ]);
      wrap.appendChild(item);
    });
  } catch (e) {
    wrap.innerHTML = '';
    wrap.appendChild(el('div', { class: 'alert alert-error' }, [e.message]));
  }
}
