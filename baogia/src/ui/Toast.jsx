
/* Thông báo ngắn ở đáy màn hình, thời gian do qsToast() (dialogs.js) quản lý. Props: text, on (false = mờ dần, vẫn giữ chữ) */
export default function Toast({ text, on }) {
  return (
    <div className={`qsc-toast${on ? ' on' : ''}`} role="status" aria-live="polite">
      {text}
    </div>
  )
}
