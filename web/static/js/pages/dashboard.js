// pages/dashboard.js — 数据看板：总览 + 热门 + 活跃分类。
import { el, escapeHTML } from '../util.js';
import { api } from '../api.js';

const view = () => document.getElementById('view');

export async function dashboardPage() {
  view().innerHTML = '<div class="empty"><div class="icon">⏳</div><div>加载中…</div></div>';
  let data;
  try {
    data = await api.get('/stats/dashboard');
  } catch (e) {
    view().innerHTML = `<div class="alert alert-error">${escapeHTML(e.message)}</div>`;
    return;
  }

  view().innerHTML = '';

  // 概览瓦片
  const tiles = el('div', { class: 'stat-grid mb-2' }, [
    tile(data.total_commands, '指令总数'),
    tile(data.total_usage, '累计使用次数'),
    tile((data.top_commands || []).length, '热门指令数'),
    tile((data.top_categories || []).length, '活跃分类数'),
  ]);
  view().appendChild(tiles);

  const row = el('div', { class: 'row' }, []);

  // 热门指令 TOP10
  const hotCard = el('div', { class: 'card', style: 'min-width:300px' }, [
    el('div', { class: 'card-title' }, ['🔥 热门指令 TOP10']),
  ]);
  const maxHot = Math.max(1, ...(data.top_commands || []).map(c => c.use_count || 0));
  (data.top_commands || []).forEach((c, i) => {
    hotCard.appendChild(barRow(`${i + 1}. ${c.title}`, c.use_count, maxHot));
  });
  if ((data.top_commands || []).length === 0) {
    hotCard.appendChild(el('div', { class: 'muted' }, ['暂无数据']));
  }
  row.appendChild(hotCard);

  // 活跃分类 TOP5
  const catCard = el('div', { class: 'card', style: 'min-width:300px' }, [
    el('div', { class: 'card-title' }, ['📊 活跃分类 TOP5']),
  ]);
  const maxCat = Math.max(1, ...(data.top_categories || []).map(c => c.count || 0));
  (data.top_categories || []).forEach(c => {
    catCard.appendChild(barRow(`${c.icon || '📁'} ${c.name}`, c.count, maxCat));
  });
  if ((data.top_categories || []).length === 0) {
    catCard.appendChild(el('div', { class: 'muted' }, ['暂无数据']));
  }
  row.appendChild(catCard);

  view().appendChild(row);
}

function tile(num, label) {
  return el('div', { class: 'stat-tile' }, [
    el('div', { class: 'num' }, [String(num)]),
    el('div', { class: 'label' }, [label]),
  ]);
}

function barRow(label, count, max) {
  const pct = max > 0 ? Math.round((count / max) * 100) : 0;
  return el('div', { class: 'bar-row' }, [
    el('div', { class: 'bar-label', title: label }, [label]),
    el('div', { class: 'bar-wrap' }, [
      el('div', { class: 'chart-bar', style: `width:${pct}%` }, []),
    ]),
    el('div', { class: 'bar-num' }, [String(count || 0)]),
  ]);
}
