// pages/commandList.js — 指令列表/搜索首页。
import { el } from '../util.js';
import { api } from '../api.js';
import { renderCommandList, pagination } from '../components.js';

const view = () => document.getElementById('view');

let state = { q: '', category: '', tag: '', sort: 'time', page: 1, pageSize: 9 };

export async function commandListPage(params = {}) {
  if (params.category) state.category = params.category;
  view().innerHTML = '';
  const card = el('div', { class: 'card' }, []);
  card.appendChild(el('div', { class: 'card-title' }, ['🔍 指令检索']));
  card.appendChild(el('div', { class: 'card-sub' }, ['按关键词搜索命令内容与说明，支持分类与标签筛选']));

  // 工具栏
  const toolbar = el('div', { class: 'toolbar' }, []);
  const qInput = el('input', {
    class: 'input', placeholder: '搜索关键词…', value: state.q,
    oninput: (e) => state.q = e.target.value,
    onkeydown: (e) => { if (e.key === 'Enter') { state.page = 1; load(); } },
  });
  const catSel = el('select', { class: 'select', onchange: (e) => { state.category = e.target.value; state.page = 1; load(); } }, [
    el('option', { value: '' }, ['全部分类']),
  ]);
  const tagInput = el('input', {
    class: 'input', placeholder: '标签筛选', value: state.tag,
    oninput: (e) => state.tag = e.target.value,
  });
  const sortSel = el('select', { class: 'select', onchange: (e) => { state.sort = e.target.value; state.page = 1; load(); } }, [
    el('option', { value: 'time' }, ['按时间']),
    el('option', { value: 'hot' }, ['按热度']),
  ]);
  const searchBtn = el('button', { class: 'btn btn-primary', onclick: () => { state.page = 1; load(); } }, ['搜索']);
  toolbar.appendChild(qInput);
  toolbar.appendChild(catSel);
  toolbar.appendChild(tagInput);
  toolbar.appendChild(sortSel);
  toolbar.appendChild(searchBtn);
  card.appendChild(toolbar);

  const listWrap = el('div', { id: 'cmd-list' }, []);
  card.appendChild(listWrap);
  const pagerWrap = el('div', { id: 'cmd-pager' }, []);
  card.appendChild(pagerWrap);
  view().appendChild(card);

  // 加载分类下拉
  try {
    const cats = await api.get('/categories');
    (cats || []).forEach(c => {
      catSel.appendChild(el('option', { value: c.id, selected: state.category === c.id ? 'selected' : null }, [
        `${c.icon || '📁'} ${c.name}`,
      ]));
    });
  } catch (_) { /* 忽略 */ }

  await load();
}

async function load() {
  const listWrap = document.getElementById('cmd-list');
  const pagerWrap = document.getElementById('cmd-pager');
  listWrap.innerHTML = '<div class="empty"><div class="icon">⏳</div><div>加载中…</div></div>';
  try {
    const params = new URLSearchParams();
    if (state.q) params.set('q', state.q);
    if (state.category) params.set('category', state.category);
    if (state.tag) params.set('tag', state.tag);
    params.set('sort', state.sort);
    params.set('page', state.page);
    params.set('page_size', state.pageSize);
    const res = await api.get('/commands?' + params.toString());
    renderCommandList(listWrap, res.items);
    pagerWrap.innerHTML = '';
    pagerWrap.appendChild(pagination(state.page, res.total_pages, (p) => {
      state.page = p;
      load();
    }));
  } catch (err) {
    listWrap.innerHTML = '';
    listWrap.appendChild(el('div', { class: 'alert alert-error' }, ['加载失败：' + err.message]));
  }
}
