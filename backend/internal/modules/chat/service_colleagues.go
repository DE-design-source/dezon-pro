package chat

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
)

// Đồng nghiệp: nhân viên đang hoạt động cùng công ty Dezon Pro với tài khoản chat của tôi (hộp "Tin nhắn mới").
// Chỉ tài khoản chat gắn Dezon Pro (chat_users.qs_user_id) mới có công ty; tài khoản OTP / QR -> danh sách rỗng.

// ColleagueDTO: đồng nghiệp đã có tài khoản chat (nhắn được), kèm phòng ban ở Dezon Pro.
type ColleagueDTO struct {
	UserDTO
	Department string `json:"department"`
}

// NotJoinedDTO: đồng nghiệp chưa vào Chat lần nào (chưa có tài khoản chat). QsUserID = users.id để nhắn trước
// (POST /chat/colleagues/:qs_user_id/direct tạo sẵn tài khoản chat cho họ).
type NotJoinedDTO struct {
	QsUserID   string `json:"qs_user_id"`
	Name       string `json:"name"`
	Department string `json:"department"`
}

// Colleagues: đồng nghiệp cùng công ty (trừ tôi), sắp theo tên; có tài khoản chat -> colleagues, chưa có -> notJoined;
// friends = bạn bè ở công ty khác mà tài khoản Dezon Pro còn và đang hoạt động. Không trả tài khoản chat chỉ có số điện
// thoại / email (OTP) hay tài khoản chat mồ côi (tài khoản Dezon Pro đã bị xoá / khoá): hộp "Tin nhắn mới" chỉ hiện người
// có trong danh sách tài khoản.
func (s *Service) Colleagues(ctx context.Context, uid int64) ([]ColleagueDTO, []NotJoinedDTO, []UserDTO, error) {
	p, err := s.pool()
	if err != nil {
		return nil, nil, nil, err
	}
	rows, err := p.Query(ctx, `with me as (
			select u.id, u.company_id from chat_users c join users u on u.id = c.qs_user_id
			where c.id = $1 and u.company_id is not null
		)
		select c.id, u.id::text, coalesce(nullif(trim(u.full_name), ''), u.username), coalesce(trim(u.department), '')
		from users u join me on u.company_id = me.company_id and u.id <> me.id
		left join chat_users c on c.qs_user_id = u.id and not c.onboarding_pending
		where u.is_active
		order by lower(coalesce(nullif(trim(u.full_name), ''), u.username)), u.username`, uid)
	if err != nil {
		return nil, nil, nil, err
	}
	var ids []int64
	dept := map[int64]string{}
	notJoined := []NotJoinedDTO{}
	for rows.Next() {
		var id *int64
		var qsID, name, dep string
		if err := rows.Scan(&id, &qsID, &name, &dep); err != nil {
			rows.Close()
			return nil, nil, nil, err
		}
		if id == nil {
			notJoined = append(notJoined, NotJoinedDTO{QsUserID: qsID, Name: dezonName(name, ""), Department: strings.TrimSpace(dep)})
			continue
		}
		ids = append(ids, *id)
		dept[*id] = dep
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, nil, nil, err
	}
	us, err := s.orderedUsers(ctx, p, uid, ids, false, true)
	if err != nil {
		return nil, nil, nil, err
	}
	out := make([]ColleagueDTO, 0, len(us))
	for _, u := range us {
		out = append(out, ColleagueDTO{UserDTO: u, Department: dept[u.ID]})
	}
	fids, err := idList(ctx, p, `select f.friend_id from chat_friendships f
		join chat_users c on c.id = f.friend_id
		join users u on u.id = c.qs_user_id and u.is_active
		where f.user_id = $1 and f.status = 'accepted'
		and u.company_id is distinct from (select m.company_id from chat_users mc join users m on m.id = mc.qs_user_id where mc.id = $1)
		order by lower(c.display_name), c.id`, uid)
	if err != nil {
		return nil, nil, nil, err
	}
	friends, err := s.orderedUsers(ctx, p, uid, fids, true, true)
	if err != nil {
		return nil, nil, nil, err
	}
	return out, notJoined, friends, nil
}

var errNoMate = errNotFound("Không tìm thấy đồng nghiệp này trong công ty")

// DirectColleague: nhắn 1-1 với đồng nghiệp (users.id = qsID) cùng công ty, kể cả người chưa vào Chat lần nào: chưa có
// tài khoản chat thì tạo sẵn (như lúc họ tự đăng nhập: tên Dezon Pro, kết bạn với đồng nghiệp đã có tài khoản chat),
// rồi mở hội thoại 1-1. Người đó phải đang hoạt động và được quyền Chat; tôi phải là tài khoản chat gắn Dezon Pro.
func (s *Service) DirectColleague(ctx context.Context, uid int64, qsID string) (*ConversationDetailDTO, error) {
	qsID = strings.ToLower(strings.TrimSpace(qsID))
	if !reUUID.MatchString(qsID) {
		return nil, errBad("qs_user_id không hợp lệ")
	}
	if s.users == nil || s.access == nil {
		return nil, errNoUsers
	}
	p, err := s.pool()
	if err != nil {
		return nil, err
	}
	var myCo string
	// tôi phải còn đang hoạt động ở Dezon Pro: token chat còn hạn sau khi tài khoản bị khoá không được tạo tài khoản chat cho người khác
	err = p.QueryRow(ctx, `select coalesce(u.company_id::text, '') from chat_users c join users u on u.id = c.qs_user_id
		where c.id = $1 and u.is_active`, uid).Scan(&myCo)
	if noRows(err) || (err == nil && myCo == "") {
		return nil, errNoMate
	}
	if err != nil {
		return nil, err
	}
	row, err := s.users.GetByID(ctx, qsID)
	if err != nil {
		return nil, err
	}
	if row == nil || row.Val("active") == false || jsval.AsString(row.Val("cong_ty_id")) != myCo {
		return nil, errNoMate
	}
	if ok, err := s.dezonAllowed(ctx, &actor.Actor{UID: qsID, R: jsval.AsString(row.Val("role"))}); err != nil {
		return nil, err
	} else if !ok {
		return nil, errForbidden("Người này chưa được cấp quyền Chat nên chưa nhắn được. Nhờ quản trị viên cấp quyền Chat cho họ.")
	}
	name := dezonName(jsval.AsString(row.Val("ho_ten")), jsval.AsString(row.Val("username")))
	var other int64
	err = s.inTx(ctx, func(tx pgx.Tx) error {
		if err := xactLock(ctx, tx, "qs:"+qsID); err != nil {
			return err
		}
		err := tx.QueryRow(ctx, `select id from chat_users where qs_user_id = $1::uuid`, qsID).Scan(&other)
		if noRows(err) {
			return s.dezonCreateTx(ctx, tx, qsID, myCo, name, &other)
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	return s.CreateDirect(ctx, uid, other)
}
