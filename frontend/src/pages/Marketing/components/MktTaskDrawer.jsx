/* Ngăn chi tiết task: các bước trạng thái, bấm giờ, sản phẩm gửi duyệt và thông tin việc (Head sửa tại chỗ).
   task = dòng trong danh sách (hiện ngay), box = chi tiết tải riêng (lib/useMktTask), asking = đang hỏi bỏ phần chưa lưu ('nop' / 'duyet' / 'sua'),
   head = được giao / sửa việc, approve = được duyệt, trả lại (tài khoản quản trị), onMove(việc, trạng thái, link đang gõ) = bấm bước
   (nhân viên chỉ tới Chờ duyệt), moving = đang đổi trạng thái,
   onSay = báo nhanh. Bố cục giữ theo bản mẫu, không đổi. Loại Buổi quay: bước Sắp quay / Đang quay / Chờ duyệt / Đã quay xong, khối Buổi quay,
   hủy và khôi phục lịch quay (MktShoot); nộp video, duyệt, trả lại như việc khác (nộp xong thì không bấm Đã quay xong), không đăng bài. */
import { useEffect, useRef, useState } from 'react'
import { isAbort } from '../../QS/api/http'
import { listMktMembers } from '../api'
import { FLOW, ST, TEAMN } from '../lib/mktEngine'
import { ONLY_ADMIN, SHOOT_FLOW, SHOOT_ST, avatarOf, bd, canMove, canMoveTo, isMine, isShoot, starsOf, isGuest } from '../lib/taskModel'
import { useTaskEdit } from '../lib/useTaskEdit'
import MktSubmit from './MktSubmit'
import { CancelBanner, CancelShootDialog, ShootBox } from './MktShoot'
import { ChatBox, CostBox, HistoryBox, PostButtons, ResultBox, ReviewButtons } from './MktTaskExtras'
import MktTaskFields from './MktTaskFields'
import { TimerBox, TimerButtons } from './MktTimer'

const ASK = {
  nop: ['Bỏ sản phẩm đang soạn, chưa nộp?', 'Soạn tiếp'],
  duyet: ['Bỏ chữ đang gõ, chưa gửi?', 'Gõ tiếp'],
  sua: ['Bỏ thay đổi chưa lưu được?', 'Sửa tiếp'],
}

/* Còn phần chưa lưu mà đóng: hỏi lại, cuộn tới để thấy dù đang ở cuối ngăn */
function AskClose({ asking, onKeep, onDrop }) {
  const ref = useRef(null)
  useEffect(() => { ref.current.scrollIntoView({ block: 'nearest' }); ref.current.querySelector('button').focus() }, [])
  return (
    <div ref={ref} className="mk-row" role="alert" style={{ marginTop: 12 }}>
      <span>{ASK[asking][0]}</span>
      <button type="button" className="mk-btn sm" onClick={onKeep}>{ASK[asking][1]}</button>
      <button type="button" className="mk-btn sm bad" onClick={onDrop}>Bỏ và đóng</button>
    </div>
  )
}

function Detail({ row, box, pages, types, username, userId, head, approve, asking, onDirty, onClose, onKeep, onDrop, onAskDelete, onMove, moving, onSay }) {
  const detail = box.data
  const task = detail || row
  const edit = useTaskEdit(task, box.edit, v => onDirty('sua', v))
  const page = pages.find(p => p.id === task.page) || { name: task.page }
  const shoot = isShoot(task)
  const flow = shoot ? SHOOT_FLOW : FLOW
  const stName = s => (shoot ? SHOOT_ST[s] : ST[s])
  const cur = flow.indexOf(task.status === 'fix' ? 'doing' : task.status)
  const mine = isMine(task, username)
  const mineOrHead = mine || approve
  const mayCancel = shoot && !['approved', 'cancel'].includes(task.status) && (mineOrHead || (!!userId && task.createdBy === userId))
  const mayRestore = shoot && task.status === 'cancel' && (approve || (!!userId && task.createdBy === userId))
  const [cancelAsk, setCancelAsk] = useState(false)
  const can = { create: head, approve }
  const onlyContent = !!task.contentBy && String(task.contentBy.username).toLowerCase() === username
    && !task.assignees.some(p => String(p.username).toLowerCase() === username)

  const [people, setPeople] = useState({ list: [], ctvs: [], error: '' })
  const loadPeople = signal => listMktMembers(signal).then(
    ({ members, ctvs }) => setPeople({ list: members, ctvs, error: '' }),
    e => { if (!isAbort(e)) setPeople({ list: [], ctvs: [], error: e.message || 'lỗi không rõ' }) },
  )
  useEffect(() => {
    const ctl = new AbortController()
    loadPeople(ctl.signal)
    return () => ctl.abort()
  }, [])

  const [chat, setChat] = useState('')
  const chatRef = useRef(null)
  // duyệt, trả lại, đã đăng: lỗi thì hiện câu báo và giữ chữ đang gõ (box.act tự tải lại việc)
  const [acting, setActing] = useState(false)
  const [actErr, setActErr] = useState('')
  const actRef = useRef(false)
  const sending = useRef(false)   // đang gửi trao đổi: không trả lại cùng lúc, hai nút dùng chung một ô chữ
  const alive = useRef(false)
  useEffect(() => { alive.current = true; return () => { alive.current = false } }, [])
  // tên máy chủ không gọi được ai (tài khoản khoá, không xem được tab, nhiều người trùng tên): báo để người gửi nhắn cách khác
  const sayMissed = data => { if (data.missed && data.missed.length) onSay(`Đã gửi, nhưng ${data.missed.join(', ')} không nhận được thông báo`) }
  const act = (kind, body) => {
    if (actRef.current || sending.current) return Promise.resolve(false)
    actRef.current = true
    setActing(true)
    setActErr('')
    return box.act(kind, body, ['approve', 'return', 'status'].includes(kind) ? task.updatedAt : undefined).then(data => { sayMissed(data); return true }, e => {
      const msg = e.message || 'Không thực hiện được'
      if (alive.current) setActErr(msg)
      else onSay(`${task.title}: ${msg}`)
      return false
    })
      .finally(() => { actRef.current = false; setActing(false) })
  }
  const shootDone = () => act('shoot-done').then(ok => { if (ok) onSay('Đã ghi buổi quay xong') })
  const restoreShoot = () => act('shoot-restore').then(ok => { if (ok) onSay('Đã khôi phục lịch quay') })
  const contentDone = () => act('content-done').then(ok => { if (ok) onSay('Đã báo người thực hiện là phần content đã xong') })
  const [chatBusy, setChatBusy] = useState(false)
  const [chatErr, setChatErr] = useState('')
  const sendChat = () => {
    const v = chat.trim()
    if (!v || sending.current || actRef.current) return
    sending.current = true
    setChatBusy(true)
    setChatErr('')
    box.act('comments', { text: v }).then(data => {
      setChat(now => (now.trim() === v ? '' : now))
      sayMissed(data)
    }, e => {
      const msg = e.message || 'Không gửi được'
      if (alive.current) setChatErr(msg)
      else onSay(`${task.title}: ${msg}`)
    }).finally(() => { sending.current = false; setChatBusy(false) })
  }
  /* Gợi ý: phòng Marketing + người của việc + người giao, trừ mình và người không có tài khoản. Họ tên cũng là họ tên hoặc tên đăng nhập của người khác thì điền
     tên đăng nhập; không biết tên đăng nhập thì không gợi ý, tránh gọi nhầm người */
  const known = [...people.list]
  ;[...task.assignees, task.contentBy, { id: task.createdBy, username: '', name: task.createdByName }]
    .forEach(p => { if (p && p.id && !isGuest(p) && p.name && !known.some(x => x.id === p.id)) known.push(p) })
  const plain = v => bd(v).trim().split(/\s+/).join(' ')
  const shared = p => known.some(x => x.id !== p.id && [x.name, x.username].some(v => plain(v) === plain(p.name)))
  const callable = known.filter(p => p.id !== userId && (p.username || !shared(p)))
    .map(p => ({ ...avatarOf(p), call: shared(p) ? p.username : p.name.trim().split(/\s+/).join(' ') }))
  const [link, setLink] = useState('')
  const [amt, setAmt] = useState(0)   // số tiền phát sinh đang gõ
  const [costBusy, setCostBusy] = useState(false)
  const [costErr, setCostErr] = useState('')
  const costRef = useRef(false)
  const saveCost = fn => {
    if (costRef.current) return Promise.resolve(false)
    costRef.current = true
    setCostBusy(true)
    setCostErr('')
    return fn().then(() => true, e => {
      const msg = e.message || 'Không lưu được'
      if (alive.current) setCostErr(msg)
      else onSay(`${task.title}: ${msg}`)
      return false
    }).finally(() => { costRef.current = false; setCostBusy(false) })
  }
  const addCost = body => saveCost(() => box.act('costs', body)).then(ok => { if (ok) setAmt(v => (v === body.amount ? 0 : v)) })
  const typing = !!chat.trim() || amt > 0 || (task.status !== 'posted' && !!link.trim())
  useEffect(() => { onDirty('duyet', typing) }, [typing])   // eslint-disable-line react-hooks/exhaustive-deps
  useEffect(() => { if (task.status === 'posted') setLink('') }, [task.status])
  const lastVersion = detail ? detail.submissions.length : 0
  // Head chuyển thẳng sang Chờ duyệt, chưa có bản nộp nào: duyệt / trả lại bằng đổi trạng thái
  const judge = (kind, body) => (lastVersion ? act(kind, { lastVersion, ...body })
    : act('status', { status: kind === 'return' ? 'fix' : 'approved', reason: body.reason }))
  const giveBack = () => {
    const reason = chat.trim()
    if (reason) {
      judge('return', { reason }).then(ok => { if (ok) setChat(v => (v.trim() === reason ? '' : v)) })
      return
    }
    onMove(task, 'fix')   // chưa gõ lý do ở Trao đổi: mở hộp hỏi lý do
  }

  return (
    <>
    <aside className="mk-dr on" aria-label="Chi tiết task">
      <div className="mk-row mk-dr-head">
        <input
          className="mk-ti" type="text" aria-label="Tên task" maxLength={300} readOnly={!head} value={edit.val('title')}
          onChange={e => edit.type('title', e.target.value)} onBlur={() => edit.commit('title')}
          onKeyDown={e => { if (e.key === 'Enter' && !e.nativeEvent.isComposing) e.currentTarget.blur() }}
        />
        {head && <button type="button" className="mk-btn sm bad" onClick={() => onAskDelete(task)}>Xóa task</button>}
        <button type="button" className="mk-btn sm" onClick={onClose}>Đóng</button>
      </div>
      <div className="mk-small mk-muted mk-dr-sub">{TEAMN[page.team] ? `${TEAMN[page.team]} · ` : ''}T{task.id}</div>
      {asking && <AskClose asking={asking} onKeep={onKeep} onDrop={onDrop} />}
      {edit.err && (
        <div className="mk-row mk-small" role="alert">
          <span className="mk-late">{edit.err}</span>
          {edit.retry && <button type="button" className="mk-btn sm" onClick={edit.retry}>Lưu lại</button>}
        </div>
      )}

      {task.status === 'cancel' && task.cancel && <CancelBanner cancel={task.cancel} />}
      {task.status !== 'cancel' && (
      <div className="mk-steps">
        {flow.map((s, i) => {
          const fix = task.status === 'fix' && s === 'doing'
          const cls = fix ? 'x' : i < cur ? 'd' : i === cur ? 'c' : ''
          if (!canMove(task, username, can)) return <span key={s} className={cls}>{fix ? ST.fix : stName(s)}</span>
          // đang Cần sửa: bước này hiện chữ Cần sửa, bấm vào thì về Đang làm
          const here = i === cur && !fix
          const no = !here && !canMoveTo(task, s, username, can)
          return (
            <button
              key={s} type="button" className={cls} aria-current={i === cur ? 'step' : undefined}
              title={here ? undefined : no ? (!shoot ? ONLY_ADMIN : s === 'review' ? 'Nộp video để gửi duyệt' : 'Bấm nút Đã quay xong') : `Chuyển sang ${stName(s)}`}
              disabled={here || no || !detail || moving || box.acting} onClick={() => onMove(task, s, link.trim())}
            >
              {fix ? ST.fix : stName(s)}
            </button>
          )
        })}
      </div>
      )}

      <div className="mk-row" style={{ marginBottom: 10 }}>
        {detail && <TimerButtons detail={detail} username={username} onAct={box.act} />}
        {detail && detail.canWork && onlyContent && (
          <button type="button" className="mk-btn ok" disabled={acting || chatBusy || !detail.sessions.some(s => String(s.user.username).toLowerCase() === username)} onClick={contentDone}>
            Xong phần content
          </button>
        )}
        {shoot && mineOrHead && ['todo', 'doing'].includes(task.status) && (
          <button type="button" className="mk-btn ok" disabled={acting || chatBusy || moving || !detail} onClick={shootDone}>Đã quay xong</button>
        )}
        {mayCancel && <button type="button" className="mk-btn bad" disabled={acting || chatBusy || moving || !detail} onClick={() => setCancelAsk(true)}>Hủy buổi quay</button>}
        {mayRestore && <button type="button" className="mk-btn" disabled={acting || chatBusy || moving || !detail} onClick={restoreShoot}>Khôi phục lịch quay</button>}
        {approve && task.status === 'review' && (
          <ReviewButtons busy={acting || chatBusy || moving || !detail} noStars={!!detail && !lastVersion} was={starsOf(detail)} onApprove={stars => judge('approve', { stars })} onReturn={giveBack} />
        )}
        {!shoot && task.status === 'approved' && (mine || head) && <PostButtons busy={acting || chatBusy || moving} link={link} setLink={setLink} onPost={url => act('post', { url })} />}
        {actErr && <span className="mk-small mk-late" role="alert">{actErr}</span>}
      </div>
      <div className="mk-dr-cols">
        <div className="mk-dr-col mk-dr-left">
          <div className="mk-dr-top">
          {detail && <MktSubmit detail={detail} onAct={box.act} onDirty={v => onDirty('nop', v)} />}
          {!detail && !box.error && <div className="mk-box mk-muted" role="status">Đang tải giờ làm và sản phẩm…</div>}
          {!detail && box.error && (
            <div className="mk-box mk-row" role="alert">
              <span className="mk-late">Không tải được giờ làm và sản phẩm: {box.error}</span>
              <button type="button" className="mk-btn sm" onClick={() => box.reload(false)}>Thử lại</button>
            </div>
          )}
          {detail && detail.post && <ResultBox detail={detail} />}
          </div>
          <ChatBox
            comments={detail && detail.comments} people={callable}
            text={chat} setText={setChat} hint="Nhắn trong task, gõ @Tên để gọi…" inputRef={chatRef} busy={chatBusy || acting} err={chatErr} onSend={sendChat}
          />
        </div>
        <div className="mk-dr-col">
          <MktTaskFields
            task={task} edit={edit} locked={!head} pages={pages} types={types}
            people={people} onLoadPeople={loadPeople}
          />
          {detail && <TimerBox detail={detail} username={username} />}
          {detail && shoot && detail.shoot && (
            <ShootBox detail={detail} edit={edit} locked={!head} canPick={mineOrHead} onPick={ids => box.act('shoot-equipment', { equipment: ids })} />
          )}
          <CostBox detail={detail} amt={amt} setAmt={setAmt} busy={costBusy} err={costErr} onAdd={addCost} onRemove={id => saveCost(() => box.removeCost(id))} />
          <HistoryBox history={detail && detail.history} />
        </div>
      </div>
    </aside>
    {cancelAsk && <CancelShootDialog task={task} onClose={() => setCancelAsk(false)} onConfirm={reason => box.act('shoot-cancel', { reason })} />}
    </>
  )
}

export default function MktTaskDrawer({ task, ...rest }) {
  if (!task) return <aside className="mk-dr" aria-label="Chi tiết task" />
  return <Detail key={task.id} row={task} {...rest} />
}
