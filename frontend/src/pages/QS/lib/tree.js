/* Cây hạng mục - port nguyên văn PUB/app.js:91-103 (TREE, nodeName), 1323-1327 (nodeCount, customGroups),
   sanpham.js:960 (spNodeCodeOf_). Đọc S.* của bản gốc thành tham số. */
import { qbNorm_ } from './format.js'

/* cây hạng mục (mã, tên, cấp) */
export const TREE=[
  ['1','Tư vấn dự án',1],['1.1','Tư vấn quản lý dự án',2],
  ['2','Tư vấn thiết kế',1],['2.1','Tư vấn thiết kế kiến trúc',2],['2.2','Tư vấn thiết kế nội thất',2],
  ['2.3','Tư vấn thiết kế kết cấu',2],['2.4','Tư vấn thiết kế MEP',2],
  ['3','Xây dựng',1],['3.1','Phần thô',2],['3.2','Phần hoàn thiện cơ bản',2],
  ['3.2.1','Thạch cao',3],['3.2.2','Sơn nước',3],['3.2.3','Xây tô',3],['3.2.4','Ốp lát',3],
  ['3.2.5','Thiết bị vệ sinh',3],['3.2.6','Thiết bị điện',3],['3.2.6.1','Thiết bị đèn',4],
  ['3.2.6.2','Công tắc - ổ cắm',4],['3.2.6.3','CB - tủ điện',4],['3.2.7','Điện lạnh',3],['3.2.8','Cửa',3],
  ['3.2.8.1','Cửa ngoại thất',4],['3.2.8.2','Cửa nội thất',4],
  ['4','Hoàn thiện nội thất',1],['4.1','Nội thất liền tường',2],['4.2','Nội thất rời',2],
  ['4.3','Rèm cửa',2],['4.4','Đồ trang trí',2],['5','Bảo dưỡng',1],['X','Thêm hạng mục',1]
];
// Đề mục mặc định của Bóc tách (S.node, app.js:84)
export const DEFAULT_NODE='3.2.6.1';
/* Đề mục đã gộp: "Sơn test" 3.2.2.1 nhập vào "Sơn nước" 3.2.2. Mã cũ còn nhớ ở trình duyệt / dòng chưa chuyển / phiên bản báo giá đã chốt
   đọc như 3.2.2; "muc" cũ của SP đọc như "Sơn nước" */
export function chuanNode_(code){ return String(code||'').trim()==='3.2.2.1'?'3.2.2':code; }
export function chuanMuc_(muc){ return /^sơn (nước )?test$/i.test(String(muc||'').trim())?'Sơn nước':muc; }
export function nodeName(code){ code=chuanNode_(code); for(var i=0;i<TREE.length;i++) if(TREE[i][0]===code) return TREE[i][1]; return code; }
// số dòng của 1 đề mục (kể cả đề mục con)
export function nodeCount(lines, code){
  return (lines||[]).filter(function(l){ return l.nhom===code || String(l.nhom||'').indexOf(code+'.')===0; }).length;
}
// hạng mục tự tạo của dự án (cur.nhomTuTao = 'A|B')
export function customGroups(cur){ return (cur&&cur.nhomTuTao)?String(cur.nhomTuTao).split('|').map(function(s){return s.trim();}).filter(Boolean):[]; }
/* Ngành Công tắc - ổ cắm (ct): hạng mục CB / Aptomat và tủ điện nằm ở đề mục riêng 3.2.6.3 "CB - tủ điện", còn lại ở 3.2.6.2.
   Vẫn là ngành ct (bộ thông số, file mẫu, bộ lọc của ct); chỉ khác đề mục */
export const CT_NODE='3.2.6.2', CT_CB_NODE='3.2.6.3';
var CT_CB_HM=['thiet bi dong cat','tu dien / vo tu dien'];
export function ctCbHm_(hm){ return CT_CB_HM.indexOf(qbNorm_(hm).replace(/\s+/g,' ').trim())>=0; }
export function ctNodeOf_(hm){ return ctCbHm_(hm)?CT_CB_NODE:CT_NODE; }
export function ctMucOf_(hm){ return nodeName(ctNodeOf_(hm)); }
// sản phẩm -> node cây đề mục qua "muc" (vd "Thiết bị đèn" -> 3.2.6.1); SP ct mang muc "Công tắc - ổ cắm" / "CB - tủ điện" (có thể còn muc cũ)
// -> đề mục theo hạng mục: CB ở 3.2.6.3, còn lại 3.2.6.2
/* Ngành Cửa nội thất (cua, cua-spec.js): 2 hạng mục "Cửa nội thất" / "Phụ kiện cửa", cả hai ở đề mục 3.2.8.2 */
export const CUA_NG='cua', CUA_NODE='3.2.8.2';
var CUA_HM=['cua noi that','phu kien cua'];
export function cuaHm_(hm){ return CUA_HM.indexOf(qbNorm_(hm).replace(/\s+/g,' ').trim())>=0; }
// -> SP cua (theo ngành, hoặc hạng mục cửa khi chưa ghi đề mục) mang muc trống / "Cửa" / "Cửa nội thất" về 3.2.8.2
export function spNodeCodeOf_(p){ var muc=chuanMuc_((p&&p.muc)||'');
  if(p&&p.nganh==='ct'&&(muc===nodeName(CT_NODE)||muc===nodeName(CT_CB_NODE))) return ctNodeOf_(p.hangMuc);
  if(p&&(p.nganh===CUA_NG||(!muc&&cuaHm_(p.hangMuc)))&&(!muc||muc===nodeName('3.2.8')||muc===nodeName(CUA_NODE))) return CUA_NODE;
  for(var i=0;i<TREE.length;i++){ if(TREE[i][1]===muc) return TREE[i][0]; } return ''; }
// node đầu tiên của cây (bỏ 'X') qua được ok(code): ưu tiên node có dòng ghi đúng mã, rồi node có dòng (kể cả con), không có dòng thì
// node đầu tiên qua được ok; không node nào qua: ''. lines nên là dòng xem được (dùng khi node đang chọn bị ẩn theo quyền hạng mục)
export function firstNodeOk_(ok, lines){
  var cs=TREE.filter(function(t){ return t[0]!=='X' && ok(t[0]); }).map(function(t){ return t[0]; });
  var ls=lines||[];
  for(var i=0;i<cs.length;i++){ if(ls.some(function(l){ return chuanNode_(l.nhom)===cs[i]; })) return cs[i]; }
  for(var j=0;j<cs.length;j++){ if(nodeCount(ls, cs[j])) return cs[j]; }
  return cs[0]||'';
}
// dòng thuộc hạng mục code (code rỗng = tất cả) - điều kiện lọc dùng ở duan.js:59-60, chiphi, muahang.js:120, baogia.js:944
export function inNode_(l, code){ var c=String(l.nhom||''); return !code || c===code || c.indexOf(code+'.')===0; }
