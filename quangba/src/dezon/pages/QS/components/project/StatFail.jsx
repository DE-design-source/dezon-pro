import { useSyncExternalStore } from 'react'
import { onStatsReset, retryStats_, statOld_ } from './projectStats'

/* Câu báo đang hiện số lần trước vì lần làm mới bị lỗi ('' = số đang hiện là mới) */
export const useStatOld = () => useSyncExternalStore(onStatsReset, statOld_, statOld_)

/* Dòng báo n dự án chưa tải được số liệu (statErr_) / số đang hiện là số lần trước + Thử lại; không có gì phải báo thì không vẽ */
export default function StatFail({ n }) {
  const old = useStatOld()
  if (!n && !old) return null
  return (
    <div className={'qsc-note' + (n ? ' err' : '')} role="alert">{(n ? 'Chưa tải được số liệu của ' + n + ' dự án. ' : '') + (old ? old + '.' : '')}
      <button type="button" className="qsc-btn qsc-note-retry" onClick={retryStats_}>Thử lại</button>
    </div>
  )
}
