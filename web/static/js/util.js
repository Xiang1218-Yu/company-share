// util.js — 前端通用工具：DOM、转义、剪贴板、Toast。
export function $(sel, parent = document) {
  return parent.querySelector(sel);
}
export function $all(sel, parent = document) {
  return [...parent.querySelectorAll(sel)];
}

export function el(tag, props = {}, children = []) {
  const node = document.createElement(tag);
  for (const [k, v] of Object.entries(props)) {
    if (k === 'class') node.className = v;
    else if (k === 'html') node.innerHTML = v;
    else if (k.startsWith('on') && typeof v === 'function') node.addEventListener(k.slice(2), v);
    else if (v !== null && v !== undefined) node.setAttribute(k, v);
  }
  for (const c of [].concat(children)) {
    if (c == null || c === false) continue;
    node.appendChild(typeof c === 'string' ? document.createTextNode(c) : c);
  }
  return node;
}

export function escapeHTML(s) {
  if (s == null) return '';
  return String(s)
    .replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;').replace(/'/g, '&#39;');
}

export function fmtDate(s) {
  if (!s) return '';
  return s.replace('T', ' ').slice(0, 19);
}

// copy 将文本写入剪贴板，兼容性回退到 execCommand。
export async function copy(text) {
  try {
    await navigator.clipboard.writeText(text);
    return true;
  } catch (_) {
    const ta = document.createElement('textarea');
    ta.value = text;
    ta.style.position = 'fixed';
    ta.style.opacity = '0';
    document.body.appendChild(ta);
    ta.select();
    let ok = false;
    try { ok = document.execCommand('copy'); } catch (_) { ok = false; }
    document.body.removeChild(ta);
    return ok;
  }
}

let toastTimer = null;
export function toast(msg, type = 'info') {
  let box = $('#toast');
  if (!box) {
    box = el('div', { id: 'toast', class: 'toast' });
    document.body.appendChild(box);
  }
  box.textContent = msg;
  box.className = 'toast show ' + type;
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => { box.className = 'toast'; }, 2500);
}

export function empty(icon, text) {
  return el('div', { class: 'empty' }, [
    el('div', { class: 'icon' }, [icon || '📭']),
    el('div', {}, [text || '暂无数据']),
  ]);
}
