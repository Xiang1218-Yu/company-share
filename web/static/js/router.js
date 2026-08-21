// router.js — 基于 hash 的极简路由器，单一职责：路径分发。
import { isLoggedIn } from './api.js';

const routes = [];
let notFoundHandler = null;

export function route(pattern, handler, opts = {}) {
  routes.push({ pattern: parsePattern(pattern), handler, opts });
}

export function notFound(handler) {
  notFoundHandler = handler;
}

function parsePattern(pattern) {
  const keys = [];
  const regexStr = pattern.replace(/:([^/]+)/g, (_, k) => {
    keys.push(k);
    return '([^/]+)';
  });
  return { regex: new RegExp('^' + regexStr + '$'), keys };
}

function match(path) {
  for (const r of routes) {
    const m = r.pattern.regex.exec(path);
    if (m) {
      const params = {};
      r.pattern.keys.forEach((k, i) => { params[k] = decodeURIComponent(m[i + 1]); });
      return { handler: r.handler, params, opts: r.opts };
    }
  }
  return null;
}

export function navigate(path) {
  if (location.hash !== '#' + path) location.hash = '#' + path;
  else render();
}

async function render() {
  const path = location.hash.slice(1) || '/';
  const m = match(path);
  if (!m) { notFoundHandler && notFoundHandler({}); return; }
  if (m.opts.requireAuth && !isLoggedIn()) {
    navigate('/login');
    return;
  }
  try {
    await m.handler(m.params);
  } catch (e) {
    console.error(e);
    document.getElementById('view').innerHTML =
      `<div class="alert alert-error">页面加载失败：${e.message}</div>`;
  }
  highlightNav(path);
  window.scrollTo(0, 0);
}

function highlightNav(path) {
  document.querySelectorAll('.nav a').forEach(a => {
    const href = a.getAttribute('href').slice(1);
    a.classList.toggle('active', href === path || (href !== '/' && path.startsWith(href)));
  });
}

window.addEventListener('hashchange', render);
window.addEventListener('DOMContentLoaded', render);
