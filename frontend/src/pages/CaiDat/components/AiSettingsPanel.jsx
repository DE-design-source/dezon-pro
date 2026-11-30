import { useEffect, useState } from 'react'
import AiConfigTab from '../../KinhDoanh/components/AiConfigTab'
import { listLeads } from '../../KinhDoanh/api'

/* Mục "Cấu hình AI" của trang Cài đặt: dùng lại AiConfigTab của Kinh doanh. Chỉ tải khi mở lần đầu, sau đó giữ mount (ẩn bằng display)
   để không mất bản nháp khi đổi mục. Danh sách khách chỉ để chọn khách chạy thử: lỗi tải thì để trống. */
export default function AiSettingsPanel({ active }) {
  const [opened, setOpened] = useState(false)
  const [leads, setLeads] = useState([])
  useEffect(() => {
    if (!active || opened) return
    setOpened(true)
    listLeads().then(setLeads, () => {})
  }, [active, opened])
  if (!opened) return null
  return <div style={{ display: active ? 'block' : 'none', paddingBottom: 90 }}><AiConfigTab leads={leads} /></div>
}
