import { useEffect } from 'react'
import { useLocation } from 'react-router-dom'
import StatusView from '../../pages/QS/components/common/StatusView'

/* Trang Báo giá của nhà cung cấp là app riêng (thư mục baogia/): /bao-gia, /<mã công ty>/bao-gia chuyển sang đó, giữ nguyên ?id=&tab= */
const APP_URL = (import.meta.env.VITE_BAOGIA_URL || (import.meta.env.DEV ? 'http://localhost:5174' : '')).trim().replace(/\/+$/, '')

export default function BaoGiaRedirect() {
  const { search } = useLocation()
  useEffect(() => { if (APP_URL) window.location.replace(APP_URL + '/' + search) }, [search])
  return (
    <div className="qs-page">
      <div className="qs-scroll qs-scroll-dash">
        {APP_URL
          ? <StatusView kind="loading" message="Đang mở trang Báo giá…" />
          : <StatusView kind="notConfigured" title="Chưa cấu hình địa chỉ trang Báo giá" message="Trang Báo giá chạy ở địa chỉ riêng nhưng chưa được khai báo (VITE_BAOGIA_URL). Liên hệ quản trị hệ thống." />}
      </div>
    </div>
  )
}
