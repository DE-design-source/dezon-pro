package newsfeed

import (
	"context"
	"errors"
	"regexp"
	"strconv"
	"strings"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

var (
	errRequestNotFound = apperr.NotFound("Không tìm thấy yêu cầu tham gia")
	errMemberNotFound  = apperr.NotFound("Không tìm thấy thành viên nhóm")
	errOwnerLast       = apperr.E(409, "Chủ nhóm cuối cùng không thể rời hoặc bị hạ quyền", "LAST_OWNER")
	errRequestDecided  = apperr.E(409, "Yêu cầu tham gia đã được xử lý", "REQUEST_DECIDED")
	reGroupUUID        = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
)

func groupActive(row *omap.Map) bool {
	return row != nil && jsval.Str(row.Val("trang_thai")) == "active" && jsval.IsNullish(row.Val("xoa_luc"))
}

func (s *Service) userName(ctx context.Context, uid string) string {
	if s.users != nil && uid != "" {
		if row, err := s.users.GetByID(ctx, uid); err == nil && row != nil {
			if n := displayName(row); n != "" {
				return n
			}
		}
	}
	return ""
}

func (s *Service) groupOut(ctx context.Context, group, membership, pending *omap.Map) *omap.Map {
	memberState := "none"
	var role any
	if membership != nil {
		st := jsval.Str(membership.Val("trang_thai"))
		if st == "active" {
			memberState = "active"
			role = jsval.Str(membership.Val("vai_tro"))
		} else if st == "left" || st == "removed" {
			memberState = st
		}
	}
	requestStatus := any(nil)
	if pending != nil && memberState != "active" {
		memberState = "pending"
		requestStatus = "pending"
	}
	canManage := memberState == "active" && (role == "owner" || role == "admin")
	canPost := memberState == "active"
	return omap.Of(
		"id", jsval.Str(group.Val("id")),
		"name", jsval.Str(group.Val("ten")),
		"description", jsval.Str(group.Val("mo_ta")),
		"joinPolicy", jsval.Str(group.Val("che_do_vao")),
		"status", jsval.Str(group.Val("trang_thai")),
		// Mã hội thoại chỉ trả qua thao tác đã kiểm quyền Chat, không lộ qua khám phá nhóm.
		"chatConversationId", nil,
		"role", role,
		"membership", memberState,
		"requestStatus", requestStatus,
		"canManage", canManage,
		"canCreatePost", canPost,
		"createdBy", nullableID(group.Val("nguoi_tao")),
		"createdByName", jsval.Str(group.Val("ten_nguoi_tao")),
		"version", jsval.ToNumber(group.Val("phien_ban")),
		"createdAt", normalizeISO(group.Val("ngay_tao")),
		"updatedAt", normalizeISO(group.Val("cap_nhat")),
	)
}

func (s *Service) groupState(ctx context.Context, groupID float64, uid string) (*omap.Map, *omap.Map, error) {
	membership, err := s.repo.GetMembership(ctx, groupID, uid, false)
	if err != nil {
		return nil, nil, err
	}
	pending, err := s.repo.FindPendingRequest(ctx, groupID, uid, false)
	if err != nil {
		return nil, nil, err
	}
	return membership, pending, nil
}

func (s *Service) groupResult(ctx context.Context, group, membership, pending *omap.Map) *omap.Map {
	return omap.Of("group", s.groupOut(ctx, group, membership, pending))
}

func (s *Service) groupByID(ctx context.Context, id float64) (*omap.Map, error) {
	group, err := s.repo.GetGroup(ctx, id, false)
	if err != nil {
		return nil, err
	}
	if !groupActive(group) {
		return nil, errGroupNotFound
	}
	return group, nil
}

// CreateGroup (D6): actor có newsfeed/tintuc/create tạo nhóm; nhóm + membership owner trong cùng transaction.
func (s *Service) CreateGroup(ctx context.Context, a *actor.Actor, body *omap.Map) (*omap.Map, error) {
	_, uid, err := s.allow(ctx, a, "create")
	if err != nil {
		return nil, err
	}
	in, err := parseGroupCreate(body)
	if err != nil {
		return nil, err
	}
	name, err := s.authorName(ctx, a)
	if err != nil {
		return nil, err
	}
	now := s.nowISO()
	var groupID any
	err = s.tx(ctx, func(ctx context.Context) error {
		idem, err := s.repo.InsertIdempotency(ctx, omap.Of(
			"tai_khoan_id", uid, "thao_tac", opGroupCreate, "ma_yeu_cau", in.requestID, "ma_bam", in.hash, "ngay_tao", now,
		))
		if err != nil {
			if database.CodeOf(err) == "23505" {
				return errIdemDup
			}
			return err
		}
		group, err := s.repo.InsertGroup(ctx, omap.Of(
			"ten", in.name, "mo_ta", in.description, "che_do_vao", in.joinPolicy, "trang_thai", "active",
			"nguoi_tao", uid, "ten_nguoi_tao", name, "phien_ban", float64(1), "ngay_tao", now, "cap_nhat", now,
		))
		if err != nil {
			return err
		}
		groupID = group.Val("id")
		if _, err := s.repo.InsertMembership(ctx, omap.Of(
			"nhom_id", groupID, "tai_khoan_id", uid, "vai_tro", "owner", "trang_thai", "active", "phien_ban", float64(1),
			"tham_gia_luc", now, "ngay_tao", now, "cap_nhat", now,
		)); err != nil {
			return err
		}
		return s.repo.SetIdempotencyResult(ctx, idem.Val("id"), groupID)
	})
	if errors.Is(err, errIdemDup) {
		existing, err := s.repo.GetIdempotency(ctx, uid, opGroupCreate, in.requestID)
		if err != nil {
			return nil, err
		}
		if existing == nil {
			return nil, apperr.E(409, "Yêu cầu trùng đang được xử lý, thử lại", CodeIdem)
		}
		if jsval.Str(existing.Val("ma_bam")) != in.hash {
			return nil, apperr.E(409, "clientRequestId đã được dùng với nội dung khác", CodeIdem)
		}
		rid := existing.Val("ket_qua_id")
		if jsval.IsNullish(rid) {
			return nil, apperr.E(409, "Yêu cầu trùng đang được xử lý, thử lại", CodeIdem)
		}
		group, err := s.repo.GetGroup(ctx, jsval.ToNumber(rid), false)
		if err != nil {
			return nil, err
		}
		if group == nil {
			return nil, errGroupNotFound
		}
		m, p, err := s.groupState(ctx, jsval.ToNumber(group.Val("id")), uid)
		if err != nil {
			return nil, err
		}
		return s.groupResult(ctx, group, m, p), nil
	}
	if err != nil {
		return nil, err
	}
	group, err := s.repo.GetGroup(ctx, jsval.ToNumber(groupID), false)
	if err != nil {
		return nil, err
	}
	if group == nil {
		return nil, errGroupNotFound
	}
	m, p, err := s.groupState(ctx, jsval.ToNumber(group.Val("id")), uid)
	if err != nil {
		return nil, err
	}
	return s.groupResult(ctx, group, m, p), nil
}

// ListGroups: danh sách metadata nhóm active trong công ty; view=mine lọc nhóm đang tham gia.
func (s *Service) ListGroups(ctx context.Context, a *actor.Actor, view string) (*omap.Map, error) {
	_, uid, err := s.allow(ctx, a, "view")
	if err != nil {
		return nil, err
	}
	view = strings.TrimSpace(view)
	if view != "" && view != "all" && view != "mine" && view != "discover" {
		return nil, apperr.BadRequest("view không hợp lệ (mine / discover / all)")
	}
	groups, err := s.repo.ListGroups(ctx, "trang_thai=eq.active&xoa_luc=is.null", "ngay_tao.asc,id.asc", 500)
	if err != nil {
		return nil, err
	}
	members, err := s.repo.MembershipsOfUser(ctx, uid)
	if err != nil {
		return nil, err
	}
	mByGroup := map[string]*omap.Map{}
	for _, m := range members {
		mByGroup[jsval.Str(m.Val("nhom_id"))] = m
	}
	pending, err := s.repo.PendingRequestsOfUser(ctx, uid)
	if err != nil {
		return nil, err
	}
	pByGroup := map[string]*omap.Map{}
	for _, p := range pending {
		pByGroup[jsval.Str(p.Val("nhom_id"))] = p
	}
	out := make([]any, 0, len(groups))
	for _, g := range groups {
		gid := jsval.Str(g.Val("id"))
		m := mByGroup[gid]
		if view == "mine" && (m == nil || jsval.Str(m.Val("trang_thai")) != "active") {
			continue
		}
		out = append(out, s.groupOut(ctx, g, m, pByGroup[gid]))
	}
	return omap.Of("groups", out), nil
}

func (s *Service) GetGroup(ctx context.Context, a *actor.Actor, id float64) (*omap.Map, error) {
	_, uid, err := s.allow(ctx, a, "view")
	if err != nil {
		return nil, err
	}
	group, err := s.groupByID(ctx, id)
	if err != nil {
		return nil, err
	}
	m, p, err := s.groupState(ctx, id, uid)
	if err != nil {
		return nil, err
	}
	return s.groupResult(ctx, group, m, p), nil
}

func (s *Service) requireGroupManager(ctx context.Context, groupID float64, uid string) (*omap.Map, *omap.Map, error) {
	m, err := s.repo.GetMembership(ctx, groupID, uid, false)
	if err != nil {
		return nil, nil, err
	}
	if m == nil || jsval.Str(m.Val("trang_thai")) != "active" {
		return nil, nil, errGroupNotFound
	}
	role := jsval.Str(m.Val("vai_tro"))
	if role != "owner" && role != "admin" {
		return nil, nil, apperr.Forbidden("Chỉ chủ nhóm hoặc quản trị nhóm được làm việc này")
	}
	return m, nil, nil
}

func (s *Service) UpdateGroup(ctx context.Context, a *actor.Actor, id float64, body *omap.Map) (*omap.Map, error) {
	_, uid, err := s.allow(ctx, a, "view")
	if err != nil {
		return nil, err
	}
	p, err := parseGroupPatch(body)
	if err != nil {
		return nil, err
	}
	now := s.nowISO()
	var outGroup *omap.Map
	err = s.tx(ctx, func(ctx context.Context) error {
		group, err := s.repo.GetGroup(ctx, id, true)
		if err != nil {
			return err
		}
		if !groupActive(group) {
			return errGroupNotFound
		}
		if _, _, err := s.requireGroupManager(ctx, id, uid); err != nil {
			return err
		}
		curV := int(jsval.ToNumber(group.Val("phien_ban")))
		if p.version != curV {
			return apperr.E(409, "Nhóm vừa được người khác sửa, tải lại rồi thử lại", CodeStale)
		}
		patch := omap.New()
		if p.name != nil {
			patch.Set("ten", *p.name)
		}
		if p.description != nil {
			patch.Set("mo_ta", *p.description)
		}
		if p.joinPolicy != nil {
			patch.Set("che_do_vao", *p.joinPolicy)
		}
		patch.Set("phien_ban", float64(curV+1)).Set("cap_nhat", now)
		updated, err := s.repo.UpdateGroup(ctx, id, curV, patch)
		if err != nil {
			return err
		}
		if updated == nil {
			return apperr.E(409, "Nhóm vừa được người khác sửa, tải lại rồi thử lại", CodeStale)
		}
		outGroup = updated
		return nil
	})
	if err != nil {
		return nil, err
	}
	m, pnd, err := s.groupState(ctx, id, uid)
	if err != nil {
		return nil, err
	}
	return s.groupResult(ctx, outGroup, m, pnd), nil
}

func (s *Service) joinGroup(ctx context.Context, a *actor.Actor, id float64, explicitRequest bool) (*omap.Map, error) {
	_, uid, err := s.allow(ctx, a, "view")
	if err != nil {
		return nil, err
	}
	now := s.nowISO()
	var outGroup, outMember, outPending *omap.Map
	err = s.tx(ctx, func(ctx context.Context) error {
		group, err := s.repo.GetGroup(ctx, id, true)
		if err != nil {
			return err
		}
		if !groupActive(group) {
			return errGroupNotFound
		}
		m, err := s.repo.GetMembership(ctx, id, uid, true)
		if err != nil {
			return err
		}
		if m != nil && jsval.Str(m.Val("trang_thai")) == "active" {
			outGroup, outMember = group, m
			return nil
		}
		policy := jsval.Str(group.Val("che_do_vao"))
		if explicitRequest && policy != "approval" {
			return apperr.BadRequest("Nhóm mở không cần gửi yêu cầu tham gia")
		}
		if policy == "approval" {
			pending, err := s.repo.FindPendingRequest(ctx, id, uid, true)
			if err != nil {
				return err
			}
			if pending == nil {
				pending, err = s.repo.InsertJoinRequest(ctx, omap.Of(
					"nhom_id", id, "nguoi_xin_id", uid, "trang_thai", "pending", "ngay_tao", now, "cap_nhat", now,
				))
				if err != nil {
					return err
				}
				reqID := jsval.ToNumber(pending.Val("id"))
				members, err := s.repo.ListMemberships(ctx, id, "id.asc")
				if err != nil {
					return err
				}
				for _, mem := range members {
					if jsval.Str(mem.Val("trang_thai")) != "active" {
						continue
					}
					role := jsval.Str(mem.Val("vai_tro"))
					target := jsval.Str(mem.Val("tai_khoan_id"))
					if (role != "owner" && role != "admin") || target == "" || target == uid {
						continue
					}
					key := "group-request:" + strconv.FormatInt(int64(reqID), 10) + ":" + target
					if err := s.enqueueNotificationTx(ctx, key, target, "nf_group_join_request", "Có yêu cầu tham gia nhóm",
						"Một thành viên muốn tham gia nhóm", groupRef(id), now); err != nil {
						return err
					}
				}
			}
			outGroup, outMember, outPending = group, m, pending
			return nil
		}
		if m != nil {
			curV := int(jsval.ToNumber(m.Val("phien_ban")))
			updated, err := s.repo.UpdateMembership(ctx, jsval.ToNumber(m.Val("id")), curV, omap.Of(
				"vai_tro", "member", "trang_thai", "active", "roi_luc", nil, "tham_gia_luc", now, "phien_ban", float64(curV+1), "cap_nhat", now,
			))
			if err != nil {
				return err
			}
			if updated == nil {
				return apperr.E(409, "Thành viên nhóm vừa thay đổi, thử lại", CodeStale)
			}
			outMember = updated
		} else {
			created, err := s.repo.InsertMembership(ctx, omap.Of(
				"nhom_id", id, "tai_khoan_id", uid, "vai_tro", "member", "trang_thai", "active", "phien_ban", float64(1),
				"tham_gia_luc", now, "ngay_tao", now, "cap_nhat", now,
			))
			if err != nil {
				return err
			}
			outMember = created
		}
		outGroup = group
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.afterMutationNotify(ctx)
	return s.groupResult(ctx, outGroup, outMember, outPending), nil
}

// JoinGroup: tham gia nhóm open (active) hoặc gửi yêu cầu pending nếu nhóm approval; idempotent.
func (s *Service) JoinGroup(ctx context.Context, a *actor.Actor, id float64) (*omap.Map, error) {
	return s.joinGroup(ctx, a, id, false)
}

// CreateJoinRequest: chỉ nhóm approval mới nhận yêu cầu tham gia (pending).
func (s *Service) CreateJoinRequest(ctx context.Context, a *actor.Actor, id float64) (*omap.Map, error) {
	return s.joinGroup(ctx, a, id, true)
}

// LeaveGroup: rời nhóm active (bảo vệ owner cuối) hoặc hủy yêu cầu pending của chính mình; idempotent.
func (s *Service) LeaveGroup(ctx context.Context, a *actor.Actor, id float64) (*omap.Map, error) {
	_, uid, err := s.allow(ctx, a, "view")
	if err != nil {
		return nil, err
	}
	now := s.nowISO()
	var outGroup, outMember *omap.Map
	err = s.tx(ctx, func(ctx context.Context) error {
		group, err := s.repo.GetGroup(ctx, id, true)
		if err != nil {
			return err
		}
		if !groupActive(group) {
			return errGroupNotFound
		}
		m, err := s.repo.GetMembership(ctx, id, uid, true)
		if err != nil {
			return err
		}
		if m != nil && jsval.Str(m.Val("trang_thai")) == "active" {
			if jsval.Str(m.Val("vai_tro")) == "owner" {
				all, err := s.repo.ListMemberships(ctx, id, "id.asc")
				if err != nil {
					return err
				}
				owners := 0
				for _, x := range all {
					if jsval.Str(x.Val("trang_thai")) == "active" && jsval.Str(x.Val("vai_tro")) == "owner" {
						owners++
					}
				}
				if owners <= 1 {
					return errOwnerLast
				}
			}
			curV := int(jsval.ToNumber(m.Val("phien_ban")))
			updated, err := s.repo.UpdateMembership(ctx, jsval.ToNumber(m.Val("id")), curV, omap.Of(
				"trang_thai", "left", "roi_luc", now, "phien_ban", float64(curV+1), "cap_nhat", now,
			))
			if err != nil {
				return err
			}
			if updated == nil {
				return apperr.E(409, "Thành viên nhóm vừa thay đổi, thử lại", CodeStale)
			}
			outGroup, outMember = group, updated
			return nil
		}
		pending, err := s.repo.FindPendingRequest(ctx, id, uid, true)
		if err != nil {
			return err
		}
		if pending != nil {
			if _, err := s.repo.UpdateJoinRequest(ctx, jsval.ToNumber(pending.Val("id")), omap.Of(
				"trang_thai", "cancelled", "duyet_luc", now, "cap_nhat", now,
			)); err != nil {
				return err
			}
		}
		outGroup, outMember = group, m
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.groupResult(ctx, outGroup, outMember, nil), nil
}

func (s *Service) requestOut(ctx context.Context, r *omap.Map) *omap.Map {
	requesterID := jsval.Str(r.Val("nguoi_xin_id"))
	return omap.Of(
		"id", jsval.Str(r.Val("id")),
		"groupId", jsval.Str(r.Val("nhom_id")),
		"requester", omap.Of("id", requesterID, "name", s.userName(ctx, requesterID)),
		"status", jsval.Str(r.Val("trang_thai")),
		"reviewedBy", nullableID(r.Val("nguoi_duyet_id")),
		"reviewedAt", func() any {
			if v := normalizeISO(r.Val("duyet_luc")); v != "" {
				return v
			}
			return nil
		}(),
		"createdAt", normalizeISO(r.Val("ngay_tao")),
		"updatedAt", normalizeISO(r.Val("cap_nhat")),
	)
}

func (s *Service) ListJoinRequests(ctx context.Context, a *actor.Actor, id float64, status string) (*omap.Map, error) {
	_, uid, err := s.allow(ctx, a, "view")
	if err != nil {
		return nil, err
	}
	if _, err := s.groupByID(ctx, id); err != nil {
		return nil, err
	}
	if _, _, err := s.requireGroupManager(ctx, id, uid); err != nil {
		return nil, err
	}
	filter := ""
	status = strings.TrimSpace(status)
	switch status {
	case "":
		filter = ""
	case "pending", "approved", "rejected", "cancelled":
		filter = "trang_thai=eq." + status
	default:
		return nil, apperr.BadRequest("Trạng thái yêu cầu không hợp lệ")
	}
	rows, err := s.repo.ListJoinRequests(ctx, id, filter, "ngay_tao.asc,id.asc", 500)
	if err != nil {
		return nil, err
	}
	out := make([]any, 0, len(rows))
	for _, r := range rows {
		out = append(out, s.requestOut(ctx, r))
	}
	return omap.Of("requests", out), nil
}

func (s *Service) ResolveJoinRequest(ctx context.Context, a *actor.Actor, groupID, requestID float64, action string) (*omap.Map, error) {
	_, uid, err := s.allow(ctx, a, "view")
	if err != nil {
		return nil, err
	}
	now := s.nowISO()
	var outReq *omap.Map
	err = s.tx(ctx, func(ctx context.Context) error {
		group, err := s.repo.GetGroup(ctx, groupID, true)
		if err != nil {
			return err
		}
		if !groupActive(group) {
			return errGroupNotFound
		}
		if _, _, err := s.requireGroupManager(ctx, groupID, uid); err != nil {
			return err
		}
		req, err := s.repo.GetJoinRequest(ctx, requestID, true)
		if err != nil {
			return err
		}
		if req == nil || jsval.ToNumber(req.Val("nhom_id")) != groupID {
			return errRequestNotFound
		}
		if jsval.Str(req.Val("trang_thai")) != "pending" {
			return errRequestDecided
		}
		if action == "approved" {
			requester := jsval.Str(req.Val("nguoi_xin_id"))
			m, err := s.repo.GetMembership(ctx, groupID, requester, true)
			if err != nil {
				return err
			}
			if m == nil {
				if _, err := s.repo.InsertMembership(ctx, omap.Of(
					"nhom_id", groupID, "tai_khoan_id", requester, "vai_tro", "member", "trang_thai", "active",
					"phien_ban", float64(1), "tham_gia_luc", now, "ngay_tao", now, "cap_nhat", now,
				)); err != nil {
					return err
				}
			} else if jsval.Str(m.Val("trang_thai")) != "active" {
				curV := int(jsval.ToNumber(m.Val("phien_ban")))
				updated, err := s.repo.UpdateMembership(ctx, jsval.ToNumber(m.Val("id")), curV, omap.Of(
					"vai_tro", "member", "trang_thai", "active", "roi_luc", nil, "tham_gia_luc", now, "phien_ban", float64(curV+1), "cap_nhat", now,
				))
				if err != nil {
					return err
				}
				if updated == nil {
					return apperr.E(409, "Thành viên nhóm vừa thay đổi, thử lại", CodeStale)
				}
			}
		}
		updated, err := s.repo.UpdateJoinRequest(ctx, requestID, omap.Of(
			"trang_thai", action, "nguoi_duyet_id", uid, "duyet_luc", now, "cap_nhat", now,
		))
		if err != nil {
			return err
		}
		if updated == nil {
			return errRequestNotFound
		}
		outReq = updated
		requester := jsval.Str(req.Val("nguoi_xin_id"))
		if requester != "" && requester != uid {
			kind, title, body := "nf_group_request_approved", "Yêu cầu tham gia nhóm đã được duyệt", "Yêu cầu tham gia nhóm của bạn đã được duyệt"
			if action == "rejected" {
				kind, title, body = "nf_group_request_rejected", "Yêu cầu tham gia nhóm bị từ chối", "Yêu cầu tham gia nhóm của bạn đã bị từ chối"
			}
			key := "group-resolve:" + strconv.FormatInt(int64(requestID), 10) + ":" + requester
			if err := s.enqueueNotificationTx(ctx, key, requester, kind, title, body, groupRef(groupID), now); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.afterMutationNotify(ctx)
	return omap.Of("request", s.requestOut(ctx, outReq)), nil
}

func (s *Service) CancelJoinRequest(ctx context.Context, a *actor.Actor, groupID, requestID float64) (*omap.Map, error) {
	_, uid, err := s.allow(ctx, a, "view")
	if err != nil {
		return nil, err
	}
	now := s.nowISO()
	var outReq *omap.Map
	err = s.tx(ctx, func(ctx context.Context) error {
		group, err := s.repo.GetGroup(ctx, groupID, true)
		if err != nil {
			return err
		}
		if !groupActive(group) {
			return errGroupNotFound
		}
		req, err := s.repo.GetJoinRequest(ctx, requestID, true)
		if err != nil {
			return err
		}
		if req == nil || jsval.ToNumber(req.Val("nhom_id")) != groupID {
			return errRequestNotFound
		}
		if jsval.Str(req.Val("nguoi_xin_id")) != uid {
			return apperr.Forbidden("Chỉ người gửi được hủy yêu cầu tham gia")
		}
		if jsval.Str(req.Val("trang_thai")) != "pending" {
			return errRequestDecided
		}
		updated, err := s.repo.UpdateJoinRequest(ctx, requestID, omap.Of(
			"trang_thai", "cancelled", "duyet_luc", now, "cap_nhat", now,
		))
		if err != nil {
			return err
		}
		outReq = updated
		return nil
	})
	if err != nil {
		return nil, err
	}
	return omap.Of("request", s.requestOut(ctx, outReq)), nil
}

func (s *Service) ListMembers(ctx context.Context, a *actor.Actor, id float64) (*omap.Map, error) {
	_, uid, err := s.allow(ctx, a, "view")
	if err != nil {
		return nil, err
	}
	if _, err := s.groupByID(ctx, id); err != nil {
		return nil, err
	}
	m, err := s.repo.GetMembership(ctx, id, uid, false)
	if err != nil {
		return nil, err
	}
	if m == nil || jsval.Str(m.Val("trang_thai")) != "active" {
		return nil, errGroupNotFound
	}
	rows, err := s.repo.ListMemberships(ctx, id, "id.asc")
	if err != nil {
		return nil, err
	}
	out := []any{}
	for _, r := range rows {
		if jsval.Str(r.Val("trang_thai")) != "active" {
			continue
		}
		uid := jsval.Str(r.Val("tai_khoan_id"))
		out = append(out, omap.Of(
			"userId", uid,
			"name", s.userName(ctx, uid),
			"role", jsval.Str(r.Val("vai_tro")),
			"joinedAt", normalizeISO(r.Val("tham_gia_luc")),
		))
	}
	return omap.Of("members", out), nil
}

func (s *Service) UpdateMemberRole(ctx context.Context, a *actor.Actor, groupID float64, targetID, role string) (*omap.Map, error) {
	_, uid, err := s.allow(ctx, a, "view")
	if err != nil {
		return nil, err
	}
	if !reGroupUUID.MatchString(targetID) {
		return nil, errMemberNotFound
	}
	now := s.nowISO()
	var outMember *omap.Map
	err = s.tx(ctx, func(ctx context.Context) error {
		group, err := s.repo.GetGroup(ctx, groupID, true)
		if err != nil {
			return err
		}
		if !groupActive(group) {
			return errGroupNotFound
		}
		actorM, err := s.repo.GetMembership(ctx, groupID, uid, false)
		if err != nil {
			return err
		}
		if actorM == nil || jsval.Str(actorM.Val("trang_thai")) != "active" {
			return errGroupNotFound
		}
		if jsval.Str(actorM.Val("vai_tro")) != "owner" {
			return apperr.Forbidden("Chỉ chủ nhóm được đổi vai trò thành viên")
		}
		target, err := s.repo.GetMembership(ctx, groupID, targetID, true)
		if err != nil {
			return err
		}
		if target == nil || jsval.Str(target.Val("trang_thai")) != "active" {
			return errMemberNotFound
		}
		curRole := jsval.Str(target.Val("vai_tro"))
		if curRole == role {
			outMember = target
			return nil
		}
		if curRole == "owner" && role != "owner" {
			all, err := s.repo.ListMemberships(ctx, groupID, "id.asc")
			if err != nil {
				return err
			}
			owners := 0
			for _, x := range all {
				if jsval.Str(x.Val("trang_thai")) == "active" && jsval.Str(x.Val("vai_tro")) == "owner" {
					owners++
				}
			}
			if owners <= 1 {
				return errOwnerLast
			}
		}
		curV := int(jsval.ToNumber(target.Val("phien_ban")))
		updated, err := s.repo.UpdateMembership(ctx, jsval.ToNumber(target.Val("id")), curV, omap.Of(
			"vai_tro", role, "phien_ban", float64(curV+1), "cap_nhat", now,
		))
		if err != nil {
			return err
		}
		if updated == nil {
			return apperr.E(409, "Thành viên nhóm vừa thay đổi, thử lại", CodeStale)
		}
		outMember = updated
		return nil
	})
	if err != nil {
		return nil, err
	}
	return omap.Of("member", omap.Of(
		"userId", jsval.Str(outMember.Val("tai_khoan_id")),
		"name", s.userName(ctx, jsval.Str(outMember.Val("tai_khoan_id"))),
		"role", jsval.Str(outMember.Val("vai_tro")),
		"joinedAt", normalizeISO(outMember.Val("tham_gia_luc")),
	)), nil
}

func (s *Service) RemoveMember(ctx context.Context, a *actor.Actor, groupID float64, targetID string) (*omap.Map, error) {
	_, uid, err := s.allow(ctx, a, "view")
	if err != nil {
		return nil, err
	}
	if !reGroupUUID.MatchString(targetID) {
		return nil, errMemberNotFound
	}
	if targetID == uid {
		return nil, apperr.BadRequest("Hãy dùng chức năng rời nhóm để tự rời")
	}
	now := s.nowISO()
	err = s.tx(ctx, func(ctx context.Context) error {
		group, err := s.repo.GetGroup(ctx, groupID, true)
		if err != nil {
			return err
		}
		if !groupActive(group) {
			return errGroupNotFound
		}
		actorM, err := s.repo.GetMembership(ctx, groupID, uid, false)
		if err != nil {
			return err
		}
		if actorM == nil || jsval.Str(actorM.Val("trang_thai")) != "active" {
			return errGroupNotFound
		}
		actorRole := jsval.Str(actorM.Val("vai_tro"))
		if actorRole != "owner" && actorRole != "admin" {
			return apperr.Forbidden("Chỉ chủ nhóm hoặc quản trị nhóm được xóa thành viên")
		}
		target, err := s.repo.GetMembership(ctx, groupID, targetID, true)
		if err != nil {
			return err
		}
		if target == nil || jsval.Str(target.Val("trang_thai")) != "active" {
			return errMemberNotFound
		}
		targetRole := jsval.Str(target.Val("vai_tro"))
		if targetRole == "owner" {
			return apperr.BadRequest("Không thể xóa chủ nhóm; hãy hạ quyền trước")
		}
		if actorRole == "admin" && targetRole != "member" {
			return apperr.Forbidden("Quản trị nhóm chỉ được xóa thành viên thường")
		}
		curV := int(jsval.ToNumber(target.Val("phien_ban")))
		updated, err := s.repo.UpdateMembership(ctx, jsval.ToNumber(target.Val("id")), curV, omap.Of(
			"trang_thai", "removed", "roi_luc", now, "phien_ban", float64(curV+1), "cap_nhat", now,
		))
		if err != nil {
			return err
		}
		if updated == nil {
			return apperr.E(409, "Thành viên nhóm vừa thay đổi, thử lại", CodeStale)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return omap.Of("ok", true), nil
}

// GroupPosts: bảng tin của nhóm; chỉ thành viên active hiện tại (kể cả super/admin ngoài nhóm -> 404).
func (s *Service) GroupPosts(ctx context.Context, a *actor.Actor, id float64, cursor, limitRaw string) (*omap.Map, error) {
	return s.ListPostsQuery(ctx, a, FeedQuery{Cursor: cursor, Limit: limitRaw, Scope: "group", GroupID: jsval.Str(id)})
}

func mapChatGroupErr(err error) error {
	switch {
	case errors.Is(err, contracts.ErrChatGroupUnavailable):
		return apperr.E(503, "Chưa nối được quyền quản trị nhóm Chat cho tài khoản này", "CHAT_GROUP_UNAVAILABLE")
	case errors.Is(err, contracts.ErrChatGroupForbidden):
		return apperr.Forbidden("Tài khoản không có quyền quản trị nhóm Chat này")
	case errors.Is(err, contracts.ErrChatGroupNotFound):
		return apperr.NotFound("Không tìm thấy nhóm Chat")
	default:
		return err
	}
}

// GroupChatOptions chỉ cho quản trị viên nhóm Newsfeed chọn các nhóm Chat mình quản trị.
func (s *Service) GroupChatOptions(ctx context.Context, a *actor.Actor, groupID float64) (*omap.Map, error) {
	ct, uid, err := s.allow(ctx, a, "view")
	if err != nil {
		return nil, err
	}
	group, err := s.groupByID(ctx, groupID)
	if err != nil {
		return nil, err
	}
	if _, _, err := s.requireGroupManager(ctx, groupID, uid); err != nil {
		return nil, err
	}
	if s.chatGroups == nil {
		return nil, apperr.E(503, "Chưa nối Chat để liên kết nhóm", "CHAT_GROUP_UNAVAILABLE")
	}
	groups, err := s.chatGroups.ListManagedChatGroups(ctx, a, ct)
	if err != nil {
		return nil, mapChatGroupErr(err)
	}
	current := jsval.Str(group.Val("hoi_thoai_chat_id"))
	var linked any
	out := make([]any, 0, len(groups))
	for _, item := range groups {
		out = append(out, omap.Of("id", item.ID, "name", item.Name))
		if item.ID == current {
			linked = item.ID
		}
	}
	return omap.Of("groups", out, "linkedId", linked), nil
}

// SetGroupChatLink: chỉ liên kết tham chiếu chat_conversation_id khi actor quản trị cả nhóm Newsfeed (owner/admin) lẫn
// nhóm Chat (owner/admin + còn quyền Chat). Không sửa thành viên/quyền Chat, không đồng bộ hai nhóm.
func (s *Service) SetGroupChatLink(ctx context.Context, a *actor.Actor, groupID, conversationID float64, clear bool) (*omap.Map, error) {
	ct, uid, err := s.allow(ctx, a, "view")
	if err != nil {
		return nil, err
	}
	group, err := s.groupByID(ctx, groupID)
	if err != nil {
		return nil, err
	}
	if _, _, err := s.requireGroupManager(ctx, groupID, uid); err != nil {
		return nil, err
	}
	if clear && jsval.IsNullish(group.Val("hoi_thoai_chat_id")) {
		m, p, err := s.groupState(ctx, groupID, uid)
		if err != nil {
			return nil, err
		}
		return s.groupResult(ctx, group, m, p), nil
	}
	if s.chatGroups == nil {
		return nil, apperr.E(503, "Chưa nối Chat để liên kết nhóm", "CHAT_GROUP_UNAVAILABLE")
	}
	targetConv := conversationID
	if clear {
		targetConv = jsval.ToNumber(group.Val("hoi_thoai_chat_id"))
	}
	if targetConv <= 0 {
		return nil, apperr.BadRequest("Thiếu conversationId")
	}
	if err := s.chatGroups.ValidateChatGroupManager(ctx, a, ct, int64(targetConv)); err != nil {
		return nil, mapChatGroupErr(err)
	}
	previousConv := jsval.ToNumber(group.Val("hoi_thoai_chat_id"))
	if !clear && previousConv > 0 && previousConv != conversationID {
		if err := s.chatGroups.ValidateChatGroupManager(ctx, a, ct, int64(previousConv)); err != nil {
			return nil, mapChatGroupErr(err)
		}
	}
	now := s.nowISO()
	var outGroup *omap.Map
	err = s.tx(ctx, func(ctx context.Context) error {
		cur, err := s.repo.GetGroup(ctx, groupID, true)
		if err != nil {
			return err
		}
		if !groupActive(cur) {
			return errGroupNotFound
		}
		if _, _, err := s.requireGroupManager(ctx, groupID, uid); err != nil {
			return err
		}
		if jsval.ToNumber(cur.Val("hoi_thoai_chat_id")) != previousConv {
			return apperr.E(409, "Liên kết nhóm vừa thay đổi, tải lại rồi thử lại", CodeStale)
		}
		curV := int(jsval.ToNumber(cur.Val("phien_ban")))
		if clear && jsval.IsNullish(cur.Val("hoi_thoai_chat_id")) {
			outGroup = cur
			return nil
		}
		if !clear && jsval.ToNumber(cur.Val("hoi_thoai_chat_id")) == conversationID {
			outGroup = cur
			return nil
		}
		var val any
		if !clear {
			val = conversationID
		}
		updated, err := s.repo.UpdateGroup(ctx, groupID, curV, omap.Of("hoi_thoai_chat_id", val, "phien_ban", float64(curV+1), "cap_nhat", now))
		if err != nil {
			return err
		}
		if updated == nil {
			return apperr.E(409, "Nhóm vừa được người khác sửa, tải lại rồi thử lại", CodeStale)
		}
		outGroup = updated
		return nil
	})
	if err != nil {
		return nil, err
	}
	m, p, err := s.groupState(ctx, groupID, uid)
	if err != nil {
		return nil, err
	}
	result := s.groupResult(ctx, outGroup, m, p)
	if !clear {
		result.Val("group").(*omap.Map).Set("chatConversationId", jsval.Str(outGroup.Val("hoi_thoai_chat_id")))
	}
	return result, nil
}
