'use strict';
// Tab Theo dõi. Khung chỉ vẽ một lần; từng phần (#mon-live, #mon-charts, #mon-log) tự vẽ lại theo nhịp riêng
// nên đang rê chuột trên biểu đồ hay cuộn log không bị giật.
let W = {id: ''}; // server đang xem: live, hist, log và lần đọc gần nhất của từng thứ
const RANGES = [['live', t('Trực tiếp')], ['1h', t('1 giờ')], ['6h', t('6 giờ')], ['24h', t('24 giờ')], ['7d', t('7 ngày')]];
const num = (v, d = 0) => v == null ? '–' : v.toLocaleString(LOCALE, {maximumFractionDigits: d});
const pct = v => v == null ? '–' : num(v) + '%';
const speed = v => v == null ? '–' : size(v) + '/s';
const MODE = {coop: 'Coop', realism: 'Realism', versus: 'Versus', survival: 'Survival', scavenge: 'Scavenge'};
const LEVEL = {easy: t('Dễ'), normal: t('Thường'), hard: t('Khó'), impossible: t('Chuyên gia')};
const ZOMBIE = {smoker: 'Smoker', boomer: 'Boomer', hunter: 'Hunter', spitter: 'Spitter', jockey: 'Jockey', charger: 'Charger', witch: 'Witch', tank: 'Tank'};
const LIFE = {alive: ['', t('Còn sống')], down: ['warn', t('Đang gục')], hanging: ['warn', t('Đang treo mép vực')], last: ['warn', t('Đen trắng, gục nữa là chết')], dead: ['bad', t('Đã chết')], ghost: ['', t('Chờ xuất hiện')]};

const watchable = () => {
  const s = S && S.servers.find(x => x.id === M.id);
  return s && usable().includes(s) && s.status === 'ACTIVE' && s.deploy_status !== 'running' ? s : null;
};
const watching = () => location.hash === '#monitor' && !document.hidden && watchable();

views.monitor = () => frame(t('Theo dõi'), () => `<div id="mon-live"></div><div id="mon-charts"></div><div id="mon-more"></div><div id="mon-log"></div>`);

// ---- Lấy số liệu ----
function look() {
  if (W.id !== M.id) W = {id: M.id, range: W.range || 'live', kind: W.kind || 'console', at: {}, busy: {}, err: {}};
}
async function pull(key, every, path) {
  const w = W;
  if (w.busy[key] || Date.now() - (w.at[key] || 0) < every) return;
  w.busy[key] = true;
  try { w[key] = await api('GET', `/api/servers/${w.id}/${path}`); delete w.err[key]; if (key === 'live') feed(w); }
  catch (e) { w.err[key] = e.message; }
  w.busy[key] = false; w.at[key] = Date.now();
  if (w === W) drawMonitor();
}
function pulse() {
  if (!watching()) return;
  look();
  pull('live', 3000, 'live');
  if (!W.live?.setup) return;
  const hist = 'hist-' + W.range, log = 'log-' + W.kind;
  pull(hist, W.range === 'live' || W.range === '1h' ? 15e3 : 60e3, 'history?range=' + W.range);
  if ($('mon-logs')?.open) pull(log, 4000, 'log?kind=' + W.kind);
}
setInterval(pulse, 500);

// Mỗi lần đọc số liệu trực tiếp thành một điểm trên biểu đồ, cùng thứ tự cột với lịch sử.
function feed(w) {
  const d = w.live, v = d.v;
  if (!d.setup || !v.at) return;
  const old = w.feed || [], last = old.at(-1)?.[0] || 0;
  if (v.at === last) return; // bộ đo chưa kịp ghi số mới
  const on = (ok, x) => ok && x != null ? x : null;
  const row = [v.at, v.cpu, v.ram_total ? (v.ram_total - v.ram_free) / v.ram_total * 100 : null, on(v.up, v.game_cpu), v.rx, v.tx, on(v.live, v.tickrate), on(v.live, v.gap), v.players || 0, on(v.live, v.entities)];
  w.feed = (v.at > last ? old.filter(r => r[0] >= v.at - 300) : []).concat([row]);
}
// Lịch sử đọc từ máy chủ ghép với các điểm trực tiếp. Server mới cài thì trục giờ co lại vừa phần đã có.
function series() {
  const h = W['hist-' + W.range], now = W.feed || [], tail = now.at(-1), live = W.range === 'live', old = h?.rows || [];
  let rows = !tail ? old : live ? old.filter(r => r[0] < tail[0] && !now.some(f => Math.abs(f[0] - r[0]) < 15)).concat(now).sort((a, b) => a[0] - b[0])
    : old.filter(r => r[0] < tail[0]).concat([tail]);
  if (!rows.length) return {rows, from: 0, seconds: 300, step: 15};
  const end = rows.at(-1)[0], max = live ? 300 : h?.seconds || 300;
  rows = rows.filter(r => r[0] >= end - max);
  const seconds = Math.min(max, Math.max(end - rows[0][0], live ? 60 : 300));
  return {rows, from: end - seconds, seconds, step: live ? 15 : h?.step || 15};
}

// ---- Vẽ ----
function drawMonitor() {
  if (!$('mon-live') || !watchable()) return;
  look(); pulse();
  paint($('mon-live'), liveHTML());
  const ok = !!W.live?.setup;
  paint($('mon-charts'), W.live ? chartsHTML() : '');
  paint($('mon-more'), ok ? moreHTML() : '');
  paint($('mon-log'), ok ? logHTML() : '');
  const pre = $('mon-pre'), text = W['log-' + W.kind]?.text;
  if (pre && text != null && pre.textContent !== text) {
    const end = pre.scrollHeight - pre.scrollTop - pre.clientHeight < 40;
    pre.textContent = text;
    if (end) pre.scrollTop = pre.scrollHeight;
  }
  drawHover();
}

const meter = (v, warn = 80, bad = 92) => `<div class="bar"><i class="${v >= bad ? 'bad' : v >= warn ? 'warn' : ''}" style="width:${Math.min(100, Math.max(0, v || 0))}%"></i></div>`;
const tile = (icon, label, value, sub, bar = '') => `<section class="card tile"><h2>${ic(icon)}${label}</h2><p class="big">${value}</p>${bar}<p class="hint">${sub}</p></section>`;

// Những gì cần người dùng để ý, kèm cách xử lý.
function troubles(d, v) {
  const out = [], add = (cls, title, tip, act = '') => out.push({cls, title, tip, act});
  const ram = 100 - v.ram_free / v.ram_total * 100, disk = 100 - v.disk_free / v.disk_total * 100;
  if (d.age > 30) add('bad', t('Số liệu đã cũ %s', span(d.age * 1000)), t('Bộ đo trên máy chủ ngừng ghi. Cài lại là chạy tiếp, không ảnh hưởng game.'), btn('mon-setup', '', t('Cài lại bộ đo'), 'link'));
  if (!v.up) add('bad', t('Game không chạy'), t('Máy vẫn bật nhưng game đã dừng. Nếu vừa khởi động lại thì chờ khoảng một phút.'), btn('restart', M.id, t('Khởi động lại game'), 'link'));
  else if (!v.plugin || !v.live && d.answer && v.players) add('warn', t('Chưa có số liệu trong game'), t('Plugin đo chưa chạy. Nếu game vừa bật thì chờ khoảng một phút, không thì cài lại bộ đo.'), btn('mon-setup', '', t('Cài lại bộ đo'), 'link'));
  else if (!v.live && !d.answer && v.game_uptime > 120) add('warn', t('Game không trả lời'), t('Thường là đang nạp map. Kéo dài quá hai phút thì game bị treo, cần khởi động lại.'), btn('restart', M.id, t('Khởi động lại game'), 'link'));
  if (v.live && v.tickrate < v.tickrate_target * 0.85) add('warn', t('Server đang chậm: tickrate %s trên %s', num(v.tickrate), num(v.tickrate_target)), t('Người chơi sẽ thấy giật. Giảm số zombie, số quái đặc biệt, hoặc dùng máy có CPU nhanh hơn.'));
  if (v.game_cpu > 92) add('warn', t('Game dùng gần hết một nhân CPU'), t('Game chỉ chạy chính trên một nhân nên thêm nhân không giúp được. Dòng máy Premium có nhân nhanh hơn.'));
  if (ram > 92) add('bad', t('RAM gần đầy'), t('Hết RAM là Ubuntu tắt game. Tắt bớt plugin, khởi động lại game, hoặc dùng máy nhiều RAM hơn.'));
  if (disk > 92) add('bad', t('Ổ đĩa gần đầy'), t('Xoá bớt map và addon không dùng ở tab Addon.'));
  if (v.live && v.entities > v.entities_max * 0.9) add('bad', t('Sắp chạm giới hạn vật thể của game'), t('Chạm giới hạn là game tự tắt. Đổi sang map khác để dọn, hoặc giảm số quái.'));
  return out;
}

function liveHTML() {
  const d = W.live;
  if (!d) return W.err.live ? `<div class="note">${ic('triangle-alert')}<div>${esc(W.err.live)}</div></div>` : `<p class="muted">${t('Đang đọc số liệu từ máy chủ…')}</p>`;
  if (!d.setup) return `<section class="card mon-new"><h2>${t('Server này chưa có bộ đo')}</h2>
    <p>${t('Server được cài bằng bản app cũ. Cài thêm bộ đo để xem CPU, RAM, mạng, tickrate và người chơi theo thời gian thực.')}</p>
    <p class="hint">${t('Mất khoảng một phút, không phải khởi động lại game và không mở thêm cổng nào ra Internet.')}</p>
    <div class="acts">${btn('mon-setup', '', W.setting ? t('Đang cài…') : t('Cài bộ đo'), 'primary', W.setting, 'download')}</div></section>`;
  const v = d.v, bad = troubles(d, v), ram = v.ram_total - v.ram_free, disk = v.disk_total - v.disk_free;
  const sleep = v.up && v.plugin && !v.live && d.answer && !v.players;
  const state = W.err.live ? `<div class="note">${ic('triangle-alert')}<div>${t('Mất kết nối tới máy chủ, đang thử lại. Số liệu bên dưới là lần đọc trước.')}<br><small>${esc(W.err.live)}</small></div></div>`
    : bad.length ? bad.map(b => `<div class="note ${b.cls}">${ic('triangle-alert')}<div><b>${b.title}</b><br>${b.tip} ${b.act}</div></div>`).join('')
    : `<div class="note good">${ic('circle-check')}<div><b>${sleep ? t('Server đang nghỉ vì không có ai') : t('Mọi thứ đang ổn')}</b><br>${sleep ? t('Game tự chạy tiếp khi có người vào.') : t('Cập nhật mỗi 3 giây.')}</div></div>`;
  return state + `<div class="tiles">
    ${tile('cpu', 'CPU', pct(v.cpu), t('%s nhân', d.cores.length), meter(v.cpu, 85, 95))}
    ${tile('monitor', 'RAM', pct(ram / v.ram_total * 100), `${size(ram)} / ${size(v.ram_total)}`, meter(ram / v.ram_total * 100))}
    ${tile('hard-drive', t('Ổ đĩa'), pct(disk / v.disk_total * 100), t('còn trống %s', size(v.disk_free)), meter(disk / v.disk_total * 100))}
    ${tile('heart-pulse', 'Tickrate', v.live ? num(v.tickrate) : '–', v.live ? t('mức chuẩn %s', num(v.tickrate_target)) : sleep ? t('game đang nghỉ') : t('chưa đo được'), v.live ? `<div class="bar"><i class="${v.tickrate < v.tickrate_target * 0.85 ? 'warn' : ''}" style="width:${Math.min(100, v.tickrate / v.tickrate_target * 100)}%"></i></div>` : meter(0))}
    ${tile('users', t('Người chơi'), num(v.players || 0), v.joining ? t('%s người đang vào', v.joining) : v.players_max ? t('tối đa %s', v.players_max) : t('đang chơi'))}
  </div>`;
}

// Chi tiết trong game, máy chủ và từng người chơi.
function moreHTML() {
  const d = W.live, v = d.v, real = d.people.filter(p => !p.bot);
  const inf = Object.entries(ZOMBIE).filter(([k]) => d.infected[k]).map(([k, n]) => `${n} ${d.infected[k]}`);
  const game = `<section class="card"><h2>${t('Trong game')}</h2><dl class="rows">
    <dt>Map</dt><dd>${esc(d.map) || '–'}</dd>
    ${v.live ? `<dt>${t('Chế độ')}</dt><dd>${esc(MODE[d.mode.toLowerCase()] || d.mode)}${d.difficulty ? ' · ' + esc(LEVEL[d.difficulty.toLowerCase()] || d.difficulty) : ''}</dd>
    <dt>${t('Đã chơi map này')}</dt><dd>${span(v.map_seconds * 1000)}</dd>
    <dt>${t('Zombie thường')}</dt><dd>${num(d.infected.common)}</dd>
    <dt>${t('Quái đặc biệt')}</dt><dd>${inf.join(', ') || t('Không có')}</dd>
    <dt>${t('Khựng lâu nhất')}</dt><dd>${num(v.gap)} ms <small class="muted">${t('trong 3 giây qua')}</small></dd>
    <dt>${t('Vật thể')}</dt><dd>${num(v.entities)} / ${num(v.entities_max)}</dd>` : ''}
    <dt>${t('Game chạy được')}</dt><dd>${v.up ? span(v.game_uptime * 1000) : '–'}</dd></dl></section>`;
  const host = `<section class="card"><h2>${t('Máy chủ')}</h2><dl class="rows">
    <dt>${t('Từng nhân CPU')}</dt><dd class="cores">${d.cores.map((c, i) => `<span title="${t('Nhân %s', i + 1)}: ${pct(c)}">${meter(c, 101, 101)}<small>${pct(c)}</small></span>`).join('')}</dd>
    <dt>${t('Game dùng')}</dt><dd>${v.up ? t('%s của một nhân, %s RAM', pct(v.game_cpu), size(v.game_ram)) : '–'}</dd>
    <dt>${t('Mạng vào')}</dt><dd>${speed(v.rx)}</dd><dt>${t('Mạng ra')}</dt><dd>${speed(v.tx)}</dd>
    <dt>${t('Tải trung bình')}</dt><dd>${num(v.load1, 2)} · ${num(v.load5, 2)} · ${num(v.load15, 2)} <small class="muted">${t('1, 5 và 15 phút')}</small></dd>
    ${v.swap_total ? `<dt>Swap</dt><dd>${size(v.swap_total - v.swap_free)} / ${size(v.swap_total)}</dd>` : ''}
    <dt>${t('Máy chạy được')}</dt><dd>${span(v.uptime * 1000)}</dd></dl></section>`;
  const who = p => {
    const [cls, life] = LIFE[p.state] || ['', ''], top = p.class === 'tank' ? 0 : 100;
    return `<tr><td><b>${esc(p.name)}</b><small>${p.team === '1' ? t('Khán giả') : p.team === '3' ? t('Phe quái') + (ZOMBIE[p.class] ? ', ' + ZOMBIE[p.class] : '') : p.bot ? t('Máy chơi thay') : t('Người sống sót')}</small></td>
      <td>${p.team === '1' ? '–' : `<span class="life ${cls}">${life}</span>`}</td>
      <td class="health">${p.team === '1' || p.state === 'dead' || p.state === 'ghost' ? '–' : num(p.health) + (top && p.state !== 'down' && p.state !== 'hanging' ? `<div class="bar"><i class="${p.health < 25 ? 'bad' : p.health < 40 ? 'warn' : ''}" style="width:${Math.min(100, p.health)}%"></i></div>` : '')}</td>
      <td class="r">${p.bot ? '–' : `<span class="${p.ping > 250 ? 'bad' : p.ping > 150 ? 'warn' : ''}">${num(p.ping)} ms</span>`}</td>
      <td class="r">${p.bot ? '–' : `<span class="${p.loss > 5 ? 'bad' : p.loss > 1 ? 'warn' : ''}">${num(p.loss, 1)}%</span>`}</td><td class="r">${p.bot ? '–' : span(p.time * 1000)}</td></tr>`;
  };
  return `<div class="mon-two">${game}${host}</div>
  ${d.people.length ? `<section class="card mon-people"><h2>${t('Ai đang chơi')}</h2><div class="scroll"><table><thead><tr><th>${t('Tên')}</th><th>${t('Tình trạng')}</th><th>${t('Máu')}</th><th class="r">Ping</th><th class="r">${t('Mất gói')}</th><th class="r">${t('Đã chơi')}</th></tr></thead><tbody>${d.people.map(who).join('')}</tbody></table></div>
    ${real.some(p => p.loss > 5 || p.ping > 250) ? `<p class="hint">${t('Ping cao hoặc mất gói ở riêng một người thường do mạng của người đó, không phải do server.')}</p>` : ''}</section>` : ''}`;
}

// ---- Biểu đồ ----
// Cột trong mỗi dòng lịch sử xem readHistory ở monitor.go.
const CHARTS = [
  {key: 'cpu', name: 'CPU', top: 100, fmt: pct, lines: [[1, t('Cả máy')], [3, t('Game (một nhân)')]]},
  {key: 'ram', name: 'RAM', top: 100, fmt: pct, lines: [[2, 'RAM']]},
  {key: 'tick', name: 'Tickrate', top: 100, fmt: v => num(v), lines: [[6, 'Tickrate']]},
  {key: 'gap', name: t('Khựng lâu nhất'), top: 50, fmt: v => v == null ? '–' : num(v) + ' ms', lines: [[7, t('Khựng lâu nhất')]]},
  {key: 'net', name: t('Mạng'), top: 10240, fmt: speed, lines: [[5, t('Ra')], [4, t('Vào')]]},
  {key: 'people', name: t('Người chơi'), top: 4, fmt: v => num(v), lines: [[8, t('Người chơi')]]},
];
const clock = (s, sec) => new Date(s * 1000).toLocaleString(LOCALE, sec <= 600 ? {hour: '2-digit', minute: '2-digit', second: '2-digit'} : sec > 86400 ? {weekday: 'short', day: '2-digit', month: '2-digit', hour: '2-digit', minute: '2-digit'} : {hour: '2-digit', minute: '2-digit'});
function ceil(v, top, bytes) { // mốc trên của trục: số tròn 1, 2, 5, hoặc gấp đôi dần với byte
  if (v <= top) return top;
  if (bytes) return top * 2 ** Math.ceil(Math.log2(v / top));
  const p = 10 ** Math.floor(Math.log10(v));
  return [1, 2, 5, 10].find(k => k * p >= v) * p;
}
function chart(c, h) {
  const from = h.from, got = h.rows.some(r => c.lines.some(([i]) => r[i] != null));
  const top = ceil(Math.max(...h.rows.flatMap(r => c.lines.map(([i]) => r[i] ?? 0))), c.top, c.fmt === speed);
  const x = s => ((s - from) / h.seconds * 600).toFixed(1), y = v => (120 - Math.min(v, top) / top * 120).toFixed(1);
  const paths = c.lines.map(([i], n) => {
    const runs = []; // từng đoạn liền nhau, đứt ở chỗ không đo được
    let last = null;
    for (const r of h.rows) {
      if (r[i] == null) { last = null; continue; }
      if (last == null || r[0] - last > h.step * 2.5) runs.push([]);
      runs.at(-1).push(`${x(r[0])} ${y(r[i])}`); last = r[0];
    }
    const fill = c.lines.length > 1 ? '' : runs.map(p => `M${p[0].split(' ')[0]} 120L${p.join('L')}V120Z`).join('');
    return `${fill ? `<path class="fill" d="${fill}"/>` : ''}<path class="s${n + 1}" d="${runs.map(p => `M${p[0]}h.01L${p.join('L')}`).join('')}"/>`;
  }).reverse().join('');
  const now = h.rows.at(-1) || [];
  return `<figure class="card plot" data-plot="${c.key}"><figcaption><b>${c.name}</b>${c.lines.length > 1 ? c.lines.map(([i, n], k) => `<span class="key"><i class="s${k + 1}"></i>${n} <b>${c.fmt(now[i])}</b></span>`).join('') : `<span class="key"><b>${c.fmt(now[c.lines[0][0]])}</b></span>`}</figcaption>
    <div class="area" tabindex="0" data-k="plot:${c.key}" role="img" aria-label="${t('Biểu đồ %s, dùng phím mũi tên trái phải để xem từng điểm', c.name)}"><svg viewBox="0 0 600 120" preserveAspectRatio="none" aria-hidden="true"><path class="grid" d="M0 .5h600M0 60h600M0 119.5h600"/>${paths}</svg>
    <span class="y" style="top:0">${c.fmt(top)}</span><span class="y" style="top:50%">${c.fmt(top / 2)}</span><i class="cross" hidden></i>${got ? '' : `<span class="none">${t('Chưa có số đo trong khoảng này')}</span>`}</div>
    <div class="x">${h.rows.length ? [0, 0.5, 1].map(k => `<span>${clock(from + h.seconds * k, h.seconds)}</span>`).join('') : '&nbsp;'}</div></figure>`;
}
function chartsHTML() {
  const h = series(), err = W.err['hist-' + W.range], ok = W.live.setup;
  const head = `<div class="mon-head"><h2>${t('Diễn biến')}</h2><div class="seg" role="group" aria-label="${t('Khoảng thời gian')}">${RANGES.map(([k, n]) => `<button type="button" data-act="mon-range" data-id="${k}" data-k="mon-range:${k}" aria-pressed="${W.range === k}">${n}</button>`).join('')}</div></div>`;
  const plots = `<div class="plots">${CHARTS.map(c => chart(c, h)).join('')}</div>`;
  if (!ok) return head + plots + `<p class="hint">${t('Biểu đồ bắt đầu chạy ngay khi cài xong bộ đo.')}</p>`;
  const note = err ? esc(err) : !W['hist-' + W.range] ? t('Đang đọc lịch sử…') : W.range === 'live' ? t('5 phút gần nhất, thêm một điểm mỗi 3 giây.') : '';
  const cols = [[1, 'CPU', pct], [3, t('CPU của game'), pct], [2, 'RAM', pct], [6, 'Tickrate', num], [7, t('Khựng (ms)'), num], [4, t('Mạng vào'), speed], [5, t('Mạng ra'), speed], [8, t('Người chơi'), num]];
  return head + plots + `<p class="hint">${note ? note + ' ' : ''}${t('Đoạn đứt ở Tickrate là lúc game nghỉ vì không có ai, hoặc máy tắt. Máy chủ giữ lịch sử 7 ngày.')}</p>
    <details class="mon-table" data-k="mon-table"><summary>${t('Xem dạng bảng')}</summary><div class="scroll"><table><thead><tr><th>${t('Lúc')}</th>${cols.map(c => `<th class="r">${c[1]}</th>`).join('')}</tr></thead><tbody>${h.rows.slice().reverse().map(r => `<tr><td>${clock(r[0], h.seconds)}</td>${cols.map(([i, , f]) => `<td class="r">${f === num ? num(r[i]) : f(r[i])}</td>`).join('')}</tr>`).join('')}</tbody></table></div></details>`;
}

// Vạch dọc + ô số liệu khi rê chuột hoặc bấm phím mũi tên trên biểu đồ.
let hover = null; // {key, i}
function drawHover() {
  const tip = $('tip'), area = hover && document.querySelector(`[data-plot="${hover.key}"] .area`), h = series();
  document.querySelectorAll('.cross').forEach(e => e.hidden = true);
  if (!area || !h.rows[hover.i]) { tip.hidden = true; return; }
  const c = CHARTS.find(x => x.key === hover.key), r = h.rows[hover.i], from = h.from;
  const at = Math.max(0, Math.min(1, (r[0] - from) / h.seconds)), box = area.getBoundingClientRect(), cross = area.querySelector('.cross');
  cross.hidden = false; cross.style.left = at * 100 + '%';
  paint(tip, `<small>${clock(r[0], h.seconds)}</small>` + c.lines.map(([i, n], k) => `<div><i class="s${k + 1}"></i><b>${c.fmt(r[i])}</b> ${c.lines.length > 1 ? n : ''}</div>`).join(''));
  tip.hidden = false;
  const left = box.left + at * box.width, w = tip.offsetWidth;
  tip.style.left = Math.max(8, left + 12 + w > innerWidth - 8 ? left - w - 12 : left + 12) + 'px';
  tip.style.top = Math.max(8, box.top + 6) + 'px';
}
document.addEventListener('pointermove', e => {
  const area = e.target.closest?.('.plot .area'), h = area && series();
  if (!h?.rows.length) { if (hover && !hover.keyed) { hover = null; drawHover(); } return; }
  const box = area.getBoundingClientRect(), at = h.from + (e.clientX - box.left) / box.width * h.seconds;
  let i = 0;
  h.rows.forEach((r, k) => { if (Math.abs(r[0] - at) < Math.abs(h.rows[i][0] - at)) i = k; });
  hover = {key: area.parentElement.dataset.plot, i}; drawHover();
});
document.addEventListener('keydown', e => {
  const area = e.target.closest?.('.plot .area'), d = {ArrowLeft: -1, ArrowRight: 1}[e.key], h = area && d && series();
  if (!h?.rows.length) return;
  e.preventDefault();
  const key = area.parentElement.dataset.plot, i = hover?.key === key ? hover.i + d : h.rows.length - 1;
  hover = {key, i: Math.max(0, Math.min(h.rows.length - 1, i)), keyed: true}; drawHover();
});
document.addEventListener('focusout', e => { if (e.target.closest?.('.plot .area') && hover?.keyed) { hover = null; drawHover(); } });
addEventListener('scroll', () => { if (hover) { hover = null; drawHover(); } }, {passive: true});
addEventListener('hashchange', () => { hover = null; drawHover(); });

// ---- Log ----
function logHTML() {
  const key = 'log-' + W.kind, now = W[key], tabs = [['console', t('Console game')], ['errors', t('Lỗi plugin')], ['system', t('Hệ thống')]];
  return `<details class="card mon-logs" data-k="mon-logs" id="mon-logs"><summary>${ic('file-text')}<b>${t('Log trên máy chủ')}</b></summary>
    <div class="mon-head"><div class="seg" role="group" aria-label="${t('Loại log')}">${tabs.map(([k, n]) => `<button type="button" data-act="mon-log" data-id="${k}" data-k="mon-log:${k}" aria-pressed="${W.kind === k}">${n}</button>`).join('')}</div>${btn('mon-copy', '', t('Chép log'), '', !now?.text, 'copy')}</div>
    ${W.err[key] ? `<p class="hint">${esc(W.err[key])}</p>` : !now ? `<p class="hint">${t('Đang đọc log…')}</p>` : now.text ? '' : `<p class="hint">${W.kind === 'errors' ? t('Chưa có lỗi plugin nào được ghi lại.') : t('Log đang trống.')}</p>`}
    <pre id="mon-pre" tabindex="0"${now?.text ? '' : ' hidden'}></pre></details>`;
}
document.addEventListener('toggle', e => {
  if (e.target.id !== 'mon-logs') return;
  pulse();
}, true);

Object.assign(acts, {
  'mon-range'(k) { W.range = k; hover = null; drawMonitor(); },
  'mon-log'(k) { W.kind = k; drawMonitor(); },
  'mon-copy': () => copy($('mon-pre').textContent),
  async 'mon-setup'() {
    const w = W;
    if (w.setting) return;
    w.setting = true; drawMonitor(); toast(t('Đang cài bộ đo, mất khoảng một phút.'));
    try { await api('POST', `/api/servers/${w.id}/metrics`); w.at = {}; toast(t('Đã cài bộ đo.')); }
    finally { w.setting = false; if (w === W) drawMonitor(); }
  },
});
