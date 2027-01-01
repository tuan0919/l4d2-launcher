// Gộp các icon Lucide (giấy phép ISC) mà giao diện dùng thành internal/app/ui/icons.svg.
//   npm pack lucide-static   (giải nén ra một thư mục riêng)
//   node tools/icons.mjs <thư mục package/icons>
import fs from 'node:fs';
import path from 'node:path';
import {fileURLToPath} from 'node:url';

const ui = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..', 'internal', 'app', 'ui');
const from = process.argv[2];
const names = `server rocket user-round puzzle package sliders-horizontal plus play terminal layout-dashboard rotate-cw download power trash-2
file-text copy external-link log-out sun moon monitor languages wallet key-round search upload map check x triangle-alert info flame
clock users map-pin cpu gamepad-2 shield wrench sparkles save undo-2 link skull bell crosshair bot heart-pulse history lock
refresh-cw globe swords hard-drive library list pencil circle-check circle-x circle-dot tag hourglass credit-card cloud`.split(/\s+/);
const out = names.map(n => {
  const svg = fs.readFileSync(path.join(from, n + '.svg'), 'utf8');
  return `<symbol id="${n}" viewBox="0 0 24 24">${svg.slice(svg.indexOf('>', svg.indexOf('<svg')) + 1, svg.lastIndexOf('</svg>')).replace(/\s*\n\s*/g, '')}</symbol>`;
});
fs.writeFileSync(path.join(ui, 'icons.svg'), `<svg xmlns="http://www.w3.org/2000/svg">\n${out.join('\n')}\n</svg>\n`);
console.log(`${names.length} icon`);
