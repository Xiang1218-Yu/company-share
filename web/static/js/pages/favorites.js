// pages/favorites.js — 个人收藏列表。
import { el } from '../util.js';
import { api } from '../api.js';
import { renderCommandList, pagination } from '../components.js';

const view = () => document.getElementById('view');

let page = 1;

export async function favoritesPage() {
  view().innerHTML = '';
  const card = el('div', { class: 'card' }, [
    el('div', { class: 'card-title' }, ['★ 我的收藏']),
    el('div', { class: 'card-sub' }, ['你收藏的全部指令']),
  ]);
  const list = el('div', { id: 'fav-list' }, []);
  const pager = el('div', { id: 'fav-pager' }, []);
  card.appendChild(list);
  card.appendChild(pager);
  view().appendChild(card);
  await load();
}

async function load() {
  const list = document.getElementById('fav-list');
  const pager = document.getElementById('fav-pager');
  list.innerHTML = '<div class="empty"><div class="icon">⏳</div><div>加载中…</div></div>';
  try {
    const res = await api.get(`/favorites?page=${page}&page_size=9`);
    renderCommandList(list, res.items);
    pager.innerHTML = '';
    pager.appendChild(pagination(page, res.total_pages, (p) => { page = p; load(); }));
  } catch (e) {
    list.innerHTML = '';
    list.appendChild(el('div', { class: 'alert alert-error' }, [e.message]));
  }
}
