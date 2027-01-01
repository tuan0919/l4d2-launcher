'use strict';
const $ = id => document.getElementById(id);
const esc = v => String(v ?? '').replace(/[&<>"']/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
const etr = v => esc(tr(v));
const ic = name => `<svg class="i" aria-hidden="true"><use href="icons.svg#${name}"/></svg>`;
const vnd = n => Math.round(n).toLocaleString(LOCALE) + ' đ';
const when = d => new Date(d).toLocaleString(LOCALE, {day:'2-digit', month:'2-digit', year:'numeric', hour:'2-digit', minute:'2-digit'});
const span = ms => {
  const m = Math.max(0, Math.round(ms / 60000));
  if (m < 60) return t('%s phút', m);
  const h = Math.floor(m / 60);
  return h < 48 ? t('%s giờ %s phút', h, m % 60) : t('%s ngày %s giờ', Math.floor(h / 24), h % 24);
};
let S = null, timer = 0;

// body: đối tượng (gửi JSON) hoặc File (gửi nguyên nội dung).
const cap = s => s && s[0].toUpperCase() + s.slice(1);
async function api(method, path, body) {
  let r;
  try {
    r = await fetch(path, {method, body: body instanceof Blob ? body : body ? JSON.stringify(body) : undefined});
  } catch { throw new Error(t('Không liên lạc được với app. Hãy đóng cửa sổ này và mở lại app.')); }
  const j = await r.json().catch(() => ({error: t('App trả lời không hợp lệ.')}));
  if (!r.ok) throw Object.assign(new Error(cap(tr(j.error))), {totp: j.totp, status: r.status});
  return j;
}
function toast(msg) {
  const el = $('toast');
  if (el.matches(':popover-open')) el.hidePopover(); // mở lại để luôn nằm trên hộp thoại
  el.textContent = msg; el.showPopover();
  clearTimeout(toast.t);
  toast.t = setTimeout(() => el.hidePopover(), 5000);
}
async function copy(text) {
  try { await navigator.clipboard.writeText(text); toast(t('Đã chép.')); }
  catch { toast(t('Không chép được, hãy bôi đen rồi bấm Ctrl+C.')); }
}

// ---- Vẽ ----
// Chỉ thay HTML khi nội dung thật sự đổi, để không mất focus và vùng đang bôi đen.
function paint(el, html) {
  if (el._html === html) return;
  const a = el.contains(document.activeElement) && document.activeElement, keep = a && a.dataset.k;
  const open = new Set([...el.querySelectorAll('details[data-k]')].map(d => d.dataset.k + d.open));
  let sel = null; try { sel = keep && a.selectionStart; } catch {}
  el._html = html; el.innerHTML = html;
  for (const d of el.querySelectorAll('details[data-k]')) if (open.has(d.dataset.k + !d.open)) d.open = !d.open;
  const b = keep && el.querySelector(`[data-k="${CSS.escape(keep)}"]`);
  if (b) { b.focus({preventScroll: true}); if (sel != null) try { b.setSelectionRange(sel, sel); } catch {} }
}
const ICON = {new: 'plus', log: 'file-text', 'copy-ip': 'copy', portal: 'external-link', news: 'history', 'news-new': 'sparkles', 'update-open': 'download', 'update-check': 'refresh-cw', topup: 'wallet', 'topup-open': 'external-link', refresh: 'refresh-cw', play: 'play', admin: 'layout-dashboard', retry: 'rotate-cw',
  start: 'power', stop: 'power', restart: 'rotate-cw', update: 'download', content: 'puzzle', delete: 'trash-2', logout: 'log-out', save: 'save', adopt: 'link'};
const btn = (act, id, label, cls = '', off = false, icon = ICON[act]) =>
  `<button type="button" data-act="${act}" data-id="${esc(id)}" data-k="${act}:${esc(id)}" class="${cls}"${off ? ' disabled' : ''}>${icon && cls !== 'link' ? ic(icon) : ''}${label}</button>`;

function road(d) {
  const at = d.steps.findIndex(s => s.key === d.step);
  return `<div class="road" role="img" aria-label="${t('Bước %s trên %s', Math.max(at, 0) + 1, d.steps.length)}">` + d.steps.map((s, i) => {
    const c = d.status === 'success' || i < at ? 'done' : i === Math.max(at, 0) ? (d.status === 'running' ? 'now' : 'fail') : '';
    return `<i class="${c}${s.key === 'game' ? ' long' : ''}" title="${etr(s.title)}"></i>`;
  }).join('') + '</div>';
}
function progress(d) {
  const at = Math.max(0, d.steps.findIndex(s => s.key === d.step));
  return `${road(d)}<div class="now-line"><p><b>${etr(d.steps[at].title)}</b> <span class="muted">${t('bước %s/%s', at + 1, d.steps.length)}</span></p>
    <p class="muted nowrap">${t('đã chạy %s', span(Date.now() - new Date(d.started_at)))}</p></div>`;
}
const MACHINE = {ACTIVE: t('Đang chạy'), STOPPED: t('Đã tắt'), SUSPENDED: t('Bị tạm ngưng'), PAUSED: t('Tạm dừng'), ERROR: t('Máy lỗi'), GONE: t('Máy không còn trên CloudFly'), BUILDING: t('Đang tạo')};
function status(s) {
  if (s.status === 'GONE') return ['bad', MACHINE.GONE];
  if (s.deploy_status === 'running') return ['warn', s.ready ? t('Đang cập nhật') : t('Đang cài')];
  if (!s.ready) return ['bad', t('Cài chưa xong')];
  if (s.status !== 'ACTIVE') return [s.status === 'ERROR' || s.status === 'SUSPENDED' ? 'bad' : 'off', MACHINE[s.status] || t('Đang chuyển trạng thái')];
  return s.info ? ['ok', t('Đang chạy')] : ['warn', t('Máy bật, game chưa trả lời')];
}

// ---- Ngôn ngữ, sáng/tối ----
const seg = (kind, now, list) => `<div class="seg" role="group" aria-label="${kind === 'lang' ? t('Ngôn ngữ') : kind === 'auto' ? t('Khi có plugin, FastDL mới') : t('Giao diện')}">` + list.map(([v, html, title]) =>
  `<button type="button" data-act="${kind}" data-id="${v}" data-k="${kind}:${v}" title="${title}" aria-label="${title}" aria-pressed="${v === now}">${html}</button>`).join('') + '</div>';
const langSeg = full => seg('lang', LANG, [['vi', full ? 'Tiếng Việt' : 'VI', 'Tiếng Việt'], ['en', full ? 'English' : 'EN', 'English']]);
const themeSeg = full => seg('theme', PREFS.theme, [['light', 'sun', t('Sáng')], ['dark', 'moon', t('Tối')], ['system', 'monitor', t('Theo Windows')]].map(([v, i, n]) => [v, ic(i) + (full ? n : ''), n]));
const drawPrefs = () => document.querySelectorAll('[data-prefs]').forEach(el => paint(el, langSeg() + themeSeg()));

// Plugin và FastDL lấy từ GitHub: server đang chậm hơn bao nhiêu thay đổi.
const CONTENT = {plugins: 'plugin', fastdl: 'FastDL', content: 'plugin, FastDL'};
const behind = id => Object.entries(S.content.servers[id] || {}).filter(([, v]) => v.count);
const changes = n => t('%s thay đổi', n < 0 ? t('hơn 30') : n);
function contentLine(s) {
  const c = S.content, now = c.servers[s.id], list = behind(s.id);
  if (!now || Object.entries(now).some(([k, v]) => !v.rev || !c.repos[k].head)) return '';
  if (!list.length) return `<p class="hint">${t('Plugin và FastDL đang là bản mới nhất.')}</p>`;
  const why = PREFS.manual_content ? t('Bấm Cập nhật plugin để lấy về.') : {players: t('Sẽ tự cập nhật khi không còn ai chơi.'), silent: t('Game chưa trả lời nên chưa tự cập nhật.'),
    tried: t('Lần tự cập nhật trước chưa xong. Bấm Cập nhật plugin để thử lại.')}[c.wait[s.id]] || t('Sẽ tự cập nhật trong ít phút.');
  return `<p class="hint">${t('Có bản mới trên GitHub: %s.', list.map(([k, v]) => `${CONTENT[k]} (${changes(v.count)})`).join(', '))} ${why}</p>`;
}
const headRow = k => {
  const r = S.content.repos[k], h = r.head;
  return `<dt>${k === 'plugins' ? t('Plugin trên GitHub') : t('FastDL trên GitHub')}</dt><dd>${h ? `${esc(h.title)}<br><small class="muted">${when(h.date)}</small>` : t('Chưa kiểm tra được')}${r.error ? `<br><small class="muted">${etr(r.error)}</small>` : ''}</dd>`;
};

// Mỗi tài khoản CloudFly chỉ có một server, kể cả khi mở app trên nhiều máy tính.
const full = () => S.foreign.length > 0 || S.servers.some(s => s.status !== 'GONE');
const foreignCard = x => `<article class="card"><div class="srv-top"><h2>${t('Server có sẵn trong tài khoản')}</h2><span class="state ${x.status === 'ACTIVE' ? 'ok' : 'off'}">${MACHINE[x.status] || t('Đang chuyển trạng thái')}</span></div>
  ${x.ip ? `<div class="addr"><span>${esc(x.ip)}</span></div>` : ''}
  <p class="muted" style="margin-top:10px">${t('Server này được tạo từ máy tính khác hoặc từ lần cài app trước. Mỗi tài khoản chỉ có một server, nên bạn không cần tạo thêm: bấm nút dưới để quản lý nó từ đây.')}</p>
  <p class="hint">${esc(x.name)}${x.created_at ? ', ' + t('tạo lúc %s', esc(x.created_at)) : ''}</p>
  <div class="acts">${btn('adopt', x.id, t('Quản lý server này'), 'primary', x.status !== 'ACTIVE')}${x.status === 'ACTIVE' ? '' : btn('portal', '', t('Mở trang CloudFly'))}</div></article>`;

// ---- Ổ lưu trữ ----
const gb = n => t('%s GB', (+n).toLocaleString(LOCALE, {maximumFractionDigits: 1}));
const day = s => { const d = new Date(String(s).replace(' ', 'T')); return isNaN(d) ? esc(s) : d.toLocaleDateString(LOCALE, {day: '2-digit', month: '2-digit', year: 'numeric'}); };
function diskState(x) {
  if (!x.alive) return ['bad', t('Không dùng được')];
  if (x.attached_to) return ['warn', t('Đang gắn vào máy')];
  return x.status === 'available' ? ['ok', t('Đang rảnh')] : ['warn', t('Đang chuyển trạng thái')];
}
function diskCard(x) {
  const [c, label] = diskState(x), g = x.game, saved = g && g.build && !g.foreign, run = x.mine && S.deploys.some(d => d.status === 'running');
  const say = !x.alive ? ['bad', t('CloudFly báo ổ này đã hết hạn hoặc bị khoá. App sẽ tải game từ Steam cho tới khi ổ dùng lại được.')]
    : g && g.foreign ? ['warn', t('Ổ đang có dữ liệu khác nên app không đụng tới. Muốn app dùng ổ này thì cần một ổ trống.')]
    : g && g.error ? ['warn', t('Lần dùng gần nhất bị lỗi: %s', etr(g.error))]
    : run ? ['', t('App đang dùng ổ này để cài server, xong sẽ tự tháo ra.')]
    : x.mine ? ['warn', t('App chưa tháo được ổ khỏi server và sẽ tự thử lại. Server vẫn chạy bình thường.')]
    : x.attached_to ? ['warn', t('Ổ đang gắn vào máy khác nên app chưa dùng được. Tháo ổ ở trang CloudFly nếu bạn muốn app dùng.')]
    : saved ? ['ok', t('Sẵn sàng. Server tạo ở %s sẽ lấy game từ ổ này, không phải tải lại từ đầu.', esc(x.region_name))]
    : !g ? ['', t('Lần tạo server tới ở %s, app sẽ mở ổ này: có sẵn bản game thì lấy ra dùng, chưa có thì tải từ Steam rồi cất vào.', esc(x.region_name))]
    : ['', t('Ổ trống. Lần tạo server tới ở %s, app tải game từ Steam rồi cất một bản vào đây.', esc(x.region_name))];
  const used = g && g.total_gb ? g.used_gb / g.total_gb * 100 : null, tone = used > 92 ? 'bad' : used > 80 ? 'warn' : 'ok';
  return `<article class="card"><div class="srv-top"><h2>${esc(x.name)}</h2><span class="state ${c}">${label}</span></div>
    <p class="facts"><span>${ic('hard-drive')}${etr(x.kind)}, ${gb(x.size)}</span><span>${ic('map-pin')}${esc(x.region_name)}</span>${x.price ? `<span>${ic('wallet')}${t('%s mỗi %s', vnd(x.price), etr(x.cycle || '1 tháng'))}</span>` : ''}</p>
    ${used != null ? `<div class="hp ${tone}" style="margin-top:16px" role="img" aria-label="${t('Dung lượng đã dùng')}"><i style="width:${Math.max(1, Math.min(100, used)).toFixed(1)}%"></i></div>
      <p class="hint">${t('Đã dùng %s trên %s', gb(g.used_gb), gb(g.total_gb))}</p>` : ''}
    <p class="${say[0]}" style="margin:14px 0">${say[1]}</p>
    <dl class="rows"><dt>${t('Bản game trong ổ')}</dt><dd>${saved ? t('Bản %s, %s', esc(g.build), gb(g.game_gb)) : g ? t('Chưa có') : t('Chưa rõ, app chưa mở ổ này lần nào')}</dd>
      ${saved ? `<dt>${t('Cất lúc')}</dt><dd>${when(g.saved_at)}</dd>` : ''}
      <dt>${t('Đang gắn vào')}</dt><dd>${x.attached_to ? esc(x.attached_to) : t('Không máy nào')}</dd>
      ${x.paid_until ? `<dt>${t('Đã trả tiền tới')}</dt><dd>${day(x.paid_until)}, ${x.auto_renew ? t('tự gia hạn') : t('không tự gia hạn')}</dd>` : ''}
      ${g && new Date(g.seen_at).getFullYear() > 2000 ? `<dt>${t('App mở ổ lần cuối')}</dt><dd>${when(g.seen_at)}</dd>` : ''}</dl></article>`;
}

const views = {
  storage() {
    const wait = new Date(S.refreshed_at).getFullYear() <= 2000;
    return `<div class="head"><h1>${t('Ổ lưu trữ')}</h1>${btn('refresh', '', t('Kiểm tra lại'))}</div>
      <p class="muted" style="margin-bottom:18px">${t('Ổ riêng trong tài khoản CloudFly của bạn, giữ sẵn một bản game gốc. Mỗi lần tạo server, app gắn ổ vào máy mới, chép game ra rồi tháo ổ. Xoá server không làm mất ổ này.')}</p>` +
      (S.disk_error ? `<p class="error">${t('Không đọc được ổ lưu trữ:')} ${etr(S.disk_error)}</p>` : '') +
      S.disks.map(diskCard).join('') +
      (S.disks.length ? `<p class="hint">${t('Trong ổ chỉ có game gốc: không có plugin, cấu hình, mật khẩu hay addon của server nào. Thuê, gia hạn hay trả ổ đều làm ở trang CloudFly.')} ${btn('portal', '', t('Mở trang CloudFly'), 'link')}</p>`
        : S.disk_error ? '' : wait ? `<p class="muted">${t('Đang đọc…')}</p>`
        : `<section class="card"><h2>${t('Bạn chưa có ổ lưu trữ')}</h2><p class="muted">${t('Không có ổ vẫn tạo server bình thường, chỉ là lần nào cũng tải lại khoảng 5 GB game từ Steam.')}</p>
          <ol><li>${t('Mở trang CloudFly, vào mục <b>Block Storage</b> và thuê một ổ HDD 40 GB, khoảng 40.000 đ mỗi tháng.')}</li>
          <li>${t('Chọn cùng khu vực với nơi bạn định đặt server.')}</li><li>${t('Để ổ trống, không gắn vào máy nào. App tự nhận ra nó.')}</li></ol>
          <div class="acts">${btn('portal', '', t('Mở trang CloudFly'), 'primary')}</div></section>`);
  },


  servers() {
    const other = S.foreign.map(foreignCard).join('');
    if (!S.servers.length && other) return `<div class="head"><h1>${t('Máy chủ')}</h1></div>` + other;
    if (!S.servers.length) return `<div class="empty"><img src="logo.png" alt="" width="72" height="72"><h1>${t('Chưa có server nào')}</h1>
      <p class="muted">${t('App sẽ thuê một máy trên CloudFly bằng tài khoản của bạn, tự cài Left 4 Dead 2 và plugin, rồi đưa bạn địa chỉ để vào chơi. Lâu nhất là đoạn tải khoảng 5 GB game. Bạn không cần làm gì thêm trong lúc đó.')}</p>
      ${btn('new', '', t('Tạo server đầu tiên'), 'primary')}</div>`;
    return `<div class="head"><h1>${t('Máy chủ')}</h1>${full() ? '' : btn('new', '', t('Tạo server mới'), 'primary')}</div>` + other + S.servers.map(s => {
      const [c, label] = status(s), d = S.deploys.find(x => x.id === s.deploy_id), busy = s.deploy_status === 'running';
      const on = s.ready && s.status === 'ACTIVE' && !busy, gone = s.status === 'GONE';
      const fact = (icon, text) => `<span>${ic(icon)}${text}</span>`;
      return `<article class="card"><div class="srv-top"><h2>${esc(s.name)}</h2><span class="state ${c}">${label}</span></div>` +
        (s.ip && !gone ? `<div class="addr"><span>${esc(s.ip)}:${esc(s.port)}</span>${btn('copy-ip', s.id, t('Chép'))}</div>` : '') +
        `<p class="facts">${s.info ? fact('users', t('%s/%s người chơi', esc(s.info.players), esc(s.info.max_players))) + fact('map', esc(s.info.map)) : ''}${fact('cpu', etr(s.spec))}${fact('map-pin', esc(s.region_name))}${fact('wallet', t('%s/giờ', vnd(s.price_per_hour)))}${s.game_pass ? fact('lock', esc(s.game_pass)) : ''}</p>` +
        (busy ? progress(d) : '') +
        (d && d.status === 'failed' && !gone ? `<p class="error">${s.ready ? t('Lần cập nhật gần nhất bị lỗi:') + ' ' : ''}${etr(d.message)}</p>` : '') +
        (d && d.status === 'success' && d.warning && !s.info ? `<p class="error warn">${etr(d.warning)}</p>` : '') +
        (on ? contentLine(s) : '') +
        `<div class="acts">` + (
          busy ? btn('log', d.id, t('Xem nhật ký')) :
          gone ? '' :
          !s.ready ? btn('retry', d.id, t('Thử lại'), 'primary') + btn('log', d.id, t('Xem nhật ký')) :
          s.status === 'STOPPED' ? btn('start', s.id, t('Bật máy'), 'primary') :
          btn('play', s.id, t('Vào chơi'), 'primary', !on) + btn('restart', s.id, t('Khởi động lại game'), '', !on) + btn('update', s.id, t('Cập nhật'), '', !on) + (on && behind(s.id).length ? btn('content', s.id, t('Cập nhật plugin')) : '') +
          btn('stop', s.id, t('Tắt máy'), '', !on)) +
        `<span class="push"></span>${btn('delete', s.id, gone ? t('Bỏ khỏi danh sách') : t('Xoá server'), 'ghost del')}</div></article>`;
    }).join('');
  },

  deploys() {
    const w = S.wallet, h = w?.hours_left, run = S.deploys.filter(d => d.status === 'running');
    const tone = h == null ? 'ok' : h < 24 ? 'bad' : h < 72 ? 'warn' : 'ok';
    const foot = [S.wallet_error && t('Chưa đọc được số dư:') + ' ' + etr(S.wallet_error) + '.', S.others > 0 && t('Tài khoản còn %s máy khác không do app tạo, chưa tính vào đây.', S.others),
      h != null && t('Thanh đầy là đủ 7 ngày.'), t('Máy đã tắt vẫn bị tính tiền tới khi xoá.')].filter(Boolean).join(' ');
    const purse = `<section class="card purse"><div><p class="muted">${t('Tiền còn lại')}</p><p class="big">${w ? vnd(w.main) : '…'}</p>
        ${w && w.bonus > 0 ? `<p class="muted">${t('và %s khuyến mãi', vnd(w.bonus))}</p>` : ''}</div>
      <div><p class="muted">${t('Đang tiêu')}</p><p class="mid">${t('%s/giờ', vnd(S.burn_per_hour))}</p></div>
      <div><p class="muted">${t('Đủ chạy thêm khoảng')}</p><p class="mid ${tone}">${!w ? '…' : h == null ? t('Chưa có máy nào') : span(h * 3600e3)}</p></div>
      ${h != null ? `<div class="hp ${tone}" role="img" aria-label="${t('Mức số dư so với 7 ngày')}"><i style="width:${Math.max(1, Math.min(100, h / 168 * 100)).toFixed(1)}%"></i></div>` : ''}
      <footer><span>${foot}</span>
      <span class="nowrap">${btn('refresh', '', t('Đọc lại số dư'), 'link')} &nbsp; ${btn('topup', '', t('Nạp tiền'), 'primary')}</span></footer></section>`;
    const now = `<section><h2>${t('Đang deploy')}</h2>` + (run.length ? run.map(d => `<article class="card">
      <div class="srv-top"><h3>${esc(d.server_name)}</h3><span class="muted">${d.ip ? esc(d.ip) : t('Chưa có địa chỉ')}, ${etr(d.spec)}</span></div>
      ${progress(d)}<div class="acts">${btn('log', d.id, t('Xem nhật ký'))}</div></article>`).join('')
      : `<p class="muted">${t('Không có máy nào đang deploy.')}</p>`) + `</section>`;
    const RES = {success: ['ok', t('Thành công')], failed: ['bad', t('Lỗi')], cancelled: ['off', t('Đã huỷ')], running: ['warn', t('Đang chạy')]};
    const rows = S.deploys.map(d => {
      const [c, label] = RES[d.status], end = d.ended_at ? new Date(d.ended_at) : new Date();
      return `<tr><td class="nowrap">${when(d.started_at)}<small>${d.kind === 'update' ? t('Cập nhật') : CONTENT[d.kind] ? t('Cập nhật %s', CONTENT[d.kind]) : d.kind === 'adopt' ? t('Nhận quản lý') : t('Tạo mới')}, ${span(end - new Date(d.started_at))}</small></td>
        <td>${esc(d.server_name)}<small>${esc(d.ip) || t('Chưa có địa chỉ')}, ${etr(d.spec)}</small></td>
        <td><span class="state ${c}">${label}</span>${d.status === 'failed' || d.warning ? `<small>${etr(d.status === 'failed' ? d.message : d.warning)}</small>` : ''}</td>
        <td class="r nowrap">${d.billed_from ? `<span class="num">≈ ${vnd(d.cost)}</span><small>${d.machine_gone_at ? t('Máy đã xoá') : t('Vẫn đang tính')}</small>` : '<span class="muted">–</span>'}</td>
        <td class="r">${btn('log', d.id, t('Nhật ký'), 'link')}</td></tr>`;
    }).join('');
    const hist = `<section><h2>${t('Lịch sử deploy')}</h2>` + (rows ? `<div class="scroll"><table><thead><tr><th>${t('Lúc')}</th><th>${t('Server')}</th><th>${t('Kết quả')}</th><th class="r">${t('Tiền máy (ước tính)')}</th><th></th></tr></thead><tbody>${rows}</tbody></table></div>`
      : `<p class="muted">${t('Chưa có lần deploy nào.')}</p>`) + `</section>`;
    return `<div class="head"><h1>${t('Deploy và chi phí')}</h1></div>` + purse + now + hist;
  },

  account() {
    return `<div class="head"><h1>${t('Tài khoản')}</h1></div><section class="card"><h2>CloudFly</h2><dl class="rows">
      <dt>API key</dt><dd>${t('Đã lưu, mã hoá bằng tài khoản Windows của bạn')}</dd>
      <dt>${t('Số dư')}</dt><dd>${S.wallet ? vnd(S.wallet.main) : t('Chưa đọc được')}</dd>
      <dt>${t('Đọc lần cuối')}</dt><dd>${new Date(S.refreshed_at).getFullYear() > 2000 ? when(S.refreshed_at) : t('Đang đọc…')}</dd></dl>
      <div class="acts">${btn('topup', '', t('Nạp tiền'), 'primary')}${btn('portal', '', t('Mở trang CloudFly'))}${btn('logout', '', t('Gỡ API key'), 'ghost del')}</div>
      <p class="hint" style="margin-top:14px">${t('Gỡ key không xoá máy nào. Các máy vẫn chạy và vẫn bị tính tiền trên CloudFly.')}</p></section>
      <section class="card"><h2>${t('Hiển thị')}</h2><dl class="rows mid-rows"><dt>${t('Ngôn ngữ')}</dt><dd>${langSeg(true)}</dd><dt>${t('Giao diện')}</dt><dd>${themeSeg(true)}</dd></dl></section>
      <section class="card"><h2>${t('Phiên bản')}</h2><dl class="rows"><dt>${t('Đang dùng')}</dt><dd>v${esc(S.update.version)}</dd>
      <dt>${t('Bản mới nhất')}</dt><dd>${S.update.news.length ? 'v' + esc(S.update.news[0].version) : new Date(S.update.checked_at).getFullYear() > 2000 ? t('Bạn đang dùng bản mới nhất.') : t('Chưa kiểm tra được')}</dd>
      ${new Date(S.update.checked_at).getFullYear() > 2000 ? `<dt>${t('Lần kiểm tra gần nhất')}</dt><dd>${when(S.update.checked_at)}</dd>` : ''}
      ${headRow('plugins')}${headRow('fastdl')}
      <dt>${t('Khi có plugin, FastDL mới')}</dt><dd>${seg('auto', PREFS.manual_content ? 'off' : 'on', [['on', t('Tự cập nhật'), t('Tự cập nhật')], ['off', t('Để tôi tự bấm'), t('Để tôi tự bấm')]])}</dd></dl>
      <p class="hint">${t('App kiểm tra cả ba mỗi lần mở và 6 giờ một lần. FastDL được cập nhật ngay, plugin thì chờ lúc không có ai chơi vì phải khởi động lại game.')}</p>
      ${S.update.error ? `<p class="hint">${etr(S.update.error)}</p>` : ''}
      <div class="acts">${S.update.news.length ? btn('update-open', '', t('Tải bản mới'), 'primary') : ''}${btn('update-check', '', t('Kiểm tra bản mới'), '', !S.update.enabled && !S.content.enabled)}${btn('news', '', t('Nhật ký cập nhật'))}</div></section>`;
  },

  hello() {
    return `<div class="hello"><div><img src="logo.png" alt="" width="64" height="64"><h1>${t('Tự dựng server Left 4 Dead 2')}</h1>
      <p class="muted">${t('App thuê máy trên CloudFly bằng tài khoản của bạn, cài game và plugin, rồi giúp bạn bật, tắt, cập nhật và theo dõi tiền.')}</p>
      <p class="muted" style="margin-top:12px">${t('CloudFly tính tiền theo giờ, trừ thẳng vào số dư của bạn. App không thu gì thêm.')}</p>
      <div class="prefs" style="margin-top:22px">${langSeg(true)}${themeSeg()}</div></div>
      <form id="form-token" class="card" autocomplete="off"><h2>${t('Kết nối CloudFly')}</h2>
      <ol><li>${t('%s và đăng nhập. Nạp sẵn tiền nếu số dư đang là 0.', btn('portal', '', t('Mở my.cloudfly.vn'), 'link'))}</li>
      <li>${t('Vào <b>Tài khoản</b>, mở tab <b>Truy cập API</b>.')}</li><li>${t('Bấm <b>Kích hoạt API</b> và chép khoá hiện ra.')}</li></ol>
      <label for="token">API key</label><input id="token" type="password" required spellcheck="false">
      <p class="hint">${t('Ai có key này đều tiêu được tiền trong tài khoản, đừng gửi cho người khác. App chỉ lưu trên máy này, có mã hoá.')}</p>
      <p class="error" role="alert"></p><div class="acts"><button class="primary">${ic('key-round')}<span>${t('Kết nối')}</span></button></div></form></div>`;
  },
};

function render() {
  if (!S) return;
  $('side').hidden = !S.has_token;
  const at = location.hash.slice(1), tab = !S.has_token ? 'hello' : at !== 'hello' && Object.hasOwn(views, at) ? at : 'servers';
  document.querySelectorAll('nav a').forEach(a => a.hash === '#' + tab ? a.setAttribute('aria-current', 'page') : a.removeAttribute('aria-current'));
  const n = S.deploys.filter(d => d.status === 'running').length;
  $('badge').hidden = !n; $('badge').textContent = n; $('badge').title = t('%s máy đang deploy', n);
  const w = S.wallet;
  paint($('purse'), w ? `<small>${t('Tiền còn lại')}</small>${vnd(w.main)}${w.hours_left != null ? `<small>${t('đủ khoảng %s', span(w.hours_left * 3600e3))}</small>` : ''}` : `<small>${S.wallet_error ? t('Chưa đọc được số dư') : t('Đang đọc số dư…')}</small>`);
  const low = w && w.hours_left != null && w.hours_left < 24;
  $('alert').hidden = !(S.has_token && (S.api_error || low));
  $('alert').textContent = S.api_error ? t('Không đọc được dữ liệu từ CloudFly:') + ' ' + tr(S.api_error)
    : low ? t('Số dư chỉ đủ khoảng %s. Hết tiền, CloudFly có thể ngưng hoặc xoá máy.', span(w.hours_left * 3600e3)) : '';
  drawUpdate();
  paint($('view'), views[tab]());
  if (tab === 'monitor') drawMonitor();
}

// ---- Phiên bản và nhật ký cập nhật ----
let later = ''; // bản đã bấm Để sau, mở lại app thì nhắc lại
function drawUpdate() {
  const u = S.update, n = u.news[0], big = u.news.some(r => r.important);
  $('version').textContent = 'v' + u.version;
  $('update').hidden = !n || !big && later === n.version;
  paint($('update'), n ? `<span>${big ? t('<b>Có bản cập nhật quan trọng: v%s.</b> Bạn đang dùng v%s.', esc(n.version), esc(u.version)) : t('Đã có bản v%s. Bạn đang dùng v%s.', esc(n.version), esc(u.version))}</span>
    <span class="nowrap">${btn('news-new', '', t('Xem có gì mới'), 'small')}${btn('update-open', '', t('Tải bản mới'), 'small primary')}${big ? '' : btn('update-later', '', t('Để sau'), 'small ghost')}</span>` : '');
  if (S.has_token && u.unseen.length && !document.querySelector('dialog[open]')) {
    showNews(t('Có gì mới trong v%s', u.version), u.unseen);
    PREFS.seen = u.version; u.unseen = [];
    savePrefs({seen: u.version}).catch(() => {});
  }
}
function showNews(title, list, get) {
  $('news-title').textContent = title;
  $('news-list').innerHTML = list.map(r => `<section class="release"><h3>v${esc(r.version)} <small>${esc(new Date(r.date).toLocaleDateString(LOCALE))}</small>${r.important ? `<span class="tag">${t('Quan trọng')}</span>` : ''}</h3>
    <ul>${(r[LANG] || r.vi || []).map(x => `<li>${esc(x)}</li>`).join('')}</ul></section>`).join('');
  $('news-foot').innerHTML = `<button type="button" class="${get ? 'ghost' : 'primary'}" data-close>${t('Đóng')}</button>${get ? btn('update-open', '', t('Tải bản mới'), 'primary') : ''}`;
  $('dlg-news').showModal();
}
async function load() {
  clearTimeout(timer);
  try { S = await api('GET', '/api/state'); render(); }
  catch (e) { $('alert').hidden = false; $('alert').textContent = e.message; }
  timer = setTimeout(load, S && (S.refreshing || S.deploys.some(d => d.status === 'running')) ? 2000 : 10000);
}

// ---- Tạo server ----
let plans = null, hw = null, hwTimer; // hw: cấu hình tự chọn, giữ lại giữa các lần mở
const line = () => plans.hardware.find(h => h.group === hw.group);
// Dựng các thanh kéo. Lúc kéo chỉ đổi giá trị chứ không dựng lại, để không mất tay kéo.
function drawHW() {
  const on = plans && $('form-new').elements.plan?.value === 'custom';
  $('hw').hidden = !on;
  if (!on) return;
  const h = line(), row = (k, label, unit, [min, max], step) => `<label for="hw-${k}">${label}</label>
    <input type="range" data-hw="${k}" min="${min}" max="${max}" step="${step}" value="${hw[k]}" aria-label="${label}">
    <input type="number" id="hw-${k}" data-hw="${k}" min="${min}" max="${max}" step="${step}" value="${hw[k]}"><span>${unit}</span>`;
  $('hw').innerHTML = `<div class="seg" role="group" aria-label="${t('Dòng máy')}">${plans.hardware.map(x => `<button type="button" data-act="hw-line" data-id="${x.group}" aria-pressed="${x.group === hw.group}">${etr(x.title)}</button>`).join('')}</div>
    <div class="sliders">${row('vcpus', t('CPU'), 'vCPU', h.vcpus, 1)}${row('ram', t('RAM'), 'GB', h.ram, 1)}${row('disk', t('Ổ đĩa'), 'GB', h.disk, plans.disk_step)}</div>
    <p class="hint" id="hw-note"></p>`;
  hwNote();
}
function hwNote() {
  if (!$('hw-note')) return; // chưa mở phần Tự chọn lần nào
  const low = hw.vcpus < 2 || hw.ram < 4;
  $('hw-note').className = 'hint' + (low ? ' warn' : '');
  $('hw-note').textContent = low ? t('Dưới 2 vCPU hoặc 4 GB RAM, game dễ giật khi đông zombie.')
    : hw.vcpus > 4 ? t('Game chủ yếu chạy trên một nhân, nhiều hơn 4 vCPU thường không mượt hơn.')
    : t('Game và plugin chiếm khoảng 20 GB ổ đĩa, phần còn lại dành cho map tải thêm.');
}
// Hỏi giá sau khi ngừng kéo một chút.
function priceHW() {
  const p = plans.plans.find(x => x.id === 'custom');
  Object.assign(p, hw, {price: null, error: ''});
  hwNote(); drawCustom(p); drawBill();
  clearTimeout(hwTimer);
  hwTimer = setTimeout(async () => {
    const key = JSON.stringify(hw), from = plans, stale = () => plans !== from || key !== JSON.stringify(hw);
    try { const r = await api('GET', '/api/price?' + new URLSearchParams({...hw, region: from.region, image: from.plans[0].image})); if (stale()) return; p.price = r.price; }
    catch (e) { if (stale()) return; p.error = e.message; }
    drawCustom(p); drawBill();
  }, 350);
}
function drawCustom(p) {
  const el = $('plans').querySelector('[value=custom]').closest('.plan');
  el.querySelector('span').textContent = t('%s vCPU, %s GB RAM, ổ %s GB', p.vcpus, p.ram, p.disk);
  el.querySelector('.num').textContent = p.price != null ? t('%s/giờ', vnd(p.price)) : p.error ? '' : '…';
  el.querySelectorAll('span')[1].textContent = p.error ? tr(p.error) : t('Tự kéo CPU, RAM, ổ đĩa theo ý bạn.');
}
function setHW(k, v) {
  const h = line(), [min, max] = h[k], step = k === 'disk' ? plans.disk_step : 1;
  hw[k] = Math.max(min, Math.min(max, Math.round((v || min) / step) * step));
}
$('hw').addEventListener('input', e => { // kéo thanh thì đổi ngay, gõ số thì đợi gõ xong
  const k = e.target.dataset.hw;
  if (!k || e.target.type !== 'range') return;
  setHW(k, +e.target.value); $('hw-' + k).value = hw[k]; priceHW();
});
$('hw').addEventListener('change', e => {
  const k = e.target.dataset.hw;
  e.stopPropagation();
  if (!k || e.target.type !== 'number') return;
  setHW(k, +e.target.value); e.target.value = hw[k]; $('hw').querySelector(`[type=range][data-hw=${k}]`).value = hw[k]; priceHW();
});
function drawBill() {
  const p = plans?.plans.find(x => x.id === $('form-new').elements.plan?.value);
  const enough = plans?.can_create;
  $('n-go').disabled = !p || p.price == null || !enough;
  $('n-go').textContent = p?.price != null ? t('Tạo server, %s/giờ', vnd(p.price)) : t('Tạo server');
  const left = p?.price != null && S.wallet ? S.wallet.main / (S.burn_per_hour + p.price) : null;
  $('bill').innerHTML = !p || p.price == null ? '' : !enough ? `<p class="bad"><b>${t('Số dư CloudFly không đủ để tạo máy.')}</b> ${btn('topup', 'new', t('Nạp tiền'), 'link')}</p>`
    : `<p>${t('<b>%s/giờ</b>, khoảng %s/ngày, %s/tháng nếu để liên tục.', vnd(p.price), vnd(p.price * 24), vnd(p.price * 720))}</p>
       <p>${t('Tính tiền từ lúc tạo máy tới lúc bạn bấm <b>Xoá server</b>. Tắt máy vẫn bị tính.')}</p>
       ${left != null ? `<p class="${left < 24 ? 'bad' : left < 72 ? 'warn' : ''}">${t('Số dư %s đủ chạy khoảng %s.', vnd(S.wallet.main), span(left * 3600e3))}</p>` : ''}`;
}
async function openNew() {
  const f = $('form-new');
  f.querySelector('.error').textContent = '';
  $('dlg-new').showModal();
  await loadPlans();
}
async function loadPlans() {
  const f = $('form-new'), chosen = f.elements.plan?.value, sel = $('n-region'), region = sel.value;
  clearTimeout(hwTimer); plans = null; sel.disabled = true; drawHW(); drawBill();
  $('plans').innerHTML = `<p class="muted">${t('Đang hỏi giá CloudFly…')}</p>`;
  try { plans = await api('GET', '/api/plans?region=' + encodeURIComponent(region)); }
  catch (e) { $('plans').innerHTML = ''; sel.innerHTML = ''; f.querySelector('.error').textContent = e.message; return; }
  sel.innerHTML = plans.regions.map(r => `<option value="${esc(r.id)}"${r.id === plans.region ? ' selected' : ''}>${esc(r.game ? t('%s (ổ lưu trữ có sẵn game)', r.name) : r.disk ? t('%s (có ổ lưu trữ)', r.name) : r.name)}</option>`).join('');
  sel.disabled = false;
  hw ??= {group: 1, vcpus: 2, ram: 4, disk: 40};
  plans.plans.push({id: 'custom', title: t('Tự chọn'), note: '', price: null, ...hw});
  const pick = plans.plans.find(p => p.id === chosen && !p.error) || plans.plans.find(p => !p.error);
  $('plans').innerHTML = plans.plans.map(p => `<label class="plan"><input type="radio" name="plan" value="${esc(p.id)}"${p === pick ? ' checked' : ''}${p.error ? ' disabled' : ''}>
    <div><b>${etr(p.title)}</b><span>${t('%s vCPU, %s GB RAM, ổ %s GB', esc(p.vcpus), esc(p.ram), esc(p.disk))}</span><span>${etr(p.error || p.note)}</span></div>
    <div class="num">${p.error || p.price == null ? '' : t('%s/giờ', vnd(p.price))}</div></label>`).join('');
  drawHW(); drawBill(); priceHW();
}
$('form-new').addEventListener('change', e => {
  if (e.target.name === 'plan' && e.target.value !== 'custom') { // đổi sang Tự chọn thì bắt đầu từ gói vừa xem
    const {group, vcpus, ram, disk} = plans.plans.find(x => x.id === e.target.value);
    hw = {group, vcpus, ram, disk}; priceHW();
  }
  if (e.target.id !== 'n-region') {
    drawHW(); drawBill();
    if (e.target.value === 'custom') $('hw').scrollIntoView({block: 'nearest', behavior: 'smooth'});
    return;
  }
  e.currentTarget.querySelector('.error').textContent = '';
  loadPlans();
});
$('form-new').addEventListener('submit', async e => {
  e.preventDefault();
  const f = e.target, v = f.elements, p = plans?.plans.find(x => x.id === v.plan.value);
  if (!p || $('n-go').disabled) return;
  $('n-go').disabled = true; f.querySelector('.error').textContent = '';
  try {
    await api('POST', '/api/deploys', {name: v.name.value, plan: p.id, group: p.group, vcpus: p.vcpus, ram: p.ram, disk: p.disk, region: plans.region, password: v.password.value, admins: v.admins.value, price: p.price});
    $('dlg-new').close(); f.reset(); location.hash = '#deploys'; await load();
    toast(t('Đã bắt đầu. Bạn có thể đóng app, lần mở sau sẽ theo dõi tiếp.'));
  } catch (err) {
    if (err.status === 409) await loadPlans();
    f.querySelector('.error').textContent = err.message;
  }
  drawBill();
});

// ---- Nạp tiền ----
const digits = s => +s.replace(/\D/g, '');
// Đọc cả cách gõ tắt: 150k, 1,5tr, 1tr5, 2 triệu. Chưa hiểu được thì trả 0.
function money(s) {
  s = s.trim().toLowerCase();
  const m = s.match(/^([\d.,]+)\s*(k|ng?|nghìn|ngàn|tr|triệu|m)$/), half = s.match(/^(\d+)\s*(?:tr|m)\s*(\d{1,3})$/);
  if (half) return Math.round(+`${half[1]}.${half[2]}` * 1e6);
  if (m) return Math.round((/^\d{1,3}([.,]\d{3})+$/.test(m[1]) ? digits(m[1]) : parseFloat(m[1].replace(',', '.'))) * (/^(tr|m)/.test(m[2]) ? 1e6 : 1e3)) || 0;
  return /^[\d.,\s]*đ?$/.test(s) && !/^\d{1,3}[.,]\d{0,2}$/.test(s) ? digits(s) : 0;
}
// Tiền mỗi giờ để tính số ngày: máy đang chạy, cộng máy sắp tạo nếu đang mở bảng tạo server.
const perHour = () => S.burn_per_hour + ($('dlg-new').open && plans?.plans.find(x => x.id === $('form-new').elements.plan?.value)?.price || 0);
let pay = null, payTimer; // hoá đơn đang hiện
function topUpFoot(html) { $('topup-foot').innerHTML = html; }
function drawAmount(e) {
  const box = $('topup-amount'), erase = e?.inputType?.startsWith('delete'), plain = /^[\d.,\s]*$/.test(box.value);
  const n = erase && plain ? digits(box.value) : money(box.value), w = S.wallet, rate = perHour();
  // Đang gõ dở "1,5tr" thì để yên, chỉ chấm phần nghìn khi là số trơn.
  if (!e || e.type === 'change' || plain && (n || erase)) { if (n || plain) box.value = n ? n.toLocaleString(LOCALE) : plain && e?.type === 'input' && !erase ? box.value : ''; }
  if (e) $('topup-n').value = '';
  $('topup-days').hidden = !rate || !w;
  $('amounts').innerHTML = [50, 100, 200, 300, 500, 1000, 2000, 5000].map(k => `<button type="button" data-act="amount" data-id="${k * 1000}" aria-pressed="${n === k * 1000}">${vnd(k * 1000)}</button>`).join('');
  $('topup-after').textContent = !n || !w ? '' : rate > 0
    ? t('Nạp xong còn khoảng %s, đủ chạy khoảng %s.', vnd(w.main + n), span((w.main + n) / rate * 3600e3)) : t('Nạp xong còn khoảng %s.', vnd(w.main + n));
}
function pickAmount() {
  clearTimeout(payTimer); pay = null;
  $('topup-pick').hidden = false; $('topup-pay').hidden = true;
  $('form-topup').querySelector('.error').textContent = '';
  topUpFoot(`<button type="button" class="ghost" data-close>${t('Huỷ')}</button><button class="primary">${t('Tiếp tục')}</button>`);
  drawAmount();
}
function openTopUp() {
  $('topup-n').value = '';
  if (!money($('topup-amount').value)) $('topup-amount').value = '100000';
  pickAmount();
  if (!$('dlg-topup').open) $('dlg-topup').showModal();
}
function drawPay() {
  const b = pay.bank, row = (label, show, raw) => `<dt>${label}</dt><dd><b>${esc(show)}</b>${raw ? btn('copy-pay', raw, t('Chép'), 'small', false, 'copy') : ''}</dd>`;
  $('topup-pick').hidden = true; $('topup-pay').hidden = false;
  $('topup-pay').innerHTML = b ? `<p>${t('Mở app ngân hàng, quét mã này rồi bấm chuyển.')}</p><div class="pay">
      ${pay.qr ? `<img src="${esc(pay.qr)}" alt="${t('Mã QR chuyển khoản %s', vnd(pay.amount))}" width="220" height="220">` : `<p class="muted noqr">${t('Không tải được ảnh mã QR. Hãy chuyển khoản theo thông tin bên cạnh.')}</p>`}
      <dl>${row(t('Số tiền'), vnd(b.amount), String(b.amount))}${row(t('Nội dung'), b.content, b.content)}${row(t('Số tài khoản'), b.account, b.account)}${row(t('Ngân hàng'), b.bank)}${row(t('Chủ tài khoản'), b.name)}</dl></div>
      <p class="hint">${t('Nếu nhập tay, giữ đúng số tiền và nội dung để CloudFly tự cộng tiền.')}</p>`
    : `<p>${t('Đã có hoá đơn %s, nhưng app chưa đọc được mã chuyển khoản. Hãy mở trang CloudFly để trả, app sẽ tự báo khi tiền về.', vnd(pay.amount))}</p>`;
  $('topup-pay').innerHTML += `<p class="waiting" role="status">${t('Đang chờ tiền về. CloudFly thường xác nhận trong khoảng một phút.')}</p>`;
  topUpFoot(btn('topup-open', pay.id, b ? t('Trả bằng MoMo, PayPal…') : t('Mở trang CloudFly'), b ? 'ghost' : 'primary') + `<span class="push"></span>${btn('topup', 'again', t('Đổi số tiền'), 'ghost', false, '')}<button type="button" data-close>${t('Đóng')}</button>`);
}
async function watchPay() {
  const p = pay;
  clearTimeout(payTimer);
  if (!p || !$('dlg-topup').open) return;
  let r = null;
  try { r = await api('GET', '/api/topup/' + p.id); } catch {} // mất mạng thì hỏi lại lượt sau
  if (pay !== p || !$('dlg-topup').open) return;
  // Hoá đơn có thể chưa đổi trạng thái dù tiền đã vào số dư.
  if (!r || !(r.paid || r.main != null && p.before != null && r.main - p.before >= p.amount / 2)) { payTimer = setTimeout(watchPay, 5000); return; }
  pay = null;
  $('topup-pay').innerHTML = `<p class="paid" role="status">${ic('circle-check')}<b>${t('Đã nhận %s.', vnd(p.amount))}</b></p>${r.main != null ? `<p>${t('Số dư hiện tại: %s.', vnd(r.main))}</p>` : ''}`;
  topUpFoot(`<button type="button" class="primary" data-close>${t('Xong')}</button>`);
  await acts.refresh();
  if ($('dlg-new').open) loadPlans();
}
$('topup-amount').addEventListener('input', drawAmount);
$('topup-amount').addEventListener('change', drawAmount);
$('topup-n').addEventListener('input', e => {
  const d = Math.min(365, +e.target.value);
  if (!(d > 0)) return;
  const need = Math.ceil((perHour() * 24 * d - S.wallet.main) / 1000) * 1000;
  $('topup-amount').value = Math.min(50e6, Math.max(20e3, need)); drawAmount();
  if (need <= 0) $('topup-after').textContent = t('Số dư hiện có đã đủ chạy %s ngày, chưa cần nạp thêm.', d);
});
$('dlg-topup').addEventListener('close', () => { clearTimeout(payTimer); pay = null; });
$('form-topup').addEventListener('submit', async e => {
  e.preventDefault();
  const go = $('topup-foot').querySelector('.primary'), err = e.target.querySelector('.error');
  if (pay || !go || go.disabled) return;
  go.disabled = true; go.textContent = t('Đang lấy mã…'); err.textContent = '';
  try {
    const p = await api('POST', '/api/topup', {amount: money($('topup-amount').value)});
    if ($('dlg-topup').open) { pay = p; drawPay(); payTimer = setTimeout(watchPay, 5000); }
  } catch (x) { err.textContent = x.message; go.disabled = false; go.textContent = t('Tiếp tục'); }
});

// ---- Hộp xác nhận chung (kèm mã 2 lớp khi CloudFly đòi) ----
let ask = null;
function confirmBox(o) {
  ask = o;
  $('ask-title').textContent = o.title; $('ask-body').innerHTML = o.body;
  $('ask-go').textContent = o.go; $('ask-go').className = o.danger ? 'danger' : 'primary';
  $('ask-name').hidden = !o.typeName; $('a-name').value = ''; $('a-name').previousSibling.textContent = t('Gõ "%s" để xác nhận', o.typeName);
  $('ask-totp').hidden = true; $('a-totp').value = '';
  $('form-ask').querySelector('.error').textContent = '';
  $('ask-go').disabled = !!o.typeName;
  $('dlg-ask').showModal();
}
$('a-name').addEventListener('input', () => $('ask-go').disabled = $('a-name').value.trim() !== ask.typeName);
$('form-ask').addEventListener('submit', async e => {
  e.preventDefault();
  if ($('ask-go').disabled) return;
  const err = e.target.querySelector('.error');
  $('ask-go').disabled = true; err.textContent = '';
  try {
    await ask.run({confirm: $('a-name').value.trim(), totp: $('a-totp').value.trim()});
    $('dlg-ask').close(); if (ask.done) toast(ask.done); load();
  } catch (x) {
    if (x.totp) { $('ask-totp').hidden = false; $('a-totp').focus(); }
    err.textContent = x.message;
  }
  $('ask-go').disabled = false;
});

// ---- Nhật ký ----
let logID = '';
const trLog = text => LANG === 'vi' ? text : text.split('\n').map(l => { const m = /^(\d\d:\d\d:\d\d |=== \[\w+\] |!!! )(.*)$/.exec(l); return m ? m[1] + tr(m[2]) : l; }).join('\n');
async function drawLog() {
  const id = logID, d = S.deploys.find(x => x.id === id);
  if (!d || !$('dlg-log').open) return;
  $('log-title').textContent = t('Nhật ký: %s', d.server_name);
  paint($('log-steps'), d.status === 'running' ? progress(d) : road(d) + `<p class="${d.status === 'failed' ? 'bad' : 'muted'}">${etr(d.message)}</p>`);
  try {
    const l = await api('GET', `/api/deploys/${id}/log`), pre = $('log-text');
    if (id !== logID) return;
    const text = trLog(l.app + (l.vps ? '\n──── ' + t('Trên máy chủ') + ' ────\n' + l.vps : ''));
    const stick = pre.scrollHeight - pre.scrollTop - pre.clientHeight < 40;
    if (pre.textContent !== text) { pre.textContent = text; if (stick) pre.scrollTop = pre.scrollHeight; }
  } catch (e) { $('log-text').textContent = e.message; }
  clearTimeout(drawLog.t);
  if (d.status === 'running') drawLog.t = setTimeout(drawLog, 2500);
}
$('log-copy').addEventListener('click', () => copy($('log-text').textContent));

// ---- Nút bấm ----
const acts = {
  new: openNew,
  log(id) { logID = id; $('log-text').textContent = ''; $('dlg-log').showModal(); return drawLog(); },
  'copy-ip'(id) { const s = S.servers.find(x => x.id === id); return copy(`${s.ip}:${s.port}`); },
  portal: () => api('POST', '/api/open-portal'),
  topup: openTopUp,
  amount(v) { $('topup-amount').value = v; $('topup-n').value = ''; drawAmount(); },
  'hw-line'(g) { hw.group = +g; for (const k of ['vcpus', 'ram', 'disk']) setHW(k, hw[k]); drawHW(); priceHW(); },
  news: async () => showNews(t('Nhật ký cập nhật'), await api('GET', '/api/changelog')),
  'news-new': () => showNews(t('Có bản mới'), S.update.news, true),
  'update-open': () => api('POST', '/api/update/open'),
  'update-later'() { later = S.update.news[0].version; drawUpdate(); },
  async 'update-check'() {
    await api('POST', '/api/update/check'); later = ''; await load();
    if (!S.update.news.length) toast(S.update.enabled ? t('Bạn đang dùng bản mới nhất.') : t('Đã kiểm tra xong.'));
  },
  'copy-pay': copy,
  'topup-open': id => api('POST', `/api/topup/${id}/open`),
  refresh: () => api('POST', '/api/refresh').then(load),
  play: id => api('POST', `/api/servers/${id}/play`).then(() => toast(t('Đang mở game qua Steam…'))),
  update: id => confirmBox({title: t('Cập nhật server?'), body: `<p>${t('Tải bản mới nhất của game và plugin. Server ngừng chơi trong suốt lúc cập nhật, có thể khá lâu nếu game có bản mới.')}</p><p>${t('Cấu hình đã chỉnh, plugin đã tắt hoặc tự thêm và addon đều được giữ lại.')}</p>`,
    go: t('Cập nhật'), done: t('Đã bắt đầu cập nhật.'), run: () => api('POST', `/api/servers/${id}/update`)}),
  content: id => confirmBox({title: t('Cập nhật plugin?'), body: `<p>${t('Lấy bản mới từ GitHub. Nếu có plugin mới thì game phải khởi động lại, ai đang chơi sẽ bị ngắt vài phút. Cấu hình đã chỉnh và plugin bạn tự thêm được giữ lại.')}</p>`
    + behind(id).map(([k, v]) => `<h3>${k === 'plugins' ? t('Plugin') : 'FastDL'}</h3><ul>${v.news.slice(0, 8).map(x => `<li>${esc(x)}</li>`).join('')}</ul>${v.news.length > 8 ? `<p class="hint">${t('và %s thay đổi khác', v.news.length - 8)}</p>` : ''}`).join(''),
    go: t('Cập nhật'), done: t('Đã bắt đầu cập nhật.'), run: () => api('POST', `/api/servers/${id}/content`)}),
  async auto(v) { PREFS.manual_content = v === 'off'; render(); await savePrefs({manual_content: PREFS.manual_content}); },
  delete(id) {
    const s = S.servers.find(x => x.id === id), gone = s.status === 'GONE' || !(s.has_machine || s.maybe_machine);
    confirmBox({title: gone ? t('Bỏ %s khỏi danh sách?', s.name) : t('Xoá %s?', s.name), danger: true, typeName: s.name, go: gone ? t('Bỏ khỏi danh sách') : t('Xoá vĩnh viễn'), done: t('Đã xoá. Lịch sử deploy vẫn được giữ.'),
      body: gone ? `<p>${t('Không còn máy nào trên CloudFly cho server này.')}</p>`
        : `<p>${t('Máy <strong>%s</strong> và mọi dữ liệu trên đó sẽ bị xoá khỏi CloudFly. <strong>Không thể khôi phục.</strong>', esc(s.instance_name) + (s.ip ? ` (${esc(s.ip)})` : ''))}</p><p>${t('Việc tính tiền cho máy này dừng lại sau khi xoá.')}</p>`,
      run: x => api('DELETE', `/api/servers/${id}`, x)});
  },
  adopt: async id => {
    toast(t('Đang kết nối tới server…'));
    await api('POST', '/api/adopt', {id}); await load();
    toast(t('Xong. Từ giờ app này quản lý được server.'));
  },
  logout: () => confirmBox({title: t('Gỡ API key?'), danger: true, body: `<p>${t('App sẽ ngừng đọc số dư và trạng thái máy cho tới khi bạn nhập lại key. Máy trên CloudFly không bị ảnh hưởng.')}</p>`, go: t('Gỡ key'), done: t('Đã gỡ API key.'), run: () => api('DELETE', '/api/token')}),
  async lang(v) { if (v === LANG) return; await savePrefs({lang: v}); location.reload(); },
  async theme(v) { PREFS.theme = v; applyTheme(); drawPrefs(); render(); await savePrefs({theme: v, dark: isDark()}); },
};
function power(id, action, title, text, done) {
  const s = S.servers.find(x => x.id === id);
  confirmBox({title: `${title} ${s.name}?`, body: `<p>${text}</p>`, go: title, done, run: x => api('POST', `/api/servers/${id}/power`, {action, totp: x.totp})});
}
document.addEventListener('click', async e => {
  const b = e.target.closest('button');
  if (!b) return;
  if ('close' in b.dataset) return b.closest('dialog').close();
  if (!b.dataset.act) return;
  e.preventDefault();
  b.disabled = true;
  try { await acts[b.dataset.act](b.dataset.id); } catch (err) { toast(err.message); }
  b.disabled = false;
});
document.addEventListener('submit', async e => {
  if (e.target.id !== 'form-token') return;
  e.preventDefault();
  const err = e.target.querySelector('.error'), b = e.target.querySelector('.primary'), label = b.querySelector('span');
  b.disabled = true; label.textContent = t('Đang kiểm tra…'); err.textContent = '';
  try { await api('POST', '/api/token', {token: $('token').value}); location.hash = '#servers'; await load(); }
  catch (x) { err.textContent = x.message; }
  b.disabled = false; label.textContent = t('Kết nối');
});
addEventListener('hashchange', () => { render(); scrollTo(0, 0); });
localize(document.body); drawPrefs();
addEventListener('DOMContentLoaded', load); // chờ manage.js thêm các tab của nó
