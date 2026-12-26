/* Tab Nhân sự & thiết lập: ghép các khối ở ./staff/ cùng bảng Nhân sự (MktStaffTable) và Content theo team (MktTeamWriters). Nhân sự, điểm
   lương, điểm quy đổi, giờ chuẩn, KPI theo page, KPI Ads, thiết bị, phần mềm lưu ở máy chủ; điểm Buổi quay còn là bản trong trình duyệt.
   Lương, KPI Ads, thiết bị, phần mềm theo tháng chọn ở thẻ Nhân sự; người không thấy lương không có ô chọn, luôn là tháng hiện tại.
   money = thấy các khối có tiền lương, thưởng: theo máy chủ trả về (canMoney). */
import { useState } from 'react'
import { TS } from '../lib/mktEngine'
import { useMktStaff } from '../lib/useMktStaff'
import { useMktAdsKpi } from '../lib/useMktAdsKpi'
import { useMktItems } from '../lib/useMktItems'
import { useMktTargets } from '../lib/useMktTargets'
import MktStaffTable from './MktStaffTable'
import MktTeamWriters from './MktTeamWriters'
import StaffPoints from './staff/StaffPoints'
import StaffAdsKpi from './staff/StaffAdsKpi'
import StaffPageKpi from './staff/StaffPageKpi'
import StaffEquip from './staff/StaffEquip'
import StaffSoft from './staff/StaffSoft'
import ConfirmRemove from './staff/ConfirmRemove'
import './staff/staff.css'

export default function MktStaffTab({ state, scope, needCompany, accessError, onRetryAccess, say, onUpdateState, onPointsSaved }) {
  const { settings } = state
  const [month, setMonth] = useState(TS.slice(0, 7))   // mỗi lần mở tab là tháng hiện tại, tránh nhập nhầm vào tháng cũ
  const box = useMktStaff(scope)
  const kpi = useMktTargets(scope)
  const items = useMktItems(scope, month)
  const [shown, setShown] = useState(false)   // Hiện lương: che lại mỗi lần mở tab
  const [paid, setPaid] = useState(0)   // số lần vừa đổi lương: lương cứng ở khối KPI Ads đổi theo
  const [removing, setRemoving] = useState(null) // {name, note, remove} dòng đang hỏi xoá
  const locked = !(box.data && box.data.canEdit) // KPI, điểm khoá riêng theo kpi.data.canEdit
  const money = !!(box.data && box.data.canMoney)
  const ads = useMktAdsKpi(scope, month, money, money ? paid + box.data.staff.map(s => `${s.id}:${s.position}:${s.status}:${s.leftDate}`).join() : '')

  const setSetting = (key, fn) => onUpdateState(prev => ({ ...prev, settings: { ...prev.settings, [key]: fn(prev.settings[key]) } }))

  if (needCompany) return <div className="mk-card mk-empty">Chọn công ty (Xem như công ty) để xem nhân sự Marketing.</div>
  if (accessError) {
    return (
      <div className="mk-card mk-empty" role="alert">
        <p style={{ margin: '0 0 12px' }}>Không tải được phân quyền: {accessError}</p>
        <button type="button" className="mk-btn" onClick={onRetryAccess}>Thử lại</button>
      </div>
    )
  }

  return (
    <section className="mk-view mk-set mk-qs">
      <MktStaffTable box={box} scope={scope} ym={month} onMonth={setMonth} say={say} onLinked={onPointsSaved} shown={shown} onShown={setShown} onPaid={() => setPaid(n => n + 1)} />
      <MktTeamWriters scope={scope} say={say} />

      <div className="mk-grid2">
        {/* tab Chi phí còn tính bằng điểm lưu trong trình duyệt nên điểm lưu ở máy chủ cũng ghi lại đây */}
        <StaffPoints
          settings={settings} kpi={kpi} items={items} locked={locked} say={say} onPointsSaved={onPointsSaved}
          onPoint={(k, v) => setSetting('k', m => ({ ...m, [k]: v }))}
        />
        {money && <StaffAdsKpi ads={ads} month={month} shown={shown} say={say} />}
      </div>

      <StaffPageKpi kpi={kpi} say={say} />

      {/* tab Chi phí vẫn tính bằng danh sách trong trình duyệt, không ghi đè ở đây */}
      <fieldset className="mk-fs" disabled={!!items.data && !items.data.canEdit}>
        <div className="mk-grid2 mk-set-wide">
          <StaffEquip items={items} onAskRemove={setRemoving} say={say} />
          <StaffSoft items={items} onAskRemove={setRemoving} say={say} />
        </div>
      </fieldset>

      {removing && <ConfirmRemove name={removing.name} note={removing.note} onClose={() => setRemoving(null)} onConfirm={() => { removing.remove().catch(e => say(e.message || 'Chưa xóa được, thử lại.')); setRemoving(null) }} />}
    </section>
  )
}
