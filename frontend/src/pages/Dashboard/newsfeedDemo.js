import interiorAfter from './assets/interior-after.svg'
import interiorBefore from './assets/interior-before.svg'
import blueprint from './assets/blueprint-detail.svg'
import swatches from './assets/paint-swatches.svg'
import veneer from './assets/wood-veneer.svg'
import tour from './assets/an-phu-tour.mp4'

const hour = 60 * 60 * 1000
const lan = { author: 'Ngọc Lan', initials: 'NL', role: 'Thiết kế nội thất', department: 'Ban Thiết kế' }
const khoi = { author: 'Trần Khôi', initials: 'TK', role: 'Kỹ sư QS', department: 'Phòng QS' }
const minh = { author: 'Lê Hoàng Minh', initials: 'HM', role: 'Quản lý dự án', department: 'Ban Dự án' }
const hr = { author: 'Phòng Nhân sự', initials: 'NS', role: 'Chuyên viên nhân sự', department: 'Nhân sự & Hành chính' }

const images = {
  before: { src: interiorBefore, name: 'Căn hộ An Phú trước khi thi công' },
  after: { src: interiorAfter, name: 'Phối cảnh hoàn thiện căn hộ An Phú' },
  drawing: { src: blueprint, name: 'Chi tiết chống thấm chân tường' },
  colors: { src: swatches, name: 'Ba bảng màu sơn thử nghiệm' },
  wood: { src: veneer, name: 'Mẫu veneer gỗ óc chó' },
  video: { src: tour, name: 'Mô phỏng mặt tiền An Phú', video: true },
}

export function createNewsfeedDemo(person, now = Date.now()) {
  const current = { author: person.name, initials: person.initials, own: true }
  const post = (id, age, author, fields) => ({
    id, ...author, scope: 'company', createdAt: now - age * hour, likes: 0, replies: [], ...fields,
  })
  const posts = [
    post('welcome', 1, hr, {
      text: 'Chào mừng các thành viên mới đến với Dezon! 🥰',
      background: 'sky', pinned: true, official: true, likes: 18, reaction: 'love',
      replies: [{ id: 'welcome-1', ...lan, text: 'Chào cả nhà! Mình phụ trách vật liệu cho dự án An Phú.' }],
    }),
    post('an-phu-before-after', 3, lan, {
      scope: 'anphu', kind: 'comparison', title: 'Căn hộ mẫu An Phú trước và sau hoàn thiện',
      text: 'Khu vực phòng khách đã đổi sang veneer óc chó và bổ sung đèn hắt. Mở ảnh rồi kéo thanh trượt để so sánh.',
      media: images.before, afterMedia: images.after, likes: 21, reaction: 'yay', saved: true,
      replies: [
        { id: 'an-phu-1', ...khoi, text: 'Tông gỗ lên đẹp. Cho mình xin mã vật liệu để cập nhật bảng khối lượng nhé.' },
        { id: 'an-phu-2', ...lan, parentId: 'an-phu-1', replyTo: khoi.author, text: 'Mã mẫu là VN-AP-03. Mình đính kèm ảnh mẫu ở đây.', attachment: images.wood },
      ],
    }),
    post('hoi-dap-chong-tham', 5, current, {
      scope: 'qs', kind: 'question', title: 'Cách nghiệm thu chống thấm chân tường',
      text: 'Đợt nghiệm thu căn hộ mẫu tuần này cần ghi nhận những bước nào trước khi ốp lát?',
      answerId: 'qs-answer', likes: 7, media: images.drawing,
      replies: [
        { id: 'qs-answer', ...khoi, text: 'Kiểm tra biên bản ngâm thử và chụp các vị trí cổ ống, góc tường trước khi ốp lát.' },
        { id: 'qs-comment', ...minh, text: 'Nhớ bổ sung ảnh mốc cao độ trong bộ hồ sơ nghiệm thu.' },
      ],
    }),
    post('video-an-phu', 7, minh, {
      scope: 'anphu', title: 'Video mặt tiền An Phú',
      text: 'Clip mô phỏng phương án mặt tiền để cả nhóm góp ý trước buổi duyệt.',
      media: images.video, likes: 12, reaction: 'wow',
    }),
    post('lich-nghi', 12, hr, {
      title: 'Cập nhật lịch nghỉ và bàn giao công việc',
      text: 'Các nhóm cập nhật người phụ trách thay và kiểm tra lịch trực trước kỳ nghỉ.',
      background: 'lilac', likes: 11, saved: true,
    }),
    post('mau-son-thao-dien', 20, lan, {
      scope: 'thaodien', title: 'Ba phương án màu sơn cho Thảo Điền',
      text: 'Mẫu A và C sẽ được thử dưới ánh sáng tự nhiên trước khi chốt với đội thiết kế.',
      media: images.colors, likes: 9, reaction: 'like',
    }),
    post('boc-tach-khoi-luong', 26, khoi, {
      scope: 'qs', title: 'Bảng bóc tách khu vực sảnh đã cập nhật',
      text: 'Bản mới tách khối lượng đá chân tường khỏi đá lát sàn. Team QS dùng bản này để đối chiếu báo giá.',
      edited: true, likes: 5, reaction: 'haha',
    }),
    post('chot-vat-lieu', 32, current, {
      title: 'Góp ý trước buổi duyệt vật liệu',
      text: 'Mình đã gom các mẫu cần chốt trong tuần. Ai có thêm đề xuất thì bình luận trong bài này nhé.',
      likes: 4,
    }),
    post('cap-nhat-gio-hen', 40, minh, {
      scope: 'thaodien', title: 'Dời giờ khảo sát hiện trường Thảo Điền',
      text: 'Giờ hẹn đang được xác nhận lại với các nhóm. Cập nhật mới sẽ được đăng sau.',
      reported: 'Nội dung không chính xác', reaction: 'sad',
    }),
    post('anh-hien-truong-mo', 46, khoi, {
      scope: 'qs', title: 'Ảnh biên bản cần chụp lại',
      text: 'Một số ảnh thiếu số căn hộ và góc chụp tổng thể. Buổi chiều nhóm sẽ chụp lại.',
      reaction: 'dislike',
    }),
    post('thong-bao-bao-ho', 52, minh, {
      scope: 'anphu', title: 'Nhắc kiểm tra bảo hộ trước giờ vào công trường',
      text: 'Đội thi công kiểm tra mũ, giày và dây đai trước khi nhận ca.',
      reaction: 'angry',
    }),
    post('ban-cu', 62, khoi, { text: 'Bản lịch khảo sát cũ đã được thay thế.', hidden: true }),
    post('tin-an-phu', 2, minh, {
      kind: 'story', scope: 'anphu', text: 'An Phú · Phối cảnh chiều nay', media: images.after, expiresAt: now + 22 * hour,
    }),
    post('tin-qs', 4, khoi, {
      kind: 'story', scope: 'qs', text: 'Phòng QS · Chi tiết cần rà soát', media: images.drawing, expiresAt: now + 20 * hour,
    }),
    post('tin-thao-dien', 8, lan, {
      kind: 'story', scope: 'thaodien', text: 'Thảo Điền · Mẫu sơn mới', media: images.colors, expiresAt: now + 16 * hour,
    }),
    post('tin-het-han', 30, hr, { kind: 'story', text: 'Tin cũ đã hết hạn', expiresAt: now - 6 * hour }),
  ]

  return {
    posts,
    groups: [
      { key: 'anphu', label: 'Nhóm An Phú', description: 'Phối hợp dự án An Phú', privacy: 'open' },
      { key: 'thaodien', label: 'Nhóm Thảo Điền', description: 'Dự án Thảo Điền', privacy: 'approval' },
      { key: 'bim', label: 'Cộng đồng BIM', description: 'Trao đổi kiến thức và công cụ BIM', privacy: 'open' },
      { key: 'vatlieu', label: 'Thư viện vật liệu', description: 'Chia sẻ và lựa chọn vật liệu', privacy: 'approval' },
    ],
    memberships: { anphu: 'member', thaodien: 'member' },
    followed: [lan.author, khoi.author],
    friends: { [lan.author]: 'friends', [khoi.author]: 'incoming', [minh.author]: 'pending' },
    draft: { kind: 'post', scope: 'company', text: 'Bản nháp mẫu về buổi nghiệm thu tuần này.' },
  }
}
