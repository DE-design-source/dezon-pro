import { projOpts_ } from '../../lib/dashModel.js'

/* projOpts_ (xếp tên A-Z bằng localeCompare 'vi') tốn vài trăm ms với hơn nghìn dự án: nhớ kết quả theo đúng mảng projects
   (store thay mảng mới khi danh sách đổi) để băng dự án, Ghi danh vào dự án... vẽ lại không xếp lại. Trả mảng dùng chung, không sửa */
const memo = new WeakMap()
export function projOptsCached(projects) {
  if (!projects) return projOpts_(projects)
  let r = memo.get(projects)
  if (!r) { r = projOpts_(projects); memo.set(projects, r) }
  return r
}
