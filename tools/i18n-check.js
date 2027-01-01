// Kiểm tra mọi chuỗi tiếng Việt đều có bản tiếng Anh. internal/app/i18n_test.go gọi file này, đưa {chuỗi: nơi dùng} qua stdin.
const fs = require('fs'), vm = require('vm'), path = require('path');
const ui = path.join(__dirname, '..', 'internal', 'app', 'ui'), read = f => fs.readFileSync(path.join(ui, f), 'utf8');
const ctx = vm.createContext({});
// Nạp cả i18n.js để câu trong config-data.js được dò theo mẫu %s, đúng như khi app chạy.
Object.assign(ctx, {PREFS: {lang: 'en'}, document: {documentElement: {dataset: {}}}, matchMedia: () => ({addEventListener() {}})});
const {EN, whole} = vm.runInContext(`${read('en.js')}\n${read('en-config.js')}\n${read('i18n.js')}\n;({EN, whole})`, ctx);
const used = JSON.parse(fs.readFileSync(0, 'utf8')), bad = [];
const VI = /[À-ỹĐđ]/;
(function walk(v, at) {
  if (typeof v === 'string') { if (VI.test(v)) used[v] ??= at; }
  else if (v && typeof v === 'object') for (const k in v) walk(v[k], at);
})(vm.runInContext(`${read('config-data.js')}\n;CONFIG`, ctx), 'config-data.js');
const holes = s => (s.match(/%(?:\.\d+f|[sdvqw])/g) || []).length;
for (const [s, at] of Object.entries(used)) {
  if (EN[s] == null && at === 'config-data.js') { if (whole(s) == null || VI.test(whole(s))) bad.push(`${at}: chưa dịch: ${s}`); }
  else if (EN[s] == null) bad.push(`${at}: chưa dịch: ${s}`);
  else if (holes(s) !== holes(EN[s])) bad.push(`${at}: lệch số %s: ${s}`);
  else if (VI.test(EN[s].replace(/đ\b|Tiếng Việt/g, '')) && s === EN[s]) bad.push(`${at}: vẫn là tiếng Việt: ${s}`);
}
if (bad.length) { console.log(bad.join('\n')); process.exitCode = 1; }
