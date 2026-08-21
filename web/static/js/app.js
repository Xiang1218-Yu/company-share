// app.js — 应用入口：注册路由、渲染导航、处理登录态。
import { route, notFound, navigate } from './router.js';
import { api, isLoggedIn, setToken } from './api.js';
import { el } from './util.js';

import { loginPage, registerPage } from './pages/auth.js';
import { commandListPage } from './pages/commandList.js';
import { commandDetailPage } from './pages/commandDetail.js';
import { commandFormPage } from './pages/commandForm.js';
import { favoritesPage } from './pages/favorites.js';
import { historyPage } from './pages/history.js';
import { categoriesPage } from './pages/categories.js';
import { dashboardPage } from './pages/dashboard.js';

// 路由注册（单一职责：声明 path → 页面函数）
route('/', commandListPage);
route('/login', loginPage);
route('/register', registerPage);
route('/commands/:id', commandDetailPage);
route('/commands/new', commandFormPage, { requireAuth: true });
route('/commands/:id/edit', commandFormPage, { requireAuth: true });
route('/favorites', favoritesPage, { requireAuth: true });
route('/history', historyPage, { requireAuth: true });
route('/categories', categoriesPage, { requireAuth: true });
route('/dashboard', dashboardPage);
notFound(() => {
  document.getElementById('view').innerHTML =
    '<div class="empty"><div class="icon">🧭</div><div>页面不存在 <a href="#/">返回首页</a></div></div>';
});

// 渲染顶部导航（根据登录态切换）
async function renderNav() {
  const nav = document.getElementById('nav');
  const userbox = document.getElementById('userbox');
  nav.innerHTML = '';
  userbox.innerHTML = '';

  const links = [
    { href: '/', label: '指令库' },
    { href: '/dashboard', label: '数据看板' },
  ];
  if (isLoggedIn()) {
    links.push({ href: '/favorites', label: '我的收藏' });
    links.push({ href: '/history', label: '使用历史' });
    links.push({ href: '/categories', label: '分类管理' });
  }
  links.forEach(l => {
    nav.appendChild(el('a', { href: '#' + l.href }, [l.label]));
  });

  // 发布指令按钮
  if (isLoggedIn()) {
    nav.appendChild(el('a', { href: '#/commands/new', class: 'btn btn-primary btn-sm' }, ['+ 发布指令']));
  }

  // 用户区
  if (isLoggedIn()) {
    try {
      const me = await api.get('/auth/me');
      const initial = (me.name || me.email || '?').slice(0, 1).toUpperCase();
      userbox.appendChild(el('span', { class: 'avatar' }, [initial]));
      userbox.appendChild(el('span', { class: 'muted' }, [me.name || me.email]));
      if (me.role === 'admin') {
        userbox.appendChild(el('span', { class: 'badge badge-warn' }, ['管理员']));
      }
      userbox.appendChild(el('button', {
        class: 'btn btn-sm',
        onclick: () => {
          setToken(null);
          renderNav();
          navigate('/login');
        },
      }, ['退出']));
    } catch (e) {
      setToken(null);
      renderNav();
    }
  } else {
    userbox.appendChild(el('a', { class: 'btn btn-sm', href: '#/login' }, ['登录']));
    userbox.appendChild(el('a', { class: 'btn btn-sm btn-primary', href: '#/register' }, ['注册']));
  }
}

// 拦截 hash 变化以刷新导航（登录/登出后立即生效）
window.addEventListener('hashchange', () => renderNav());
window.addEventListener('DOMContentLoaded', () => renderNav());

// 导出供页面直接调用（如登录成功后）
window.__renderNav = renderNav;
export { renderNav };
