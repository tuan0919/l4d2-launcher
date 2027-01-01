'use strict';
// Tab Addon phần tìm trên Workshop, và tab Lệnh.
const SORTS = [['trend', t('Đang hot')], ['top', t('Nhiều người dùng nhất')], ['new', t('Mới nhất')], ['updated', t('Mới cập nhật')]];
// Tên thẻ là của Steam, gửi nguyên văn.
const TAGS = [[t('Nội dung'), ['Campaigns', 'Weapons', 'Items', 'Sounds', 'Scripts', 'UI', 'Miscellaneous', 'Models', 'Textures']], [t('Nhân vật'), ['Survivors', 'Common Infected', 'Special Infected', 'Tank', 'Witch']],
  [t('Chế độ chơi'), ['Co-op', 'Versus', 'Survival', 'Scavenge', 'Realism', 'Mutations']]];
const thumb = url => url ? `<img class="thumb" src="${esc(url)}" alt="" loading="lazy" referrerpolicy="no-referrer">` : `<span class="thumb">${ic('package')}</span>`;
const shopKey = () => 'ws:' + new URLSearchParams(M.ws);
const option = (v, label, now) => `<option value="${esc(v)}"${v === now ? ' selected' : ''}>${esc(label)}</option>`;

function shop() {
  const w = M.ws, key = shopKey(), d = need(key, () => srv('GET', 'workshop?' + new URLSearchParams(w)));
  const mine = new Set((need('addons', () => srv('GET', 'addons'))?.addons || []).map(a => a.workshopId).filter(Boolean));
  const sorts = w.q ? [['match', t('Khớp nhất')], ...SORTS] : SORTS, label = t('Tìm trên Workshop hoặc dán link');
  const tools = `<div class="tools"><div class="find">${ic('search')}<input type="search" data-in="ws" data-id="q" data-k="ws:q" value="${esc(M.typed ?? w.q)}" placeholder="${label}" aria-label="${label}" spellcheck="false"></div>
    <select data-in="ws" data-id="tag" data-k="ws:tag" aria-label="${t('Loại addon')}">${option('', t('Mọi loại'), w.tag)}${TAGS.map(([g, l]) => `<optgroup label="${g}">${l.map(x => option(x, x, w.tag)).join('')}</optgroup>`).join('')}</select>
    <select data-in="ws" data-id="sort" data-k="ws:sort" aria-label="${t('Sắp xếp')}">${sorts.map(([v, l]) => option(v, l, w.sort)).join('')}</select></div>`;
  if (!d) return tools + wait(key, t('Đang mở Workshop…'));
  const items = d.items || [];
  const cards = items.map(i => {
    const info = [i.fileSize && size(+i.fileSize), i.subs && t('%s người dùng', i.subs.toLocaleString(LOCALE)), i.updated && stamp(i.updated)].filter(Boolean).join(', ');
    return `<article class="ws"><button type="button" class="pic" data-act="ws-page" data-id="${esc(i.id)}" data-k="ws-pic:${esc(i.id)}" aria-label="${esc(t('Mở %s trên Steam', i.title || i.id))}">${thumb(i.preview)}</button>
      <h3 title="${esc(i.title || i.id)}">${esc(i.title || i.id)}</h3><p class="muted">${esc(info)}</p><p class="about">${esc(i.about || '')}</p>
      ${mine.has(i.id) ? `<span class="got">${ic('check')}${t('Đã có')}</span>` : btn('ws-get', i.id, t('Cài vào server'), '', !!M.job, 'download')}</article>`;
  }).join('');
  const pager = d.page > 1 || d.more ? `<div class="pager">${btn('ws-turn', String(d.page - 1), t('Trang trước'), '', d.page < 2, '')}<span>${t('Trang %s', d.page)}</span>${btn('ws-turn', String(d.page + 1), t('Trang sau'), '', !d.more, '')}</div>` : '';
  return tools + `<p class="hint about">${t('Map và script chạy trên server. Skin, súng, âm thanh thì từng người chơi phải tự đăng ký trên Workshop mới thấy.')}</p>` +
    (items.length ? `<div class="wsgrid">${cards}</div>` : none(`<p class="muted">${t('Không có addon nào khớp.')}</p>`)) + pager;
}

let typing;
function shopSet(k, v) {
  const m = M;
  if (k !== 'q') { m.ws = {...m.ws, [k]: v, page: 1}; return render(); }
  m.typed = v;
  clearTimeout(typing);
  typing = setTimeout(() => {
    const q = v.trim(), w = m.ws;
    m.typed = null;
    if (q === w.q) return;
    m.ws = {...w, q, page: 1, sort: q && !w.q ? 'match' : !q && w.sort === 'match' ? 'trend' : w.sort};
    if (m === M) render();
  }, 600);
}

const fetchAddons = ids => withJob(t('Đang tải từ Workshop'), async (set, m) => {
  const x = await workshop(ids, set);
  toast(x.maps?.length ? t('Đã tải xong, có %s map mới.', x.maps.length) : t('Đã tải xong.'));
}).catch(e => toast(e.message)).finally(() => { forget('addons'); render(); });

Object.assign(acts, {
  'addon-tab'(k) { M.shop = k === 'shop'; render(); },
  'ws-turn'(p) { M.ws = {...M.ws, page: +p}; render(); scrollTo(0, 0); },
  'ws-page': id => api('POST', `/api/workshop/${id}/open`),
  'ws-get'(id) {
    const i = M.data[shopKey()]?.items.find(x => x.id === id);
    confirmBox({title: t('Cài %s?', i?.title || id), body: `<p>${t('Addon nặng %s. App tải thẳng về server, không qua máy bạn.', i?.fileSize ? size(+i.fileSize) : '?')}</p>`, go: t('Cài vào server'), run: async () => { fetchAddons([id]); }});
  },
  'addon-renew'(id) {
    const ids = id ? [id] : M.data.addons.addons.filter(a => a.outdated).map(a => a.workshopId);
    confirmBox({title: t('Cập nhật %s addon?', ids.length), body: `<p>${t('File cũ được thay bằng bản mới. Nếu đang chơi đúng map đó thì nên đợi chơi xong.')}</p>`, go: t('Cập nhật'), run: async () => { fetchAddons(ids); }});
  },
});

// ---- Lệnh ----
const QUICK = [['status', t('Ai đang chơi'), 'users'], ['sm plugins list', t('Danh sách plugin'), 'puzzle'], ['sm exts list', t('Danh sách extension'), 'package'], ['stats', t('Tải của server'), 'cpu'], ['sm_say ', t('Nhắn cả server'), 'bell'], ['sm_kick ', t('Đuổi người chơi'), 'log-out'], ['changelevel ', t('Đổi map'), 'map']];
views.console = () => frame(t('Lệnh'), () => `<section class="card"><p class="muted">${t('Gõ lệnh console của server game, như trong cửa sổ máy chủ. Đổi cvar ở đây chỉ giữ tới lần khởi động lại; muốn giữ lâu thì sửa ở tab Cấu hình.')}</p>
  <div class="chips">${QUICK.map(([c, l, icon]) => btn('quick', c, l, '', M.sending, icon)).join('')}</div>
  <div class="con-in"><input id="cmd" type="text" data-in="cmd" data-k="cmd" value="${esc(M.cmd)}" maxlength="500" placeholder="status" aria-label="${t('Lệnh')}" autocomplete="off" spellcheck="false">${btn('send', '', M.sending ? t('Đang chạy…') : t('Chạy'), 'primary', M.sending, 'play')}</div></section>` +
  (M.con.length ? `<pre class="con" tabindex="0" aria-label="${t('Kết quả')}">${M.con.map(c => `<b>&gt; ${esc(c.cmd)}</b>\n${c.bad ? `<span class="bad">${esc(c.text)}</span>` : esc(c.text.trim() || t('(không có gì trả về)'))}`).join('\n\n')}</pre>` : none(`<p class="muted" style="margin-top:14px">${t('Kết quả hiện ở đây, lệnh mới nhất nằm trên cùng.')}</p>`)));

async function runCmd(line) {
  const m = M, cmd = line.trim();
  if (!cmd || m.sending) return;
  m.sending = true; render();
  const out = {cmd, text: '', bad: false};
  try { out.text = (await srv('POST', 'console', {cmd})).text || ''; m.cmd = ''; } catch (e) { out.text = e.message; out.bad = true; }
  m.con = [out, ...m.con].slice(0, 30);
  m.sending = false; render();
  if (m === M) $('cmd')?.focus();
}
Object.assign(acts, {
  send: () => runCmd(M.cmd),
  quick(c) {
    if (!c.endsWith(' ')) return runCmd(c);
    M.cmd = c; render();
    const el = $('cmd'); el.focus(); el.setSelectionRange(c.length, c.length); // còn thiếu tham số, chờ người dùng gõ nốt
  },
});
document.addEventListener('keydown', e => { if (e.key === 'Enter' && !e.isComposing && e.target.id === 'cmd') { e.preventDefault(); runCmd(M.cmd); } });
