// pages/categories.js — 分类管理（管理员）。
import { el, escapeHTML } from '../util.js';
import { api } from '../api.js';
import { toast } from '../util.js';

const view = () => document.getElementById('view');

export async function categoriesPage() {
  view().innerHTML = '';
  const card = el('div', { class: 'card' }, [
    el('div', { class: 'card-title' }, ['🗂 分类管理']),
    el('div', { class: 'card-sub' }, ['新增、编辑、删除指令分类（需管理员权限）']),
  ]);

  const form = el('div', { class: 'row', style: 'margin-bottom:16px' }, [
    field('名称', el('input', { id: 'cat-name', class: 'input', placeholder: '如 数据库' })),
    field('图标', el('input', { id: 'cat-icon', class: 'input', placeholder: '🗄️' })),
    field('排序', el('input', { id: 'cat-sort', class: 'input', type: 'number', value: '0' })),
  ]);
  card.appendChild(form);
  card.appendChild(el('button', {
    class: 'btn btn-primary',
    onclick: async () => {
      const name = document.getElementById('cat-name').value.trim();
      if (!name) { toast('请输入分类名称', 'error'); return; }
      try {
        await api.post('/categories', {
          name,
          icon: document.getElementById('cat-icon').value,
          sort_order: parseInt(document.getElementById('cat-sort').value || '0', 10),
        });
        toast('已添加', 'success');
        document.getElementById('cat-name').value = '';
        loadList();
      } catch (e) { toast(e.message, 'error'); }
    },
  }, ['添加分类']));

  const list = el('div', { id: 'cat-list' }, []);
  card.appendChild(list);
  view().appendChild(card);
  await loadList();
}

async function loadList() {
  const list = document.getElementById('cat-list');
  list.innerHTML = '<div class="muted">加载中…</div>';
  try {
    const cats = await api.get('/categories');
    list.innerHTML = '';
    (cats || []).forEach(c => {
      const item = el('div', { class: 'list-item flex-between' }, [
        el('div', {}, [
          el('span', { style: 'font-size:18px;margin-right:6px' }, [c.icon || '📁']),
          el('strong', {}, [c.name]),
          el('span', { class: 'muted', style: 'margin-left:8px' }, [`排序 ${c.sort_order}`]),
        ]),
        el('div', { style: 'display:flex;gap:6px' }, [
          el('button', {
            class: 'btn btn-sm',
            onclick: () => {
              const name = prompt('新名称', c.name);
              if (name === null) return;
              const icon = prompt('图标', c.icon || '');
              api.put('/categories/' + c.id, { name, icon: icon || '', sort_order: c.sort_order })
                .then(() => { toast('已更新', 'success'); loadList(); })
                .catch(e => toast(e.message, 'error'));
            },
          }, ['编辑']),
          el('button', {
            class: 'btn btn-sm btn-danger',
            onclick: async () => {
              if (!confirm(`删除分类「${c.name}」？`)) return;
              try {
                await api.del('/categories/' + c.id);
                toast('已删除', 'success');
                loadList();
              } catch (e) { toast(e.message, 'error'); }
            },
          }, ['删除']),
        ]),
      ]);
      list.appendChild(item);
    });
  } catch (e) {
    list.innerHTML = '';
    list.appendChild(el('div', { class: 'alert alert-error' }, [e.message]));
  }
}

function field(label, control) {
  return el('div', { class: 'field', style: 'margin:0' }, [
    el('label', { style: 'font-size:12px' }, [label]), control,
  ]);
}
