import { useEffect, useRef, useState } from 'react'
import './customer.css'
import './layout2.css'
import CdHeader from './CdHeader'
import StageSuggestion from './StageSuggestion'
import CdProfile from './CdProfile'
import CdOwners from './CdOwners'
import CdCare from './CdCare'
import CdNext from './CdNext'
import CdTasks from './CdTasks'
import CdScore from './CdScore'
import CdAi from './CdAi'
import CdLive, { readLiveDraft } from './CdLive'
import { LiveCoachCards, scrollToCoach } from './CdLiveCoach'
import CdRecordings from './CdRecordings'
import TrainingDialog from './TrainingDialog'

/* Trang khách hàng dạng dashboard (thay CustomerPage): đầu trang tràn viền + lưới 2 cột (hẹp: 1 cột), xem layout2.css.
   Cột chính: [Hồ sơ | Cập nhật chăm sóc] (2 thẻ cùng hàng, cao bằng nhau), Chỉ số chính, Phân tích AI.
   Cột phụ: Việc tiếp theo, Danh sách Task, Phụ trách, Mời thầu (nhóm Nhà thầu; khách đang mời thầu: nhà thầu đăng ký + thông tin đăng Vua Thầu).
   Mỗi khối nhận {lead, me, interactions, onAddInteraction, onEdit, people}, tự tải dữ liệu thêm qua customerApi
   và báo nhau bằng emitLeadChange / useLeadChange.
   Esc = quay lại danh sách, trừ khi đang có hộp thoại ([role=dialog]), đang gõ trong ô nhập, hoặc một khối đang mở
   form tại chỗ (khối đặt thuộc tính data-cd-busy lên phần tử của form đó; Esc lúc ấy để khối tự xử lý).
   Bố cục mới không kéo dài thẻ bằng JS nữa (bỏ useAlignScore): không thẻ nào nhận style minHeight.
   Ô gợi ý trực tiếp khi Live + các lượt gợi ý đã lưu (LiveCoachCards) nằm ngay trên Chỉ số đánh giá.
   Nút Live ở phần AI mở khối CdLive (ghi lại cuộc trò chuyện) ở cột phụ; khách còn bản ghi Live dở thì tự mở lại.
   Nút Huấn luyện tư vấn cạnh nút Live mở hộp TrainingDialog (AI đóng vai khách để luyện nói).
   Ngay trên đó là khối CdRecordings "Hội thoại đã ghi" (ẩn khi khách chưa có hội thoại nào).
   readOnly (N21: không có quyền Sửa ở Kinh doanh > Pipeline): các khối ẩn nút sửa / thêm / xoá, không có nút Live. Hỏi AI nằm trong khung Dezbot của
   Kinh doanh (Dezbot.jsx, cần quyền Sửa). Không có onAddInteraction (thiếu quyền Thêm): Cập nhật chăm sóc chỉ xem, không có Live. */

const typing = el => !!el && (el.isContentEditable || /^(INPUT|TEXTAREA|SELECT)$/.test(el.tagName))

export default function CustomerDashboard({ lead: l, me, interactions, onAddInteraction, onDeleteInteraction, onBack, onEdit, onMove, onAdvance, onSetCreated, onOpenNotif, onPatch, readOnly }) {
  useEffect(() => {
    const onKey = e => {
      if (e.key !== 'Escape' || e.defaultPrevented) return
      if (document.querySelector('[role=dialog], [role=alertdialog]') || document.querySelector('.cd [data-cd-busy]') || typing(e.target)) return
      onBack()
    }
    document.addEventListener('keydown', onKey)
    return () => document.removeEventListener('keydown', onKey)
  }, [onBack])
  const lid = l ? String(l.id) : ''
  // đổi khách: chỉ mở sẵn Live khi khách đó còn bản ghi dở của chính người này (mở tạm dừng, không tự bật micro)
  const [liveId, setLiveId] = useState(() => (lid && readLiveDraft(lid, me) ? lid : ''))
  useEffect(() => { setLiveId(lid && readLiveDraft(lid, me) ? lid : '') }, [lid]) // eslint-disable-line react-hooks/exhaustive-deps
  const trainRef = useRef(null)
  // H2/N63: gợi ý chuyển bước (StageSuggestion tự tải); giữ nextStage cho CdHeader để bấm bước kế tiếp thì cuộn tới panel
  const [stageSug, setStageSug] = useState(null)
  if (!l) return null
  const canAdd = !readOnly && !!onAddInteraction   // ghi tương tác / lưu bản ghi Live: máy chủ cần quyền Thêm
  const live = canAdd && liveId === lid
  const people = [...new Set([me, l.manager, l.creator, ...(l.assignees || []).map(x => x && x.name)].map(x => String(x || '').trim()).filter(Boolean))]
  const bp = { lead: l, me, interactions: interactions || [], onAddInteraction: readOnly ? undefined : onAddInteraction, onEdit: readOnly ? undefined : onEdit, onPatch: readOnly ? undefined : onPatch, people, readOnly: !!readOnly }
  const sugKey = lid + '|' + String(l.stage || '')
  const nextStage = stageSug && stageSug.key === sugKey ? stageSug.nextStage : ''
  return (
    <div className="cd cd2">
      <CdHeader lead={l} me={me} people={people} onBack={onBack} onMove={onMove} onOpenNotif={onOpenNotif} readOnly={!!readOnly} nextStage={nextStage} />
      {/* key = khách: đổi khách khi trang đang mở (bấm thông báo) thì các khối dựng lại, bỏ trạng thái của khách cũ.
          Khối gợi ý chuyển bước nằm trong cùng .cd-grid để thẳng mép với hàng 3 cột bên dưới. */}
      <div className="cd-grid" key={String(l.id)}>
        <StageSuggestion key={sugKey} lead={l} me={me} readOnly={!!readOnly} onAdvance={readOnly ? undefined : onAdvance}
          onSuggestion={s => setStageSug(s ? { key: sugKey, nextStage: s.nextStage ? String(s.nextStage) : '' } : null)} />
        <div className="cd-col cd-col-main">
          <div className="cd-pair">
            <CdProfile {...bp} onSetCreated={readOnly ? undefined : onSetCreated} />
            {/* Cập nhật chăm sóc nhận nguyên giá trị: undefined = đang tải, null = tải lỗi, để không báo nhầm "chưa liên hệ" */}
            <CdCare {...bp} interactions={interactions} readOnly={!canAdd} onDeleteInteraction={readOnly ? undefined : onDeleteInteraction} />
          </div>
          <LiveCoachCards leadId={l.id} live={live} />
          <CdScore {...bp} />
          <CdAi {...bp} live={live} onLive={!canAdd ? undefined : () => {
            if (!live) { setLiveId(lid); return }
            scrollToCoach()
          }} onTrain={canAdd ? el => trainRef.current && trainRef.current.open(el) : undefined} />
          {canAdd && <TrainingDialog ref={trainRef} lead={l} />}
        </div>
        <div className={'cd-col cd-col-side' + (live ? ' live' : '')}>
          <CdNext {...bp} />
          <CdTasks {...bp} />
          <CdOwners {...bp} onPatch={readOnly ? undefined : onPatch} />
          <CdOwners {...bp} bid onPatch={readOnly ? undefined : onPatch} />
          <CdRecordings {...bp} />
          {/* cuối cột: bám theo khi cuộn (xem live.css) mà không che khối nào */}
          {live && <CdLive {...bp} onClose={() => setLiveId(v => (v === lid ? '' : v))} />}
        </div>
      </div>
    </div>
  )
}
