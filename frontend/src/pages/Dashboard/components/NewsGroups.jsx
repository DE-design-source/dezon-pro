import { useRef, useState } from 'react'
import NewsDialog from './NewsDialog'
import * as newsfeedApi from '../newsfeedApi'

export default function NewsGroups({ groups, memberships, selected, onSelect, onChange, onCreate, onCompany, preview = false, onRefresh }) {
  const [view, setView] = useState('mine')
  const [query, setQuery] = useState('')
  const [creating, setCreating] = useState(false)
  const [name, setName] = useState('')
  const [description, setDescription] = useState('')
  const [privacy, setPrivacy] = useState('open')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [leaving, setLeaving] = useState(null)
  const [managing, setManaging] = useState(null)
  const [requests, setRequests] = useState([])
  const [members, setMembers] = useState([])
  const [manageError, setManageError] = useState('')
  const [manageBusy, setManageBusy] = useState(false)
  const [chatOptions, setChatOptions] = useState(null)
  const [chatChoice, setChatChoice] = useState('')
  const [chatError, setChatError] = useState('')
  const manageRequest = useRef(0)
  const visible = groups.filter(group => (view === 'discover' || memberships[group.key] === 'member' || memberships[group.key] === 'owner') && `${group.label} ${group.description || ''}`.toLocaleLowerCase('vi').includes(query.trim().toLocaleLowerCase('vi')))

  async function change(key, status) {
    setBusy(true)
    setError('')
    try {
      await onChange(key, status)
      setLeaving(null)
    } catch {
      setError('Không lưu được thay đổi. Hãy thử lại.')
    } finally {
      setBusy(false)
    }
  }

  async function submit(event) {
    event.preventDefault()
    if (busy || !name.trim()) return
    setBusy(true)
    setError('')
    try {
      await onCreate({ key: crypto.randomUUID(), label: name.trim(), description: description.trim(), privacy })
      setCreating(false)
      setName('')
      setDescription('')
      setPrivacy('open')
      setQuery('')
      setView('mine')
    } catch {
      setError('Không tạo được nhóm. Hãy thử lại.')
    } finally {
      setBusy(false)
    }
  }

  async function openManage(group) {
    if (preview) return
    const request = ++manageRequest.current
    setManaging(group)
    setManageError('')
    setChatOptions(null)
    setChatChoice('')
    setChatError('')
    setManageBusy(true)
    try {
      const [reqs, mems] = await Promise.all([newsfeedApi.listGroupRequests(group.key, 'pending'), newsfeedApi.listGroupMembers(group.key)])
      if (request !== manageRequest.current) return
      setRequests(reqs)
      setMembers(mems)
    } catch (error) {
      if (request !== manageRequest.current) return
      setManageError(error?.message || 'Không tải được quản trị nhóm.')
    } finally {
      if (request === manageRequest.current) setManageBusy(false)
    }
    if (request !== manageRequest.current) return
    try {
      const options = await newsfeedApi.listGroupChatOptions(group.key)
      if (request !== manageRequest.current) return
      setChatOptions(options)
      setChatChoice(options.linkedId || '')
    } catch (error) {
      if (request !== manageRequest.current) return
      setChatError(error?.message || 'Không tải được nhóm Chat bạn quản trị.')
    }
  }

  async function changeChatLink(group, unlink = false) {
    if (manageBusy || (!unlink && !chatChoice)) return
    setManageBusy(true)
    setChatError('')
    try {
      if (unlink) await newsfeedApi.clearGroupChatLink(group.key)
      else await newsfeedApi.setGroupChatLink(group.key, chatChoice)
      const options = await newsfeedApi.listGroupChatOptions(group.key)
      setChatOptions(options)
      setChatChoice(options.linkedId || '')
      await onRefresh?.()
    } catch (error) {
      setChatError(error?.message || 'Không thay đổi được liên kết nhóm Chat.')
    } finally {
      setManageBusy(false)
    }
  }

  async function reloadManage(group) {
    const [reqs, mems] = await Promise.all([newsfeedApi.listGroupRequests(group.key, 'pending'), newsfeedApi.listGroupMembers(group.key)])
    setRequests(reqs)
    setMembers(mems)
    await onRefresh?.()
  }

  async function resolveRequest(group, requestId, action) {
    if (manageBusy) return
    setManageBusy(true)
    setManageError('')
    try {
      await newsfeedApi.resolveGroupRequest(group.key, requestId, action)
      await reloadManage(group)
    } catch (error) {
      setManageError(error?.message || 'Không xử lý được yêu cầu.')
    } finally {
      setManageBusy(false)
    }
  }

  async function changeMemberRole(group, member, role) {
    if (manageBusy) return
    setManageBusy(true)
    setManageError('')
    try {
      await newsfeedApi.updateGroupMemberRole(group.key, member.userId, role)
      await reloadManage(group)
    } catch (error) {
      setManageError(error?.message || 'Không đổi được vai trò.')
    } finally {
      setManageBusy(false)
    }
  }

  async function removeMember(group, member) {
    if (manageBusy) return
    setManageBusy(true)
    setManageError('')
    try {
      await newsfeedApi.removeGroupMember(group.key, member.userId)
      await reloadManage(group)
    } catch (error) {
      setManageError(error?.message || 'Không xóa được thành viên.')
    } finally {
      setManageBusy(false)
    }
  }

  return <section className="db-group-panel" aria-labelledby="db-groups-title">
    <div className="db-group-heading">
      <div><h2 id="db-groups-title">Nhóm</h2></div>
      <button type="button" className="db-group-primary" onClick={() => { setError(''); setCreating(true) }}>Tạo nhóm</button>
    </div>
    <div className="db-group-tabs" aria-label="Danh sách nhóm">
      <button type="button" aria-pressed={view === 'mine'} onClick={() => setView('mine')}>Nhóm của tôi</button>
      <button type="button" aria-pressed={view === 'discover'} onClick={() => setView('discover')}>Khám phá</button>
    </div>
    <input className="db-group-search" type="search" aria-label="Tìm nhóm" placeholder="Tìm nhóm theo tên hoặc giới thiệu" value={query} onChange={event => setQuery(event.target.value)} />
    {error && !creating && <p className="db-compose-error" role="alert">{error}</p>}
    <h3 className="db-group-list-heading">{view === 'mine' ? 'Nhóm bạn đã tham gia' : 'Khám phá nhóm'}</h3>
    <div className="db-group-list">
    {!query && <article className="db-group-row db-group-card">
      <div className="db-group-cover db-group-cover-company" aria-hidden="true" />
      <div className="db-group-card-body"><span className="db-group-card-avatar">TC</span><strong>Toàn công ty</strong><span className="db-group-status">Nhóm mặc định</span><p>Không gian chung của thành viên công ty</p><button type="button" className="db-group-primary db-group-card-action" onClick={onCompany}>Xem bảng tin</button></div>
    </article>}
    {visible.map((group, index) => {
      const status = memberships[group.key]
      const joined = status === 'member' || status === 'owner'
      const initials = group.label.replace(/^Nhóm\s+/i, '').split(/\s+/).slice(0, 2).map(word => word[0]).join('').toUpperCase()
      return <article className="db-group-row db-group-card" key={group.key}>
        <div className={`db-group-cover db-group-cover-${index % 3}`} aria-hidden="true" />
        <div className="db-group-card-body">
        <span className="db-group-card-avatar">{initials}</span>
        <button type="button" className="db-group-name" onClick={() => onSelect(group.key)}>
          <strong>{group.label}</strong>
        </button>
        <span className="db-group-status">{group.privacy === 'approval' ? 'Cần duyệt' : 'Tham gia tự do'}{status === 'pending' ? ' · Đã gửi yêu cầu' : ''}</span>
        <p>{group.description || 'Nhóm công việc'}</p>
        {joined ? <div className="db-group-buttons">
          <button type="button" onClick={() => onSelect(group.key)} aria-pressed={selected === group.key}>Xem nhóm</button>
          {status === 'member' && <button type="button" onClick={() => setLeaving(group)}>Rời nhóm</button>}
          {!preview && (group.canManage || group.role === 'owner' || group.role === 'admin' || status === 'owner') && <button type="button" onClick={() => openManage(group)}>Quản trị</button>}
          {(status === 'owner' || group.role === 'admin') && <span className="db-group-status">{group.role === 'admin' ? 'Quản trị viên' : 'Chủ nhóm'}</span>}
        </div> : <button type="button" className="db-group-primary" disabled={busy} onClick={() => change(group.key, status === 'pending' ? '' : group.privacy === 'approval' ? 'pending' : 'member')}>
          {status === 'pending' ? 'Hủy yêu cầu' : group.privacy === 'approval' ? 'Yêu cầu tham gia' : 'Tham gia'}
        </button>}
        </div>
      </article>
    })}</div>
    {!visible.length && <p className="db-events-note">{query ? 'Không tìm thấy nhóm phù hợp.' : 'Chưa có nhóm công việc. Mở Khám phá để xem các nhóm.'}</p>}
    {creating && <NewsDialog title="Tạo nhóm" onClose={() => { if (!busy) setCreating(false) }}>
      <form className="db-event-form" onSubmit={submit}>
        <label>Tên nhóm<input value={name} onChange={event => setName(event.target.value)} maxLength={100} required /></label>
        <label>Giới thiệu<input value={description} onChange={event => setDescription(event.target.value)} maxLength={200} /></label>
        <label>Tham gia<select value={privacy} onChange={event => setPrivacy(event.target.value)}><option value="open">Mọi người có thể tham gia</option><option value="approval">Cần quản trị viên duyệt</option></select></label>
        <p className="db-events-note">{preview ? 'Nhóm và thành viên được mô phỏng trong phiên này.' : 'Nhóm được tạo trong công ty và lưu trên máy chủ.'}</p>
        {error && <p className="db-compose-error" role="alert">{error}</p>}
        <button type="submit" className="db-compose-submit" disabled={busy || !name.trim()}>Tạo nhóm</button>
      </form>
    </NewsDialog>}
    {leaving && <NewsDialog title="Rời nhóm" onClose={() => setLeaving(null)}>
      <div className="db-dialog-content"><p>Bạn muốn rời {leaving.label}?</p><p>Sau khi rời, bạn không thể xem bài viết, bình luận và tệp của nhóm. Nội dung bạn đã đăng vẫn được giữ cho các thành viên trong nhóm.</p>
        <div className="db-dialog-buttons"><button type="button" onClick={() => setLeaving(null)}>Hủy</button>
          <button type="button" disabled={busy} onClick={() => change(leaving.key, '')}>Rời nhóm</button></div>
      </div>
    </NewsDialog>}
    {managing && <NewsDialog title={`Quản trị ${managing.label}`} onClose={() => { manageRequest.current++; setManaging(null) }} wide>
      <div className="db-dialog-content">
        {manageError && <p className="db-compose-error" role="alert">{manageError}</p>}
        <h3>Liên kết nhóm Chat</h3>
        <p className="db-events-note">Chỉ hiện nhóm Chat bạn quản trị. Thành viên của hai nhóm được quản lý riêng.</p>
        {chatError && <p className="db-compose-error" role="alert">{chatError}</p>}
        {!chatOptions && !chatError && <p className="db-events-note">Đang tải nhóm Chat…</p>}
        {chatOptions && (chatOptions.groups?.length ? <div className="db-group-buttons">
          <select aria-label="Chọn nhóm Chat" value={chatChoice} disabled={manageBusy} onChange={event => setChatChoice(event.target.value)}>
            <option value="">Chọn nhóm Chat</option>
            {chatOptions.groups.map(group => <option key={group.id} value={group.id}>{group.name}</option>)}
          </select>
          <button type="button" disabled={manageBusy || !chatChoice || chatChoice === chatOptions.linkedId} onClick={() => changeChatLink(managing)}>Liên kết</button>
          {chatOptions.linkedId && <button type="button" disabled={manageBusy} onClick={() => changeChatLink(managing, true)}>Bỏ liên kết</button>}
        </div> : <p className="db-events-note">Bạn chưa quản trị nhóm Chat nào.</p>)}
        <h3>Yêu cầu tham gia</h3>
        {requests.length ? requests.map(request => <div className="db-group-buttons" key={request.id}>
          <span>{request.requester?.name || request.requester?.id}</span>
          <button type="button" disabled={manageBusy} onClick={() => resolveRequest(managing, request.id, 'approve')}>Duyệt</button>
          <button type="button" disabled={manageBusy} onClick={() => resolveRequest(managing, request.id, 'reject')}>Từ chối</button>
        </div>) : <p className="db-events-note">Không có yêu cầu chờ duyệt.</p>}
        <h3>Thành viên</h3>
        {members.length ? members.map(member => <div className="db-group-buttons" key={member.userId}>
          <span>{member.name || member.userId}</span>
          {managing.role === 'owner' ? <select aria-label={`Vai trò ${member.name || member.userId}`} value={member.role} disabled={manageBusy} onChange={event => changeMemberRole(managing, member, event.target.value)}>
            <option value="member">Thành viên</option><option value="admin">Quản trị viên</option><option value="owner">Chủ nhóm</option>
          </select> : <span className="db-group-status">{member.role === 'owner' ? 'Chủ nhóm' : member.role === 'admin' ? 'Quản trị viên' : 'Thành viên'}</span>}
          {member.role !== 'owner' && <button type="button" disabled={manageBusy} onClick={() => removeMember(managing, member)}>Xóa</button>}
        </div>) : <p className="db-events-note">Chưa có thành viên.</p>}
      </div>
    </NewsDialog>}
  </section>
}
