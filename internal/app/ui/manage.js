'use strict';
// Ba tab quản lý server: Plugin, Addon, Cấu hình. Dùng chung các hàm của app.js.
// HTML ở đây chỉ phụ thuộc M (dữ liệu đã tải + phần đang sửa), nên vẽ lại theo nhịp không mất chữ đang gõ.
const fresh = id => ({id, data: {}, err: {}, busy: {}, edits: {}, q: {}, tab: 'server', elite: 'general', file: 'coop.cfg', block: 'default', reload: true, kind: 'all', urls: '', con: [], cmd: '', sending: false, shop: false, ws: {q: '', sort: 'trend', tag: '', page: 1}, people: {}, job: null, stale: false});
let M = fresh('');

const usable = () => S.servers.filter(s => s.ready && s.status !== 'GONE');
const base = () => `/api/servers/${M.id}`;
const srv = (method, path, body) => api(method, `${base()}/${path}`, body);
// Tải dữ liệu một lần rồi giữ lại; need() được gọi trong lúc vẽ.
function need(key, get) {
  if (M.data[key] || M.busy[key] || M.err[key]) return M.data[key];
  const m = M;
  m.busy[key] = true;
  get().then(d => { m.data[key] = d; }, e => { m.err[key] = e.message; }).finally(() => { m.busy[key] = false; render(); });
}
const forget = (...keys) => keys.forEach(k => { delete M.data[k]; delete M.err[k]; });
const wait = (key, what) => M.err[key]
  ? `<div class="note">${ic('triangle-alert')}<div>${esc(M.err[key])}<br>${btn('again', key, t('Thử lại'), 'link')}</div></div>`
  : `<p class="muted">${what}</p>`;
const stamp = s => new Date(s * 1000).toLocaleDateString(LOCALE, {day: '2-digit', month: '2-digit', year: 'numeric'});
const size = n => n >= 1 << 30 ? (n / (1 << 30)).toLocaleString(LOCALE, {maximumFractionDigits: 1}) + ' GB' : n >= 1 << 20 ? (n / (1 << 20)).toLocaleString(LOCALE, {maximumFractionDigits: 1}) + ' MB' : Math.max(1, Math.round(n / 1024)) + ' KB';
const has = (q, ...texts) => !q || q.toLowerCase().split(/\s+/).every(w => texts.some(x => x && x.toLowerCase().includes(w)));
const find = (key, label) => `<div class="find">${ic('search')}<input type="search" data-in="q" data-id="${key}" data-k="q:${key}" value="${esc(M.q[key])}" placeholder="${label}" aria-label="${label}" spellcheck="false"></div>`;

// frame vẽ tiêu đề + chọn server, và lo các trạng thái chưa dùng được.
function frame(title, body, tools = '') {
  const list = usable();
  if (!list.length) return `<div class="empty"><img src="logo.png" alt="" width="72" height="72"><h1>${title}</h1><p class="muted">${t('Cần có một server đã cài xong. Tạo server ở tab Máy chủ trước.')}</p>${btn('go', 'servers', t('Mở tab Máy chủ'), 'primary', false, 'server')}</div>`;
  if (!list.some(s => s.id === M.id)) M = fresh(list[0].id);
  const s = list.find(x => x.id === M.id), busy = s.deploy_status === 'running';
  const pick = list.length > 1 ? `<select data-in="server" data-k="server" aria-label="${t('Chọn server')}">${list.map(x => `<option value="${esc(x.id)}"${x === s ? ' selected' : ''}>${esc(x.name)}</option>`).join('')}</select>` : `<span class="muted">${esc(s.name)}</span>`;
  const head = `<div class="head"><h1>${title}</h1><div class="pick">${ic('server')}${pick}</div></div>`;
  if (busy) return head + `<div class="note">${ic('hourglass')}<p>${t('Server đang cập nhật, chờ xong rồi thử lại.')}</p></div>`;
  if (s.status !== 'ACTIVE') return head + `<div class="note">${ic('power')}<div><p>${t('Máy đang tắt. Bật máy lên rồi quay lại đây.')}</p><br>${s.status === 'STOPPED' ? btn('start', s.id, t('Bật máy'), 'primary') : ''}</div></div>`;
  return head + (M.stale ? `<div class="note">${ic('info')}<div>${t('Plugin vừa đổi sẽ có tác dụng khi server đổi map hoặc khởi động lại.')} ${btn('restart', s.id, t('Khởi động lại game'), 'link')}</div></div>` : '') + tools + body();
}

// ---- Plugin ----
const ABOUT = {
  l4d2_custom_commands: t('Thêm lệnh quản trị và lệnh vui cho admin'),
  ThirdPersonShoulder_Detect: t('Nhận biết người chơi dùng góc nhìn thứ ba'), WeaponHandling: t('Cho plugin khác chỉnh tốc độ bắn, nạp đạn'), attachments_api: t('Hỗ trợ gắn vật thể lên súng'), left4dhooks: t('Thư viện chính của mọi plugin Left 4 Dead'), sourcescramble_manager: t('Hỗ trợ các bản vá bộ nhớ game'),
  Charger_Collision_patch: t('Charger húc trúng được nhiều người trùng nhân vật'), Defib_Fix: t('Sửa máy sốc tim không cứu được người'), Witch_Double_Startle_Fix: t('Sửa Witch bị giật mình hai lần'), Witch_Target_patch: t('Sửa Witch đuổi nhầm người'),
  command_buffer: t('Chống tràn bộ đệm lệnh của server'), l4d2_a2s_fix: t('Sửa thông tin server hiện trong danh sách Steam'), l4d2_client_inputkill_prevention: t('Chặn lỗi làm người chơi bị văng khỏi server'), l4d2_fix_changelevel: t('Sửa lỗi khi ép đổi map'),
  l4d2_fix_character_mixed: t('Sửa lẫn nhân vật khi có từ 8 người'), l4d2_getup_fixes: t('Sửa động tác đứng dậy bị lặp hoặc bị mất'), l4d2_maptankfix: t('Sửa Tank do map gọi ra'), l4d2_rescue_vehicle_multi: t('Đủ chỗ trên xe cứu hộ khi có từ 5 người'),
  l4d2_transition_info_fix: t('Sửa thông tin bị sai khi chuyển map'), l4d2_trigger_flow_fix: t('Sửa lỗi khi chơi bộ nhân vật khác với map'), l4d2_ty_saveweapons: t('Giữ vũ khí qua map khi có hơn 4 người'), l4d2_vocalizebasedmodel: t('Giọng nói khớp với nhân vật đang dùng'),
  l4d_common_lagfix: t('Giảm giật do zombie thường'), l4d_explosive_chains: t('Tính đúng người gây ra chuỗi nổ'), l4d_fix_deathfall_cam: t('Sửa camera bị khoá khi rơi vực'), l4d_heartbeat: t('Sửa tiếng tim đập và trạng thái đen trắng'), l4d_survivor_identity_fix: t('Sửa nhân vật bị đổi khi có người ra vào'),
  l4d_unreservelobby: t('Cho hơn 4 người (hoặc hơn 8) vào server từ lobby'), l4d_unrestrict_panic_battlefield: t('Cho quái đặc biệt xuất hiện trong lúc có horde'), l4d_use_priority: t('Sửa phím E bị vật gắn trên người chặn'), l4dafkfix_deadbot: t('Sửa lỗi khi bot của người đang nghỉ bị chết'),
  lfd_both_fixUpgradePack: t('Sửa lỗi hộp nâng cấp đạn'), rescue_glow: t('Hiện viền sáng cho người chờ cứu'), 'game-fixes/reservedslots': t('Giữ chỗ cho admin'), reservedslots: t('Giữ chỗ cho admin'), survivor_afk_fix: t('Sửa lỗi khi người chơi vào chế độ nghỉ'),
  witch_allow_in_safezone: t('Witch vào được phòng an toàn'), witch_prevent_target_loss: t('Witch không bỏ mục tiêu giữa chừng'), zombie_spawn_fix: t('Sửa quái đặc biệt không xuất hiện được'),
  cge_l4d2_commonregulator: t('Tăng giảm số zombie theo số người còn sống'), l4d2_max_common_spawn: t('Giữ số zombie thường không vượt giới hạn'), l4d2_score_recovery: t('Giữ thành tích khi người chơi vào lại'), l4d_CreateSurvivorBot: t('Tạo thêm bot cho người chơi thứ 5 trở đi'),
  launcher_metrics: t('Đo số liệu trong game cho tab Theo dõi'),
  l4dinfectedbots: t('Chỉnh số lượng và nhịp xuất hiện quái đặc biệt'), l4dmultislots: t('Cho chơi hơn 4 người'),
  Enhanced_Throwables: t('Bom, chai cháy phát sáng khi cầm và ném'), Tuan_l4d2_death_incap_red: t('Báo gục và chết bằng chữ đỏ trong chat'), Tuan_l4d2_health_status_glow: t('Viền sáng cho đồng đội bị thương khi cầm đồ hồi máu'), Tuan_l4d2_item_marker: t('Đánh dấu vật phẩm cho đồng đội (lệnh !ping)'),
  Tuan_l4d2_pill_adrenaline_save: t('Cứu người gục từ xa bằng thuốc hoặc adrenaline'), Tuan_l4d2_show_hud_message: t('Hiện thông báo hạ gục trên màn hình'), Tuan_l4d_incapped_weapons: t('Tự cứu và dùng thêm vũ khí khi gục'), Tuan_night_vision: t('Kính nhìn đêm'), Tuan_upgrade_ammo_pack: t('Hộp đạn cháy, đạn nổ dùng lâu dài'),
  '_[L4D2]Survivor_Legs': t('Thấy chân nhân vật khi nhìn xuống'), cannounce: t('Thông báo người vào, người ra'), drop_secondary: t('Rơi súng phụ khi chết'), fortnite_emotes_extended: t('Nhảy các điệu Fortnite'), l4d2_biletheworld: t('Bom mật và Boomer nổ dính cả người lẫn quái'),
  l4d2_dynamic_jump: t('Zombie thường biết nhảy khi đuổi'), l4d2_gun_damage_modify: t('Chỉnh sát thương từng loại súng'), l4d2_heroic_hunter: t('Hunter mang theo bom ống'), l4d2_incapped_crawling: t('Bò được khi gục'), l4d2_random_si_model: t('Quái đặc biệt đổi ngoại hình ngẫu nhiên'),
  l4d2_type_suvivors_select: t('Gõ tên trong chat để đổi nhân vật'), l4d_DynamicHostname: t('Đặt tên server'), l4d_drop: t('Vứt vũ khí đang cầm (lệnh !drop)'), l4d_gear_transfer: t('Đưa đồ cho nhau'), l4d_population_editor: t('Chỉnh loại zombie xuất hiện'), l4d_tank_showhp: t('Hiện máu Tank khi bắn'),
  laser_sight_upgrade_on_equip: t('Tự gắn laser khi nhặt súng'), level_start_heal: t('Hồi máu đầu mỗi map'), tuan_notify_member_bw: t('Báo khi có người đen trắng'), tuan_notify_member_death_incap: t('Báo khi có người gục hoặc chết'), tuan_notify_member_events: t('Báo các sự kiện khác trong trận'), tuan_notify_member_explosion: t('Báo người gây nổ'), tuan_notify_member_throwable: t('Báo khi ném bom, chai cháy'),
  l4d2_elite_si_core: t('Lõi của hệ quái Elite, các module Elite đều cần'), l4d2_elite_si_rewards: t('Thưởng máu tạm khi hạ quái Elite'),
  'admin-flatfile': t('Đọc danh sách admin'), adminhelp: t('Trợ giúp lệnh admin'), adminmenu: t('Menu admin (lệnh !admin)'), antiflood: t('Chống spam chat'), basebans: t('Cấm người chơi'), basechat: t('Lệnh chat của admin'), basecomm: t('Khoá chat, khoá mic'), basecommands: t('Lệnh cơ bản: đuổi người, đổi map'), basetriggers: t('Lệnh chat như timeleft, nextmap'),
  basevotes: t('Bỏ phiếu đuổi người, đổi map'), clientprefs: t('Nhớ tuỳ chọn của từng người chơi'), funcommands: t('Lệnh vui của admin'), funvotes: t('Bỏ phiếu vui'), l4dffannounce: t('Báo khi bắn trúng đồng đội'), nextmap: t('Quản lý map kế tiếp'), playercommands: t('Lệnh tát, giết người chơi của admin'), sounds: t('Admin phát âm thanh'),
};
const GROUPS = [
  ['own', 'user-round', t('Bạn tự thêm')], ['qol', 'sparkles', t('Tính năng thêm')], ['elite', 'skull', t('Quái Elite')], ['multiplayer-stuffs', 'users', t('Nhiều người chơi')],
  ['admin', 'shield', t('Quản trị')], ['base', 'list', t('SourceMod cơ bản')], ['game-fixes', 'wrench', t('Sửa lỗi game')], ['api', 'lock', t('Thư viện nền')], ['other', 'puzzle', t('Khác')],
];
const plugName = p => p.path.split('/').pop().replace(/\.smx$/i, '');
const groupOf = p => p.own ? 'own' : /(^|\/)l4d2_elite_si_/.test(p.path) ? 'elite' : !p.path.includes('/') ? 'base' : GROUPS.some(g => g[0] === p.path.split('/')[0]) ? p.path.split('/')[0] : 'other';

views.plugins = () => frame(t('Plugin'), () => {
  const d = need('plugins', () => api('GET', `${base()}/plugins`));
  if (!d) return wait('plugins', t('Đang đọc danh sách plugin…'));
  const q = M.q.plugins, on = d.plugins.filter(p => p.on).length;
  const tools = `<div class="tools">${find('plugins', t('Tìm plugin'))}<span class="muted">${t('%s bật, %s tắt', on, d.plugins.length - on)}</span>${btn('plug-add', '', t('Thêm plugin (.smx)'), 'primary', !!M.job, 'plus')}</div>`;
  const row = p => {
    const n = plugName(p), about = ABOUT[p.path.replace(/\.smx$/i, '')] || ABOUT[n] || '';
    return has(q, n, about) && `<div class="${p.on ? '' : 'offed'}"><span class="txt"><b>${esc(about || n)}</b>${about ? `<small>${esc(n)}</small>` : ''}</span>
      ${p.own ? btn('plug-del', p.path, t('Gỡ'), 'ghost del', false, 'trash-2') : ''}
      ${p.locked ? `<span class="muted" title="${t('Plugin khác cần cái này nên không tắt được.')}">${ic('lock')}</span>` : `<input type="checkbox" role="switch" class="sw" data-in="plug" data-id="${esc(p.path)}" data-k="plug:${esc(p.path)}" aria-label="${esc(about || n)}"${p.on ? ' checked' : ''}>`}</div>`;
  };
  const html = GROUPS.map(([key, icon, title]) => {
    const all = d.plugins.filter(p => groupOf(p) === key), rows = all.map(row).filter(Boolean);
    return rows.length ? `<details data-k="g:${key}${q ? ':q' : ''}"${q || key === 'own' || key === 'qol' ? ' open' : ''}><summary>${ic(icon)}${title}<small>${t('%s/%s đang bật', all.filter(p => p.on).length, all.length)}</small></summary><div class="list">${rows.join('')}</div></details>` : '';
  }).join('');
  return tools + (html || `<p class="muted">${t('Không có plugin nào khớp.')}</p>`);
});

// ---- Addon ----
const MAPS = [
  ['Dead Center', 'c1m1_hotel c1m2_streets c1m3_mall c1m4_atrium'], ['The Passing', 'c6m1_riverbank c6m2_bedlam c6m3_port'], ['Dark Carnival', 'c2m1_highway c2m2_fairgrounds c2m3_coaster c2m4_barns c2m5_concert'],
  ['Swamp Fever', 'c3m1_plankcountry c3m2_swamp c3m3_shantytown c3m4_plantation'], ['Hard Rain', 'c4m1_milltown_a c4m2_sugarmill_a c4m3_sugarmill_b c4m4_milltown_b c4m5_milltown_escape'], ['The Parish', 'c5m1_waterfront c5m2_park c5m3_cemetery c5m4_quarter c5m5_bridge'],
  ['No Mercy', 'c8m1_apartment c8m2_subway c8m3_sewers c8m4_interior c8m5_rooftop'], ['The Sacrifice', 'c7m1_docks c7m2_barge c7m3_port'], ['Crash Course', 'c9m1_alleys c9m2_lots'], ['Death Toll', 'c10m1_caves c10m2_drainage c10m3_ranchhouse c10m4_mainstreet c10m5_houseboat'],
  ['Dead Air', 'c11m1_greenhouse c11m2_offices c11m3_garage c11m4_terminal c11m5_runway'], ['Blood Harvest', 'c12m1_hilltop c12m2_traintunnel c12m3_bridge c12m4_barn c12m5_cornfield'], ['Cold Stream', 'c13m1_alpinecreek c13m2_southpinestream c13m3_memorialbridge c13m4_cutthroatcreek'], ['The Last Stand', 'c14m1_junkyard c14m2_lighthouse'],
].map(([n, m]) => [n, m.split(' ')]);
const mapBtn = (m, label) => btn('map', m, `<span>${esc(label ?? m)}</span>${S.servers.find(s => s.id === M.id)?.info?.map === m ? ic('gamepad-2') : ic('play')}`, 'ghost', false, '');
const jobBar = () => M.job ? `<div class="card"><p><b>${esc(M.job.title)}</b></p><div class="bar"><i style="width:${M.job.pct}%"></i></div><p class="muted">${esc(M.job.note)}</p></div>` : '';

views.addons = () => frame(t('Addon'), () => {
  const nav = `<div class="tabs" role="group" aria-label="${t('Addon')}">${[['', 'package', t('Đã cài')], ['shop', 'cloud', t('Tìm trên Workshop')]].map(([k, icon, l]) => `<button type="button" data-act="addon-tab" data-id="${k}" data-k="addon-tab:${k}" aria-pressed="${!!k === M.shop}">${ic(icon)}${l}</button>`).join('')}</div>`;
  if (M.shop) return nav + jobBar() + shop();
  const add = `<details data-k="ws" class="card"><summary>${ic('link')}${t('Thêm bằng link Workshop')}</summary><label for="ws-urls">${t('Dán link hoặc ID, mỗi dòng một cái')}</label>
    <textarea id="ws-urls" rows="3" spellcheck="false" data-in="urls" data-k="urls" placeholder="https://steamcommunity.com/sharedfiles/filedetails/?id=…">${esc(M.urls)}</textarea>
    <p class="hint">${t('Dán được cả link bộ sưu tập (collection). Người chơi cũng cần đăng ký map đó trên Workshop để vào chơi.')}</p><div class="acts">${btn('ws-add', '', t('Tải về server'), 'primary', !!M.job, 'download')}</div></details>`;
  const d = need('addons', () => srv('GET', 'addons'));
  if (!d) return nav + jobBar() + add + wait('addons', t('Đang đọc danh sách addon…'));
  const isMap = a => a.type === 'map', maps = d.addons.filter(isMap).length, q = M.q.addons;
  const list = d.addons.filter(a => (M.kind === 'all' || isMap(a) === (M.kind === 'map')) && has(q, a.name, a.displayName, ...(a.maps || []))).sort((a, b) => isMap(b) - isMap(a) || String(a.displayName || a.name).localeCompare(b.displayName || b.name));
  const tools = `<div class="tools">${find('addons', t('Tìm addon hoặc map'))}${seg('kind', M.kind, [['all', t('Tất cả %s', d.addons.length), t('Tất cả')], ['map', t('Map %s', maps), 'Map'], ['mod', t('Mod %s', d.addons.length - maps), 'Mod']])}${btn('addon-up', '', t('Tải lên file .vpk'), 'primary', !!M.job, 'upload')}</div>`;
  const old = d.addons.filter(a => a.outdated);
  const news = old.length ? `<div class="card newer"><p><b>${t('%s addon có bản mới trên Workshop', old.length)}</b></p>${btn('addon-renew', '', t('Cập nhật tất cả'), 'primary', !!M.job, 'download')}</div>` : '';
  return nav + tools + jobBar() + news + add + (list.length ? `<div class="list">` + list.map(a => `<div>${a.preview ? thumb(a.preview) : `<span class="lead">${ic(isMap(a) ? 'map' : 'package')}</span>`}<span class="txt"><b>${esc(a.displayName || a.name)}</b><small>${esc([a.name !== a.displayName && a.name, size(a.size), a.workshopId && 'Workshop ' + a.workshopId].filter(Boolean).join(', '))}</small>${a.outdated ? `<small class="late">${t('Có bản mới, cập nhật ngày %s', stamp(a.updated))}</small>` : ''}
      ${a.maps?.length ? `<span class="chips">${a.maps.map(m => mapBtn(m.name ?? m)).join('')}</span>` : ''}</span>${a.outdated ? btn('addon-renew', a.workshopId, t('Cập nhật'), '', !!M.job, 'download') : ''}${a.workshopId ? btn('ws-page', a.workshopId, t('Trang Steam'), 'ghost', false, 'external-link') : ''}${btn('addon-del', a.name, t('Xoá'), 'ghost del', false, 'trash-2')}</div>`).join('') + '</div>'
    : `<p class="muted" style="margin-top:14px">${d.addons.length ? t('Không có addon nào khớp.') : t('Server chưa có addon nào. Tải lên file .vpk, hoặc thêm từ Steam Workshop.')}</p>`);
});

// ---- Cấu hình ----
// Khoá phần đang sửa: s:<ô của server.cfg>, c:<cvar>, d:<file>|<block>|<ô>.
const SERVER = [
  {k: 'l4d_current_mode', t: 'text', l: t('Tên chế độ hiện trên danh sách server'), d: t('Chữ hiện cạnh tên server, ví dụ Coop 8 người.')},
  {k: 'z_difficulty', t: 'select', l: t('Độ khó'), o: [['Easy', t('Dễ')], ['Normal', t('Thường')], ['Hard', t('Khó')], ['Impossible', t('Chuyên gia')]]},
  {k: 'friendly_fire', l: t('Bắn trúng đồng đội mất máu'), d: t('Tắt để đạn không gây sát thương lên đồng đội.')},
  {k: 'sv_consistency', l: t('Bắt buộc file game giống server'), d: t('Bật để chặn người chơi sửa model, âm thanh. Tắt nếu bạn bè dùng mod.')},
  {k: 'sv_gametypes', t: 'text', l: t('Chế độ chơi cho phép'), d: t('Cách nhau bằng dấu phẩy, ví dụ coop,realism,survival.')},
  {k: 'sv_region', t: 'number', l: t('Khu vực'), d: t('Châu Á là 4, toàn thế giới là 255.')},
  {k: 'sv_tags', t: 'text', l: t('Thẻ tìm kiếm'), d: t('Giúp người khác tìm thấy server, cách nhau bằng dấu phẩy.')},
  {k: 'sv_search_key', t: 'text', l: t('Khoá tìm lobby'), d: t('Người chơi đặt cùng khoá này thì lobby sẽ vào đúng server của bạn.')},
  {k: 'sv_contact', t: 'text', l: t('Liên hệ chủ server'), d: t('Email hoặc link nhóm. Mọi người đều xem được.')},
];
const SECTIONS = [['server', 'server', t('Cơ bản')], ['maps', 'map', t('Đổi map')], ['slots', 'users', t('Số người chơi')], ['bots', 'skull', t('Quái đặc biệt')], ['elite', 'flame', t('Quái Elite')],
  ['damage', 'crosshair', t('Sát thương')], ['notify', 'bell', t('Thông báo')], ['incapped', 'heart-pulse', t('Khi bị gục')], ['people', 'shield', t('Quản trị và cấm')], ['all', 'list', t('Tất cả')]];
const SI = {smoker: 'Smoker', boomer: 'Boomer', hunter: 'Hunter', spitter: 'Spitter', jockey: 'Jockey', charger: 'Charger', tank: 'Tank'};
const LABEL = {}; // khoá -> field, để hộp xem lại ghi đúng tên ô
const csv = v => String(v || '').split(',').map(x => x.trim()).filter(Boolean);
const NUM = /^-?\d+(\.\d+)?$/;
const isOn = v => !!parseFloat(v);

const cvarMap = () => M.data.cvars && (M.data.cvarMap ||= Object.fromEntries(M.data.cvars.cvars.flatMap(p => p.cvars.map(c => [c.name, c.value]))));
function current(key) {
  const [kind, name] = [key[0], key.slice(2)];
  const [file, block, item] = name.split('|');
  const v = kind === 's' ? M.data.servercfg?.config[name] : kind === 'd' ? M.data.data?.files.find(f => f.name === file)?.values[block]?.[item] : cvarMap()?.[name];
  return String(v ?? '') !== '' ? String(v) : kind === 'c' ? String(CONFIG.defaults[name] ?? '') : '';
}
const value = key => M.edits[key] ?? current(key);
const wrong = key => LABEL[key]?.t === 'number' && M.edits[key] !== undefined && !NUM.test(M.edits[key]);
function setEdit(key, v) {
  if (v === current(key) || (v === '0' && LABEL[key] && !LABEL[key].t && !isOn(current(key)))) delete M.edits[key]; else M.edits[key] = v;
}
const shown = (key, v) => {
  const f = LABEL[key];
  if (!f?.t) return isOn(v) ? t('Bật') : t('Tắt');
  if (f.t === 'multi-checkbox') return f.o.filter(o => v & o[0]).map(o => tr(o[1])).join(', ') || t('(trống)');
  if (f.t === 'csv-checkbox') return csv(v).map(x => tr(f.o.find(o => o[0] === x || o.slice(2).includes(x))?.[1] ?? x)).join(', ') || t('(trống)');
  return tr(f.o?.find(o => o[0] === v)?.[1] ?? v) || t('(trống)');
};
function control(f, key) {
  const v = value(key), at = `data-in="edit" data-id="${esc(key)}" data-k="e:${esc(key)}"`, name = `aria-label="${etr(f.l)}"`;
  if (!f.t) return `<input type="checkbox" role="switch" class="sw" ${at} ${name}${isOn(v) ? ' checked' : ''}>`;
  if (f.t === 'select' || f.t === 'radio') return `<select ${at} ${name}>${f.o.some(o => o[0] === v) ? '' : `<option value="${esc(v)}" selected>${esc(v) || '–'}</option>`}${f.o.map(o => `<option value="${esc(o[0])}"${o[0] === v ? ' selected' : ''}>${etr(o[1])}</option>`).join('')}</select>`;
  if (f.t === 'multi-checkbox' || f.t === 'csv-checkbox') {
    const list = csv(v);
    return `<div class="checks" role="group" ${name}>${f.o.map((o, i) => `<label><input type="checkbox" data-in="${f.t === 'multi-checkbox' ? 'bit' : 'csv'}" data-id="${esc(key)}" data-n="${i}" data-k="e:${esc(key)}:${i}"${(f.t === 'multi-checkbox' ? v & o[0] : list.some(x => x === o[0] || o.slice(2).includes(x))) ? ' checked' : ''}>${etr(o[1])}</label>`).join('')}</div>`;
  }
  return `<input type="text"${f.t === 'number' ? ' inputmode="decimal"' : ''} spellcheck="false" ${at} ${name} value="${esc(v)}"${wrong(key) ? ' aria-invalid="true"' : ''}>`;
}
function field(f, kind = 'c:') {
  const key = kind + f.k;
  LABEL[key] = f;
  if (!has(M.q.config, tr(f.l), f.l, f.d && tr(f.d), f.k)) return '';
  const row = !f.t;
  return `<div class="f${key in M.edits ? ' dirty' : ''}"><div><label>${etr(f.l)}</label>${row ? control(f, key) : ''}</div>${row ? '' : control(f, key)}${wrong(key) ? `<p class="error">${t('Ô này chỉ nhận số.')}</p>` : ''}${f.d ? `<p class="hint">${etr(f.d)}</p>` : ''}${kind === 's:' ? '' : `<code>${esc(f.k)}</code>`}</div>`;
}
const fields = (list, kind, title) => { const h = list.map(f => field(f, kind)).join(''); return h && (title ? `<h2>${title}</h2>` : '') + `<div class="fields">${h}</div>`; };
const none = html => html || `<p class="muted">${t('Không có ô nào khớp.')}</p>`;

const sections = {
  server() {
    if (!need('servercfg', () => srv('GET', 'servercfg'))) return wait('servercfg', t('Đang đọc cấu hình…'));
    return none(fields(SERVER, 's:')) + `<h2>${t('Ngay trong trận')}</h2><div class="fields"><div class="f"><div><label for="maxp">${t('Số người tối đa')}</label></div>
      <div class="inline"><input id="maxp" type="text" inputmode="numeric" data-in="maxp" data-k="maxp" value="${esc(M.maxp ?? S.servers.find(s => s.id === M.id)?.info?.max_players ?? '')}">${btn('maxp', '', t('Áp dụng'), '', false, 'check')}</div>
      <p class="hint">${t('Từ 1 đến 32. Áp dụng ngay và được giữ lại sau khi khởi động lại.')}</p></div>
      <div class="f"><div><label>${t('Lấy cấu hình đang chạy')}</label></div><div class="inline">${btn('live', '', t('Đọc từ server'), '', false, 'refresh-cw')}</div><p class="hint">${t('Điền các ô phía trên bằng giá trị server đang dùng, rồi bạn bấm Lưu để giữ lại.')}</p></div></div>`;
  },
  maps() {
    need('addons', () => srv('GET', 'addons'));
    const q = M.q.config, mine = (M.data.addons?.addons || []).filter(a => a.maps?.length);
    const box = (title, list) => { const m = list.filter(x => has(q, title, x)); return m.length ? `<article><h3>${esc(title)}</h3>${m.map(x => mapBtn(x)).join('')}</article>` : ''; };
    const own = mine.map(a => box(a.displayName || a.name, a.maps.map(m => m.name ?? m))).join('');
    return `<p class="muted" style="margin-bottom:16px">${t('Bấm vào một map để đổi ngay. Người đang chơi được đưa sang map mới.')}</p>` + (own ? `<h2>${t('Map tải thêm')}</h2><div class="maps">${own}</div>` : '') + `<h2>${t('Map có sẵn')}</h2><div class="maps">${MAPS.map(([n, m]) => box(n, m)).join('')}</div>`;
  },
  slots: () => none(fields(CONFIG.slots)),
  bots() {
    const d = need('data', () => srv('GET', 'data'));
    let data = wait('data', t('Đang đọc cấu hình…'));
    if (d && !d.files.length) data = `<p class="muted">${t('Server chưa có file cấu hình bot nào.')}</p>`;
    else if (d) {
      const f = d.files.find(x => x.name === M.file) || d.files[0], b = f.blocks.includes(M.block) ? M.block : f.blocks[0];
      M.file = f.name; M.block = b;
      const opt = (kind, list, now, text) => `<select data-in="${kind}" data-k="${kind}" aria-label="${kind === 'file' ? t('Chế độ chơi') : t('Số người')}">${list.map(x => `<option value="${esc(x)}"${x === now ? ' selected' : ''}>${esc(text(x))}</option>`).join('')}</select>`;
      data = `<div class="tools">${opt('file', d.files.map(x => x.name), f.name, x => x.replace(/\.cfg$/, ''))}${opt('block', f.blocks, b, x => /^\d+$/.test(x) ? t('%s người chơi', x) : x === 'default' ? t('Mặc định') : x)}
          <label class="tick"><input type="checkbox" data-in="reload" data-k="reload"${M.reload ? ' checked' : ''}>${t('Áp dụng ngay sau khi lưu')}</label></div>` + fields(CONFIG.botData, `d:${f.name}|${b}|`);
    }
    return fields(CONFIG.bots) + `<h2>${t('Số lượng và nhịp xuất hiện')}</h2>` + data;
  },
  elite() {
    const pick = M.q.config ? Object.keys(CONFIG.eliteTypes) : [M.elite], all = [];
    if (M.q.config || M.elite === 'general') all.push(fields(CONFIG.elite, 'c:', M.q.config && t('Chung')));
    for (const k of pick) { const e = CONFIG.eliteTypes[k]; if (e) all.push(e.reward ? fields([e.reward], 'c:', t('Thưởng khi hạ %s', SI[k])) : '', ...e.sections.map(([title, list]) => fields(list, 'c:', etr(title)))); }
    return (M.q.config ? '' : `<div class="tools">${seg('elite', M.elite, [['general', t('Chung'), t('Chung')], ...Object.keys(CONFIG.eliteTypes).map(k => [k, SI[k], SI[k]])])}</div>`) + none(all.join(''));
  },
  damage() {
    const rows = CONFIG.weapons.filter(w => has(M.q.config, w[1], w[0]));
    return fields([{k: 'l4d_gun_damage_modify_enable', l: 'Bật chỉnh sát thương', d: 'Tính năng chỉnh sát thương.'}]) + `<p class="muted" style="margin:16px 0">${t('Mỗi số là hệ số nhân: 1 là như thường, 2 là gấp đôi, 0 là không gây sát thương, -1 là để game tự tính.')}</p>
      <div class="card scroll"><table class="dmg"><thead><tr><th>${t('Súng')}</th>${CONFIG.targets.map(x => `<th>${etr(x[1])}</th>`).join('')}</tr></thead><tbody>${rows.map(w => `<tr><td>${esc(w[1])}</td>${CONFIG.targets.map(x => {
        const key = `c:l4d_${w[0]}_damage_${x[0]}`; LABEL[key] = {k: key.slice(2), t: 'number', l: `${w[1]}, ${tr(x[1])}`};
        return `<td class="${key in M.edits ? 'dirty' : ''}">${control(LABEL[key], key)}</td>`;
      }).join('')}</tr>`).join('')}</tbody></table></div>`;
  },
  notify: () => none(fields(CONFIG.notify)),
  incapped: () => none([t('Chung'), t('Tự cứu và hồi máu'), t('Vũ khí')].map((n, i) => fields(CONFIG.incapped[i], 'c:', n)).join('')),
  all() {
    const q = M.q.config;
    let left = 150;
    const html = M.data.cvars.cvars.map(p => {
      const list = p.cvars.filter(c => has(q, c.name, c.desc, p.plugin)), show = q ? list.slice(0, Math.max(0, left)) : M.open === p.path ? list : [];
      left -= show.length;
      return list.length ? `<div><span class="txt"><b>${esc(p.plugin)}</b><small>${t('%s ô', list.length)}</small>${show.length ? `<dl class="cv">${show.map(c => `<dt><code>${esc(c.name)}</code></dt><dd>${esc(c.value) || '–'}</dd>`).join('')}</dl>` : ''}</span>
        ${q ? '' : btn('open', p.path, M.open === p.path ? t('Ẩn') : t('Xem'), 'ghost', false, M.open === p.path ? '' : 'search')}${btn('raw', p.plugin, t('Sửa file'), '', false, 'pencil')}</div>` : '';
    }).join('');
    return `<p class="muted" style="margin-bottom:16px">${t('Mọi file cấu hình plugin trên server. Dành cho người đã biết mình cần sửa ô nào.')}</p>` + (html ? `<div class="list top">${html}</div>` : none(''));
  },
  people() {
    const d = need('people', () => srv('GET', 'people'));
    if (!d) return wait('people', t('Đang đọc danh sách…'));
    const box = (k, title, hint) => `<section class="card"><h2><label for="ids-${k}">${title}</label></h2><p class="muted">${hint}</p><textarea id="ids-${k}" class="ids" rows="7" spellcheck="false" data-in="people" data-id="${k}" data-k="people:${k}" placeholder="STEAM_1:0:12345678">${esc(M.people[k] ?? (d[k] || []).join('\n'))}</textarea></section>`;
    return box('admins', t('Quản trị viên'), t('Dùng được lệnh quản trị trong game: đuổi, cấm, đổi map. Chỉ thêm người bạn tin.')) + box('bans', t('Người bị cấm'), t('Không vào được server nữa. Xoá khỏi danh sách là bỏ cấm.')) +
      `<p class="hint about">${t('Mỗi dòng một người. Nhận SteamID dạng STEAM_1:0:123, [U:1:123] hoặc 17 số, và link steamcommunity.com/profiles.')}</p><div class="acts">${btn('people', '', t('Lưu danh sách'), 'primary', !Object.keys(M.people).length, 'save')}</div>`;
  },
};

views.config = () => frame(t('Cấu hình server'), () => {
  const nav = `<div class="tabs" role="group" aria-label="${t('Nhóm cấu hình')}">${SECTIONS.map(([k, icon, l]) => `<button type="button" data-act="tab" data-id="${k}" data-k="tab:${k}" aria-pressed="${k === M.tab}">${ic(icon)}${l}</button>`).join('')}</div>`;
  const ready = ['server', 'maps', 'people'].includes(M.tab) || need('cvars', () => srv('GET', 'cvars'));
  const n = Object.keys(M.edits).length, bad = Object.keys(M.edits).some(wrong);
  return nav + (M.tab === 'people' ? '' : `<div class="tools">${find('config', M.tab === 'maps' ? t('Tìm map') : t('Tìm ô cấu hình'))}</div>`) + (ready ? sections[M.tab]() : wait('cvars', t('Đang đọc cấu hình…'))) +
    (n ? `<div class="savebar"><b>${t('%s ô đã sửa, chưa lưu', n)}</b>${btn('undo', '', t('Bỏ sửa'), 'ghost', false, 'undo-2')}${btn('save', '', t('Xem lại và lưu'), 'primary', bad, 'save')}</div>` : '');
});

async function save(edits) {
  const s = {}, c = {}, d = {};
  for (const [key, v] of Object.entries(edits)) {
    if (key[0] === 's') s[key.slice(2)] = v;
    else if (key[0] === 'c') c[key.slice(2)] = v;
    else { const [file, block, k] = key.slice(2).split('|'); ((d[file + '|' + block] ||= {file, block, changes: {}}).changes)[k] = v; }
  }
  const m = M, done = kind => { for (const k in edits) if (k.startsWith(kind) && m.edits[k] === edits[k]) delete m.edits[k]; };
  if (Object.keys(s).length) { await srv('POST', 'servercfg', {config: s}); done('s:'); forget('servercfg'); }
  if (Object.keys(c).length) {
    const r = await srv('POST', 'cvars', {cvars: c});
    done('c:'); forget('cvars', 'cvarMap');
    if (r.rejected?.length) throw new Error(t('Server không nhận các ô: %s', r.rejected.join(', ')));
  }
  for (const x of Object.values(d)) {
    await srv('POST', 'data', {...x, reload: m.reload});
    done(`d:${x.file}|${x.block}|`); forget('data');
  }
}

// ---- Nút bấm ----
// Hộp chọn file của Windows; trả null khi người dùng bấm Huỷ.
const pickFile = accept => new Promise(ok => {
  const i = Object.assign(document.createElement('input'), {type: 'file', accept});
  i.onchange = () => ok(i.files[0] || null); i.oncancel = () => ok(null); i.click();
});
// fetch không báo tiến độ tải lên nên dùng XHR.
const upload = (path, file, onpct) => new Promise((ok, no) => {
  const x = new XMLHttpRequest();
  x.open('POST', path);
  x.upload.onprogress = e => e.lengthComputable && onpct(e.loaded / e.total * 100, e.loaded);
  x.onerror = () => no(new Error(t('Tải lên bị đứt giữa chừng, hãy thử lại.')));
  x.onload = () => { let j = {}; try { j = JSON.parse(x.responseText); } catch {} x.status < 300 ? ok(j) : no(new Error(cap(tr(j.error || 'Tải lên bị đứt giữa chừng, hãy thử lại.')))); };
  x.send(file);
});
async function withJob(title, run) {
  const m = M, set = (pct, note) => { m.job = {title: m.job?.title ?? title, pct: pct == null ? m.job?.pct ?? 0 : Math.min(100, pct).toFixed(1), note: note ?? m.job?.note ?? ''}; render(); };
  m.job = {title, pct: 0, note: ''}; render();
  try { return await run(set, m); } finally { m.job = null; render(); }
}
// Server báo tiến độ Workshop bằng từng dòng JSON; dòng cuối là {maps} hoặc {error}.
async function workshop(urls, set) {
  const r = await fetch(`${base()}/workshop`, {method: 'POST', body: JSON.stringify({urls})});
  if (!r.ok || !r.body) throw new Error(cap(tr((await r.json().catch(() => ({}))).error || 'Server báo lỗi.')));
  const read = r.body.pipeThrough(new TextDecoderStream()).getReader();
  let buf = '', end = null;
  for (;;) {
    const {value: chunk, done} = await read.read();
    if (done) break;
    buf += chunk;
    for (let i; (i = buf.indexOf('\n')) >= 0; buf = buf.slice(i + 1)) {
      const j = JSON.parse(buf.slice(0, i));
      if (j.error || j.maps) { end = j; continue; }
      set(j.size ? (j.done || 0) / j.size * 100 : 0, `${t('%s/%s: %s', j.index, j.total, j.title)}${j.size ? `, ${size(j.done || 0)} / ${size(j.size)}` : ''}`);
    }
  }
  if (!end?.maps) throw new Error(end?.error ? cap(tr(end.error)) : t('Tải từ Workshop bị đứt giữa chừng, hãy thử lại.'));
  return end;
}
let rawPlugin = '';
Object.assign(acts, {
  go(tab) { location.hash = '#' + tab; },
  again(key) { forget(key); render(); },
  tab(k) { M.tab = k; M.q.config = ''; render(); },
  kind(k) { M.kind = k; render(); },
  elite(k) { M.elite = k; render(); },
  open(p) { M.open = M.open === p ? '' : p; render(); },
  undo() { M.edits = {}; render(); },
  async people() {
    const m = M, sent = m.people;
    m.data.people = await srv('POST', 'people', sent);
    if (m.people === sent) m.people = {};
    toast(t('Đã lưu danh sách.'));
  },
  async 'plug-add'() {
    const f = await pickFile('.smx');
    if (!f) return;
    const path = base();
    confirmBox({title: t('Thêm plugin %s?', f.name), body: `<p>${t('Plugin chạy với toàn quyền trên server game. Chỉ thêm file từ nguồn bạn tin.')}</p><p>${t('Nếu plugin cần file kèm theo (gamedata, bản dịch), app này chưa thêm được các file đó.')}</p>`, go: t('Thêm plugin'), done: t('Đã thêm plugin.'),
      run: async () => { await api('POST', `${path}/plugins?name=${encodeURIComponent(f.name)}`, f); forget('plugins'); M.stale = true; render(); }});
  },
  'plug-del': p => confirmBox({title: t('Gỡ plugin %s?', p.split('/').pop()), danger: true, body: `<p>${t('File plugin sẽ bị xoá khỏi server.')}</p>`, go: t('Gỡ plugin'), done: t('Đã gỡ plugin.'),
    run: async () => { await api('DELETE', `${base()}/plugins?path=${encodeURIComponent(p)}`); forget('plugins'); M.stale = true; render(); }}),
  async 'addon-up'() {
    const f = await pickFile('.vpk');
    if (!f) return;
    await withJob(t('Đang tải lên %s', f.name), async (set, m) => {
      await upload(`/api/servers/${m.id}/addons?name=${encodeURIComponent(f.name)}`, f, (pct, n) => set(pct, `${size(n)} / ${size(f.size)}`));
      forget('addons'); toast(t('Đã tải lên. Map mới dùng được sau khi server đổi map hoặc khởi động lại.'));
    });
  },
  'addon-del': n => confirmBox({title: t('Xoá addon này?'), danger: true, body: `<p>${t('File <strong>%s</strong> sẽ bị xoá khỏi server. Muốn dùng lại thì phải tải lên lại.', esc(n))}</p>`, go: t('Xoá addon'), done: t('Đã xoá addon.'),
    run: async () => { await srv('DELETE', `addons/${encodeURIComponent(n)}`); forget('addons'); render(); }}),
  async 'ws-add'() {
    const urls = M.urls.split(/[\s,]+/).filter(Boolean);
    if (!urls.length) throw new Error(t('Dán ít nhất một link Workshop.'));
    const r = await api('POST', '/api/workshop/resolve', {urls}), items = r.items || [];
    if (!items.length) throw new Error(t('Không tìm thấy addon nào từ các link này.'));
    confirmBox({title: t('Tải %s addon về server?', items.length), body: `<div class="diff">${items.map(i => `<div><b>${esc(i.title || i.id)}</b><span class="muted">${i.fileSize ? size(+i.fileSize) : esc(i.id)}</span></div>`).join('')}</div>`, go: t('Tải về server'),
      run: async () => {
        withJob(t('Đang tải từ Workshop'), async (set, m) => { const x = await workshop(urls, set); m.urls = ''; forget('addons'); toast(x.maps?.length ? t('Đã tải xong, có %s map mới.', x.maps.length) : t('Đã tải xong.')); }).catch(e => { forget('addons'); toast(e.message); });
      }});
  },
  map: m => confirmBox({title: t('Đổi sang %s?', m), body: `<p>${t('Người đang chơi sẽ được đưa sang map mới ngay.')}</p>`, go: t('Đổi map'), done: t('Đang đổi map.'), run: async () => { await srv('POST', 'map', {map: m}); M.stale = false; }}),
  async maxp() {
    const n = +(M.maxp ?? $('maxp').value);
    if (!Number.isInteger(n) || n < 1 || n > 32) throw new Error(t('Nhập số từ 1 đến 32.'));
    await srv('POST', 'maxplayers', {count: n}); toast(t('Đã áp dụng.'));
  },
  async live() {
    const r = await srv('GET', 'servercfg/live');
    if (!Object.keys(r.config).length) throw new Error(t('Không đọc được từ server. Xem game có đang chạy không rồi thử lại.'));
    let n = 0;
    for (const f of SERVER) if (r.config[f.k] != null && String(r.config[f.k]) !== '') { LABEL['s:' + f.k] = f; const was = value('s:' + f.k); setEdit('s:' + f.k, String(r.config[f.k])); n += was !== value('s:' + f.k); }
    render(); toast(n ? t('Đã điền %s ô theo server đang chạy.', n) : t('Các ô đã giống server đang chạy.'));
  },
  save() {
    const edits = {...M.edits};
    confirmBox({title: t('Lưu thay đổi?'), go: t('Lưu'), done: t('Đã lưu.'), run: () => save(edits).finally(render),
      body: `<div class="diff">${Object.entries(edits).map(([k, v]) => `<div><b>${etr(LABEL[k]?.l ?? k)}</b><s>${esc(shown(k, current(k)))}</s> → ${esc(shown(k, v))}</div>`).join('')}</div>`});
  },
  async raw(p) {
    const r = await srv('GET', 'cvars/raw?plugin=' + encodeURIComponent(p));
    rawPlugin = p; $('raw-title').textContent = p; $('raw-text').value = r.content; $('dlg-raw').querySelector('.error').textContent = '';
    $('dlg-raw').showModal();
  },
  async 'raw-save'() {
    try { await srv('POST', 'cvars/raw', {plugin: rawPlugin, content: $('raw-text').value}); }
    catch (e) { $('dlg-raw').querySelector('.error').textContent = e.message; return; }
    forget('cvars', 'cvarMap'); $('dlg-raw').close(); toast(t('Đã lưu file. Server dùng cấu hình mới khi đổi map.')); render();
  },
});
const restart = acts.restart;
acts.restart = id => { restart(id); const run = ask.run; ask.run = async x => { await run(x); if (M.id === id) M.stale = false; }; };

document.addEventListener('input', async e => {
  const el = e.target, {in: kind, id} = el.dataset;
  if (!kind) return;
  if (kind === 'q') M.q[id] = el.value;
  else if (kind === 'urls' || kind === 'cmd') { M[kind] = el.value; return; }
  else if (kind === 'people') M.people = {...M.people, [id]: el.value};
  else if (kind === 'ws') return shopSet(id, el.value);
  else if (kind === 'maxp') M.maxp = el.value;
  else if (kind === 'reload') M.reload = el.checked;
  else if (kind === 'file' || kind === 'block') M[kind] = el.value;
  else if (kind === 'server') {
    if ((Object.keys(M.edits).length || Object.keys(M.people).length) && !confirm(t('Bỏ các ô đã sửa mà chưa lưu?'))) { el.value = M.id; return; }
    M = fresh(el.value);
  } else if (kind === 'edit') setEdit(id, el.type === 'checkbox' ? (el.checked ? '1' : '0') : LABEL[id].t === 'number' ? el.value.trim().replace(',', '.') : el.value);
  else if (kind === 'bit') { const bit = +LABEL[id].o[el.dataset.n][0], v = +value(id) || 0; setEdit(id, String(el.checked ? v | bit : v & ~bit)); }
  else if (kind === 'csv') {
    const o = LABEL[id].o[el.dataset.n], rest = csv(value(id)).filter(x => x !== o[0] && !o.slice(2).includes(x)); // giữ nguyên giá trị lạ
    setEdit(id, [...rest, ...(el.checked ? [o[0]] : [])].join(','));
  } else if (kind === 'plug') return togglePlugin(id, el);
  render();
});
async function togglePlugin(path, el) {
  const p = M.data.plugins.plugins.find(x => x.path === path), on = el.checked, m = M;
  const set = async () => { await api('POST', `/api/servers/${m.id}/plugins/switch`, {path, on}); p.on = on; m.stale = true; render(); };
  if (!on && plugName(p) === 'l4d2_elite_si_core') {
    el.checked = true;
    return confirmBox({title: t('Tắt lõi quái Elite?'), body: `<p>${t('Mọi module quái Elite đều cần plugin này và sẽ ngừng chạy theo.')}</p>`, go: t('Tắt'), done: t('Đã tắt.'), run: set});
  }
  el.disabled = true;
  try { await set(); } catch (e) { el.checked = !on; toast(e.message); }
  el.disabled = false;
}
addEventListener('beforeunload', e => { if (Object.keys(M.edits).length || Object.keys(M.people).length) e.preventDefault(); });
