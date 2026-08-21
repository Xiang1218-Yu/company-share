// pages/auth.js — 登录与注册页。
import { el } from '../util.js';
import { api, setToken } from '../api.js';
import { navigate } from '../router.js';

const view = () => document.getElementById('view');

export function loginPage() {
  view().innerHTML = '';
  const card = el('div', { class: 'card', style: 'max-width:400px;margin:40px auto' }, []);
  card.appendChild(el('div', { class: 'card-header' }, [
    el('div', { class: 'card-title' }, ['登录']),
  ]));
  const form = el('form', {}, []);
  form.appendChild(field('邮箱', 'email', 'email', 'admin@team.local'));
  form.appendChild(field('密码', 'password', 'password', 'admin123'));
  const alertBox = el('div', {});
  const submit = el('button', { class: 'btn btn-primary', style: 'width:100%' }, ['登录']);
  submit.type = 'submit';
  form.appendChild(alertBox);
  form.appendChild(submit);
  form.appendChild(el('div', { class: 'muted mt-3', style: 'text-align:center;font-size:13px' }, [
    '还没有账号？', el('a', { href: '#/register' }, ['注册']),
  ]));
  form.addEventListener('submit', async (e) => {
    e.preventDefault();
    alertBox.innerHTML = '';
    try {
      const data = await api.post('/auth/login', {
        email: form.email.value, password: form.password.value,
      });
      setToken(data.token);
      navigate('/');
    } catch (err) {
      alertBox.appendChild(el('div', { class: 'alert alert-error' }, [err.message]));
    }
  });
  card.appendChild(form);
  view().appendChild(card);
}

export function registerPage() {
  view().innerHTML = '';
  const card = el('div', { class: 'card', style: 'max-width:400px;margin:40px auto' }, []);
  card.appendChild(el('div', { class: 'card-header' }, [
    el('div', { class: 'card-title' }, ['注册']),
  ]));
  const form = el('form', {}, []);
  form.appendChild(field('昵称', 'name', 'text', ''));
  form.appendChild(field('邮箱', 'email', 'email', ''));
  form.appendChild(field('密码（至少 6 位）', 'password', 'password', ''));
  const alertBox = el('div', {});
  const submit = el('button', { class: 'btn btn-primary', style: 'width:100%' }, ['注册']);
  submit.type = 'submit';
  form.appendChild(alertBox);
  form.appendChild(submit);
  form.appendChild(el('div', { class: 'muted mt-3', style: 'text-align:center;font-size:13px' }, [
    '已有账号？', el('a', { href: '#/login' }, ['登录']),
  ]));
  form.addEventListener('submit', async (e) => {
    e.preventDefault();
    alertBox.innerHTML = '';
    try {
      const data = await api.post('/auth/register', {
        email: form.email.value,
        password: form.password.value,
        name: form.name.value,
      });
      setToken(data.token);
      navigate('/');
    } catch (err) {
      alertBox.appendChild(el('div', { class: 'alert alert-error' }, [err.message]));
    }
  });
  card.appendChild(form);
  view().appendChild(card);
}

function field(label, name, type, placeholder) {
  const f = el('div', { class: 'field' }, []);
  f.appendChild(el('label', { for: name }, [label]));
  f.appendChild(el('input', { id: name, name, type: type, class: 'input', placeholder, required: 'required' }));
  return f;
}
