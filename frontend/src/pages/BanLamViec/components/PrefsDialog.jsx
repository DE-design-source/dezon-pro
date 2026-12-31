/* Tùy chọn hiển thị widget: thứ tự + ẩn/hiện, lưu theo tài khoản tại Auth; quyền nguồn luôn lọc lại khi hiển thị. */
import { useMemo, useState } from 'react'
import Icon from '../../../components/ui/Icon'
import BlvDialog from './BlvDialog'
import { WIDGET_IDS, orderWithDefaults, validatePrefsValue, widgetLabel } from '../model'

export default function PrefsDialog({ prefs, allowedIds, supported = false, hasSavedPrefs = false, onClose, onSave }) {
  const baseOrder = useMemo(() => orderWithDefaults(prefs), [prefs])
  const allowedSet = useMemo(() => new Set(allowedIds || WIDGET_IDS), [allowedIds])
  const [order, setOrder] = useState(() => baseOrder.filter(id => allowedSet.has(id)))
  const [hidden, setHidden] = useState(() => new Set(prefs.hidden || []))
  const [touched, setTouched] = useState(false)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [discardAsk, setDiscardAsk] = useState(false)

  function toggleHidden(id) {
    setTouched(true)
    setHidden(prev => { const n = new Set(prev); if (n.has(id)) n.delete(id); else n.add(id); return n })
  }
  function move(id, dir) {
    setTouched(true)
    setOrder(prev => {
      const i = prev.indexOf(id)
      const j = i + dir
      if (i < 0 || j < 0 || j >= prev.length) return prev
      const n = prev.slice()
      ;[n[i], n[j]] = [n[j], n[i]]
      return n
    })
  }
  function requestClose() {
    if (busy) return
    if (touched) setDiscardAsk(true)
    else onClose()
  }
  function buildValue() {
    const allOrder = order.concat(baseOrder.filter(id => !order.includes(id)))
    const allHidden = WIDGET_IDS.filter(id => (allowedSet.has(id) ? hidden.has(id) : (prefs.hidden || []).includes(id)))
    return { version: 1, hidden: allHidden, order: allOrder }
  }
  async function save(e) {
    if (e) e.preventDefault()
    if (busy || !supported) return
    const value = buildValue()
    const check = validatePrefsValue(value)
    if (!check.ok) { setError(check.error); return }
    setBusy(true); setError('')
    try {
      const res = await onSave(check.value)
      if (res && res.ok) onClose()
      else if (res && res.kind !== 'stale') setError(res.error || 'Không lưu được tùy chọn hiển thị.')
    } catch (err) {
      setError((err && err.message) || 'Không lưu được tùy chọn hiển thị.')
    } finally {
      setBusy(false)
    }
  }
  async function reset() {
    if (busy || !supported) return
    setBusy(true); setError('')
    try {
      const res = await onSave(null)
      if (res && res.ok) onClose()
      else if (res && res.kind !== 'stale') setError(res.error || 'Không đặt lại được tùy chọn hiển thị.')
    } catch (err) {
      setError((err && err.message) || 'Không đặt lại được tùy chọn hiển thị.')
    } finally {
      setBusy(false)
    }
  }

  const footer = !supported ? (
    <button type="button" className="blv-btn" onClick={onClose}>Đóng</button>
  ) : discardAsk ? (
    <>
      <span className="blv-discard-text">Bỏ thay đổi bố cục?</span>
      <button type="button" className="blv-btn ghost" onClick={() => setDiscardAsk(false)}>Tiếp tục chỉnh</button>
      <button type="button" className="blv-btn danger" onClick={onClose}>Bỏ thay đổi</button>
    </>
  ) : (
    <>
      <button type="button" className="blv-btn ghost blv-foot-left" disabled={busy} onClick={reset}>Đặt lại mặc định</button>
      <button type="button" className="blv-btn ghost" disabled={busy} onClick={requestClose}>Huỷ</button>
      <button type="submit" form="blv-prefs-form" className="blv-btn" disabled={busy}>{busy ? 'Đang lưu…' : 'Lưu tùy chọn'}</button>
    </>
  )

  return (
    <BlvDialog title="Tùy chọn hiển thị Bàn làm việc" onRequestClose={requestClose} busy={busy} footer={footer}>
      <form id="blv-prefs-form" className="blv-form" onSubmit={save}>
        {!supported ? (
          <div className="blv-alert warn" role="status">
            <span>
              {hasSavedPrefs
                ? 'Lưu tùy chọn hiển thị chưa sẵn sàng giai đoạn này. Tài khoản có tùy chọn đã lưu trước đó nhưng chưa thể thay đổi hoặc đặt lại.'
                : 'Lưu tùy chọn hiển thị chưa sẵn sàng giai đoạn này. Bạn đang dùng bố cục mặc định và chưa thể lưu thay đổi.'}
            </span>
          </div>
        ) : !hasSavedPrefs ? (
          <p className="blv-hint" role="status">Tài khoản chưa lưu tùy chọn nào.</p>
        ) : null}
        <p className="blv-hint">Bật/tắt khối và đổi thứ tự từ trái sang phải, từ trên xuống.</p>
        <div className="blv-pref-list">
          {order.map((id, i) => {
            const shown = !hidden.has(id)
            return (
              <div key={id} className="blv-pref-row">
                <label className="blv-pref-check">
                  <input type="checkbox" checked={shown} disabled={!supported} onChange={() => toggleHidden(id)} />
                  <span>{widgetLabel(id)}</span>
                </label>
                <div className="blv-pref-move">
                  <button type="button" className="blv-icon-btn sm" title={`Đưa ${widgetLabel(id)} lên`} aria-label={`Đưa ${widgetLabel(id)} lên`}
                    disabled={!supported || i === 0} onClick={() => move(id, -1)}><Icon name="chevronUp" size={15} /></button>
                  <button type="button" className="blv-icon-btn sm" title={`Đưa ${widgetLabel(id)} xuống`} aria-label={`Đưa ${widgetLabel(id)} xuống`}
                    disabled={!supported || i === order.length - 1} onClick={() => move(id, 1)}><Icon name="chevronDown" size={15} /></button>
                </div>
              </div>
            )
          })}
        </div>
        {error ? <div className="blv-alert err" role="alert">{error}</div> : null}
      </form>
    </BlvDialog>
  )
}
