-- Nền tảng dữ liệu Newsfeed production V1 (bảng social_*).
--   Bảng gốc thuộc công ty (có company_id): social_groups, social_media, social_posts, social_comments, social_follows,
--     social_reports, social_idempotency, social_outbox.
--   Bảng con lấy công ty qua dòng cha (không lặp company_id): social_group_members, social_group_join_requests,
--     social_post_media, social_comment_media, social_post_reactions, social_comment_reactions, social_post_saves.
-- Code: các bảng nf_* (backend/internal/modules/newsfeed); db-map.json dịch tên Việt <-> Anh; TenantTables bật lọc công ty.
-- Phạm vi: chỉ thêm schema mới, không sửa/xoá dữ liệu hiện có; chưa nhập dữ liệu mock.
-- Kiểm tra trước: có companies, users; các bảng social_* chưa tồn tại.
-- Xác minh sau: đủ bảng, ràng buộc, index; không có dòng dữ liệu nào bị tạo/xoá bởi migration này.
-- Quay lui: drop các bảng social_* theo thứ tự con trước cha (mất dữ liệu Newsfeed đã ghi); rồi chạy bản server trước migration này.

do $$ begin
  if to_regclass('public.companies') is null then
    raise exception '0125: thiếu bảng companies';
  end if;
  if to_regclass('public.users') is null then
    raise exception '0125: thiếu bảng users';
  end if;
  if to_regclass('public.social_groups') is not null or to_regclass('public.social_posts') is not null
     or to_regclass('public.social_comments') is not null or to_regclass('public.social_idempotency') is not null then
    raise exception '0125: bảng social_* đã có';
  end if;
end $$;

create table social_groups (
  id                    bigint       generated always as identity,
  company_id            uuid         not null,
  name                  text         not null,
  description           text         not null default '',
  join_policy           text         not null default 'open',
  status                text         not null default 'active',
  chat_conversation_id  bigint,
  created_by            uuid,
  created_by_name       text         not null default '',
  version               integer      not null default 1,
  created_at            timestamptz  not null default now(),
  updated_at            timestamptz  not null default now(),
  deleted_at            timestamptz,
  constraint pk_social_groups primary key (id),
  constraint uq_social_groups_id_company_id unique (id, company_id),
  constraint fk_social_groups_company_id foreign key (company_id) references companies (id) on delete cascade,
  constraint fk_social_groups_created_by foreign key (created_by) references users (id) on delete set null,
  constraint ck_social_groups_name check (btrim(name) <> '' and char_length(name) <= 200),
  constraint ck_social_groups_description check (char_length(description) <= 5000),
  constraint ck_social_groups_join_policy check (join_policy in ('open', 'approval')),
  constraint ck_social_groups_status check (status in ('active', 'archived', 'deleted')),
  constraint ck_social_groups_version check (version >= 1),
  constraint ck_social_groups_deleted check (status <> 'deleted' or deleted_at is not null)
);
create index idx_social_groups_company_id_status on social_groups (company_id, status);
create index idx_social_groups_created_by on social_groups (created_by);

comment on table social_groups is 'Newsfeed groups of a company (independent of Chat groups).';
comment on column social_groups.id is 'Primary key (identity).';
comment on column social_groups.company_id is 'Owning company (tenant); set from server context, never from client.';
comment on column social_groups.name is 'Group name, 1-200 characters.';
comment on column social_groups.description is 'Group description ('''' when empty, at most 5000 characters).';
comment on column social_groups.join_policy is 'open = join directly | approval = join request must be approved.';
comment on column social_groups.status is 'active | archived | deleted.';
comment on column social_groups.chat_conversation_id is 'Soft reference to chat_conversations.id when linked to a Chat group; no FK because Chat owns the row.';
comment on column social_groups.created_by is 'users.id of the creator; NULL when the account was deleted.';
comment on column social_groups.created_by_name is 'Display name snapshot of the creator.';
comment on column social_groups.version is 'Optimistic concurrency version; incremented on each change.';
comment on column social_groups.created_at is 'Creation time.';
comment on column social_groups.updated_at is 'Last change time.';
comment on column social_groups.deleted_at is 'Soft delete time; NULL when not deleted.';

create table social_group_members (
  id            bigint       generated always as identity,
  group_id      bigint       not null,
  user_id       uuid         not null,
  role          text         not null default 'member',
  status        text         not null default 'active',
  version       integer      not null default 1,
  joined_at     timestamptz  not null default now(),
  left_at       timestamptz,
  created_at    timestamptz  not null default now(),
  updated_at    timestamptz  not null default now(),
  constraint pk_social_group_members primary key (id),
  constraint uq_social_group_members_group_id_user_id unique (group_id, user_id),
  constraint fk_social_group_members_group_id foreign key (group_id) references social_groups (id) on delete cascade,
  constraint fk_social_group_members_user_id foreign key (user_id) references users (id) on delete cascade,
  constraint ck_social_group_members_role check (role in ('owner', 'admin', 'member')),
  constraint ck_social_group_members_status check (status in ('active', 'left', 'removed')),
  constraint ck_social_group_members_version check (version >= 1),
  constraint ck_social_group_members_left check ((status = 'active') = (left_at is null))
);
create index idx_social_group_members_user_id_status on social_group_members (user_id, status);
create index idx_social_group_members_group_id_status on social_group_members (group_id, status);

comment on table social_group_members is 'Current and historical membership of a Newsfeed group; company = company of the parent group.';
comment on column social_group_members.id is 'Primary key (identity).';
comment on column social_group_members.group_id is 'Parent group (social_groups.id).';
comment on column social_group_members.user_id is 'Member account (users.id).';
comment on column social_group_members.role is 'owner | admin | member.';
comment on column social_group_members.status is 'active | left | removed.';
comment on column social_group_members.version is 'Optimistic concurrency version; incremented on each change.';
comment on column social_group_members.joined_at is 'When the account became an active member.';
comment on column social_group_members.left_at is 'When the account left or was removed; NULL while active.';
comment on column social_group_members.created_at is 'Creation time.';
comment on column social_group_members.updated_at is 'Last change time.';

create table social_group_join_requests (
  id            bigint       generated always as identity,
  group_id      bigint       not null,
  requester_id  uuid         not null,
  status        text         not null default 'pending',
  reviewed_by   uuid,
  reviewed_at   timestamptz,
  created_at    timestamptz  not null default now(),
  updated_at    timestamptz  not null default now(),
  constraint pk_social_group_join_requests primary key (id),
  constraint fk_social_group_join_requests_group_id foreign key (group_id) references social_groups (id) on delete cascade,
  constraint fk_social_group_join_requests_requester_id foreign key (requester_id) references users (id) on delete cascade,
  constraint fk_social_group_join_requests_reviewed_by foreign key (reviewed_by) references users (id) on delete set null,
  constraint ck_social_group_join_requests_status check (status in ('pending', 'approved', 'rejected', 'cancelled')),
  constraint ck_social_group_join_requests_reviewed check ((status = 'pending') = (reviewed_at is null)),
  constraint ck_social_group_join_requests_reviewer check (reviewed_at is not null or reviewed_by is null)
);
create unique index uq_social_group_join_requests_pending on social_group_join_requests (group_id, requester_id) where status = 'pending';
create index idx_social_group_join_requests_group_id_status on social_group_join_requests (group_id, status);
create index idx_social_group_join_requests_requester_id on social_group_join_requests (requester_id);
create index idx_social_group_join_requests_reviewed_by on social_group_join_requests (reviewed_by);

comment on table social_group_join_requests is 'Join requests of approval-policy Newsfeed groups; company = company of the parent group.';
comment on column social_group_join_requests.id is 'Primary key (identity).';
comment on column social_group_join_requests.group_id is 'Parent group (social_groups.id).';
comment on column social_group_join_requests.requester_id is 'Account asking to join (users.id).';
comment on column social_group_join_requests.status is 'pending | approved | rejected | cancelled; at most one pending per group/requester.';
comment on column social_group_join_requests.reviewed_by is 'Account that approved/rejected the request; NULL when pending.';
comment on column social_group_join_requests.reviewed_at is 'Review time; NULL when pending.';
comment on column social_group_join_requests.created_at is 'Creation time.';
comment on column social_group_join_requests.updated_at is 'Last change time.';

create table social_media (
  id               bigint       generated always as identity,
  company_id       uuid         not null,
  owner_id         uuid,
  storage_key      text         not null,
  mime_type        text         not null default '',
  size_bytes       bigint       not null default 0,
  width            integer,
  height           integer,
  duration_ms      integer,
  checksum_sha256  text,
  state            text         not null default 'staged',
  created_at       timestamptz  not null default now(),
  updated_at       timestamptz  not null default now(),
  ready_at         timestamptz,
  deleted_at       timestamptz,
  constraint pk_social_media primary key (id),
  constraint uq_social_media_id_company_id unique (id, company_id),
  constraint uq_social_media_storage_key unique (storage_key),
  constraint fk_social_media_company_id foreign key (company_id) references companies (id) on delete cascade,
  constraint fk_social_media_owner_id foreign key (owner_id) references users (id) on delete set null,
  constraint ck_social_media_storage_key check (btrim(storage_key) <> ''),
  constraint ck_social_media_size_bytes check (size_bytes >= 0),
  constraint ck_social_media_width check (width is null or width > 0),
  constraint ck_social_media_height check (height is null or height > 0),
  constraint ck_social_media_duration_ms check (duration_ms is null or duration_ms >= 0),
  constraint ck_social_media_state check (state in ('staged', 'scanning', 'ready', 'rejected', 'attached', 'deleted', 'expired')),
  constraint ck_social_media_deleted check (state <> 'deleted' or deleted_at is not null)
);
create index idx_social_media_company_id_owner_id_state on social_media (company_id, owner_id, state);
create index idx_social_media_company_id_state on social_media (company_id, state);
create index idx_social_media_owner_id on social_media (owner_id);

comment on table social_media is 'Private Newsfeed uploads; bytes live in private storage, never in public /files/.';
comment on column social_media.id is 'Primary key (identity).';
comment on column social_media.company_id is 'Owning company (tenant); set from server context, never from client.';
comment on column social_media.owner_id is 'Uploader account (users.id); NULL when the account was deleted.';
comment on column social_media.storage_key is 'Private object storage key; never exposed to clients or logs.';
comment on column social_media.mime_type is 'MIME type verified by the server (not trusted from client).';
comment on column social_media.size_bytes is 'File size in bytes.';
comment on column social_media.width is 'Image/video width in pixels when known.';
comment on column social_media.height is 'Image/video height in pixels when known.';
comment on column social_media.duration_ms is 'Video duration in milliseconds when known.';
comment on column social_media.checksum_sha256 is 'Optional SHA-256 hex checksum of the file.';
comment on column social_media.state is 'staged | scanning | ready | rejected | attached | deleted | expired.';
comment on column social_media.created_at is 'Creation time.';
comment on column social_media.updated_at is 'Last change time.';
comment on column social_media.ready_at is 'When the file passed validation/scan and became attachable.';
comment on column social_media.deleted_at is 'Soft delete time; NULL when not deleted.';

create table social_posts (
  id              bigint       generated always as identity,
  company_id      uuid         not null,
  author_id       uuid,
  author_name     text         not null default '',
  kind            text         not null default 'post',
  body            text         not null default '',
  audience_type   text,
  audience_ref    bigint,
  status          text         not null default 'published',
  version         integer      not null default 1,
  published_at    timestamptz,
  edited_at       timestamptz,
  created_at      timestamptz  not null default now(),
  updated_at      timestamptz  not null default now(),
  deleted_at      timestamptz,
  deleted_by      uuid,
  constraint pk_social_posts primary key (id),
  constraint uq_social_posts_id_company_id unique (id, company_id),
  constraint fk_social_posts_company_id foreign key (company_id) references companies (id) on delete cascade,
  constraint fk_social_posts_author_id foreign key (author_id) references users (id) on delete set null,
  constraint fk_social_posts_deleted_by foreign key (deleted_by) references users (id) on delete set null,
  constraint fk_social_posts_audience_group foreign key (audience_ref, company_id) references social_groups (id, company_id) on delete restrict,
  constraint ck_social_posts_kind check (kind in ('post', 'question', 'comparison', 'story', 'video')),
  constraint ck_social_posts_body check (char_length(body) <= 5000),
  constraint ck_social_posts_audience check (
    (status = 'draft' and audience_type is null and audience_ref is null)
    or (status <> 'draft' and (
      (audience_type = 'company' and audience_ref is null)
      or (audience_type = 'group' and audience_ref is not null)
    ))
  ),
  constraint ck_social_posts_status check (status in ('draft', 'published', 'hidden', 'deleted')),
  constraint ck_social_posts_version check (version >= 1),
  constraint ck_social_posts_deleted check ((status = 'deleted') = (deleted_at is not null) and (deleted_by is null or deleted_at is not null))
);
create index idx_social_posts_company_id_audience_created_at_id on social_posts (company_id, audience_type, audience_ref, created_at, id)
  where status = 'published' and deleted_at is null;
create index idx_social_posts_author_id_created_at_id on social_posts (author_id, created_at desc, id desc) where deleted_at is null;
create index idx_social_posts_audience_ref_company_id on social_posts (audience_ref, company_id);
create index idx_social_posts_deleted_by on social_posts (deleted_by);

comment on table social_posts is 'Newsfeed posts of a company; V1 audience is company or a Newsfeed group; soft-deleted without cascading comments.';
comment on column social_posts.id is 'Primary key (identity).';
comment on column social_posts.company_id is 'Owning company (tenant); set from server context, never from client.';
comment on column social_posts.author_id is 'Author account (users.id); NULL when the account was deleted.';
comment on column social_posts.author_name is 'Display name snapshot of the author at publish time.';
comment on column social_posts.kind is 'post | question | comparison | story | video.';
comment on column social_posts.body is 'Plain text body (at most 5000 UTF-16 code units enforced by service; DB bound is code points).';
comment on column social_posts.audience_type is 'V1: company | group; NULL only for personal drafts.';
comment on column social_posts.audience_ref is 'social_groups.id for group audience; NULL for company audience and drafts; same company enforced by composite FK.';
comment on column social_posts.status is 'draft | published | hidden | deleted.';
comment on column social_posts.version is 'Optimistic concurrency version; incremented on each change.';
comment on column social_posts.published_at is 'Publish time; NULL for drafts.';
comment on column social_posts.edited_at is 'Last edit time after publish; NULL if never edited.';
comment on column social_posts.created_at is 'Creation time.';
comment on column social_posts.updated_at is 'Last change time.';
comment on column social_posts.deleted_at is 'Soft delete time; NULL when not deleted.';
comment on column social_posts.deleted_by is 'Account that deleted the post; NULL when not deleted.';

create table social_post_media (
  id          bigint       generated always as identity,
  post_id     bigint       not null,
  media_id    bigint       not null,
  position    integer      not null default 0,
  role        text         not null default 'attachment',
  created_at  timestamptz  not null default now(),
  constraint pk_social_post_media primary key (id),
  constraint uq_social_post_media_post_id_position unique (post_id, position),
  constraint uq_social_post_media_post_id_media_id unique (post_id, media_id),
  constraint fk_social_post_media_post_id foreign key (post_id) references social_posts (id) on delete cascade,
  constraint fk_social_post_media_media_id foreign key (media_id) references social_media (id) on delete restrict,
  constraint ck_social_post_media_position check (position >= 0),
  constraint ck_social_post_media_role check (role in ('attachment', 'before', 'after', 'cover'))
);
create index idx_social_post_media_media_id on social_post_media (media_id);

comment on table social_post_media is 'Ordered media attached to a post; company = company of the parent post.';
comment on column social_post_media.id is 'Primary key (identity).';
comment on column social_post_media.post_id is 'Parent post (social_posts.id).';
comment on column social_post_media.media_id is 'Attached media (social_media.id); service checks same company and ready state.';
comment on column social_post_media.position is 'Display order, unique per post.';
comment on column social_post_media.role is 'attachment | before | after | cover.';
comment on column social_post_media.created_at is 'Attach time.';

create table social_comments (
  id           bigint       generated always as identity,
  company_id   uuid         not null,
  post_id      bigint       not null,
  parent_id    bigint,
  author_id    uuid,
  author_name  text         not null default '',
  body         text         not null default '',
  status       text         not null default 'active',
  version      integer      not null default 1,
  created_at   timestamptz  not null default now(),
  updated_at   timestamptz  not null default now(),
  deleted_at   timestamptz,
  deleted_by   uuid,
  constraint pk_social_comments primary key (id),
  constraint uq_social_comments_id_company_id unique (id, company_id),
  constraint uq_social_comments_id_post_id unique (id, post_id),
  constraint fk_social_comments_company_id foreign key (company_id) references companies (id) on delete cascade,
  constraint fk_social_comments_post_id foreign key (post_id, company_id) references social_posts (id, company_id) on delete cascade,
  constraint fk_social_comments_parent_id foreign key (parent_id, post_id) references social_comments (id, post_id) on delete cascade,
  constraint fk_social_comments_author_id foreign key (author_id) references users (id) on delete set null,
  constraint fk_social_comments_deleted_by foreign key (deleted_by) references users (id) on delete set null,
  constraint ck_social_comments_body check (char_length(body) <= 2000),
  constraint ck_social_comments_status check (status in ('active', 'deleted')),
  constraint ck_social_comments_version check (version >= 1),
  constraint ck_social_comments_deleted check ((status = 'deleted') = (deleted_at is not null) and (deleted_by is null or deleted_at is not null))
);
create index idx_social_comments_post_id_parent_id_created_at_id on social_comments (post_id, parent_id, created_at, id);
create index idx_social_comments_parent_id_post_id on social_comments (parent_id, post_id);
create index idx_social_comments_author_id on social_comments (author_id);
create index idx_social_comments_deleted_by on social_comments (deleted_by);

comment on table social_comments is 'Comments and replies of Newsfeed posts; soft-deleted parent keeps tombstone and children.';
comment on column social_comments.id is 'Primary key (identity).';
comment on column social_comments.company_id is 'Owning company (tenant); same as parent post enforced by composite FK.';
comment on column social_comments.post_id is 'Parent post (social_posts.id).';
comment on column social_comments.parent_id is 'Parent comment (social_comments.id) in the same post; NULL for root comments.';
comment on column social_comments.author_id is 'Author account (users.id); NULL when the account was deleted.';
comment on column social_comments.author_name is 'Display name snapshot of the author.';
comment on column social_comments.body is 'Plain text body (at most 2000 UTF-16 code units enforced by service; DB bound is code points).';
comment on column social_comments.status is 'active | deleted (tombstone when it has children).';
comment on column social_comments.version is 'Optimistic concurrency version; incremented on each change.';
comment on column social_comments.created_at is 'Creation time.';
comment on column social_comments.updated_at is 'Last change time.';
comment on column social_comments.deleted_at is 'Soft delete time; NULL when active.';
comment on column social_comments.deleted_by is 'Account that deleted the comment; NULL when active.';

create table social_comment_media (
  id          bigint       generated always as identity,
  comment_id  bigint       not null,
  media_id    bigint       not null,
  position    integer      not null default 0,
  created_at  timestamptz  not null default now(),
  constraint pk_social_comment_media primary key (id),
  constraint uq_social_comment_media_comment_id_position unique (comment_id, position),
  constraint uq_social_comment_media_comment_id_media_id unique (comment_id, media_id),
  constraint fk_social_comment_media_comment_id foreign key (comment_id) references social_comments (id) on delete cascade,
  constraint fk_social_comment_media_media_id foreign key (media_id) references social_media (id) on delete restrict,
  constraint ck_social_comment_media_position check (position >= 0)
);
create index idx_social_comment_media_media_id on social_comment_media (media_id);

comment on table social_comment_media is 'Ordered media attached to a comment; company = company of the parent comment.';
comment on column social_comment_media.id is 'Primary key (identity).';
comment on column social_comment_media.comment_id is 'Parent comment (social_comments.id).';
comment on column social_comment_media.media_id is 'Attached media (social_media.id).';
comment on column social_comment_media.position is 'Display order, unique per comment.';
comment on column social_comment_media.created_at is 'Attach time.';

create table social_post_reactions (
  id          bigint       generated always as identity,
  post_id     bigint       not null,
  user_id     uuid         not null,
  kind        text         not null,
  created_at  timestamptz  not null default now(),
  updated_at  timestamptz  not null default now(),
  constraint pk_social_post_reactions primary key (id),
  constraint uq_social_post_reactions_post_id_user_id unique (post_id, user_id),
  constraint fk_social_post_reactions_post_id foreign key (post_id) references social_posts (id) on delete cascade,
  constraint fk_social_post_reactions_user_id foreign key (user_id) references users (id) on delete cascade,
  constraint ck_social_post_reactions_kind check (kind in ('like', 'dislike', 'love', 'haha', 'yay', 'wow', 'sad', 'angry'))
);
create index idx_social_post_reactions_user_id on social_post_reactions (user_id);

comment on table social_post_reactions is 'One reaction per account per post; company = company of the parent post.';
comment on column social_post_reactions.id is 'Primary key (identity).';
comment on column social_post_reactions.post_id is 'Target post (social_posts.id).';
comment on column social_post_reactions.user_id is 'Account that reacted (users.id).';
comment on column social_post_reactions.kind is 'like | dislike | love | haha | yay | wow | sad | angry.';
comment on column social_post_reactions.created_at is 'First reaction time.';
comment on column social_post_reactions.updated_at is 'Last change time.';

create table social_comment_reactions (
  id          bigint       generated always as identity,
  comment_id  bigint       not null,
  user_id     uuid         not null,
  kind        text         not null,
  created_at  timestamptz  not null default now(),
  updated_at  timestamptz  not null default now(),
  constraint pk_social_comment_reactions primary key (id),
  constraint uq_social_comment_reactions_comment_id_user_id unique (comment_id, user_id),
  constraint fk_social_comment_reactions_comment_id foreign key (comment_id) references social_comments (id) on delete cascade,
  constraint fk_social_comment_reactions_user_id foreign key (user_id) references users (id) on delete cascade,
  constraint ck_social_comment_reactions_kind check (kind in ('like', 'dislike', 'love', 'haha', 'yay', 'wow', 'sad', 'angry'))
);
create index idx_social_comment_reactions_user_id on social_comment_reactions (user_id);

comment on table social_comment_reactions is 'One reaction per account per comment; company = company of the parent comment.';
comment on column social_comment_reactions.id is 'Primary key (identity).';
comment on column social_comment_reactions.comment_id is 'Target comment (social_comments.id).';
comment on column social_comment_reactions.user_id is 'Account that reacted (users.id).';
comment on column social_comment_reactions.kind is 'like | dislike | love | haha | yay | wow | sad | angry.';
comment on column social_comment_reactions.created_at is 'First reaction time.';
comment on column social_comment_reactions.updated_at is 'Last change time.';

create table social_post_saves (
  id          bigint       generated always as identity,
  post_id     bigint       not null,
  user_id     uuid         not null,
  created_at  timestamptz  not null default now(),
  constraint pk_social_post_saves primary key (id),
  constraint uq_social_post_saves_post_id_user_id unique (post_id, user_id),
  constraint fk_social_post_saves_post_id foreign key (post_id) references social_posts (id) on delete cascade,
  constraint fk_social_post_saves_user_id foreign key (user_id) references users (id) on delete cascade
);
create index idx_social_post_saves_user_id on social_post_saves (user_id);

comment on table social_post_saves is 'Saved posts per account; company = company of the parent post.';
comment on column social_post_saves.id is 'Primary key (identity).';
comment on column social_post_saves.post_id is 'Saved post (social_posts.id).';
comment on column social_post_saves.user_id is 'Account that saved (users.id).';
comment on column social_post_saves.created_at is 'Save time.';

create table social_follows (
  id            bigint       generated always as identity,
  company_id    uuid         not null,
  follower_id   uuid         not null,
  following_id  uuid         not null,
  created_at    timestamptz  not null default now(),
  constraint pk_social_follows primary key (id),
  constraint uq_social_follows_company_id_follower_id_following_id unique (company_id, follower_id, following_id),
  constraint fk_social_follows_company_id foreign key (company_id) references companies (id) on delete cascade,
  constraint fk_social_follows_follower_id foreign key (follower_id) references users (id) on delete cascade,
  constraint fk_social_follows_following_id foreign key (following_id) references users (id) on delete cascade,
  constraint ck_social_follows_not_self check (follower_id <> following_id)
);
create index idx_social_follows_following_id on social_follows (following_id);

comment on table social_follows is 'Newsfeed follow relation (user follows author) inside one company.';
comment on column social_follows.id is 'Primary key (identity).';
comment on column social_follows.company_id is 'Owning company (tenant); both accounts must belong to it (checked by service).';
comment on column social_follows.follower_id is 'Account doing the follow (users.id).';
comment on column social_follows.following_id is 'Account being followed (users.id); cannot equal follower_id.';
comment on column social_follows.created_at is 'Follow time.';

create table social_reports (
  id               bigint       generated always as identity,
  company_id       uuid         not null,
  reporter_id      uuid,
  post_id          bigint,
  comment_id       bigint,
  reason           text         not null,
  detail           text         not null default '',
  status           text         not null default 'open',
  reviewed_by      uuid,
  reviewed_at      timestamptz,
  resolution_note  text         not null default '',
  created_at       timestamptz  not null default now(),
  updated_at       timestamptz  not null default now(),
  constraint pk_social_reports primary key (id),
  constraint fk_social_reports_company_id foreign key (company_id) references companies (id) on delete cascade,
  constraint fk_social_reports_reporter_id foreign key (reporter_id) references users (id) on delete set null,
  constraint fk_social_reports_reviewed_by foreign key (reviewed_by) references users (id) on delete set null,
  constraint fk_social_reports_post_id foreign key (post_id, company_id) references social_posts (id, company_id) on delete cascade,
  constraint fk_social_reports_comment_id foreign key (comment_id, company_id) references social_comments (id, company_id) on delete cascade,
  constraint ck_social_reports_target check ((post_id is not null) <> (comment_id is not null)),
  constraint ck_social_reports_reason check (btrim(reason) <> '' and char_length(reason) <= 200),
  constraint ck_social_reports_detail check (char_length(detail) <= 2000),
  constraint ck_social_reports_status check (status in ('open', 'reviewing', 'resolved', 'dismissed')),
  constraint ck_social_reports_reviewed check ((status in ('resolved', 'dismissed')) = (reviewed_at is not null))
);
create index idx_social_reports_company_id_status on social_reports (company_id, status);
create index idx_social_reports_reporter_id on social_reports (reporter_id);
create index idx_social_reports_post_id_company_id on social_reports (post_id, company_id);
create index idx_social_reports_comment_id_company_id on social_reports (comment_id, company_id);
create index idx_social_reports_reviewed_by on social_reports (reviewed_by);

comment on table social_reports is 'User reports on a Newsfeed post or comment; moderation policy is separate.';
comment on column social_reports.id is 'Primary key (identity).';
comment on column social_reports.company_id is 'Owning company (tenant); target must belong to the same company (composite FK).';
comment on column social_reports.reporter_id is 'Account that reported; NULL when the account was deleted.';
comment on column social_reports.post_id is 'Reported post (social_posts.id); exactly one of post_id/comment_id is set.';
comment on column social_reports.comment_id is 'Reported comment (social_comments.id); exactly one of post_id/comment_id is set.';
comment on column social_reports.reason is 'Short reason, 1-200 characters.';
comment on column social_reports.detail is 'Optional detail (at most 2000 characters).';
comment on column social_reports.status is 'open | reviewing | resolved | dismissed.';
comment on column social_reports.reviewed_by is 'Moderator account; NULL until resolved/dismissed.';
comment on column social_reports.reviewed_at is 'Review time; set when resolved/dismissed.';
comment on column social_reports.resolution_note is 'Internal resolution note ('''' when empty).';
comment on column social_reports.created_at is 'Creation time.';
comment on column social_reports.updated_at is 'Last change time.';

create table social_idempotency (
  id                 bigint       generated always as identity,
  company_id         uuid         not null,
  actor_id           uuid         not null,
  operation          text         not null,
  client_request_id  text         not null,
  request_hash       text         not null,
  result_id          bigint,
  created_at         timestamptz  not null default now(),
  expires_at         timestamptz,
  constraint pk_social_idempotency primary key (id),
  constraint uq_social_idempotency_company_actor_operation_request unique (company_id, actor_id, operation, client_request_id),
  constraint fk_social_idempotency_company_id foreign key (company_id) references companies (id) on delete cascade,
  constraint fk_social_idempotency_actor_id foreign key (actor_id) references users (id) on delete cascade,
  constraint ck_social_idempotency_operation check (btrim(operation) <> ''),
  constraint ck_social_idempotency_request_id check (btrim(client_request_id) <> '' and char_length(client_request_id) <= 200),
  constraint ck_social_idempotency_hash check (btrim(request_hash) <> '')
);
create index idx_social_idempotency_expires_at on social_idempotency (expires_at) where expires_at is not null;

comment on table social_idempotency is 'Idempotency records for Newsfeed create operations (tenant + actor + operation + clientRequestId).';
comment on column social_idempotency.id is 'Primary key (identity).';
comment on column social_idempotency.company_id is 'Owning company (tenant); set from server context.';
comment on column social_idempotency.actor_id is 'Account that made the request (users.id).';
comment on column social_idempotency.operation is 'Operation key, e.g. post.create, comment.create.';
comment on column social_idempotency.client_request_id is 'Client generated request id; same key with different request_hash -> 409.';
comment on column social_idempotency.request_hash is 'Hash of canonical request payload; compared on retry.';
comment on column social_idempotency.result_id is 'Id of the created resource (post/comment id); NULL until the transaction inserts it.';
comment on column social_idempotency.created_at is 'Creation time.';
comment on column social_idempotency.expires_at is 'Optional expiry for cleanup policy; NULL means no expiry configured yet.';

create table social_outbox (
  id           bigint       generated always as identity,
  company_id   uuid         not null,
  event_type   text         not null,
  dedupe_key   text         not null,
  payload      jsonb        not null default '{}'::jsonb,
  status       text         not null default 'pending',
  attempts     integer      not null default 0,
  available_at timestamptz  not null default now(),
  created_at   timestamptz  not null default now(),
  processed_at timestamptz,
  last_error   text         not null default '',
  constraint pk_social_outbox primary key (id),
  constraint uq_social_outbox_company_id_dedupe_key unique (company_id, dedupe_key),
  constraint fk_social_outbox_company_id foreign key (company_id) references companies (id) on delete cascade,
  constraint ck_social_outbox_event_type check (btrim(event_type) <> ''),
  constraint ck_social_outbox_dedupe_key check (btrim(dedupe_key) <> ''),
  constraint ck_social_outbox_payload check (jsonb_typeof(payload) = 'object'),
  constraint ck_social_outbox_status check (status in ('pending', 'processing', 'done', 'failed')),
  constraint ck_social_outbox_attempts check (attempts >= 0)
);
create index idx_social_outbox_status_available_at on social_outbox (status, available_at);

comment on table social_outbox is 'Outbox events written in the same transaction as Newsfeed mutations; worker delivers idempotently.';
comment on column social_outbox.id is 'Primary key (identity).';
comment on column social_outbox.company_id is 'Owning company (tenant).';
comment on column social_outbox.event_type is 'Event type, e.g. notification.create.';
comment on column social_outbox.dedupe_key is 'Unique per company; prevents duplicate events on retry.';
comment on column social_outbox.payload is 'Minimal JSON object payload; never contains private content or tokens.';
comment on column social_outbox.status is 'pending | processing | done | failed.';
comment on column social_outbox.attempts is 'Delivery attempts so far.';
comment on column social_outbox.available_at is 'Earliest time the worker may process the event.';
comment on column social_outbox.created_at is 'Creation time.';
comment on column social_outbox.processed_at is 'Completion time; NULL until done.';
comment on column social_outbox.last_error is 'Last error message (safe, no private content).';

-- Xác minh sau
do $$ begin
  if (select count(*) from pg_tables
       where schemaname = 'public'
         and tablename in ('social_groups', 'social_group_members', 'social_group_join_requests', 'social_media',
                           'social_posts', 'social_post_media', 'social_comments', 'social_comment_media',
                           'social_post_reactions', 'social_comment_reactions', 'social_post_saves', 'social_follows',
                           'social_reports', 'social_idempotency', 'social_outbox')) <> 15 then
    raise exception '0125: thiếu bảng social_*';
  end if;
  if (select count(*) from pg_constraint
       where conrelid = 'public.social_posts'::regclass
         and conname in ('pk_social_posts', 'uq_social_posts_id_company_id', 'fk_social_posts_company_id', 'fk_social_posts_author_id',
                         'fk_social_posts_deleted_by', 'fk_social_posts_audience_group', 'ck_social_posts_kind', 'ck_social_posts_body',
                         'ck_social_posts_audience', 'ck_social_posts_status', 'ck_social_posts_version', 'ck_social_posts_deleted')) <> 12 then
    raise exception '0125: thiếu ràng buộc của social_posts';
  end if;
  if (select count(*) from pg_constraint
       where conrelid = 'public.social_comments'::regclass
         and conname in ('pk_social_comments', 'uq_social_comments_id_company_id', 'uq_social_comments_id_post_id',
                         'fk_social_comments_company_id', 'fk_social_comments_post_id', 'fk_social_comments_parent_id',
                         'fk_social_comments_author_id', 'fk_social_comments_deleted_by', 'ck_social_comments_body',
                         'ck_social_comments_status', 'ck_social_comments_version', 'ck_social_comments_deleted')) <> 12 then
    raise exception '0125: thiếu ràng buộc của social_comments';
  end if;
  if (select count(*) from pg_constraint
       where conrelid = 'public.social_idempotency'::regclass
         and conname in ('pk_social_idempotency', 'uq_social_idempotency_company_actor_operation_request',
                         'fk_social_idempotency_company_id', 'fk_social_idempotency_actor_id',
                         'ck_social_idempotency_operation', 'ck_social_idempotency_request_id', 'ck_social_idempotency_hash')) <> 7 then
    raise exception '0125: thiếu ràng buộc của social_idempotency';
  end if;
  if to_regclass('public.idx_social_posts_company_id_audience_created_at_id') is null
     or to_regclass('public.idx_social_comments_post_id_parent_id_created_at_id') is null
     or to_regclass('public.uq_social_group_join_requests_pending') is null
     or to_regclass('public.idx_social_outbox_status_available_at') is null then
    raise exception '0125: thiếu index của social_*';
  end if;
end $$;
