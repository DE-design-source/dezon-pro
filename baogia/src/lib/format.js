/* Định dạng / đọc số, chép nguyên văn từ frontend/src/pages/QS/lib/format.js (sửa bên đó thì sửa cả đây). */

export function money(n){ return (Math.round(Number(n)||0)).toLocaleString('vi-VN'); }
// Ngày tạo -> dd/mm/yyyy (không lệch ngày do múi giờ)
export function fmtDate(v){
  if(!v) return '—';
  var s=String(v).trim();
  if(/^\d{4}-\d{2}-\d{2}T/.test(s)){ var d=new Date(s); if(!isNaN(d)) return ('0'+d.getDate()).slice(-2)+'/'+('0'+(d.getMonth()+1)).slice(-2)+'/'+d.getFullYear(); }
  var m=s.match(/^(\d{4})-(\d{2})-(\d{2})/); if(m) return m[3]+'/'+m[2]+'/'+m[1];
  m=s.match(/^(\d{2})\/(\d{2})\/(\d{4})/); if(m) return s.slice(0,10);
  var d2=new Date(s); if(!isNaN(d2.getTime())) return ('0'+d2.getDate()).slice(-2)+'/'+('0'+(d2.getMonth()+1)).slice(-2)+'/'+d2.getFullYear();
  return s;
}
// Ô nhập %: trống / không phải số -> null
export function pctIn_(v){ var t=String(v==null?'':v).trim().replace(',','.'); if(t==='') return null; var n=Number(t); return isFinite(n)?n:null; }
export function ptQty(x){ x=Number(x)||0; return x.toLocaleString('vi-VN',{maximumFractionDigits:2}); }
// bỏ dấu tiếng Việt để tìm nhanh
export function qbNorm_(s){ return String(s||'').normalize('NFD').replace(/[̀-ͯ]/g,'').replace(/đ/g,'d').replace(/Đ/g,'D').toLowerCase(); }
