import { ctGroup, ctType, useCompanyTypes } from '../../lib/companyTypes'

/* Nhãn phân loại công ty (lib/companyTypes.js): màu theo nhóm (Tổ chức / Cá nhân / Người dùng cuối, nhóm tự thêm một màu chung), chưa phân loại thì xám */
export default function TypeTag({ loai, title }) {
  useCompanyTypes()
  const t = ctType(loai)
  const g = t ? ctGroup(t.group) : null
  return <span className={`qsco-tt ${t ? (g && g.custom ? 'qsco-tt-g' : t.group) : 'none'}`} title={title || (t ? t.groupTen + ' · ' + t.ten : 'Chưa chọn phân loại')}>{t ? t.ten : 'Chưa phân loại'}</span>
}
