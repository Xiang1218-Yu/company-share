// pages/commandForm.js — 发布/编辑指令，含动态占位符编辑。
import { el, escapeHTML, toast } from '../util.js';
import { api } from '../api.js';
import { navigate } from '../router.js';

const view = () => document.getElementById('view');

export async function commandFormPage(params = {}) {
  const editing = !!params.id;
  view().innerHTML = '<div class="empty"><div class="icon">⏳</div><div>加载中…</div></div>';

  let cats = [];
  try { cats = (await api.get('/categories')) || []; }
  catch (e) { /* 忽略 */ }

  let cmd = null;
  if (editing) {
    try { cmd = await api.get('/commands/' + params.id); }
    catch (e) { view().innerHTML = `<div class="alert alert-error">加载失败</div>`; return; }
  }

  view().innerHTML = '';
  const card = el('div', { class: 'card' }, []);
  card.appendChild(el('div', { class: 'card-title' }, [editing ? '编辑指令' : '发布指令']));

  const form = el('form', { id: 'cmd-form' }, []);
  // 标题
  form.appendChild(row('标题', el('input', {
    class: 'input', name: 'title', required: 'required',
    value: cmd ? cmd.title : '', placeholder: '如：查看 Pod 日志',
  })));

  // 分类
  const catSel = el('select', { class: 'select', name: 'category_id', required: 'required' }, []);
  cats.forEach(c => {
    catSel.appendChild(el('option', {
      value: c.id,
      selected: cmd && cmd.category_id === c.id ? 'selected' : null,
    }, [`${c.icon || '📁'} ${c.name}`]));
  });
  form.appendChild(row('分类', catSel));

  // 命令内容
  const contentTA = el('textarea', { class: 'textarea', name: 'content', required: 'required',
    placeholder: 'kubectl logs {{pod_name}} -n {{namespace}}', style: 'min-height:110px' });
  if (cmd) contentTA.textContent = cmd.content;
  form.appendChild(row('命令内容（支持 {{占位符}}）', contentTA));

  // 说明
  const descTA = el('textarea', { class: 'textarea', name: 'description',
    placeholder: '说明该指令的用途、适用场景', style: 'min-height:70px' });
  if (cmd) descTA.textContent = cmd.description || '';
  form.appendChild(row('说明描述', descTA));

  // 标签
  form.appendChild(row('标签（逗号分隔）', el('input', {
    class: 'input', name: 'tags', value: cmd ? (cmd.tags || []).map(t => t.name).join(', ') : '',
    placeholder: 'docker, 日志, 调试',
  })));

  // 是否公开
  form.appendChild(row('是否公开', el('label', { style: 'display:flex;align-items:center;gap:8px;font-size:14px' }, [
    el('input', { type: 'checkbox', name: 'is_public', style: 'width:auto',
      checked: (!cmd || cmd.is_public) ? 'checked' : null }),
    el('span', {}, ['公开给所有成员（取消则仅自己可见列表中仍可见）']),
  ])));

  // 占位符动态编辑
  form.appendChild(el('div', { class: 'field' }, [
    el('label', {}, ['参数占位符（可选）']),
    el('div', { id: 'ph-list' }, []),
    el('button', { type: 'button', class: 'btn btn-sm mt-2', onclick: () => addPlaceholder() }, ['+ 添加占位符']),
  ]));

  const alertBox = el('div', {});
  form.appendChild(alertBox);
  form.appendChild(el('button', { class: 'btn btn-primary', type: 'submit' }, [editing ? '保存修改' : '发布']));
  form.appendChild(el('a', { class: 'btn', href: cmd ? `#/commands/${cmd.id}` : '#/', style: 'margin-left:8px' }, ['取消']));

  card.appendChild(form);
  view().appendChild(card);

  // 回填占位符
  if (cmd && cmd.placeholders) {
    cmd.placeholders.forEach(p => addPlaceholder(p));
  }

  form.addEventListener('submit', async (e) => {
    e.preventDefault();
    alertBox.innerHTML = '';
    const body = {
      title: form.title.value,
      content: form.content.value,
      description: form.description.value,
      category_id: form.category_id.value,
      is_public: form.is_public.checked,
      tags: form.tags.value.split(',').map(s => s.trim()).filter(Boolean),
      placeholders: collectPlaceholders(),
    };
    try {
      if (editing) {
        await api.put('/commands/' + params.id, body);
        toast('已更新', 'success');
        navigate(`/commands/${params.id}`);
      } else {
        const created = await api.post('/commands', body);
        toast('发布成功', 'success');
        navigate(`/commands/${created.id}`);
      }
    } catch (err) {
      alertBox.appendChild(el('div', { class: 'alert alert-error' }, [err.message]));
    }
  });
}

function row(label, control) {
  return el('div', { class: 'field' }, [el('label', {}, [label]), control]);
}

function addPlaceholder(existing = null) {
  const list = document.getElementById('ph-list');
  const item = el('div', { class: 'row', style: 'margin-bottom:8px;align-items:end' }, []);
  item.appendChild(wrap('名称', el('input', {
    class: 'input', 'data-ph': 'key', placeholder: 'pod_name',
    value: existing ? existing.key : '',
  })));
  item.appendChild(wrap('标签', el('input', {
    class: 'input', 'data-ph': 'label', placeholder: 'Pod 名称',
    value: existing ? existing.label : '',
  })));
  const typeSel = el('select', { class: 'select', 'data-ph': 'type', onchange: (e) => {
    const o = item.querySelector('[data-ph=options]');
    o.classList.toggle('hidden', e.target.value !== 'select');
  } }, [
    el('option', { value: 'string', selected: !existing || existing.type === 'string' ? 'selected' : null }, ['字符串']),
    el('option', { value: 'number', selected: existing && existing.type === 'number' ? 'selected' : null }, ['数字']),
    el('option', { value: 'select', selected: existing && existing.type === 'select' ? 'selected' : null }, ['下拉']),
  ]);
  item.appendChild(wrap('类型', typeSel));
  item.appendChild(wrap('默认值', el('input', {
    class: 'input', 'data-ph': 'default_value', value: existing ? existing.default_value : '',
  })));
  item.appendChild(wrap('下拉选项(逗号)', el('input', {
    class: 'input' + (existing && existing.type === 'select' ? '' : ' hidden'),
    'data-ph': 'options', placeholder: 'app1, app2',
    value: existing && existing.options ? existing.options.join(', ') : '',
  })));
  item.appendChild(el('button', {
    type: 'button', class: 'btn btn-sm btn-danger',
    style: 'align-self:end', onclick: () => item.remove(),
  }, ['删除']));
  list.appendChild(item);
}

function wrap(label, control) {
  return el('div', { class: 'field', style: 'margin:0' }, [el('label', { style: 'font-size:12px' }, [label]), control]);
}

function collectPlaceholders() {
  const items = document.querySelectorAll('#ph-list .row');
  const out = [];
  items.forEach(item => {
    const get = (k) => item.querySelector(`[data-ph=${k}]`);
    const key = get('key').value.trim();
    if (!key) return;
    const ph = {
      key,
      label: get('label').value.trim(),
      type: get('type').value,
      default_value: get('default_value').value,
    };
    if (ph.type === 'select') {
      ph.options = get('options').value.split(',').map(s => s.trim()).filter(Boolean);
    }
    out.push(ph);
  });
  return out;
}
