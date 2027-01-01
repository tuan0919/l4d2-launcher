// Hai ngôn ngữ, sáng/tối. Chuỗi tiếng Việt chính là khoá; bản tiếng Anh nằm trong en.js và en-config.js.
'use strict';
const LANG = PREFS.lang === 'en' ? 'en' : 'vi', LOCALE = LANG === 'en' ? 'en-GB' : 'vi-VN';
document.documentElement.lang = LANG;

// t('Còn %s phút', 5): chuỗi trong giao diện. Người gọi tự esc() các giá trị đưa vào.
function t(key, ...args) {
  let i = 0;
  return (LANG === 'en' && EN[key] || key).replace(/%s/g, () => args[i++]);
}

// tr(text): câu nhận từ phần chạy ngầm hoặc máy chủ, có thể đã ghép sẵn số liệu, tên file…
const HOLE = /%(?:\.\d+f|[sdvqw%])/g;
let forms = null;
function tr(text) {
  if (LANG === 'vi' || !text) return text ?? '';
  text = String(text);
  if (text.includes('\n')) return text.split('\n').map(tr).join('\n');
  const all = whole(text);
  if (all != null) return all;
  // Nhiều câu ghép lại: lấy đoạn đầu dài nhất dịch được, rồi tới phần sau.
  const cuts = [...text.matchAll(/[.;:] /g)].map(m => m.index + 1).reverse();
  for (const c of cuts) {
    const head = whole(text.slice(0, c));
    if (head != null) return head + ' ' + tr(text.slice(c + 1));
  }
  return cuts.length ? text.slice(0, cuts.at(-1)) + ' ' + tr(text.slice(cuts.at(-1) + 1)) : text;
}
function whole(text) {
  if (EN[text] != null) return EN[text];
  forms ??= Object.keys(EN).filter(k => k.search(HOLE) >= 0 && k.replace(HOLE, '').trim().length > 3)
    .sort((a, b) => b.replace(HOLE, '').length - a.replace(HOLE, '').length)
    .map(k => [new RegExp('^' + k.split(/(%(?:\.\d+f|[sdvqw%]))/).map((p, i) => i % 2 ? (p === '%%' ? '%' : '(.+?)') : p.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')).join('') + '$'), EN[k]]);
  for (const [re, en] of forms) {
    const m = re.exec(text);
    if (m) { let i = 1; return en.replace(HOLE, p => p === '%%' ? '%' : tr(m[i++])); }
  }
  return null;
}

// Dịch phần HTML viết sẵn trong index.html.
function localize(root) {
  if (LANG === 'vi') return;
  const w = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);
  for (let n; (n = w.nextNode());) { const s = n.data.trim(); if (EN[s]) n.data = n.data.replace(s, () => EN[s]); }
  for (const a of ['placeholder', 'title', 'aria-label']) for (const e of root.querySelectorAll(`[${a}]`)) e.setAttribute(a, t(e.getAttribute(a)));
}

// ---- Sáng / tối ----
const sysDark = matchMedia('(prefers-color-scheme: dark)');
const isDark = () => PREFS.theme === 'dark' || (PREFS.theme !== 'light' && sysDark.matches);
const savePrefs = p => fetch('/api/prefs', {method: 'POST', body: JSON.stringify(p)});
function applyTheme() {
  const dark = isDark();
  document.documentElement.dataset.theme = dark ? 'dark' : 'light';
  if (dark !== PREFS.dark) { PREFS.dark = dark; savePrefs({theme: PREFS.theme, dark}).catch(() => {}); } // đổi cả màu thanh tiêu đề
}
sysDark.addEventListener('change', applyTheme);
applyTheme();
