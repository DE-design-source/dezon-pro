import { ctType, useCompanyTypes } from '../../lib/companyTypes'

/* Nhãn phân loại công ty (lib/companyTypes.js): màu theo nhóm (Tổ chức / Cá nhân / Người dùng cuối), chưa phân loại thì xám */
export default function TypeTag({ loai, title }) {
  useCompanyTypes()
  const t = ctType(loai)
  return <span className={`qsco-tt ${t ? t.group : 'none'}`} title={title || (t ? t.groupTen + ' · ' + t.ten : 'Chưa chọn phân loại')}>{t ? t.ten : 'Chưa phân loại'}</span>
}
