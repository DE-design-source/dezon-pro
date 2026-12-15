/* Dữ liệu trang Chat — lấy nguyên từ chat.html.
   Tin nhắn thật đi qua máy chủ chat (pages/Chat/state/chatStore.js); ở đây chỉ còn bảng màu
   và câu trả lời mẫu của Dezbot. */

export const COLORS = { blue:'#2F5DA8', teal:'#0E8A82', amber:'#B7791F', purple:'#7658C2', green:'#1E8E5A', pink:'#C2618F', gray:'#5B6472' };

/* ===================== Dezbot — câu trả lời mẫu (AI_KB trong chat.html) ===================== */
export const AI_KB = {
  tiendo: 'Dự án "Chung cư Riverside GĐ2" đang hoàn thành 62% khối lượng — đúng tiến độ tổng thể. Hạng mục "Hoàn thiện" có 2 đầu việc đang trễ hạn, cần ưu tiên xử lý trong tuần này.',
  chamcong: 'Hôm nay có 18/21 nhân sự đã chấm công đúng giờ, 2 người chấm công trễ và 1 người xin nghỉ phép. Tỷ lệ chuyên cần tuần này đạt 94%.',
  dongtien: 'Dòng tiền tháng này: Thu về 1.85 tỷ, Chi ra 1.42 tỷ — dương 430 triệu. Có 3 hoá đơn nhà cung cấp sắp đến hạn thanh toán trong 7 ngày tới.',
  khachhang: 'Hiện có 12 khách hàng đang trong giai đoạn đàm phán, 4 khách vừa ký hợp đồng trong tuần này. Cơ hội "Nhà phố Lô B12" có giá trị lớn nhất, đang chờ chốt hợp đồng.',
  tinnhan: 'Bạn có 1 tin nhắn chưa đọc từ Phan Bảo Ngọc. Mở mục "Chưa đọc" ở danh sách hội thoại để xem nhanh.',
  boctach: 'Bóc tách khối lượng mới nhất từ QS ghi nhận tổng giá trị vật tư khoảng 11.93 triệu trên 5 đơn mua hàng, trong đó 2 đơn chưa đặt hàng.',
  quytrinh: 'Quy trình thi công hiện tại gồm 5 bước: Khảo sát → Thiết kế → Xin phép → Thi công → Nghiệm thu. Bước "Thi công" đang được nhiều dự án thực hiện nhất.',
  default: 'Mình đã tra trong dữ liệu workspace nhưng chưa tìm thấy câu trả lời chính xác cho câu hỏi này — bạn thử hỏi cụ thể hơn về tiến độ, chấm công, dòng tiền, khách hàng, bóc tách hoặc quy trình nhé.'
};

/* Câu hỏi gửi đi khi bấm chip chủ đề ở màn hình chào (labels trong chat.html) */
export const AI_TOPIC_LABELS = { tiendo:'Tiến độ dự án đang thế nào?', chamcong:'Tình hình chấm công hôm nay?', dongtien:'Dòng tiền tháng này ra sao?', khachhang:'Khách hàng nào đang tiềm năng?', tinnhan:'Tôi có tin nhắn nào chưa đọc?' };

/* Gợi ý nhanh phía trên ô nhập (data-ai-prompt trong chat.html) */
export const AI_SUGGESTS = ['Tôi có tin nhắn nào chưa đọc?', 'Tóm tắt hội thoại nhóm Riverside', 'Tóm tắt các hội thoại chưa đọc'];
