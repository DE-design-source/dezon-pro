--
-- PostgreSQL database dump
--

\restrict kk1rSC3XAldKD5ThDNRamuNKxvcvfx1Laf2Okd46IH6WKuO3jRrbA86OYbmVFVq

-- Dumped from database version 17.11
-- Dumped by pg_dump version 17.11

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET transaction_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

--
-- Name: quarantine; Type: SCHEMA; Schema: -; Owner: -
--

CREATE SCHEMA quarantine;


--
-- Name: chat_search_fold(text); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.chat_search_fold(t text) RETURNS text
    LANGUAGE sql IMMUTABLE STRICT PARALLEL SAFE
    AS $$
  select btrim(regexp_replace(translate(regexp_replace(lower(t), '[' || chr(768) || '-' || chr(879) || ']', '', 'g'),
    'áàảãạăắằẳẵặâấầẩẫậđéèẻẽẹêếềểễệíìỉĩịóòỏõọôốồổỗộơớờởỡợúùủũụưứừửữựýỳỷỹỵ',
    'aaaaaaaaaaaaaaaaadeeeeeeeeeeeiiiiiooooooooooooooooouuuuuuuuuuuyyyyy'),
    '[^[:alnum:]]+', ' ', 'g'))
$$;


--
-- Name: FUNCTION chat_search_fold(t text); Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON FUNCTION public.chat_search_fold(t text) IS 'Search normalization for chat messages: lowercase, strip Vietnamese diacritics (NFD combining marks and precomposed letters, đ -> d), every run of non letter / digit characters -> one space, trimmed. IMMUTABLE so it can back idx_chat_messages_content_file_name; mirrored by foldVN in Go.';


--
-- Name: hr_request_workbench_status(jsonb); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.hr_request_workbench_status(steps jsonb) RETURNS text
    LANGUAGE sql IMMUTABLE PARALLEL SAFE
    AS $$
  select case
    when jsonb_typeof(steps) is distinct from 'array' or jsonb_array_length(steps) = 0 then 'unknown'
    when exists (
      select 1 from jsonb_array_elements(steps) as e(v)
      where jsonb_typeof(e.v) is distinct from 'object'
         or jsonb_typeof(e.v -> 'state') is distinct from 'string'
         or (e.v ->> 'state') not in ('done', 'active', 'waiting', 'rejected')
    ) then 'unknown'
    when exists (
      select 1 from jsonb_array_elements(steps) as e(v)
      where e.v ->> 'state' = 'rejected'
    ) then 'rejected'
    when exists (
      select 1 from jsonb_array_elements(steps) as e(v)
      where e.v ->> 'state' in ('active', 'waiting')
    ) then 'pending'
    else 'approved'
  end
$$;


--
-- Name: FUNCTION hr_request_workbench_status(steps jsonb); Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON FUNCTION public.hr_request_workbench_status(steps jsonb) IS 'Derives Workbench status of an HR request approval_steps JSONB; returns pending/approved/rejected/unknown. Immutable because classification depends only on the JSONB value.';


SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: access_grants; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.access_grants (
    id bigint NOT NULL,
    company_id uuid NOT NULL,
    user_id uuid,
    grants jsonb DEFAULT '{}'::jsonb NOT NULL,
    granted_by uuid,
    updated_by text DEFAULT ''::text NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_access_grants_grants CHECK ((jsonb_typeof(grants) = 'object'::text))
);


--
-- Name: TABLE access_grants; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.access_grants IS 'Three-level access matrix (N21): company ceiling (user_id null) and per-account grants. No row = legacy behaviour (companies.features / users.permissions).';


--
-- Name: COLUMN access_grants.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.access_grants.id IS 'Primary key.';


--
-- Name: COLUMN access_grants.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.access_grants.company_id IS 'Owning company.';


--
-- Name: COLUMN access_grants.user_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.access_grants.user_id IS 'Account the grants apply to; null = ceiling of the whole company (set by system super admin).';


--
-- Name: COLUMN access_grants.grants; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.access_grants.grants IS 'Granted rights {"<module>": {"<tab>": ["view", "create", "edit", "delete", "approve", "export"]}}; tab "*" = every tab of the module.';


--
-- Name: COLUMN access_grants.granted_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.access_grants.granted_by IS 'Account that set these grants; a company admin here also caps the staff rights at read time. Null if deleted.';


--
-- Name: COLUMN access_grants.updated_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.access_grants.updated_by IS 'Username of the last editor.';


--
-- Name: COLUMN access_grants.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.access_grants.updated_at IS 'Last change time.';


--
-- Name: access_grants_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.access_grants ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.access_grants_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: access_owner_grants; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.access_owner_grants (
    id bigint NOT NULL,
    company_id uuid NOT NULL,
    viewer_user_id uuid NOT NULL,
    owner_user_id uuid NOT NULL,
    denied_items jsonb DEFAULT '{}'::jsonb NOT NULL,
    updated_by text DEFAULT ''::text NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_access_owner_grants_denied_items CHECK ((jsonb_typeof(denied_items) = 'object'::text)),
    CONSTRAINT ck_access_owner_grants_viewer_owner CHECK ((viewer_user_id <> owner_user_id))
);


--
-- Name: TABLE access_owner_grants; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.access_owner_grants IS 'Per-owner access rules: items a viewer account may not view / edit on rows created by an owner account of the same company. No row = no extra limit; super admins are never limited.';


--
-- Name: COLUMN access_owner_grants.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.access_owner_grants.id IS 'Primary key.';


--
-- Name: COLUMN access_owner_grants.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.access_owner_grants.company_id IS 'Owning company (of both viewer and owner).';


--
-- Name: COLUMN access_owner_grants.viewer_user_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.access_owner_grants.viewer_user_id IS 'Account whose access is limited.';


--
-- Name: COLUMN access_owner_grants.owner_user_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.access_owner_grants.owner_user_id IS 'Account that created the rows (products.created_by / work_items.created_by hold its username).';


--
-- Name: COLUMN access_owner_grants.denied_items; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.access_owner_grants.denied_items IS 'Denied items {"<module>": {"<tab>": {"<item>": ["view"] | ["edit"]}}}; item keys come from the access catalog; denying view also denies edit.';


--
-- Name: COLUMN access_owner_grants.updated_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.access_owner_grants.updated_by IS 'Username of the last editor.';


--
-- Name: COLUMN access_owner_grants.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.access_owner_grants.updated_at IS 'Last change time.';


--
-- Name: access_owner_grants_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.access_owner_grants ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.access_owner_grants_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: access_roles; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.access_roles (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    name text NOT NULL,
    base_role text NOT NULL,
    grants jsonb DEFAULT '{}'::jsonb NOT NULL,
    sort_order integer DEFAULT 0 NOT NULL,
    created_by text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    company_types text[] DEFAULT '{}'::text[] NOT NULL,
    CONSTRAINT ck_access_roles_base_role CHECK ((base_role = ANY (ARRAY['admin'::text, 'subadmin'::text, 'staff'::text]))),
    CONSTRAINT ck_access_roles_company_types CHECK ((cardinality(company_types) <= 50)),
    CONSTRAINT ck_access_roles_grants CHECK ((jsonb_typeof(grants) = 'object'::text)),
    CONSTRAINT ck_access_roles_name CHECK ((btrim(name) <> ''::text))
);


--
-- Name: TABLE access_roles; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.access_roles IS 'Custom access roles shared by every company, managed by super admins only. An account linked to a role gets company ceiling ∩ role grants (its own access_grants row and granter chain are ignored); users.role equals the role base tier while linked.';


--
-- Name: COLUMN access_roles.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.access_roles.id IS 'Primary key.';


--
-- Name: COLUMN access_roles.name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.access_roles.name IS 'Role name shown in the Company tab; unique case-insensitively.';


--
-- Name: COLUMN access_roles.base_role; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.access_roles.base_role IS 'Fixed base tier of the role: admin, subadmin or staff (users.role of linked accounts).';


--
-- Name: COLUMN access_roles.grants; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.access_roles.grants IS 'Role grants, same shape as access_grants.grants {"<module>": {"<tab>" | "*": [actions], "!": {...}}}.';


--
-- Name: COLUMN access_roles.sort_order; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.access_roles.sort_order IS 'Display order (ascending).';


--
-- Name: COLUMN access_roles.created_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.access_roles.created_by IS 'Username of the creator.';


--
-- Name: COLUMN access_roles.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.access_roles.created_at IS 'Creation time.';


--
-- Name: COLUMN access_roles.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.access_roles.updated_at IS 'Last change time.';


--
-- Name: COLUMN access_roles.company_types; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.access_roles.company_types IS 'Company type keys (companies.company_type) allowed to use the role; empty = every type, unclassified companies included. Checked only when an account is linked to the role (migration 0094).';


--
-- Name: access_supplier_scopes; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.access_supplier_scopes (
    id bigint NOT NULL,
    company_id uuid NOT NULL,
    user_id uuid NOT NULL,
    all_suppliers boolean DEFAULT false NOT NULL,
    suppliers text[] DEFAULT '{}'::text[] NOT NULL,
    updated_by text DEFAULT ''::text NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    is_supplier_account boolean DEFAULT false NOT NULL,
    default_brand_level text DEFAULT 'view'::text NOT NULL,
    brand_levels jsonb DEFAULT '{}'::jsonb NOT NULL,
    CONSTRAINT ck_access_supplier_scopes_brand_levels CHECK (((jsonb_typeof(brand_levels) = 'object'::text) AND (NOT jsonb_path_exists(brand_levels, '$.*?(@.type() != "string" || (@ != "hidden" && @ != "view") && @ != "price")'::jsonpath)))),
    CONSTRAINT ck_access_supplier_scopes_default_brand_level CHECK ((default_brand_level = ANY (ARRAY['hidden'::text, 'view'::text, 'price'::text]))),
    CONSTRAINT ck_access_supplier_scopes_suppliers CHECK ((array_position(suppliers, NULL::text) IS NULL))
);


--
-- Name: TABLE access_supplier_scopes; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.access_supplier_scopes IS 'Per-account brand levels (hidden / view / price) for staff / sub-admin accounts; since 0093 the supplier columns are deprecated. No row = default view (products visible, prices only of products the account created). Company admins and super admins are never limited.';


--
-- Name: COLUMN access_supplier_scopes.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.access_supplier_scopes.id IS 'Primary key.';


--
-- Name: COLUMN access_supplier_scopes.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.access_supplier_scopes.company_id IS 'Owning company of the account.';


--
-- Name: COLUMN access_supplier_scopes.user_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.access_supplier_scopes.user_id IS 'Account whose price view is limited.';


--
-- Name: COLUMN access_supplier_scopes.all_suppliers; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.access_supplier_scopes.all_suppliers IS 'Deprecated since 0093 (replaced by default_brand_level / brand_levels; kept for rollback, drop in a later release). True = may view prices of every supplier.';


--
-- Name: COLUMN access_supplier_scopes.suppliers; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.access_supplier_scopes.suppliers IS 'Deprecated since 0093 (replaced by default_brand_level / brand_levels; kept for rollback, drop in a later release). Opened supplier names (products.supplier_name).';


--
-- Name: COLUMN access_supplier_scopes.updated_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.access_supplier_scopes.updated_by IS 'Username of the last editor.';


--
-- Name: COLUMN access_supplier_scopes.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.access_supplier_scopes.updated_at IS 'Last change time.';


--
-- Name: COLUMN access_supplier_scopes.is_supplier_account; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.access_supplier_scopes.is_supplier_account IS 'Deprecated since 0093 (now default_brand_level = hidden; kept for rollback, drop in a later release). True = supplier account.';


--
-- Name: COLUMN access_supplier_scopes.default_brand_level; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.access_supplier_scopes.default_brand_level IS 'Default brand level for brands without an own entry (including brands added later): hidden = products not visible, view = products visible without prices, price = products and prices visible. Products created by the account itself always show prices.';


--
-- Name: COLUMN access_supplier_scopes.brand_levels; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.access_supplier_scopes.brand_levels IS 'Per-brand levels {"<brand name as chosen by the admin>": "hidden" | "view" | "price"}; names matched after NFC, whitespace collapsing and lower-casing; empty name = products without a brand. Entries equal to the default are not stored.';


--
-- Name: access_supplier_scopes_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.access_supplier_scopes ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.access_supplier_scopes_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: audit_logs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.audit_logs (
    id bigint NOT NULL,
    user_id uuid,
    username text,
    action text,
    detail text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    company_id uuid
);


--
-- Name: COLUMN audit_logs.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.audit_logs.id IS 'Audit entry primary key (identity)';


--
-- Name: COLUMN audit_logs.user_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.audit_logs.user_id IS 'Acting user. Soft reference - no FK by design: the audit trail outlives the account (username keeps the snapshot).';


--
-- Name: COLUMN audit_logs.username; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.audit_logs.username IS 'Snapshot of the actor''s username at the time of the action (''hệ thống'' for system jobs)';


--
-- Name: COLUMN audit_logs.action; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.audit_logs.action IS 'Action key (login, them_sp, sua_sp, create_user, ...); values are stored as written by the app';


--
-- Name: COLUMN audit_logs.detail; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.audit_logs.detail IS 'Human-readable description of what happened';


--
-- Name: COLUMN audit_logs.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.audit_logs.created_at IS 'When the action happened';


--
-- Name: COLUMN audit_logs.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.audit_logs.company_id IS 'Tenant of the action; NULL for system rows. Soft reference - no FK by design: the audit trail outlives the company.';


--
-- Name: audit_logs_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.audit_logs ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.audit_logs_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: calendar_event_guests; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.calendar_event_guests (
    id bigint NOT NULL,
    event_id bigint NOT NULL,
    user_id uuid,
    guest_name text NOT NULL,
    guest_email text DEFAULT ''::text NOT NULL,
    is_external boolean DEFAULT false NOT NULL,
    response text DEFAULT 'pending'::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_calendar_event_guests_guest_name CHECK ((guest_name <> ''::text)),
    CONSTRAINT ck_calendar_event_guests_response CHECK ((response = ANY (ARRAY['pending'::text, 'yes'::text, 'no'::text, 'maybe'::text])))
);


--
-- Name: TABLE calendar_event_guests; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.calendar_event_guests IS 'Guests invited to a calendar event: an account of the same company (user_id) or an external guest (name + email). Company = company of the parent event.';


--
-- Name: COLUMN calendar_event_guests.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.calendar_event_guests.id IS 'Primary key (identity).';


--
-- Name: COLUMN calendar_event_guests.event_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.calendar_event_guests.event_id IS 'Parent event (calendar_events.id); deleting the event deletes its guests.';


--
-- Name: COLUMN calendar_event_guests.user_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.calendar_event_guests.user_id IS 'Invited account (users.id); NULL = external guest.';


--
-- Name: COLUMN calendar_event_guests.guest_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.calendar_event_guests.guest_name IS 'Display name of the guest (snapshot for accounts).';


--
-- Name: COLUMN calendar_event_guests.guest_email; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.calendar_event_guests.guest_email IS 'Email of the guest ('''' when unknown).';


--
-- Name: COLUMN calendar_event_guests.is_external; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.calendar_event_guests.is_external IS 'True = guest outside the company (no account).';


--
-- Name: COLUMN calendar_event_guests.response; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.calendar_event_guests.response IS 'Guest answer: pending, yes, no, maybe.';


--
-- Name: COLUMN calendar_event_guests.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.calendar_event_guests.created_at IS 'When the guest was added.';


--
-- Name: calendar_event_guests_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.calendar_event_guests ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.calendar_event_guests_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: calendar_events; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.calendar_events (
    id bigint NOT NULL,
    company_id uuid NOT NULL,
    title text NOT NULL,
    description text DEFAULT ''::text NOT NULL,
    event_date date NOT NULL,
    start_time text DEFAULT ''::text NOT NULL,
    end_time text DEFAULT ''::text NOT NULL,
    is_all_day boolean DEFAULT false NOT NULL,
    color text DEFAULT ''::text NOT NULL,
    calendar_key text DEFAULT 'me'::text NOT NULL,
    recurrence text DEFAULT 'none'::text NOT NULL,
    meeting_provider text DEFAULT 'none'::text NOT NULL,
    meeting_url text DEFAULT ''::text NOT NULL,
    room text DEFAULT ''::text NOT NULL,
    guest_permission text DEFAULT 'invite'::text NOT NULL,
    created_by uuid,
    created_by_name text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    attachments jsonb DEFAULT '[]'::jsonb NOT NULL,
    CONSTRAINT ck_calendar_events_attachments CHECK ((jsonb_typeof(attachments) = 'array'::text)),
    CONSTRAINT ck_calendar_events_calendar_key CHECK ((calendar_key = ANY (ARRAY['me'::text, 'qs'::text, 'finance'::text, 'project'::text, 'hr'::text]))),
    CONSTRAINT ck_calendar_events_color CHECK (((color = ''::text) OR (color ~ '^#[0-9A-Fa-f]{6}$'::text))),
    CONSTRAINT ck_calendar_events_description CHECK ((char_length(description) <= 5000)),
    CONSTRAINT ck_calendar_events_end_time CHECK (((end_time = ''::text) OR (end_time = '24:00'::text) OR (end_time ~ '^([01][0-9]|2[0-3]):[0-5][0-9]$'::text))),
    CONSTRAINT ck_calendar_events_guest_permission CHECK ((guest_permission = ANY (ARRAY['invite'::text, 'see_guests'::text, 'view_only'::text]))),
    CONSTRAINT ck_calendar_events_meeting_provider CHECK ((meeting_provider = ANY (ARRAY['none'::text, 'google'::text, 'lark'::text]))),
    CONSTRAINT ck_calendar_events_recurrence CHECK ((recurrence = ANY (ARRAY['none'::text, 'daily'::text, 'weekly'::text, 'monthly'::text]))),
    CONSTRAINT ck_calendar_events_room CHECK ((char_length(room) <= 200)),
    CONSTRAINT ck_calendar_events_start_time CHECK (((start_time = ''::text) OR (start_time ~ '^([01][0-9]|2[0-3]):[0-5][0-9]$'::text))),
    CONSTRAINT ck_calendar_events_start_time_end_time CHECK (((start_time = ''::text) OR (end_time = ''::text) OR (end_time > start_time))),
    CONSTRAINT ck_calendar_events_title CHECK (((title <> ''::text) AND (char_length(title) <= 300)))
);


--
-- Name: TABLE calendar_events; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.calendar_events IS 'Calendar events of a company (Calendar page). Only the creator may edit or delete an event; invited guests are in calendar_event_guests.';


--
-- Name: COLUMN calendar_events.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.calendar_events.id IS 'Primary key (identity).';


--
-- Name: COLUMN calendar_events.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.calendar_events.company_id IS 'Owning company (tenant).';


--
-- Name: COLUMN calendar_events.title; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.calendar_events.title IS 'Event title (1-300 characters).';


--
-- Name: COLUMN calendar_events.description; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.calendar_events.description IS 'Free-text description ('''' when empty, at most 5000 characters).';


--
-- Name: COLUMN calendar_events.event_date; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.calendar_events.event_date IS 'Date of the event; for recurring events, the date of the first occurrence.';


--
-- Name: COLUMN calendar_events.start_time; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.calendar_events.start_time IS 'Start time as HH:MM (00:00-23:59), '''' for all-day events.';


--
-- Name: COLUMN calendar_events.end_time; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.calendar_events.end_time IS 'End time as HH:MM or ''24:00'' (end of day), '''' for all-day events; later than start_time when both are set.';


--
-- Name: COLUMN calendar_events.is_all_day; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.calendar_events.is_all_day IS 'True = all-day event (no start / end time).';


--
-- Name: COLUMN calendar_events.color; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.calendar_events.color IS 'Display color #RRGGBB, '''' = color of the calendar.';


--
-- Name: COLUMN calendar_events.calendar_key; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.calendar_events.calendar_key IS 'Calendar the event belongs to: me, qs, finance, project, hr.';


--
-- Name: COLUMN calendar_events.recurrence; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.calendar_events.recurrence IS 'Repeat rule: none, daily, weekly, monthly (same day of month; months without that day are skipped).';


--
-- Name: COLUMN calendar_events.meeting_provider; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.calendar_events.meeting_provider IS 'Video meeting provider: none, google, lark.';


--
-- Name: COLUMN calendar_events.meeting_url; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.calendar_events.meeting_url IS 'Video meeting link generated by the server ('''' when none).';


--
-- Name: COLUMN calendar_events.room; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.calendar_events.room IS 'Meeting room name ('''' when none, at most 200 characters).';


--
-- Name: COLUMN calendar_events.guest_permission; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.calendar_events.guest_permission IS 'What guests may do: invite (invite others), see_guests (see the guest list), view_only.';


--
-- Name: COLUMN calendar_events.created_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.calendar_events.created_by IS 'users.id of the creator; NULL when the account was deleted.';


--
-- Name: COLUMN calendar_events.created_by_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.calendar_events.created_by_name IS 'Display name snapshot of the creator.';


--
-- Name: COLUMN calendar_events.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.calendar_events.created_at IS 'Creation time.';


--
-- Name: COLUMN calendar_events.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.calendar_events.updated_at IS 'Last change time; used as the version for optimistic concurrency (409 on mismatch).';


--
-- Name: COLUMN calendar_events.attachments; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.calendar_events.attachments IS 'Attached files as a JSON array of {name, url, size}: url is a server file path (e.g. /files/...), size in bytes (optional); at most 20 files, checked by the server.';


--
-- Name: calendar_events_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.calendar_events ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.calendar_events_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: chat_conversation_members; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.chat_conversation_members (
    conversation_id bigint NOT NULL,
    user_id bigint NOT NULL,
    member_role text DEFAULT 'member'::text NOT NULL,
    last_read_seq bigint DEFAULT 0 NOT NULL,
    last_delivered_seq bigint DEFAULT 0 NOT NULL,
    muted_until timestamp with time zone,
    left_at timestamp with time zone,
    joined_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    last_mention_seq bigint DEFAULT 0 NOT NULL,
    CONSTRAINT ck_chat_conversation_members_last_delivered_seq CHECK ((last_delivered_seq >= 0)),
    CONSTRAINT ck_chat_conversation_members_last_mention_seq CHECK ((last_mention_seq >= 0)),
    CONSTRAINT ck_chat_conversation_members_last_read_seq CHECK ((last_read_seq >= 0)),
    CONSTRAINT ck_chat_conversation_members_member_role CHECK ((member_role = ANY (ARRAY['owner'::text, 'admin'::text, 'member'::text])))
);


--
-- Name: TABLE chat_conversation_members; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.chat_conversation_members IS 'Membership of an account in a conversation, with its delivered / read pointers (seq). Rows are kept after leaving (left_at) so /sync can report the removal.';


--
-- Name: COLUMN chat_conversation_members.conversation_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_conversation_members.conversation_id IS 'Conversation.';


--
-- Name: COLUMN chat_conversation_members.user_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_conversation_members.user_id IS 'Member account.';


--
-- Name: COLUMN chat_conversation_members.member_role; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_conversation_members.member_role IS 'owner / admin / member (direct conversations: member).';


--
-- Name: COLUMN chat_conversation_members.last_read_seq; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_conversation_members.last_read_seq IS 'Every message with seq <= this was seen by the member. Never decreases while active.';


--
-- Name: COLUMN chat_conversation_members.last_delivered_seq; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_conversation_members.last_delivered_seq IS 'Every message with seq <= this reached a device of the member. Never decreases; the service keeps it >= last_read_seq.';


--
-- Name: COLUMN chat_conversation_members.muted_until; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_conversation_members.muted_until IS 'No push for this conversation until then; ''infinity'' = muted forever; null or past = not muted.';


--
-- Name: COLUMN chat_conversation_members.left_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_conversation_members.left_at IS 'Null = active member; set when the member left or was removed (re-adding clears it).';


--
-- Name: COLUMN chat_conversation_members.joined_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_conversation_members.joined_at IS 'Time the member (re)joined; earliest-joined admin / member inherits ownership when the owner leaves.';


--
-- Name: COLUMN chat_conversation_members.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_conversation_members.updated_at IS 'Bumped when this member''s pointers, mute or membership change; drives GET /chat/sync.';


--
-- Name: COLUMN chat_conversation_members.last_mention_seq; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_conversation_members.last_mention_seq IS 'Derived: seq of the newest message of the conversation that mentions this member (explicitly or @all); 0 = none. Written only by the send path; unread mention = last_mention_seq > last_read_seq.';


--
-- Name: chat_conversations; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.chat_conversations (
    id bigint NOT NULL,
    conversation_type text NOT NULL,
    name text,
    last_seq bigint DEFAULT 0 NOT NULL,
    last_message_at timestamp with time zone,
    created_by bigint NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    description text,
    avatar_media_id bigint,
    is_admin_only_send boolean DEFAULT false NOT NULL,
    is_admin_only_info boolean DEFAULT true NOT NULL,
    is_admin_only_add boolean DEFAULT false NOT NULL,
    disbanded_at timestamp with time zone,
    CONSTRAINT ck_chat_conversations_avatar_media_id CHECK (((avatar_media_id IS NULL) OR (conversation_type = 'group'::text))),
    CONSTRAINT ck_chat_conversations_conversation_type CHECK ((conversation_type = ANY (ARRAY['direct'::text, 'group'::text]))),
    CONSTRAINT ck_chat_conversations_description CHECK (((description IS NULL) OR ((conversation_type = 'group'::text) AND (btrim(description) <> ''::text) AND (char_length(description) <= 500)))),
    CONSTRAINT ck_chat_conversations_disbanded_at CHECK (((disbanded_at IS NULL) OR (conversation_type = 'group'::text))),
    CONSTRAINT ck_chat_conversations_last_seq CHECK ((last_seq >= 0)),
    CONSTRAINT ck_chat_conversations_name CHECK ((((conversation_type = 'group'::text) = (name IS NOT NULL)) AND ((name IS NULL) OR ((btrim(name) <> ''::text) AND (char_length(name) <= 100)))))
);


--
-- Name: TABLE chat_conversations; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.chat_conversations IS 'A 1-1 (direct) or group conversation. last_seq is the per-conversation message counter: allocated with UPDATE ... SET last_seq = last_seq + 1 RETURNING inside the send transaction (row lock = ordering).';


--
-- Name: COLUMN chat_conversations.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_conversations.id IS 'Primary key (conversation_id).';


--
-- Name: COLUMN chat_conversations.conversation_type; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_conversations.conversation_type IS 'direct / group.';


--
-- Name: COLUMN chat_conversations.name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_conversations.name IS 'Group name (1..100 characters); null for direct conversations.';


--
-- Name: COLUMN chat_conversations.last_seq; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_conversations.last_seq IS 'Derived: seq of the newest message (= max(chat_messages.seq) of the conversation, 0 = none). Written only by the send path.';


--
-- Name: COLUMN chat_conversations.last_message_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_conversations.last_message_at IS 'Derived: created_at of the newest message; null = no message yet. Orders the conversation list.';


--
-- Name: COLUMN chat_conversations.created_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_conversations.created_by IS 'Account that created the conversation (chat accounts are not deleted in the MVP: restrict).';


--
-- Name: COLUMN chat_conversations.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_conversations.created_at IS 'Creation time.';


--
-- Name: COLUMN chat_conversations.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_conversations.updated_at IS 'Bumped on every message, rename and membership change; drives GET /chat/sync.';


--
-- Name: COLUMN chat_conversations.description; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_conversations.description IS 'Group description, 1..500 characters (blank -> null); null = none / direct conversation.';


--
-- Name: COLUMN chat_conversations.avatar_media_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_conversations.avatar_media_id IS 'Group avatar: a ready image chat_media uploaded by the member who set it (checked by the service); null = default avatar. Restrict: the media janitor skips rows referenced here.';


--
-- Name: COLUMN chat_conversations.is_admin_only_send; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_conversations.is_admin_only_send IS 'Group setting: true = only owner / admins may send messages (members still read and send receipts).';


--
-- Name: COLUMN chat_conversations.is_admin_only_info; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_conversations.is_admin_only_info IS 'Group setting: true = only owner / admins may change name / avatar / description (default true = MVP behaviour).';


--
-- Name: COLUMN chat_conversations.is_admin_only_add; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_conversations.is_admin_only_add IS 'Group setting: true = only owner / admins may add members and create invite links.';


--
-- Name: COLUMN chat_conversations.disbanded_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_conversations.disbanded_at IS 'Set once when the owner disbands the group; every member active at that moment gets left_at = disbanded_at (read-only history). Null = not disbanded.';


--
-- Name: chat_conversations_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.chat_conversations ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.chat_conversations_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: chat_devices; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.chat_devices (
    id bigint NOT NULL,
    user_id bigint NOT NULL,
    platform text NOT NULL,
    device_name text DEFAULT ''::text NOT NULL,
    push_kind text,
    push_token text,
    last_seen_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    user_agent text DEFAULT ''::text NOT NULL,
    last_ip text DEFAULT ''::text NOT NULL,
    login_method text DEFAULT 'otp'::text NOT NULL,
    CONSTRAINT ck_chat_devices_device_name CHECK ((char_length(device_name) <= 200)),
    CONSTRAINT ck_chat_devices_last_ip CHECK ((char_length(last_ip) <= 64)),
    CONSTRAINT ck_chat_devices_login_method CHECK ((login_method = ANY (ARRAY['otp'::text, 'qr'::text, 'dezon'::text]))),
    CONSTRAINT ck_chat_devices_platform CHECK ((platform = ANY (ARRAY['ios'::text, 'android'::text, 'web'::text, 'desktop'::text]))),
    CONSTRAINT ck_chat_devices_push_kind CHECK ((push_kind = ANY (ARRAY['webpush'::text, 'fcm'::text, 'apns'::text]))),
    CONSTRAINT ck_chat_devices_push_token CHECK (((push_kind IS NULL) = (push_token IS NULL))),
    CONSTRAINT ck_chat_devices_user_agent CHECK ((char_length(user_agent) <= 500))
);


--
-- Name: TABLE chat_devices; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.chat_devices IS 'A signed-in device (one row per successful OTP login). Deleting the row = logout: refresh tokens and push token go with it.';


--
-- Name: COLUMN chat_devices.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_devices.id IS 'Primary key (device_id, also the "did" claim of the access token).';


--
-- Name: COLUMN chat_devices.user_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_devices.user_id IS 'Owning chat account.';


--
-- Name: COLUMN chat_devices.platform; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_devices.platform IS 'ios / android / web / desktop.';


--
-- Name: COLUMN chat_devices.device_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_devices.device_name IS 'Free-text label (browser / OS), at most 200 characters.';


--
-- Name: COLUMN chat_devices.push_kind; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_devices.push_kind IS 'Push channel of push_token: webpush / fcm / apns; null = no push for this device.';


--
-- Name: COLUMN chat_devices.push_token; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_devices.push_token IS 'webpush: the PushSubscription JSON string; fcm / apns: the device token. Null together with push_kind.';


--
-- Name: COLUMN chat_devices.last_seen_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_devices.last_seen_at IS 'Last token refresh or WebSocket authentication from this device.';


--
-- Name: COLUMN chat_devices.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_devices.created_at IS 'Login time.';


--
-- Name: COLUMN chat_devices.user_agent; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_devices.user_agent IS 'User-Agent header at login (truncated to 500 characters); empty when unknown / logged in before 0023. Shown in the device list.';


--
-- Name: COLUMN chat_devices.last_ip; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_devices.last_ip IS 'Client IP at login (OTP / QR) or at the latest token refresh; empty when unknown. Shown in the device list.';


--
-- Name: COLUMN chat_devices.login_method; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_devices.login_method IS 'otp = SMS / email code; qr = approved by another signed-in device (chat_qr_login_sessions); dezon = exchanged a Dezon Pro session (POST /chat/auth/dezon).';


--
-- Name: chat_devices_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.chat_devices ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.chat_devices_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: chat_direct_pairs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.chat_direct_pairs (
    user_low bigint NOT NULL,
    user_high bigint NOT NULL,
    conversation_id bigint NOT NULL,
    CONSTRAINT ck_chat_direct_pairs_user_high CHECK ((user_low < user_high))
);


--
-- Name: TABLE chat_direct_pairs; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.chat_direct_pairs IS 'At most one direct conversation per pair of accounts: the primary key on (min id, max id) stops two concurrent creates from making two conversations.';


--
-- Name: COLUMN chat_direct_pairs.user_low; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_direct_pairs.user_low IS 'Smaller account id of the pair.';


--
-- Name: COLUMN chat_direct_pairs.user_high; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_direct_pairs.user_high IS 'Larger account id of the pair.';


--
-- Name: COLUMN chat_direct_pairs.conversation_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_direct_pairs.conversation_id IS 'The direct conversation of the pair.';


--
-- Name: chat_friendships; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.chat_friendships (
    user_id bigint NOT NULL,
    friend_id bigint NOT NULL,
    status text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_chat_friendships_friend_id CHECK ((user_id <> friend_id)),
    CONSTRAINT ck_chat_friendships_status CHECK ((status = ANY (ARRAY['pending'::text, 'accepted'::text, 'blocked'::text])))
);


--
-- Name: TABLE chat_friendships; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.chat_friendships IS 'Directed relation user -> friend. pending = user sent a friend request; accepted = friends (both directions have an accepted row); blocked = user blocked friend.';


--
-- Name: COLUMN chat_friendships.user_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_friendships.user_id IS 'Account that owns this side of the relation.';


--
-- Name: COLUMN chat_friendships.friend_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_friendships.friend_id IS 'The other account.';


--
-- Name: COLUMN chat_friendships.status; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_friendships.status IS 'pending / accepted / blocked.';


--
-- Name: COLUMN chat_friendships.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_friendships.created_at IS 'Time the relation row was created (friend request time for pending).';


--
-- Name: COLUMN chat_friendships.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_friendships.updated_at IS 'Last status change (set by the service).';


--
-- Name: chat_group_invite_links; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.chat_group_invite_links (
    id bigint NOT NULL,
    conversation_id bigint NOT NULL,
    token_hash text NOT NULL,
    created_by bigint NOT NULL,
    requires_approval boolean DEFAULT false NOT NULL,
    expires_at timestamp with time zone,
    revoked_at timestamp with time zone,
    use_count integer DEFAULT 0 NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_chat_group_invite_links_expires_at CHECK (((expires_at IS NULL) OR (expires_at > created_at))),
    CONSTRAINT ck_chat_group_invite_links_token_hash CHECK ((token_hash ~ '^[0-9a-f]{64}$'::text)),
    CONSTRAINT ck_chat_group_invite_links_use_count CHECK ((use_count >= 0))
);


--
-- Name: TABLE chat_group_invite_links; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.chat_group_invite_links IS 'Invite links of groups. Only the SHA-256 of the random token is stored (the token is shown once, at creation). At most one non-revoked link per group.';


--
-- Name: COLUMN chat_group_invite_links.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_group_invite_links.id IS 'Primary key.';


--
-- Name: COLUMN chat_group_invite_links.conversation_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_group_invite_links.conversation_id IS 'Group the link joins (conversation_type = group, checked by the service).';


--
-- Name: COLUMN chat_group_invite_links.token_hash; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_group_invite_links.token_hash IS 'Lowercase hex SHA-256 of the base64url token (32 random bytes); the token itself is never stored.';


--
-- Name: COLUMN chat_group_invite_links.created_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_group_invite_links.created_by IS 'Member who created the link.';


--
-- Name: COLUMN chat_group_invite_links.requires_approval; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_group_invite_links.requires_approval IS 'True = joining creates a pending chat_group_join_requests row that an owner / admin approves.';


--
-- Name: COLUMN chat_group_invite_links.expires_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_group_invite_links.expires_at IS 'Link stops working after this time; null = never expires.';


--
-- Name: COLUMN chat_group_invite_links.revoked_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_group_invite_links.revoked_at IS 'Set when revoked (explicitly, by creating a new link, or when the group is disbanded); null = active.';


--
-- Name: COLUMN chat_group_invite_links.use_count; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_group_invite_links.use_count IS 'Derived: number of joins (direct joins + approved requests) made through this link. Shown to admins only.';


--
-- Name: COLUMN chat_group_invite_links.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_group_invite_links.created_at IS 'Creation time.';


--
-- Name: chat_group_invite_links_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.chat_group_invite_links ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.chat_group_invite_links_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: chat_group_join_requests; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.chat_group_join_requests (
    id bigint NOT NULL,
    conversation_id bigint NOT NULL,
    user_id bigint NOT NULL,
    invite_link_id bigint NOT NULL,
    status text DEFAULT 'pending'::text NOT NULL,
    resolved_by bigint,
    resolved_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_chat_group_join_requests_resolved_at CHECK (((status = 'pending'::text) = (resolved_at IS NULL))),
    CONSTRAINT ck_chat_group_join_requests_resolved_by CHECK (((resolved_by IS NULL) OR (status = ANY (ARRAY['approved'::text, 'rejected'::text])))),
    CONSTRAINT ck_chat_group_join_requests_status CHECK ((status = ANY (ARRAY['pending'::text, 'approved'::text, 'rejected'::text, 'cancelled'::text])))
);


--
-- Name: TABLE chat_group_join_requests; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.chat_group_join_requests IS 'Requests to join a group through an invite link with requires_approval. One pending row per (group, user); resolved rows are kept as history.';


--
-- Name: COLUMN chat_group_join_requests.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_group_join_requests.id IS 'Primary key (request_id in the chat API).';


--
-- Name: COLUMN chat_group_join_requests.conversation_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_group_join_requests.conversation_id IS 'Group asked to join.';


--
-- Name: COLUMN chat_group_join_requests.user_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_group_join_requests.user_id IS 'Account asking to join.';


--
-- Name: COLUMN chat_group_join_requests.invite_link_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_group_join_requests.invite_link_id IS 'Link used (pending requests stay valid after the link is revoked).';


--
-- Name: COLUMN chat_group_join_requests.status; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_group_join_requests.status IS 'pending / approved / rejected / cancelled (user was added another way, or the group was disbanded).';


--
-- Name: COLUMN chat_group_join_requests.resolved_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_group_join_requests.resolved_by IS 'Owner / admin who approved or rejected; null while pending or when cancelled by the system.';


--
-- Name: COLUMN chat_group_join_requests.resolved_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_group_join_requests.resolved_at IS 'Time the request left pending; null exactly while pending.';


--
-- Name: COLUMN chat_group_join_requests.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_group_join_requests.created_at IS 'Request time.';


--
-- Name: chat_group_join_requests_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.chat_group_join_requests ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.chat_group_join_requests_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: chat_media; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.chat_media (
    id bigint NOT NULL,
    uploader_id bigint NOT NULL,
    media_type text NOT NULL,
    mime_type text NOT NULL,
    size_bytes bigint NOT NULL,
    sha256 text NOT NULL,
    file_name text,
    object_key text NOT NULL,
    thumb_key text,
    status text DEFAULT 'pending'::text NOT NULL,
    width integer,
    height integer,
    duration_ms integer,
    waveform smallint[],
    blurhash text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_chat_media_blurhash CHECK (((blurhash IS NULL) OR ((media_type = ANY (ARRAY['image'::text, 'video'::text])) AND ((char_length(blurhash) >= 6) AND (char_length(blurhash) <= 100))))),
    CONSTRAINT ck_chat_media_duration_ms CHECK (((duration_ms IS NULL) OR ((duration_ms >= 1) AND (duration_ms <= 86400000)))),
    CONSTRAINT ck_chat_media_file_name CHECK (((file_name IS NULL) OR (((char_length(file_name) >= 1) AND (char_length(file_name) <= 255)) AND (file_name !~ '[/\\[:cntrl:]]'::text)))),
    CONSTRAINT ck_chat_media_media_type CHECK ((media_type = ANY (ARRAY['image'::text, 'video'::text, 'file'::text, 'voice'::text]))),
    CONSTRAINT ck_chat_media_mime_type CHECK (((char_length(mime_type) <= 100) AND (mime_type ~ '^[a-z0-9.+-]+/[a-z0-9.+-]+$'::text) AND ((media_type = 'file'::text) OR ((media_type = 'image'::text) AND (mime_type ~~ 'image/%'::text)) OR ((media_type = 'video'::text) AND (mime_type ~~ 'video/%'::text)) OR ((media_type = 'voice'::text) AND (mime_type ~~ 'audio/%'::text))))),
    CONSTRAINT ck_chat_media_object_key CHECK ((object_key ~~ 'chat/m/%'::text)),
    CONSTRAINT ck_chat_media_sha256 CHECK ((sha256 ~ '^[0-9a-f]{64}$'::text)),
    CONSTRAINT ck_chat_media_size_bytes CHECK (((size_bytes > 0) AND (size_bytes <= 209715200))),
    CONSTRAINT ck_chat_media_status CHECK ((status = ANY (ARRAY['pending'::text, 'processing'::text, 'ready'::text, 'failed'::text, 'blocked'::text]))),
    CONSTRAINT ck_chat_media_thumb_key CHECK (((thumb_key IS NULL) OR (media_type = ANY (ARRAY['image'::text, 'video'::text])))),
    CONSTRAINT ck_chat_media_voice CHECK (((media_type <> 'voice'::text) OR ((duration_ms IS NOT NULL) AND (waveform IS NOT NULL)))),
    CONSTRAINT ck_chat_media_waveform CHECK (((waveform IS NULL) OR ((media_type = 'voice'::text) AND ((cardinality(waveform) >= 1) AND (cardinality(waveform) <= 128)) AND (array_position(waveform, NULL::smallint) IS NULL) AND (0 <= ALL (waveform)) AND (255 >= ALL (waveform))))),
    CONSTRAINT ck_chat_media_width_height CHECK ((((width IS NULL) = (height IS NULL)) AND ((width IS NULL) OR (((width >= 1) AND (width <= 100000)) AND ((height >= 1) AND (height <= 100000))))))
);


--
-- Name: TABLE chat_media; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.chat_media IS 'Chat attachments stored on S3/MinIO (bytes never pass through the API). One row per uploader + verified content hash + type; a message references at most one row via chat_messages.media_id.';


--
-- Name: COLUMN chat_media.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_media.id IS 'Primary key (media_id in the chat API, sent as attachments[] of a message).';


--
-- Name: COLUMN chat_media.uploader_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_media.uploader_id IS 'Account that requested the upload; only this account can attach it to a message.';


--
-- Name: COLUMN chat_media.media_type; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_media.media_type IS 'image / video / file / voice; must equal chat_messages.message_type of every message using it (checked by the service).';


--
-- Name: COLUMN chat_media.mime_type; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_media.mime_type IS 'Lowercase MIME without parameters. Image: overwritten with the sniffed type at complete. File: informational only, always served as application/octet-stream.';


--
-- Name: COLUMN chat_media.size_bytes; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_media.size_bytes IS 'Declared size, signed into the presigned PUT (Content-Length) and re-checked by Stat at complete.';


--
-- Name: COLUMN chat_media.sha256; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_media.sha256 IS 'Lowercase hex SHA-256 declared by the client and re-computed by the server at complete (mismatch -> failed); per-uploader dedup key.';


--
-- Name: COLUMN chat_media.file_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_media.file_name IS 'Sanitized file name of the first upload (no path, no control characters). Each message carries its own chat_messages.file_name.';


--
-- Name: COLUMN chat_media.object_key; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_media.object_key IS 'Final object key chat/m/u<uploader_id>/<yyyymm>/<32 hex random>; never presigned for PUT. Staging key = same path under chat/in/.';


--
-- Name: COLUMN chat_media.thumb_key; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_media.thumb_key IS 'Image: server-made 320 px JPEG (<object_key>.t.jpg), null when the original is a JPEG of at most 320 px. Video: client poster copied to <object_key>.p.jpg.';


--
-- Name: COLUMN chat_media.status; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_media.status IS 'pending (URL issued) / processing (complete running) / ready / failed (size, type or hash mismatch, or expired) / blocked (virus scan).';


--
-- Name: COLUMN chat_media.width; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_media.width IS 'Pixel width as displayed (EXIF orientation applied). Image: measured by the server; video: client hint.';


--
-- Name: COLUMN chat_media.height; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_media.height IS 'Pixel height as displayed, see width.';


--
-- Name: COLUMN chat_media.duration_ms; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_media.duration_ms IS 'Video / voice length in milliseconds (client-provided).';


--
-- Name: COLUMN chat_media.waveform; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_media.waveform IS 'Voice only: 1..128 amplitude buckets 0..255, no nulls, for the waveform drawing.';


--
-- Name: COLUMN chat_media.blurhash; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_media.blurhash IS 'Blurhash (4x3 components) of the image / poster, computed by the server.';


--
-- Name: COLUMN chat_media.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_media.created_at IS 'Time the upload URL was first issued (service clock); never reset on re-issue; basis of the 24 h quota.';


--
-- Name: COLUMN chat_media.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_media.updated_at IS 'Last state change or dedup reuse (service clock). Janitor: objects of pending/failed removed after 2 h, processing reset after 10 min, failed/pending rows deleted after 24 h, unreferenced ready rows after 24 h.';


--
-- Name: chat_media_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.chat_media ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.chat_media_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: chat_message_reactions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.chat_message_reactions (
    message_id bigint NOT NULL,
    user_id bigint NOT NULL,
    reaction text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_chat_message_reactions_reaction CHECK ((reaction = ANY (ARRAY['like'::text, 'love'::text, 'haha'::text, 'wow'::text, 'sad'::text, 'angry'::text])))
);


--
-- Name: TABLE chat_message_reactions; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.chat_message_reactions IS 'Emoji reactions on messages: at most one per (message, user); setting another reaction replaces it. Not allowed on system / recalled messages (checked by the service; recall deletes the rows).';


--
-- Name: COLUMN chat_message_reactions.message_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_message_reactions.message_id IS 'Message reacted to (primary key part 1).';


--
-- Name: COLUMN chat_message_reactions.user_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_message_reactions.user_id IS 'Member who reacted (primary key part 2); must be an active member of the conversation when reacting.';


--
-- Name: COLUMN chat_message_reactions.reaction; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_message_reactions.reaction IS 'like / love / haha / wow / sad / angry (client shows 👍 ❤️ 😆 😮 😢 😡).';


--
-- Name: COLUMN chat_message_reactions.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_message_reactions.created_at IS 'Time the current reaction was set (reset when replaced).';


--
-- Name: chat_messages; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.chat_messages (
    id bigint NOT NULL,
    conversation_id bigint NOT NULL,
    seq bigint NOT NULL,
    client_msg_id uuid,
    sender_id bigint NOT NULL,
    message_type text NOT NULL,
    content text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    media_id bigint,
    file_name text,
    mentions jsonb,
    reply_to_message_id bigint,
    is_forwarded boolean DEFAULT false NOT NULL,
    edited_at timestamp with time zone,
    recalled_at timestamp with time zone,
    recalled_by bigint,
    updated_at timestamp with time zone,
    CONSTRAINT ck_chat_messages_client_msg_id CHECK (((message_type = 'system'::text) = (client_msg_id IS NULL))),
    CONSTRAINT ck_chat_messages_content CHECK (((char_length(content) <= 4000) AND
CASE
    WHEN (recalled_at IS NOT NULL) THEN (content = ''::text)
    WHEN (message_type = ANY (ARRAY['text'::text, 'system'::text])) THEN (btrim(content) <> ''::text)
    WHEN (message_type = 'voice'::text) THEN (content = ''::text)
    ELSE true
END)),
    CONSTRAINT ck_chat_messages_edited_at CHECK (((edited_at IS NULL) OR (message_type = 'text'::text))),
    CONSTRAINT ck_chat_messages_file_name CHECK (((file_name IS NULL) OR ((message_type = 'file'::text) AND ((char_length(file_name) >= 1) AND (char_length(file_name) <= 255)) AND (file_name !~ '[/\\[:cntrl:]]'::text)))),
    CONSTRAINT ck_chat_messages_is_forwarded CHECK (((NOT is_forwarded) OR (message_type <> 'system'::text))),
    CONSTRAINT ck_chat_messages_media_id CHECK (
CASE
    WHEN (recalled_at IS NOT NULL) THEN (media_id IS NULL)
    ELSE ((message_type = ANY (ARRAY['image'::text, 'video'::text, 'file'::text, 'voice'::text])) = (media_id IS NOT NULL))
END),
    CONSTRAINT ck_chat_messages_mentions CHECK (((mentions IS NULL) OR ((jsonb_typeof(mentions) = 'array'::text) AND ((jsonb_array_length(mentions) >= 1) AND (jsonb_array_length(mentions) <= 50)) AND (message_type = ANY (ARRAY['text'::text, 'image'::text, 'video'::text, 'file'::text]))))),
    CONSTRAINT ck_chat_messages_message_type CHECK ((message_type = ANY (ARRAY['text'::text, 'system'::text, 'image'::text, 'video'::text, 'file'::text, 'voice'::text]))),
    CONSTRAINT ck_chat_messages_recalled CHECK ((((recalled_at IS NULL) = (recalled_by IS NULL)) AND ((recalled_at IS NULL) OR ((message_type <> 'system'::text) AND (content = ''::text) AND (media_id IS NULL) AND (file_name IS NULL) AND (mentions IS NULL))))),
    CONSTRAINT ck_chat_messages_reply_to_message_id CHECK (((reply_to_message_id IS NULL) OR ((reply_to_message_id <> id) AND (message_type <> 'system'::text)))),
    CONSTRAINT ck_chat_messages_seq CHECK ((seq > 0))
);


--
-- Name: TABLE chat_messages; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.chat_messages IS 'Messages of all conversations (MVP keeps them in PostgreSQL; CHAT.md section 4 allows moving them to Cassandra later with the same keys).';


--
-- Name: COLUMN chat_messages.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_messages.id IS 'Primary key (message_id).';


--
-- Name: COLUMN chat_messages.conversation_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_messages.conversation_id IS 'Conversation.';


--
-- Name: COLUMN chat_messages.seq; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_messages.seq IS 'Position in the conversation: 1, 2, 3... without gaps (allocated from chat_conversations.last_seq).';


--
-- Name: COLUMN chat_messages.client_msg_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_messages.client_msg_id IS 'UUID generated by the sending client; resending the same id returns the stored message (idempotent). Null for system messages.';


--
-- Name: COLUMN chat_messages.sender_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_messages.sender_id IS 'Sender (for system messages: the member who performed the action).';


--
-- Name: COLUMN chat_messages.message_type; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_messages.message_type IS 'text / system / image / video / file / voice (system: group created, members added / removed / left, renamed, role changed, pinned...). Kept after recall.';


--
-- Name: COLUMN chat_messages.content; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_messages.content IS 'text/system: 1..4000 characters, not blank. image/video/file: optional caption 0..4000. voice: empty. Recalled: empty.';


--
-- Name: COLUMN chat_messages.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_messages.created_at IS 'Time the message was stored (the "sent" time).';


--
-- Name: COLUMN chat_messages.media_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_messages.media_id IS 'Attachment (chat_media) of an image / video / file / voice message; null for text / system and after recall. A forwarded message reuses the media_id of the source message.';


--
-- Name: COLUMN chat_messages.file_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_messages.file_name IS 'Type file only: display / download name for this message (a dedup hit reuses the object but keeps the new name). Null after recall.';


--
-- Name: COLUMN chat_messages.mentions; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_messages.mentions IS 'Mentions in content, read / written with the message as a whole: [{"user_id": <id, 0 = @all>, "offset": <UTF-16 index>, "length": <UTF-16 units>}] sorted by offset, non-overlapping, 1..50 items; null = none / recalled. Group messages only (checked by the service); re-validated on edit.';


--
-- Name: COLUMN chat_messages.reply_to_message_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_messages.reply_to_message_id IS 'Message this one replies to: same conversation, not a system message (checked by the service); null = not a reply. The quoted preview is built at read time (recalled target -> "recalled").';


--
-- Name: COLUMN chat_messages.is_forwarded; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_messages.is_forwarded IS 'True = created by forwarding another message (content / media copied, mentions and reply dropped); shown as "Đã chuyển tiếp". The source is not recorded.';


--
-- Name: COLUMN chat_messages.edited_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_messages.edited_at IS 'Last edit time (text messages only, by the sender within 24 h); null = never edited.';


--
-- Name: COLUMN chat_messages.recalled_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_messages.recalled_at IS 'Recall time; content, mentions, media_id, file_name are wiped in the same statement. Null = not recalled. Set together with recalled_by.';


--
-- Name: COLUMN chat_messages.recalled_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_messages.recalled_by IS 'Who recalled: the sender, or the group owner / admin moderating; null = not recalled.';


--
-- Name: COLUMN chat_messages.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_messages.updated_at IS 'Derived: time of the last change after sending (edit, recall, reaction set / removed); null = never changed. Drives GET /conversations/:id/messages/changes.';


--
-- Name: chat_messages_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.chat_messages ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.chat_messages_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: chat_otp_codes; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.chat_otp_codes (
    id bigint NOT NULL,
    phone text,
    code_hash text NOT NULL,
    request_ip text DEFAULT ''::text NOT NULL,
    attempts integer DEFAULT 0 NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    consumed_at timestamp with time zone,
    locked_until timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    email text,
    CONSTRAINT ck_chat_otp_codes_attempts CHECK ((attempts >= 0)),
    CONSTRAINT ck_chat_otp_codes_email CHECK (((email IS NULL) OR ((email = lower(email)) AND (char_length(email) <= 254)))),
    CONSTRAINT ck_chat_otp_codes_phone CHECK ((phone ~ '^\+[1-9][0-9]{7,14}$'::text)),
    CONSTRAINT ck_chat_otp_codes_phone_email CHECK (((phone IS NULL) <> (email IS NULL)))
);


--
-- Name: TABLE chat_otp_codes; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.chat_otp_codes IS 'One-time login codes sent by SMS (phone) or email; also the source of the OTP rate limits (rows per phone / email / IP per hour). Rows older than 24 h are deleted on the next request of the same phone / email.';


--
-- Name: COLUMN chat_otp_codes.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_otp_codes.id IS 'Primary key.';


--
-- Name: COLUMN chat_otp_codes.phone; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_otp_codes.phone IS 'E.164 phone the code was sent to; null when sent by email. Soft reference: the account may not exist yet, no FK.';


--
-- Name: COLUMN chat_otp_codes.code_hash; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_otp_codes.code_hash IS 'Lowercase hex HMAC-SHA256(server OTP secret, phone-or-email || '':'' || code); the code itself is never stored.';


--
-- Name: COLUMN chat_otp_codes.request_ip; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_otp_codes.request_ip IS 'Client IP of the request (rate limit per IP); empty when unknown.';


--
-- Name: COLUMN chat_otp_codes.attempts; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_otp_codes.attempts IS 'Wrong verification attempts against this code.';


--
-- Name: COLUMN chat_otp_codes.expires_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_otp_codes.expires_at IS 'created_at + 5 minutes.';


--
-- Name: COLUMN chat_otp_codes.consumed_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_otp_codes.consumed_at IS 'Set when verified successfully; a consumed code is never accepted again.';


--
-- Name: COLUMN chat_otp_codes.locked_until; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_otp_codes.locked_until IS 'Set when attempts reach 5: the phone / email cannot request or verify codes until then (15 minutes).';


--
-- Name: COLUMN chat_otp_codes.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_otp_codes.created_at IS 'Request time.';


--
-- Name: COLUMN chat_otp_codes.email; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_otp_codes.email IS 'Lowercase email the code was sent to; null when sent by SMS. Exactly one of phone / email is set.';


--
-- Name: chat_otp_codes_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.chat_otp_codes ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.chat_otp_codes_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: chat_pinned_messages; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.chat_pinned_messages (
    conversation_id bigint NOT NULL,
    message_id bigint NOT NULL,
    pinned_by bigint NOT NULL,
    pinned_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: TABLE chat_pinned_messages; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.chat_pinned_messages IS 'Messages pinned in a conversation (at most 5 per conversation, enforced by the service under the chat_conversations row lock). The message must belong to the same conversation and must not be a system message (checked by the service).';


--
-- Name: COLUMN chat_pinned_messages.conversation_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_pinned_messages.conversation_id IS 'Conversation (primary key part 1; list order = pinned_at desc).';


--
-- Name: COLUMN chat_pinned_messages.message_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_pinned_messages.message_id IS 'Pinned message of that conversation (primary key part 2).';


--
-- Name: COLUMN chat_pinned_messages.pinned_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_pinned_messages.pinned_by IS 'Member who pinned it (group: owner / admin; direct: either member).';


--
-- Name: COLUMN chat_pinned_messages.pinned_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_pinned_messages.pinned_at IS 'Time the message was pinned.';


--
-- Name: chat_qr_login_sessions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.chat_qr_login_sessions (
    id bigint NOT NULL,
    code_hash text NOT NULL,
    poll_token_hash text NOT NULL,
    platform text NOT NULL,
    device_name text DEFAULT ''::text NOT NULL,
    user_agent text DEFAULT ''::text NOT NULL,
    request_ip text DEFAULT ''::text NOT NULL,
    status text DEFAULT 'pending'::text NOT NULL,
    user_id bigint,
    scanned_at timestamp with time zone,
    resolved_at timestamp with time zone,
    consumed_at timestamp with time zone,
    expires_at timestamp with time zone NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_chat_qr_login_sessions_code_hash CHECK ((code_hash ~ '^[0-9a-f]{64}$'::text)),
    CONSTRAINT ck_chat_qr_login_sessions_consumed_at CHECK (((status = 'consumed'::text) = (consumed_at IS NOT NULL))),
    CONSTRAINT ck_chat_qr_login_sessions_device_name CHECK ((char_length(device_name) <= 200)),
    CONSTRAINT ck_chat_qr_login_sessions_expires_at CHECK ((expires_at > created_at)),
    CONSTRAINT ck_chat_qr_login_sessions_platform CHECK ((platform = ANY (ARRAY['ios'::text, 'android'::text, 'web'::text, 'desktop'::text]))),
    CONSTRAINT ck_chat_qr_login_sessions_poll_token_hash CHECK ((poll_token_hash ~ '^[0-9a-f]{64}$'::text)),
    CONSTRAINT ck_chat_qr_login_sessions_request_ip CHECK ((char_length(request_ip) <= 64)),
    CONSTRAINT ck_chat_qr_login_sessions_resolved_at CHECK (((status = ANY (ARRAY['approved'::text, 'rejected'::text, 'consumed'::text])) = (resolved_at IS NOT NULL))),
    CONSTRAINT ck_chat_qr_login_sessions_scanned_at CHECK (((status = 'pending'::text) = (scanned_at IS NULL))),
    CONSTRAINT ck_chat_qr_login_sessions_status CHECK ((status = ANY (ARRAY['pending'::text, 'scanned'::text, 'approved'::text, 'rejected'::text, 'consumed'::text]))),
    CONSTRAINT ck_chat_qr_login_sessions_user_agent CHECK ((char_length(user_agent) <= 500)),
    CONSTRAINT ck_chat_qr_login_sessions_user_id CHECK (((status = 'pending'::text) = (user_id IS NULL)))
);


--
-- Name: TABLE chat_qr_login_sessions; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.chat_qr_login_sessions IS 'QR login of a web / desktop device (CHAT.md section 11 step 3): the new device shows a short code (in a QR), a signed-in device scans it, sees the new device info and approves; the new device then polls with its secret poll token and receives tokens once. Lives 2 minutes (+60 s after approval); rows older than 24 h are deleted on the next start.';


--
-- Name: COLUMN chat_qr_login_sessions.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_qr_login_sessions.id IS 'Primary key (qr_id in the chat API).';


--
-- Name: COLUMN chat_qr_login_sessions.code_hash; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_qr_login_sessions.code_hash IS 'Lowercase hex HMAC-SHA256(server key, normalized 10-character code); the code itself (shown in the QR / typed) is never stored.';


--
-- Name: COLUMN chat_qr_login_sessions.poll_token_hash; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_qr_login_sessions.poll_token_hash IS 'Lowercase hex SHA-256 of the 32-byte poll token kept only by the waiting device (never in the QR); required to read the result.';


--
-- Name: COLUMN chat_qr_login_sessions.platform; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_qr_login_sessions.platform IS 'Platform of the waiting device: ios / android / web / desktop (copied to chat_devices on success).';


--
-- Name: COLUMN chat_qr_login_sessions.device_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_qr_login_sessions.device_name IS 'Label sent by the waiting device (browser / OS), at most 200 characters; shown on the confirm screen.';


--
-- Name: COLUMN chat_qr_login_sessions.user_agent; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_qr_login_sessions.user_agent IS 'User-Agent header of the start request (truncated to 500 characters); shown on the confirm screen.';


--
-- Name: COLUMN chat_qr_login_sessions.request_ip; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_qr_login_sessions.request_ip IS 'Client IP of the start request (rate limit per IP + shown on the confirm screen); empty when unknown.';


--
-- Name: COLUMN chat_qr_login_sessions.status; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_qr_login_sessions.status IS 'pending (shown) -> scanned (a user opened the confirm screen) -> approved / rejected -> consumed (tokens handed to the waiting device). Expiry is expires_at, not a status.';


--
-- Name: COLUMN chat_qr_login_sessions.user_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_qr_login_sessions.user_id IS 'Account that scanned (and approves / rejects); the new device logs into this account. Null exactly while pending.';


--
-- Name: COLUMN chat_qr_login_sessions.scanned_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_qr_login_sessions.scanned_at IS 'Time the code was scanned / typed; null exactly while pending.';


--
-- Name: COLUMN chat_qr_login_sessions.resolved_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_qr_login_sessions.resolved_at IS 'Time it was approved or rejected; null while pending / scanned.';


--
-- Name: COLUMN chat_qr_login_sessions.consumed_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_qr_login_sessions.consumed_at IS 'Time the waiting device received its tokens (chat_devices row created with login_method = qr); null until then.';


--
-- Name: COLUMN chat_qr_login_sessions.expires_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_qr_login_sessions.expires_at IS 'created_at + 2 minutes; approval extends it to at least approval time + 60 seconds so the waiting device can claim.';


--
-- Name: COLUMN chat_qr_login_sessions.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_qr_login_sessions.created_at IS 'Start time.';


--
-- Name: chat_qr_login_sessions_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.chat_qr_login_sessions ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.chat_qr_login_sessions_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: chat_refresh_tokens; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.chat_refresh_tokens (
    id bigint NOT NULL,
    device_id bigint NOT NULL,
    token_hash text NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    used_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_chat_refresh_tokens_token_hash CHECK ((token_hash ~ '^[0-9a-f]{64}$'::text))
);


--
-- Name: TABLE chat_refresh_tokens; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.chat_refresh_tokens IS 'Refresh tokens of a device, stored hashed. Rotation: each refresh marks the presented token used and issues a new row; a used token presented again = reuse -> device revoked.';


--
-- Name: COLUMN chat_refresh_tokens.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_refresh_tokens.id IS 'Primary key.';


--
-- Name: COLUMN chat_refresh_tokens.device_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_refresh_tokens.device_id IS 'Device the token belongs to.';


--
-- Name: COLUMN chat_refresh_tokens.token_hash; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_refresh_tokens.token_hash IS 'Lowercase hex SHA-256 of the opaque token (the token itself is never stored).';


--
-- Name: COLUMN chat_refresh_tokens.expires_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_refresh_tokens.expires_at IS 'Expiry (issue time + CHAT_REFRESH_TTL_DAYS).';


--
-- Name: COLUMN chat_refresh_tokens.used_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_refresh_tokens.used_at IS 'Set when the token was rotated; null = still usable.';


--
-- Name: COLUMN chat_refresh_tokens.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_refresh_tokens.created_at IS 'Issue time.';


--
-- Name: chat_refresh_tokens_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.chat_refresh_tokens ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.chat_refresh_tokens_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: chat_scheduled_messages; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.chat_scheduled_messages (
    id bigint NOT NULL,
    user_id bigint NOT NULL,
    conversation_id bigint NOT NULL,
    content text NOT NULL,
    mentions jsonb,
    reply_to_message_id bigint,
    send_at timestamp with time zone NOT NULL,
    status text DEFAULT 'pending'::text NOT NULL,
    error text,
    message_id bigint,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    sent_at timestamp with time zone,
    CONSTRAINT ck_chat_scheduled_messages_content CHECK (((btrim(content) <> ''::text) AND (char_length(content) <= 4000))),
    CONSTRAINT ck_chat_scheduled_messages_mentions CHECK (((mentions IS NULL) OR ((jsonb_typeof(mentions) = 'array'::text) AND ((jsonb_array_length(mentions) >= 1) AND (jsonb_array_length(mentions) <= 50))))),
    CONSTRAINT ck_chat_scheduled_messages_sent CHECK (((status = 'sent'::text) = ((sent_at IS NOT NULL) AND (message_id IS NOT NULL)))),
    CONSTRAINT ck_chat_scheduled_messages_status CHECK ((status = ANY (ARRAY['pending'::text, 'sent'::text, 'canceled'::text, 'failed'::text])))
);


--
-- Name: TABLE chat_scheduled_messages; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.chat_scheduled_messages IS 'Text message a user scheduled in a conversation; the server sends it at send_at exactly as if the user had sent it (persist, realtime fan-out, push). Not tenant-scoped.';


--
-- Name: COLUMN chat_scheduled_messages.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_scheduled_messages.id IS 'Primary key (scheduled id in the chat API); the sent message uses a client_msg_id derived from it (idempotent retries).';


--
-- Name: COLUMN chat_scheduled_messages.user_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_scheduled_messages.user_id IS 'Author: the message is sent as this chat account.';


--
-- Name: COLUMN chat_scheduled_messages.conversation_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_scheduled_messages.conversation_id IS 'Target conversation; the author must still be an active member at send time, otherwise status becomes failed.';


--
-- Name: COLUMN chat_scheduled_messages.content; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_scheduled_messages.content IS 'Message text, trimmed, 1..4000 characters (same rule as chat_messages).';


--
-- Name: COLUMN chat_scheduled_messages.mentions; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_scheduled_messages.mentions IS '@mentions like chat_messages.mentions (UTF-16 offsets on content); null = none. Re-validated at send time.';


--
-- Name: COLUMN chat_scheduled_messages.reply_to_message_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_scheduled_messages.reply_to_message_id IS 'Soft reference to chat_messages.id being replied to (no foreign key: validated again at send time, the target may be recalled meanwhile); null = not a reply.';


--
-- Name: COLUMN chat_scheduled_messages.send_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_scheduled_messages.send_at IS 'When the server sends it (30 seconds .. 1 year after scheduling / editing).';


--
-- Name: COLUMN chat_scheduled_messages.status; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_scheduled_messages.status IS 'pending (waiting) / sent / canceled (by the author) / failed (permanent error, see error).';


--
-- Name: COLUMN chat_scheduled_messages.error; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_scheduled_messages.error IS 'Reason of a failed send (Vietnamese API error message); null otherwise.';


--
-- Name: COLUMN chat_scheduled_messages.message_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_scheduled_messages.message_id IS 'Soft reference to the sent chat_messages.id (no foreign key: messages are only deleted together with their conversation, which deletes this row too); set with status sent.';


--
-- Name: COLUMN chat_scheduled_messages.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_scheduled_messages.created_at IS 'Time the message was scheduled.';


--
-- Name: COLUMN chat_scheduled_messages.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_scheduled_messages.updated_at IS 'Last change (edit, cancel, send, fail).';


--
-- Name: COLUMN chat_scheduled_messages.sent_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_scheduled_messages.sent_at IS 'Time the server sent it; set with status sent.';


--
-- Name: chat_scheduled_messages_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.chat_scheduled_messages ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.chat_scheduled_messages_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: chat_users; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.chat_users (
    id bigint NOT NULL,
    phone text,
    phone_hash text GENERATED ALWAYS AS (encode(sha256((phone)::bytea), 'hex'::text)) STORED,
    display_name text NOT NULL,
    show_read_receipts boolean DEFAULT true NOT NULL,
    last_seen_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    email text,
    qs_user_id uuid,
    qs_company_id uuid,
    CONSTRAINT ck_chat_users_display_name CHECK (((btrim(display_name) <> ''::text) AND (char_length(display_name) <= 100))),
    CONSTRAINT ck_chat_users_email CHECK (((email IS NULL) OR ((email = lower(email)) AND (char_length(email) <= 254) AND (email ~ '^[^[:space:]@]+@[^[:space:]@]+\.[^[:space:]@]+$'::text)))),
    CONSTRAINT ck_chat_users_phone CHECK ((phone ~ '^\+[1-9][0-9]{7,14}$'::text)),
    CONSTRAINT ck_chat_users_phone_email CHECK (((phone IS NOT NULL) OR (email IS NOT NULL) OR (qs_user_id IS NOT NULL)))
);


--
-- Name: TABLE chat_users; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.chat_users IS 'Chat account (identity = phone number, email or linked Dezon Pro account). Separate from QS users and not tenant-scoped: one account across all companies.';


--
-- Name: COLUMN chat_users.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_users.id IS 'Primary key (user_id in the chat API).';


--
-- Name: COLUMN chat_users.phone; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_users.phone IS 'Phone number in E.164 form (+84901234567), normalized by the service; unique. Null = account created by email.';


--
-- Name: COLUMN chat_users.phone_hash; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_users.phone_hash IS 'Derived: lowercase hex SHA-256 of phone (null when phone is null); contact matching without sending raw numbers.';


--
-- Name: COLUMN chat_users.display_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_users.display_name IS 'Name shown to other users, 1..100 characters.';


--
-- Name: COLUMN chat_users.show_read_receipts; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_users.show_read_receipts IS 'False: other members never see this user''s read pointer (last_read_seq); the user''s own devices still do.';


--
-- Name: COLUMN chat_users.last_seen_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_users.last_seen_at IS 'Time the user went offline (last connection closed + grace period); null = never.';


--
-- Name: COLUMN chat_users.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_users.created_at IS 'Account creation time (first successful OTP verification by SMS / email, or first Dezon Pro sign-in).';


--
-- Name: COLUMN chat_users.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_users.updated_at IS 'Last profile change time (set by the service).';


--
-- Name: COLUMN chat_users.email; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_users.email IS 'Lowercase email address, normalized by the service; unique. Null = account created by phone. At least one of phone / email is set.';


--
-- Name: COLUMN chat_users.qs_user_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_users.qs_user_id IS 'users.id of the Dezon Pro account this chat account signs in with (POST /chat/auth/dezon); unique. Null = OTP / QR account. No FK: deleting the Dezon Pro user keeps the chat history.';


--
-- Name: COLUMN chat_users.qs_company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.chat_users.qs_company_id IS 'companies.id of the linked Dezon Pro account at its last Dezon Pro sign-in; a different users.company_id on the next sign-in means the person moved company (colleague friendships are redone). Null = OTP / QR account or a Dezon Pro account without a company. No FK.';


--
-- Name: chat_users_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.chat_users ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.chat_users_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: companies; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.companies (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    name text NOT NULL,
    code text,
    logo_url text,
    primary_color text,
    features text DEFAULT ''::text,
    user_limit integer DEFAULT 10,
    is_active boolean DEFAULT true,
    expiry_date date,
    note text,
    created_at timestamp with time zone DEFAULT now(),
    email text,
    phone text,
    last_reminder_date date,
    reminder_milestone integer,
    has_dezon_catalog_access boolean DEFAULT false,
    is_main boolean DEFAULT false NOT NULL,
    company_type text,
    registrant_name text,
    manager_username text,
    approved_at timestamp with time zone,
    registration_status text,
    CONSTRAINT ck_companies_registration_status CHECK (((registration_status IS NULL) OR (registration_status = ANY (ARRAY['pending'::text, 'approved'::text, 'rejected'::text])))),
    CONSTRAINT ck_companies_user_limit CHECK ((user_limit >= 0))
);


--
-- Name: COLUMN companies.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.companies.id IS 'Company (tenant) primary key';


--
-- Name: COLUMN companies.name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.companies.name IS 'Company display name';


--
-- Name: COLUMN companies.code; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.companies.code IS 'Unique lowercase slug of the company (e.g. ''dezon''); generated from the name on creation';


--
-- Name: COLUMN companies.logo_url; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.companies.logo_url IS 'URL of the company logo';


--
-- Name: COLUMN companies.primary_color; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.companies.primary_color IS 'Brand primary color (CSS value) applied to the UI theme';


--
-- Name: COLUMN companies.features; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.companies.features IS 'Comma-separated list of feature modules enabled by the service plan (dash,boc,chiphi,...)';


--
-- Name: COLUMN companies.user_limit; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.companies.user_limit IS 'Maximum number of user accounts allowed by the plan (0 = unlimited)';


--
-- Name: COLUMN companies.is_active; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.companies.is_active IS 'Whether the company account is active';


--
-- Name: COLUMN companies.expiry_date; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.companies.expiry_date IS 'Subscription expiry date (NULL = no expiry)';


--
-- Name: COLUMN companies.note; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.companies.note IS 'Internal note written by the system administrator';


--
-- Name: COLUMN companies.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.companies.created_at IS 'When the company was created';


--
-- Name: COLUMN companies.email; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.companies.email IS 'Contact / billing email';


--
-- Name: COLUMN companies.phone; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.companies.phone IS 'Contact phone number';


--
-- Name: COLUMN companies.last_reminder_date; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.companies.last_reminder_date IS 'In-app expiry reminder (M17.3): date (Vietnam time) the last reminder was sent. Cleared together with reminder_milestone when expiry_date changes.';


--
-- Name: COLUMN companies.reminder_milestone; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.companies.reminder_milestone IS 'In-app expiry reminder (M17.3): last milestone sent, one of 30/14/7/3/1/0 days before expiry_date. NULL = not reminded yet; values outside that set (legacy -1, 5...) are treated as NULL. Cleared when expiry_date changes.';


--
-- Name: COLUMN companies.has_dezon_catalog_access; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.companies.has_dezon_catalog_access IS 'Whether the company may use Dezon''s shared product catalog';


--
-- Name: COLUMN companies.is_main; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.companies.is_main IS 'Main (owner) company: shared product catalog, public bids, Lark product report, supplier scope. At most one row is true.';


--
-- Name: COLUMN companies.company_type; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.companies.company_type IS 'User classification key (ncc, xay-dung, thiet-ke, tk-xd, cty-khac, kts, ntk, qs, khach); NULL or empty = not classified.';


--
-- Name: COLUMN companies.registrant_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.companies.registrant_name IS 'Full name of the person who filled in the self-service registration form (shown as "Khách hàng").';


--
-- Name: COLUMN companies.manager_username; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.companies.manager_username IS 'Username of the super admin in charge: who approved the registration or created the company (shown as "Người phụ trách").';


--
-- Name: COLUMN companies.approved_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.companies.approved_at IS 'Time the self-service registration was approved.';


--
-- Name: COLUMN companies.registration_status; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.companies.registration_status IS 'Self-service registration state: pending, approved, rejected; NULL = company created by a super admin.';


--
-- Name: company_settings; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.company_settings (
    id bigint NOT NULL,
    company_id uuid,
    setting_key text NOT NULL,
    setting_value jsonb,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_by text,
    CONSTRAINT ck_company_settings_setting_key CHECK ((setting_key <> ''::text))
);


--
-- Name: TABLE company_settings; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.company_settings IS 'Per-company key/value documents (was: project_data_entries rows under the pseudo project codes ''__cty:<company_id>'', ''__cty'', ''__cty:0'').';


--
-- Name: COLUMN company_settings.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.company_settings.company_id IS 'Owning company; NULL = not tied to any company (super admin with no company selected).';


--
-- Name: COLUMN company_settings.setting_key; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.company_settings.setting_key IS 'Document key, e.g. ptInfo (work-item info), bgOrg (company profile printed on quotations).';


--
-- Name: COLUMN company_settings.setting_value; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.company_settings.setting_value IS 'JSON document; replaced as a whole on every save.';


--
-- Name: COLUMN company_settings.updated_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.company_settings.updated_by IS 'Username of the last editor.';


--
-- Name: company_settings_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.company_settings ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.company_settings_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: cost_estimate_lines; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.cost_estimate_lines (
    id bigint NOT NULL,
    project_code text,
    item_no text,
    item_name text,
    description text,
    cost numeric DEFAULT 0,
    sort_order numeric DEFAULT 0,
    CONSTRAINT ck_cost_estimate_lines_cost CHECK ((cost >= (0)::numeric)),
    CONSTRAINT ck_cost_estimate_lines_project_code CHECK ((project_code <> ''::text)),
    CONSTRAINT ck_cost_estimate_lines_sort_order CHECK ((sort_order >= (0)::numeric))
);


--
-- Name: COLUMN cost_estimate_lines.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.cost_estimate_lines.id IS 'Surrogate primary key';


--
-- Name: COLUMN cost_estimate_lines.project_code; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.cost_estimate_lines.project_code IS 'Code of the project this cover-sheet row belongs to (projects.project_code)';


--
-- Name: COLUMN cost_estimate_lines.item_no; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.cost_estimate_lines.item_no IS 'Hierarchical item number of the cover-sheet row (e.g. ''3.2.1''); matches takeoff group codes';


--
-- Name: COLUMN cost_estimate_lines.item_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.cost_estimate_lines.item_name IS 'Work item / cost category name';


--
-- Name: COLUMN cost_estimate_lines.description; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.cost_estimate_lines.description IS 'Description of what the item covers';


--
-- Name: COLUMN cost_estimate_lines.cost; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.cost_estimate_lines.cost IS 'Estimated cost of the item in VND';


--
-- Name: COLUMN cost_estimate_lines.sort_order; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.cost_estimate_lines.sort_order IS 'Row position on the cover sheet (0-based array index)';


--
-- Name: cost_estimate_lines_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.cost_estimate_lines ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.cost_estimate_lines_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: delete_requests; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.delete_requests (
    id bigint NOT NULL,
    requester_id uuid,
    requester_name text,
    items text,
    status text DEFAULT 'pending'::text NOT NULL,
    note text,
    resolver_name text,
    resolved_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    company_id uuid,
    resolution_note text,
    CONSTRAINT ck_delete_requests_status CHECK ((status = ANY (ARRAY['pending'::text, 'approved'::text, 'rejected'::text])))
);


--
-- Name: COLUMN delete_requests.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delete_requests.id IS 'Product delete request primary key (identity)';


--
-- Name: COLUMN delete_requests.requester_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delete_requests.requester_id IS 'User who submitted the request';


--
-- Name: COLUMN delete_requests.requester_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delete_requests.requester_name IS 'Snapshot of the requester''s full name or username';


--
-- Name: COLUMN delete_requests.items; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delete_requests.items IS 'JSON array (stored as text) of the products to delete: [{maSP, id, ten}]';


--
-- Name: COLUMN delete_requests.status; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delete_requests.status IS 'Request status: pending, approved or rejected';


--
-- Name: COLUMN delete_requests.note; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delete_requests.note IS 'Reason for the deletion given by the requester (optional, at most 500 characters); NULL = none given';


--
-- Name: COLUMN delete_requests.resolver_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delete_requests.resolver_name IS 'Name of the admin who approved or rejected the request';


--
-- Name: COLUMN delete_requests.resolved_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delete_requests.resolved_at IS 'When the request was approved or rejected';


--
-- Name: COLUMN delete_requests.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delete_requests.created_at IS 'When the request was submitted';


--
-- Name: COLUMN delete_requests.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delete_requests.company_id IS 'Company the request belongs to (tenant scope)';


--
-- Name: COLUMN delete_requests.resolution_note; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delete_requests.resolution_note IS 'Reason given by the admin when rejecting the request (optional); NULL = none given';


--
-- Name: delete_requests_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.delete_requests ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.delete_requests_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: delivery_phases; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.delivery_phases (
    id bigint NOT NULL,
    project_id bigint NOT NULL,
    name text NOT NULL,
    sort_order integer DEFAULT 0 NOT NULL,
    members jsonb DEFAULT '[]'::jsonb NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_delivery_phases_members CHECK ((jsonb_typeof(members) = 'array'::text)),
    CONSTRAINT ck_delivery_phases_name CHECK ((name <> ''::text))
);


--
-- Name: TABLE delivery_phases; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.delivery_phases IS 'Schedule phase (Gantt group) of a delivery project.';


--
-- Name: COLUMN delivery_phases.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_phases.id IS 'Primary key.';


--
-- Name: COLUMN delivery_phases.project_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_phases.project_id IS 'Owning project.';


--
-- Name: COLUMN delivery_phases.name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_phases.name IS 'Phase name.';


--
-- Name: COLUMN delivery_phases.sort_order; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_phases.sort_order IS 'Display order (ascending).';


--
-- Name: COLUMN delivery_phases.members; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_phases.members IS 'Document read/written whole: [{"name": text, "role": text}] in charge of the phase.';


--
-- Name: COLUMN delivery_phases.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_phases.created_at IS 'Row creation time.';


--
-- Name: delivery_phases_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.delivery_phases ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.delivery_phases_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: delivery_project_members; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.delivery_project_members (
    id bigint NOT NULL,
    project_id bigint NOT NULL,
    member_name text NOT NULL,
    role text DEFAULT ''::text NOT NULL,
    dept_key text DEFAULT 'general'::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_delivery_project_members_member_name CHECK ((member_name <> ''::text))
);


--
-- Name: TABLE delivery_project_members; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.delivery_project_members IS 'People on a delivery project (child of delivery_projects).';


--
-- Name: COLUMN delivery_project_members.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_project_members.id IS 'Primary key.';


--
-- Name: COLUMN delivery_project_members.project_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_project_members.project_id IS 'Owning project.';


--
-- Name: COLUMN delivery_project_members.member_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_project_members.member_name IS 'Display name (free text; staff directory is not in the database yet).';


--
-- Name: COLUMN delivery_project_members.role; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_project_members.role IS 'Role on the project.';


--
-- Name: COLUMN delivery_project_members.dept_key; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_project_members.dept_key IS 'Department / org-chart node key the person sits in (open list).';


--
-- Name: COLUMN delivery_project_members.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_project_members.created_at IS 'Row creation time.';


--
-- Name: delivery_project_members_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.delivery_project_members ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.delivery_project_members_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: delivery_projects; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.delivery_projects (
    id bigint NOT NULL,
    company_id uuid NOT NULL,
    kind text NOT NULL,
    lead_id bigint,
    project_code text,
    name text NOT NULL,
    client_name text DEFAULT ''::text NOT NULL,
    contact_name text DEFAULT ''::text NOT NULL,
    phone text DEFAULT ''::text NOT NULL,
    email text DEFAULT ''::text NOT NULL,
    address text DEFAULT ''::text NOT NULL,
    project_type text DEFAULT ''::text NOT NULL,
    status text DEFAULT 'nhap'::text NOT NULL,
    start_date date,
    handover_date date,
    contract_value_vnd numeric(18,0) DEFAULT 0 NOT NULL,
    approved_budget_vnd numeric(18,0) DEFAULT 0 NOT NULL,
    note text DEFAULT ''::text NOT NULL,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    progress_pct numeric(5,2),
    bar_color text DEFAULT ''::text NOT NULL,
    org_chart jsonb,
    is_lead_detached boolean DEFAULT false NOT NULL,
    CONSTRAINT ck_delivery_projects_approved_budget_vnd CHECK ((approved_budget_vnd >= (0)::numeric)),
    CONSTRAINT ck_delivery_projects_contract_value_vnd CHECK ((contract_value_vnd >= (0)::numeric)),
    CONSTRAINT ck_delivery_projects_dates CHECK (((handover_date IS NULL) OR (start_date IS NULL) OR (handover_date >= start_date))),
    CONSTRAINT ck_delivery_projects_kind CHECK ((kind = ANY (ARRAY['design'::text, 'construction'::text]))),
    CONSTRAINT ck_delivery_projects_name CHECK ((name <> ''::text)),
    CONSTRAINT ck_delivery_projects_org_chart CHECK (((org_chart IS NULL) OR (jsonb_typeof(org_chart) = 'object'::text))),
    CONSTRAINT ck_delivery_projects_progress_pct CHECK (((progress_pct IS NULL) OR ((progress_pct >= (0)::numeric) AND (progress_pct <= (100)::numeric)))),
    CONSTRAINT ck_delivery_projects_status CHECK ((status = ANY (ARRAY['nhap'::text, 'thiet-ke'::text, 'dang-lam'::text, 'tam-dung'::text, 'hoan-tat'::text])))
);


--
-- Name: TABLE delivery_projects; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.delivery_projects IS 'Design or construction project run after a sale (tenant-owned root of the delivery tables).';


--
-- Name: COLUMN delivery_projects.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_projects.id IS 'Primary key.';


--
-- Name: COLUMN delivery_projects.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_projects.company_id IS 'Owning company; set from the login session.';


--
-- Name: COLUMN delivery_projects.kind; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_projects.kind IS 'design = Quản lý thiết kế page, construction = Quản lý dự án page.';


--
-- Name: COLUMN delivery_projects.lead_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_projects.lead_id IS 'Sales lead it came from; null when created by hand. Unique per kind.';


--
-- Name: COLUMN delivery_projects.project_code; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_projects.project_code IS 'Linked QS project (copied from the lead when created, editable).';


--
-- Name: COLUMN delivery_projects.name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_projects.name IS 'Project display name.';


--
-- Name: COLUMN delivery_projects.client_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_projects.client_name IS 'Customer name (copied from the lead at creation, then independent).';


--
-- Name: COLUMN delivery_projects.contact_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_projects.contact_name IS 'Customer contact person.';


--
-- Name: COLUMN delivery_projects.phone; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_projects.phone IS 'Customer phone.';


--
-- Name: COLUMN delivery_projects.email; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_projects.email IS 'Customer email.';


--
-- Name: COLUMN delivery_projects.address; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_projects.address IS 'Site address.';


--
-- Name: COLUMN delivery_projects.project_type; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_projects.project_type IS 'Building type (Nhà phố, Biệt thự, ...).';


--
-- Name: COLUMN delivery_projects.status; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_projects.status IS 'nhap (draft) / thiet-ke (design, new from sales) / dang-lam (in progress) / tam-dung (paused) / hoan-tat (done).';


--
-- Name: COLUMN delivery_projects.start_date; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_projects.start_date IS 'Planned start date.';


--
-- Name: COLUMN delivery_projects.handover_date; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_projects.handover_date IS 'Planned handover date.';


--
-- Name: COLUMN delivery_projects.contract_value_vnd; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_projects.contract_value_vnd IS 'Contract value, VND. Snapshot of the lead value at creation, then edited here.';


--
-- Name: COLUMN delivery_projects.approved_budget_vnd; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_projects.approved_budget_vnd IS 'Approved cost budget, VND.';


--
-- Name: COLUMN delivery_projects.note; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_projects.note IS 'General note.';


--
-- Name: COLUMN delivery_projects.created_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_projects.created_by IS 'User who created the row (or moved the lead); set null if deleted.';


--
-- Name: COLUMN delivery_projects.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_projects.created_at IS 'Row creation time.';


--
-- Name: COLUMN delivery_projects.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_projects.updated_at IS 'Last change of the project header (set by the service).';


--
-- Name: COLUMN delivery_projects.progress_pct; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_projects.progress_pct IS 'Manual progress shown in the project list while the project has no Gantt tasks; null = 0.';


--
-- Name: COLUMN delivery_projects.bar_color; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_projects.bar_color IS 'CSS colour of the progress bar in the project list; empty = by status.';


--
-- Name: COLUMN delivery_projects.org_chart; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_projects.org_chart IS 'Project org chart {parallel: [...], children: [...]} (dept, label, color, icon key, flags); null = default chart.';


--
-- Name: COLUMN delivery_projects.is_lead_detached; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_projects.is_lead_detached IS 'true = hidden from the lists: its sales lead no longer needs a project of this kind (sales deliveryKinds: the receiving department of the lead''s hand-off slip, else the thiet-ke / thi-cong column); shown again when it needs one.';


--
-- Name: delivery_projects_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.delivery_projects ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.delivery_projects_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: delivery_subcontractors; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.delivery_subcontractors (
    id bigint NOT NULL,
    project_id bigint NOT NULL,
    name text NOT NULL,
    scope text DEFAULT ''::text NOT NULL,
    contact_name text DEFAULT ''::text NOT NULL,
    phone text DEFAULT ''::text NOT NULL,
    contract_value_vnd numeric(18,0) DEFAULT 0 NOT NULL,
    status text DEFAULT 'pending'::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_delivery_subcontractors_contract_value_vnd CHECK ((contract_value_vnd >= (0)::numeric)),
    CONSTRAINT ck_delivery_subcontractors_name CHECK ((name <> ''::text)),
    CONSTRAINT ck_delivery_subcontractors_status CHECK ((status = ANY (ARRAY['active'::text, 'pending'::text, 'done'::text])))
);


--
-- Name: TABLE delivery_subcontractors; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.delivery_subcontractors IS 'Subcontractor hired on a delivery project (child of delivery_projects).';


--
-- Name: COLUMN delivery_subcontractors.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_subcontractors.id IS 'Primary key.';


--
-- Name: COLUMN delivery_subcontractors.project_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_subcontractors.project_id IS 'Owning project.';


--
-- Name: COLUMN delivery_subcontractors.name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_subcontractors.name IS 'Subcontractor company name.';


--
-- Name: COLUMN delivery_subcontractors.scope; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_subcontractors.scope IS 'Work scope.';


--
-- Name: COLUMN delivery_subcontractors.contact_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_subcontractors.contact_name IS 'Contact person.';


--
-- Name: COLUMN delivery_subcontractors.phone; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_subcontractors.phone IS 'Contact phone.';


--
-- Name: COLUMN delivery_subcontractors.contract_value_vnd; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_subcontractors.contract_value_vnd IS 'Subcontract value, VND.';


--
-- Name: COLUMN delivery_subcontractors.status; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_subcontractors.status IS 'active / pending / done.';


--
-- Name: COLUMN delivery_subcontractors.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_subcontractors.created_at IS 'Row creation time.';


--
-- Name: delivery_subcontractors_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.delivery_subcontractors ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.delivery_subcontractors_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: delivery_task_comments; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.delivery_task_comments (
    id bigint NOT NULL,
    project_id bigint NOT NULL,
    task_id bigint NOT NULL,
    author_name text DEFAULT ''::text NOT NULL,
    body text NOT NULL,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_delivery_task_comments_body CHECK ((body <> ''::text))
);


--
-- Name: TABLE delivery_task_comments; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.delivery_task_comments IS 'Comment thread on a schedule task.';


--
-- Name: COLUMN delivery_task_comments.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_task_comments.id IS 'Primary key.';


--
-- Name: COLUMN delivery_task_comments.project_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_task_comments.project_id IS 'Owning project (tenant path; must equal the task project, enforced by fk_delivery_task_comments_task).';


--
-- Name: COLUMN delivery_task_comments.task_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_task_comments.task_id IS 'Task commented on.';


--
-- Name: COLUMN delivery_task_comments.author_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_task_comments.author_name IS 'Display name of the writer at the time (snapshot).';


--
-- Name: COLUMN delivery_task_comments.body; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_task_comments.body IS 'Comment text (may contain @mentions).';


--
-- Name: COLUMN delivery_task_comments.created_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_task_comments.created_by IS 'User who wrote it; set null if deleted.';


--
-- Name: COLUMN delivery_task_comments.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_task_comments.created_at IS 'Row creation time.';


--
-- Name: delivery_task_comments_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.delivery_task_comments ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.delivery_task_comments_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: delivery_tasks; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.delivery_tasks (
    id bigint NOT NULL,
    project_id bigint NOT NULL,
    phase_id bigint NOT NULL,
    name text NOT NULL,
    start_date date NOT NULL,
    end_date date NOT NULL,
    progress_pct numeric(5,2) DEFAULT 0 NOT NULL,
    is_critical boolean DEFAULT false NOT NULL,
    is_milestone boolean DEFAULT false NOT NULL,
    description text DEFAULT ''::text NOT NULL,
    depts text[] DEFAULT '{}'::text[] NOT NULL,
    owners text[] DEFAULT '{}'::text[] NOT NULL,
    finance_kind text,
    planned_date date,
    amount_vnd numeric(18,0),
    is_confirmed boolean DEFAULT false NOT NULL,
    sort_order integer DEFAULT 0 NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    purchase_orders jsonb DEFAULT '[]'::jsonb NOT NULL,
    purchase_flow jsonb,
    CONSTRAINT ck_delivery_tasks_amount_vnd CHECK (((amount_vnd IS NULL) OR (amount_vnd >= (0)::numeric))),
    CONSTRAINT ck_delivery_tasks_dates CHECK ((end_date >= start_date)),
    CONSTRAINT ck_delivery_tasks_finance_kind CHECK (((finance_kind IS NULL) OR (finance_kind = ANY (ARRAY['thu'::text, 'chi'::text])))),
    CONSTRAINT ck_delivery_tasks_name CHECK ((name <> ''::text)),
    CONSTRAINT ck_delivery_tasks_progress_pct CHECK (((progress_pct >= (0)::numeric) AND (progress_pct <= (100)::numeric))),
    CONSTRAINT ck_delivery_tasks_purchase_flow CHECK (((purchase_flow IS NULL) OR (jsonb_typeof(purchase_flow) = 'array'::text))),
    CONSTRAINT ck_delivery_tasks_purchase_orders CHECK ((jsonb_typeof(purchase_orders) = 'array'::text))
);


--
-- Name: TABLE delivery_tasks; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.delivery_tasks IS 'Schedule task / milestone / payment milestone of a delivery project (child of a phase).';


--
-- Name: COLUMN delivery_tasks.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_tasks.id IS 'Primary key.';


--
-- Name: COLUMN delivery_tasks.project_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_tasks.project_id IS 'Owning project (tenant path; must equal the phase project, enforced by fk_delivery_tasks_phase).';


--
-- Name: COLUMN delivery_tasks.phase_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_tasks.phase_id IS 'Phase the task sits in.';


--
-- Name: COLUMN delivery_tasks.name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_tasks.name IS 'Task name.';


--
-- Name: COLUMN delivery_tasks.start_date; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_tasks.start_date IS 'Start date (actual date once a payment milestone is confirmed).';


--
-- Name: COLUMN delivery_tasks.end_date; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_tasks.end_date IS 'End date.';


--
-- Name: COLUMN delivery_tasks.progress_pct; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_tasks.progress_pct IS 'Progress 0-100 entered by the team.';


--
-- Name: COLUMN delivery_tasks.is_critical; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_tasks.is_critical IS 'On the critical path (drawn red).';


--
-- Name: COLUMN delivery_tasks.is_milestone; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_tasks.is_milestone IS 'Milestone (drawn as a diamond).';


--
-- Name: COLUMN delivery_tasks.description; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_tasks.description IS 'Task description.';


--
-- Name: COLUMN delivery_tasks.depts; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_tasks.depts IS 'Departments in charge (display only, never filtered on).';


--
-- Name: COLUMN delivery_tasks.owners; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_tasks.owners IS 'People in charge (display only; first one shown as assignee).';


--
-- Name: COLUMN delivery_tasks.finance_kind; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_tasks.finance_kind IS 'Payment milestone: thu (money in) / chi (money out); null = normal task.';


--
-- Name: COLUMN delivery_tasks.planned_date; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_tasks.planned_date IS 'Planned date of a payment milestone (start_date holds the actual date once confirmed).';


--
-- Name: COLUMN delivery_tasks.amount_vnd; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_tasks.amount_vnd IS 'Amount of a payment milestone, VND.';


--
-- Name: COLUMN delivery_tasks.is_confirmed; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_tasks.is_confirmed IS 'Payment milestone confirmed as paid / received.';


--
-- Name: COLUMN delivery_tasks.sort_order; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_tasks.sort_order IS 'Order inside the phase (ascending).';


--
-- Name: COLUMN delivery_tasks.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_tasks.created_at IS 'Row creation time.';


--
-- Name: COLUMN delivery_tasks.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_tasks.updated_at IS 'Last change (set by the service).';


--
-- Name: COLUMN delivery_tasks.purchase_orders; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_tasks.purchase_orders IS 'Purchase orders of a task in the purchasing phase (kanban): [{id, code, item, supplier, qty, value (million VND), due, owner, stage, assignees, dept}].';


--
-- Name: COLUMN delivery_tasks.purchase_flow; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.delivery_tasks.purchase_flow IS 'Purchase kanban stages of the task: [{key, label, color, depts, owners, received, closed}]; null = default stages.';


--
-- Name: delivery_tasks_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.delivery_tasks ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.delivery_tasks_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: dezon_reviews; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.dezon_reviews (
    id bigint NOT NULL,
    company_id uuid NOT NULL,
    kind text NOT NULL,
    ref_key text NOT NULL,
    ref_name text,
    status text DEFAULT 'pending'::text NOT NULL,
    note text,
    requested_by text,
    reviewed_by text,
    reviewed_at timestamp with time zone,
    main_ref text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_dezon_reviews_kind CHECK ((kind = ANY (ARRAY['sp'::text, 'ncc'::text, 'da'::text]))),
    CONSTRAINT ck_dezon_reviews_status CHECK ((status = ANY (ARRAY['pending'::text, 'approved'::text, 'rejected'::text])))
);


--
-- Name: TABLE dezon_reviews; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.dezon_reviews IS 'Review by the system admin (super) of products, suppliers and projects created by a non-main company. Approved products / suppliers are COPIED to the main company catalog (companies.is_main); main_ref links the copy so later approvals update it instead of creating duplicates. Approved projects are not copied: every company can view the original read only, without customer data and prices.';


--
-- Name: COLUMN dezon_reviews.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.dezon_reviews.id IS 'Primary key.';


--
-- Name: COLUMN dezon_reviews.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.dezon_reviews.company_id IS 'Company that created the product / supplier / project (never the main company).';


--
-- Name: COLUMN dezon_reviews.kind; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.dezon_reviews.kind IS 'sp = product, ncc = supplier, da = project (listing in the shared project list).';


--
-- Name: COLUMN dezon_reviews.ref_key; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.dezon_reviews.ref_key IS 'Product: products.id as text. Supplier: normalized supplier name (NFC, collapsed whitespace, lower case). Project: projects.project_code.';


--
-- Name: COLUMN dezon_reviews.ref_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.dezon_reviews.ref_name IS 'Display name (product name, supplier name as typed, or project name when it was sent).';


--
-- Name: COLUMN dezon_reviews.status; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.dezon_reviews.status IS 'pending, approved (product / supplier copied to the Dezon catalog; project listed for every company) or rejected (note = reason).';


--
-- Name: COLUMN dezon_reviews.note; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.dezon_reviews.note IS 'Rejection reason; cleared when the item goes back to pending.';


--
-- Name: COLUMN dezon_reviews.requested_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.dezon_reviews.requested_by IS 'Username who created / last edited the item (sent it for review).';


--
-- Name: COLUMN dezon_reviews.reviewed_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.dezon_reviews.reviewed_by IS 'Username of the super admin who approved or rejected.';


--
-- Name: COLUMN dezon_reviews.reviewed_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.dezon_reviews.reviewed_at IS 'Approval / rejection time.';


--
-- Name: COLUMN dezon_reviews.main_ref; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.dezon_reviews.main_ref IS 'Copy in the main company: product id as text (products.id) or supplier name (company_settings nccInfo key). Null = not copied yet or copy removed; always null for projects.';


--
-- Name: COLUMN dezon_reviews.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.dezon_reviews.created_at IS 'Creation time.';


--
-- Name: COLUMN dezon_reviews.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.dezon_reviews.updated_at IS 'Last change time.';


--
-- Name: dezon_reviews_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.dezon_reviews_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: dezon_reviews_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.dezon_reviews_id_seq OWNED BY public.dezon_reviews.id;


--
-- Name: dezon_shares; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.dezon_shares (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    company_id uuid NOT NULL,
    projects_mode text DEFAULT 'none'::text NOT NULL,
    project_codes text[] DEFAULT '{}'::text[] NOT NULL,
    project_parts jsonb DEFAULT '{}'::jsonb NOT NULL,
    default_brand_level text DEFAULT 'price'::text NOT NULL,
    brand_levels jsonb DEFAULT '{}'::jsonb NOT NULL,
    updated_by text,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    catalog_places jsonb DEFAULT '{"boc": true, "sanpham": true}'::jsonb NOT NULL,
    place_brand_levels jsonb DEFAULT '{}'::jsonb NOT NULL,
    is_on_dashboard boolean DEFAULT false NOT NULL,
    own_suppliers text[] DEFAULT '{}'::text[] NOT NULL,
    CONSTRAINT ck_dezon_shares_brand_levels CHECK (((jsonb_typeof(brand_levels) = 'object'::text) AND (NOT jsonb_path_exists(brand_levels, '$.*?(@.type() != "string" || (@ != "hidden" && @ != "view") && @ != "price")'::jsonpath)))),
    CONSTRAINT ck_dezon_shares_catalog_places CHECK ((jsonb_typeof(catalog_places) = 'object'::text)),
    CONSTRAINT ck_dezon_shares_default_brand_level CHECK ((default_brand_level = ANY (ARRAY['hidden'::text, 'view'::text, 'price'::text]))),
    CONSTRAINT ck_dezon_shares_place_brand_levels CHECK ((jsonb_typeof(place_brand_levels) = 'object'::text)),
    CONSTRAINT ck_dezon_shares_project_parts CHECK ((jsonb_typeof(project_parts) = 'object'::text)),
    CONSTRAINT ck_dezon_shares_projects_mode CHECK ((projects_mode = ANY (ARRAY['none'::text, 'all'::text, 'selected'::text])))
);


--
-- Name: TABLE dezon_shares; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.dezon_shares IS 'What a recipient company may VIEW of the main company (companies.is_main) data: projects (mode, codes, visible parts) and shared catalog brands (hidden / view / price). Read only for the recipient. No row = no projects, every brand with prices (behaviour before 0095).';


--
-- Name: COLUMN dezon_shares.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.dezon_shares.id IS 'Primary key.';


--
-- Name: COLUMN dezon_shares.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.dezon_shares.company_id IS 'Recipient company (never the main company); one row per company.';


--
-- Name: COLUMN dezon_shares.projects_mode; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.dezon_shares.projects_mode IS 'Main company projects visible to the recipient: none, all, or selected (project_codes).';


--
-- Name: COLUMN dezon_shares.project_codes; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.dezon_shares.project_codes IS 'Main company project codes (projects.project_code) shared when projects_mode = selected.';


--
-- Name: COLUMN dezon_shares.project_parts; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.dezon_shares.project_parts IS 'Visible parts of shared projects {"gia","von","khach","boc","anh","taiLieu": bool}: sale prices, cost / supplier prices and margins, customer info, takeoff lines, project images, documents.';


--
-- Name: COLUMN dezon_shares.default_brand_level; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.dezon_shares.default_brand_level IS 'Level of shared catalog brands without an own entry: hidden = brand and its main company products not visible, view = visible without prices, price = visible with prices.';


--
-- Name: COLUMN dezon_shares.brand_levels; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.dezon_shares.brand_levels IS 'Per-brand levels {"<brand name>": "hidden" | "view" | "price"}; names matched after NFC, whitespace collapsing and lower-casing; empty name = products without a brand.';


--
-- Name: COLUMN dezon_shares.updated_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.dezon_shares.updated_by IS 'Username of the super admin who last changed the row.';


--
-- Name: COLUMN dezon_shares.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.dezon_shares.updated_at IS 'Last change time.';


--
-- Name: COLUMN dezon_shares.catalog_places; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.dezon_shares.catalog_places IS 'Where the recipient sees shared catalog (main company) products {"sanpham": bool, "boc": bool}: product list tab, takeoff catalog panel. Missing key = true. Both false = shared catalog rows treated as brand level hidden; the recipient''s own products are always visible.';


--
-- Name: COLUMN dezon_shares.place_brand_levels; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.dezon_shares.place_brand_levels IS 'Shared catalog brand levels per place {"ncc" | "sanpham" | "boc": {"default": level, "levels": {"<brand name>": level}}}, level = hidden | view | price: suppliers tab (hidden or shown only), product list tab, takeoff catalog panel. Missing place = default_brand_level / brand_levels. Brand names matched like brand_levels.';


--
-- Name: COLUMN dezon_shares.is_on_dashboard; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.dezon_shares.is_on_dashboard IS 'Shared projects also appear on the dashboard tab of the receiving company; false = project list tab only.';


--
-- Name: COLUMN dezon_shares.own_suppliers; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.dezon_shares.own_suppliers IS 'No longer used since migration 0104 (replaced by user_dezon_suppliers, one row per account): not read or written by the server, kept for rollback and dropped in a later release. A row created only to hold own_suppliers has project_parts = {} and counts as not configured.';


--
-- Name: favorite_products; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.favorite_products (
    id bigint NOT NULL,
    company_id uuid,
    product_id bigint NOT NULL,
    product_code text,
    created_by text,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: COLUMN favorite_products.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.favorite_products.id IS 'Surrogate primary key (identity)';


--
-- Name: COLUMN favorite_products.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.favorite_products.company_id IS 'Company that marked the favorite; NULL when marked by a super admin without company context';


--
-- Name: COLUMN favorite_products.product_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.favorite_products.product_id IS 'Favorited product (products.id); may belong to the shared Dezon catalog of another company';


--
-- Name: COLUMN favorite_products.product_code; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.favorite_products.product_code IS 'DEPRECATED: copy of the product code at the time of marking; never read back.';


--
-- Name: COLUMN favorite_products.created_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.favorite_products.created_by IS 'Username of the person who marked the favorite (''ẩn danh'' when unknown)';


--
-- Name: COLUMN favorite_products.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.favorite_products.created_at IS 'When the favorite was marked (DEFAULT now())';


--
-- Name: favorite_products_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.favorite_products ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.favorite_products_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: floorplan_libraries; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.floorplan_libraries (
    id bigint NOT NULL,
    company_id uuid NOT NULL,
    name text NOT NULL,
    source_note text DEFAULT ''::text NOT NULL,
    is_enabled boolean DEFAULT true NOT NULL,
    item_count integer NOT NULL,
    items jsonb NOT NULL,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_floorplan_libraries_item_count CHECK ((item_count = jsonb_array_length(items))),
    CONSTRAINT ck_floorplan_libraries_items CHECK ((jsonb_typeof(items) = 'array'::text)),
    CONSTRAINT ck_floorplan_libraries_name CHECK ((name <> ''::text))
);


--
-- Name: TABLE floorplan_libraries; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.floorplan_libraries IS 'Imported furniture library for the floor plan tool (tenant-owned root table).';


--
-- Name: COLUMN floorplan_libraries.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.floorplan_libraries.id IS 'Primary key.';


--
-- Name: COLUMN floorplan_libraries.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.floorplan_libraries.company_id IS 'Owning company; set from the login session, never from the client.';


--
-- Name: COLUMN floorplan_libraries.name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.floorplan_libraries.name IS 'Library name shown in the palette.';


--
-- Name: COLUMN floorplan_libraries.source_note; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.floorplan_libraries.source_note IS 'Where the data comes from / usage rights, free text.';


--
-- Name: COLUMN floorplan_libraries.is_enabled; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.floorplan_libraries.is_enabled IS 'Whether its items are offered in the palette.';


--
-- Name: COLUMN floorplan_libraries.item_count; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.floorplan_libraries.item_count IS 'Number of entries in items (= jsonb_array_length(items)), so lists do not read items.';


--
-- Name: COLUMN floorplan_libraries.items; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.floorplan_libraries.items IS 'Whole document: [{id, name, kind, group, L, D, H (metres), sym (data URI of the plan symbol or empty)}].';


--
-- Name: COLUMN floorplan_libraries.created_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.floorplan_libraries.created_by IS 'Account that imported it; null if that account was deleted.';


--
-- Name: COLUMN floorplan_libraries.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.floorplan_libraries.created_at IS 'Creation time.';


--
-- Name: COLUMN floorplan_libraries.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.floorplan_libraries.updated_at IS 'Last change time.';


--
-- Name: floorplan_libraries_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.floorplan_libraries ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.floorplan_libraries_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: floorplan_samples; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.floorplan_samples (
    id bigint NOT NULL,
    company_id uuid NOT NULL,
    name text NOT NULL,
    width_m numeric(6,2),
    depth_m numeric(6,2),
    floor_count smallint,
    bedroom_count smallint,
    facing text DEFAULT ''::text NOT NULL,
    image_url text DEFAULT ''::text NOT NULL,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_floorplan_samples_bedroom_count CHECK ((bedroom_count > 0)),
    CONSTRAINT ck_floorplan_samples_depth_m CHECK ((depth_m > (0)::numeric)),
    CONSTRAINT ck_floorplan_samples_facing CHECK ((facing = ANY (ARRAY[''::text, 'Bắc'::text, 'Đông Bắc'::text, 'Đông'::text, 'Đông Nam'::text, 'Nam'::text, 'Tây Nam'::text, 'Tây'::text, 'Tây Bắc'::text]))),
    CONSTRAINT ck_floorplan_samples_floor_count CHECK ((floor_count > 0)),
    CONSTRAINT ck_floorplan_samples_name CHECK ((name <> ''::text)),
    CONSTRAINT ck_floorplan_samples_width_m CHECK ((width_m > (0)::numeric))
);


--
-- Name: TABLE floorplan_samples; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.floorplan_samples IS 'Labelled sample floor plan (tenant-owned root table).';


--
-- Name: COLUMN floorplan_samples.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.floorplan_samples.id IS 'Primary key.';


--
-- Name: COLUMN floorplan_samples.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.floorplan_samples.company_id IS 'Owning company; set from the login session, never from the client.';


--
-- Name: COLUMN floorplan_samples.name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.floorplan_samples.name IS 'Sample name.';


--
-- Name: COLUMN floorplan_samples.width_m; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.floorplan_samples.width_m IS 'Lot width in metres; null = not labelled yet.';


--
-- Name: COLUMN floorplan_samples.depth_m; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.floorplan_samples.depth_m IS 'Lot depth in metres; null = not labelled yet.';


--
-- Name: COLUMN floorplan_samples.floor_count; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.floorplan_samples.floor_count IS 'Number of floors; null = not labelled yet.';


--
-- Name: COLUMN floorplan_samples.bedroom_count; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.floorplan_samples.bedroom_count IS 'Number of bedrooms; null = not labelled yet.';


--
-- Name: COLUMN floorplan_samples.facing; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.floorplan_samples.facing IS 'Facing direction; empty = not labelled yet.';


--
-- Name: COLUMN floorplan_samples.image_url; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.floorplan_samples.image_url IS 'Image in the file store (/files/floorplan/...); empty = drawn placeholder.';


--
-- Name: COLUMN floorplan_samples.created_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.floorplan_samples.created_by IS 'Account that added it; null if that account was deleted.';


--
-- Name: COLUMN floorplan_samples.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.floorplan_samples.created_at IS 'Creation time.';


--
-- Name: COLUMN floorplan_samples.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.floorplan_samples.updated_at IS 'Last change time.';


--
-- Name: floorplan_samples_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.floorplan_samples ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.floorplan_samples_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: hr_attendance_logs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.hr_attendance_logs (
    id bigint NOT NULL,
    employee_id bigint NOT NULL,
    work_date date NOT NULL,
    check_in time without time zone,
    check_out time without time zone,
    log_source text NOT NULL,
    gps_zone text,
    gps_distance_m integer,
    note text DEFAULT ''::text NOT NULL,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_hr_attendance_logs_check_time CHECK (((check_in IS NOT NULL) OR (check_out IS NULL))),
    CONSTRAINT ck_hr_attendance_logs_gps_distance_m CHECK (((gps_distance_m IS NULL) OR (gps_distance_m >= 0))),
    CONSTRAINT ck_hr_attendance_logs_gps_zone CHECK (((gps_zone IS NULL) OR (gps_zone = ANY (ARRAY['in'::text, 'out'::text])))),
    CONSTRAINT ck_hr_attendance_logs_log_source CHECK ((log_source = ANY (ARRAY['machine'::text, 'gps'::text, 'import'::text, 'manual'::text])))
);


--
-- Name: TABLE hr_attendance_logs; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.hr_attendance_logs IS 'One attendance record per employee per day (child of hr_employees).';


--
-- Name: COLUMN hr_attendance_logs.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_attendance_logs.id IS 'Primary key.';


--
-- Name: COLUMN hr_attendance_logs.employee_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_attendance_logs.employee_id IS 'Employee; rows are deleted with it.';


--
-- Name: COLUMN hr_attendance_logs.work_date; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_attendance_logs.work_date IS 'Working day.';


--
-- Name: COLUMN hr_attendance_logs.check_in; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_attendance_logs.check_in IS 'Check-in time (local time, Asia/Ho_Chi_Minh); null = not checked in.';


--
-- Name: COLUMN hr_attendance_logs.check_out; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_attendance_logs.check_out IS 'Check-out time; null = not checked out yet.';


--
-- Name: COLUMN hr_attendance_logs.log_source; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_attendance_logs.log_source IS 'machine / gps / import / manual (HR correction) - source of the last change.';


--
-- Name: COLUMN hr_attendance_logs.gps_zone; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_attendance_logs.gps_zone IS 'GPS check only: in / out of the work site radius; null for other sources.';


--
-- Name: COLUMN hr_attendance_logs.gps_distance_m; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_attendance_logs.gps_distance_m IS 'GPS check only: distance to the work site, metres.';


--
-- Name: COLUMN hr_attendance_logs.note; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_attendance_logs.note IS 'Free note (e.g. reason of an HR correction).';


--
-- Name: COLUMN hr_attendance_logs.created_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_attendance_logs.created_by IS 'User who wrote the row last; set null if the user is deleted.';


--
-- Name: COLUMN hr_attendance_logs.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_attendance_logs.created_at IS 'Row creation time.';


--
-- Name: COLUMN hr_attendance_logs.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_attendance_logs.updated_at IS 'Last change time (set by the service).';


--
-- Name: hr_attendance_logs_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.hr_attendance_logs ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.hr_attendance_logs_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: hr_candidates; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.hr_candidates (
    id bigint NOT NULL,
    job_id bigint NOT NULL,
    full_name text NOT NULL,
    email text DEFAULT ''::text NOT NULL,
    phone text DEFAULT ''::text NOT NULL,
    lead_source text DEFAULT ''::text NOT NULL,
    stage text DEFAULT 'applied'::text NOT NULL,
    applied_date date NOT NULL,
    cv_name text DEFAULT ''::text NOT NULL,
    experience_note text DEFAULT ''::text NOT NULL,
    reviews jsonb DEFAULT '[]'::jsonb NOT NULL,
    interviews jsonb DEFAULT '[]'::jsonb NOT NULL,
    hired_employee_id bigint,
    hired_date date,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    cv_url text DEFAULT ''::text NOT NULL,
    CONSTRAINT ck_hr_candidates_full_name CHECK ((full_name <> ''::text)),
    CONSTRAINT ck_hr_candidates_interviews CHECK ((jsonb_typeof(interviews) = 'array'::text)),
    CONSTRAINT ck_hr_candidates_reviews CHECK ((jsonb_typeof(reviews) = 'array'::text)),
    CONSTRAINT ck_hr_candidates_stage CHECK ((stage = ANY (ARRAY['applied'::text, 'screening'::text, 'interview'::text, 'offer'::text, 'hired'::text, 'rejected'::text])))
);


--
-- Name: TABLE hr_candidates; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.hr_candidates IS 'Candidate applying to a job opening, with their interview reviews and schedule (child of hr_job_openings).';


--
-- Name: COLUMN hr_candidates.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_candidates.id IS 'Primary key.';


--
-- Name: COLUMN hr_candidates.job_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_candidates.job_id IS 'Job opening applied to; rows are deleted with it.';


--
-- Name: COLUMN hr_candidates.full_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_candidates.full_name IS 'Candidate name.';


--
-- Name: COLUMN hr_candidates.email; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_candidates.email IS 'Email, free text.';


--
-- Name: COLUMN hr_candidates.phone; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_candidates.phone IS 'Phone, free text.';


--
-- Name: COLUMN hr_candidates.lead_source; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_candidates.lead_source IS 'Where the CV came from (frontend SOURCES). Open list.';


--
-- Name: COLUMN hr_candidates.stage; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_candidates.stage IS 'applied / screening / interview / offer / hired / rejected.';


--
-- Name: COLUMN hr_candidates.applied_date; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_candidates.applied_date IS 'Application date.';


--
-- Name: COLUMN hr_candidates.cv_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_candidates.cv_name IS 'CV file name (name only, no upload yet).';


--
-- Name: COLUMN hr_candidates.experience_note; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_candidates.experience_note IS 'Short experience summary.';


--
-- Name: COLUMN hr_candidates.reviews; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_candidates.reviews IS 'Document appended by the service: [{"by","round","scores": {criterion: 1-5},"note","date"}] - interview evaluations, shown only.';


--
-- Name: COLUMN hr_candidates.interviews; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_candidates.interviews IS 'Document appended by the service: [{"date","time","round","interviewer","mode","place"}] - interview schedule, shown only. No invitation is sent.';


--
-- Name: COLUMN hr_candidates.hired_employee_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_candidates.hired_employee_id IS 'Employee profile created at onboarding (same company, checked by the service); set null if deleted.';


--
-- Name: COLUMN hr_candidates.hired_date; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_candidates.hired_date IS 'Date the candidate was marked hired.';


--
-- Name: COLUMN hr_candidates.created_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_candidates.created_by IS 'User who entered the candidate; set null if the user is deleted.';


--
-- Name: COLUMN hr_candidates.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_candidates.created_at IS 'Row creation time.';


--
-- Name: COLUMN hr_candidates.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_candidates.updated_at IS 'Last change time (set by the service).';


--
-- Name: COLUMN hr_candidates.cv_url; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_candidates.cv_url IS 'Link of the uploaded CV in the file store (/files/...); empty = only the file name is known.';


--
-- Name: hr_candidates_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.hr_candidates ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.hr_candidates_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: hr_course_enrollments; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.hr_course_enrollments (
    id bigint NOT NULL,
    employee_id bigint NOT NULL,
    course_id integer NOT NULL,
    progress_pct numeric(5,2) DEFAULT 0 NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_hr_course_enrollments_course_id CHECK ((course_id > 0)),
    CONSTRAINT ck_hr_course_enrollments_progress_pct CHECK (((progress_pct >= (0)::numeric) AND (progress_pct <= (100)::numeric)))
);


--
-- Name: TABLE hr_course_enrollments; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.hr_course_enrollments IS 'Course enrollment and progress of an employee (child of hr_employees).';


--
-- Name: COLUMN hr_course_enrollments.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_course_enrollments.id IS 'Primary key.';


--
-- Name: COLUMN hr_course_enrollments.employee_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_course_enrollments.employee_id IS 'Employee; rows are deleted with it.';


--
-- Name: COLUMN hr_course_enrollments.course_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_course_enrollments.course_id IS 'Course id in the frontend catalog COURSES (catalog not stored in the database yet).';


--
-- Name: COLUMN hr_course_enrollments.progress_pct; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_course_enrollments.progress_pct IS 'Progress, 0-100 (100 = completed).';


--
-- Name: COLUMN hr_course_enrollments.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_course_enrollments.updated_at IS 'Last change time (set by the service).';


--
-- Name: hr_course_enrollments_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.hr_course_enrollments ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.hr_course_enrollments_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: hr_courses; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.hr_courses (
    id bigint NOT NULL,
    company_id uuid NOT NULL,
    title text NOT NULL,
    category text DEFAULT ''::text NOT NULL,
    hours numeric(6,1) DEFAULT 0 NOT NULL,
    course_format text DEFAULT ''::text NOT NULL,
    is_mandatory boolean DEFAULT false NOT NULL,
    tone text DEFAULT 'primary'::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_hr_courses_hours CHECK ((hours >= (0)::numeric)),
    CONSTRAINT ck_hr_courses_title CHECK ((title <> ''::text))
);


--
-- Name: TABLE hr_courses; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.hr_courses IS 'Training course in the company catalog (tenant-owned root table).';


--
-- Name: COLUMN hr_courses.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_courses.id IS 'Primary key; referenced (soft) by hr_course_enrollments.course_id and hr_learning_paths.course_ids.';


--
-- Name: COLUMN hr_courses.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_courses.company_id IS 'Owning company; set from the login session, never from the client.';


--
-- Name: COLUMN hr_courses.title; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_courses.title IS 'Course title.';


--
-- Name: COLUMN hr_courses.category; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_courses.category IS 'Category (Bắt buộc, Chuyên môn...). Open list.';


--
-- Name: COLUMN hr_courses.hours; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_courses.hours IS 'Duration, hours.';


--
-- Name: COLUMN hr_courses.course_format; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_courses.course_format IS 'Format (Trực tiếp, E-learning, Blended). Open list.';


--
-- Name: COLUMN hr_courses.is_mandatory; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_courses.is_mandatory IS 'Mandatory course: counted in the training compliance KPI.';


--
-- Name: COLUMN hr_courses.tone; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_courses.tone IS 'Colour tone (frontend palette key).';


--
-- Name: COLUMN hr_courses.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_courses.created_at IS 'Row creation time.';


--
-- Name: COLUMN hr_courses.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_courses.updated_at IS 'Last change time (set by the service).';


--
-- Name: hr_courses_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.hr_courses ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.hr_courses_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: hr_employees; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.hr_employees (
    id bigint NOT NULL,
    company_id uuid NOT NULL,
    employee_code text NOT NULL,
    full_name text NOT NULL,
    gender text DEFAULT ''::text NOT NULL,
    birth_date date,
    dept_key text NOT NULL,
    job_title text DEFAULT ''::text NOT NULL,
    job_level text DEFAULT 'Nhân viên'::text NOT NULL,
    employment_status text DEFAULT 'probation'::text NOT NULL,
    join_date date NOT NULL,
    leave_date date,
    manager_id bigint,
    work_site text DEFAULT ''::text NOT NULL,
    contract_type text DEFAULT ''::text NOT NULL,
    salary_vnd numeric(18,0) DEFAULT 0 NOT NULL,
    phone text DEFAULT ''::text NOT NULL,
    email text DEFAULT ''::text NOT NULL,
    details jsonb DEFAULT '{}'::jsonb NOT NULL,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    user_id uuid,
    hr_role text DEFAULT 'employee'::text NOT NULL,
    CONSTRAINT ck_hr_employees_details CHECK ((jsonb_typeof(details) = 'object'::text)),
    CONSTRAINT ck_hr_employees_employee_code CHECK ((employee_code <> ''::text)),
    CONSTRAINT ck_hr_employees_employment_status CHECK ((employment_status = ANY (ARRAY['probation'::text, 'active'::text, 'left'::text]))),
    CONSTRAINT ck_hr_employees_full_name CHECK ((full_name <> ''::text)),
    CONSTRAINT ck_hr_employees_hr_role CHECK ((hr_role = ANY (ARRAY['sysadmin'::text, 'hradmin'::text, 'manager'::text, 'employee'::text]))),
    CONSTRAINT ck_hr_employees_manager_id CHECK (((manager_id IS NULL) OR (manager_id <> id))),
    CONSTRAINT ck_hr_employees_salary_vnd CHECK ((salary_vnd >= (0)::numeric))
);


--
-- Name: TABLE hr_employees; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.hr_employees IS 'Employee profile in the HR module (tenant-owned root table). Not linked to login accounts (users).';


--
-- Name: COLUMN hr_employees.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_employees.id IS 'Primary key.';


--
-- Name: COLUMN hr_employees.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_employees.company_id IS 'Owning company; set from the login session, never from the client.';


--
-- Name: COLUMN hr_employees.employee_code; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_employees.employee_code IS 'Employee code (NV001...), unique within the company.';


--
-- Name: COLUMN hr_employees.full_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_employees.full_name IS 'Full name.';


--
-- Name: COLUMN hr_employees.gender; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_employees.gender IS 'Nam / Nữ / ... (free text).';


--
-- Name: COLUMN hr_employees.birth_date; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_employees.birth_date IS 'Date of birth; null = not entered.';


--
-- Name: COLUMN hr_employees.dept_key; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_employees.dept_key IS 'Main unit (hr_org_units.unit_key of the same company).';


--
-- Name: COLUMN hr_employees.job_title; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_employees.job_title IS 'Position title.';


--
-- Name: COLUMN hr_employees.job_level; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_employees.job_level IS 'Level (frontend LEVELS: Nhân viên ... Giám đốc). Open list, no CHECK.';


--
-- Name: COLUMN hr_employees.employment_status; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_employees.employment_status IS 'probation / active / left.';


--
-- Name: COLUMN hr_employees.join_date; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_employees.join_date IS 'First working day.';


--
-- Name: COLUMN hr_employees.leave_date; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_employees.leave_date IS 'Last day when status = left; null otherwise.';


--
-- Name: COLUMN hr_employees.manager_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_employees.manager_id IS 'Direct manager (same company); set null when the manager is deleted. Reports move to the manager''s manager on delete / offboarding (service).';


--
-- Name: COLUMN hr_employees.work_site; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_employees.work_site IS 'Work location (open list).';


--
-- Name: COLUMN hr_employees.contract_type; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_employees.contract_type IS 'Current contract type (Thử việc, Xác định thời hạn, ...). Open list.';


--
-- Name: COLUMN hr_employees.salary_vnd; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_employees.salary_vnd IS 'Current gross base salary, VND.';


--
-- Name: COLUMN hr_employees.phone; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_employees.phone IS 'Phone, free text.';


--
-- Name: COLUMN hr_employees.email; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_employees.email IS 'Work email, free text.';


--
-- Name: COLUMN hr_employees.details; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_employees.details IS 'Document read/written whole with the profile form: every other profile key of the frontend employee object (hometown, address, cccd, bank, education[], experience[], contracts[], certificates[], tax{}, insurance{}, promotions[], attachments[], profile{} ...). See data-dictionary.md.';


--
-- Name: COLUMN hr_employees.created_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_employees.created_by IS 'User who created the row; set null if the user is deleted.';


--
-- Name: COLUMN hr_employees.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_employees.created_at IS 'Row creation time.';


--
-- Name: COLUMN hr_employees.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_employees.updated_at IS 'Last change time (set by the service).';


--
-- Name: COLUMN hr_employees.user_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_employees.user_id IS 'Login account of this employee (same company, checked by the service); null = not linked. Set null when the account is deleted.';


--
-- Name: COLUMN hr_employees.hr_role; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_employees.hr_role IS 'HR role of the linked account: sysadmin / hradmin (whole company) / manager (own department) / employee (self). Company admins are always sysadmin.';


--
-- Name: hr_employees_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.hr_employees ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.hr_employees_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: hr_job_descriptions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.hr_job_descriptions (
    id bigint NOT NULL,
    company_id uuid NOT NULL,
    jd_code text DEFAULT ''::text NOT NULL,
    title text NOT NULL,
    dept_key text DEFAULT ''::text NOT NULL,
    job_level text DEFAULT ''::text NOT NULL,
    salary_text text DEFAULT ''::text NOT NULL,
    summary text DEFAULT ''::text NOT NULL,
    duties text[] DEFAULT '{}'::text[] NOT NULL,
    requirements text[] DEFAULT '{}'::text[] NOT NULL,
    benefits text[] DEFAULT '{}'::text[] NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_hr_job_descriptions_title CHECK ((title <> ''::text))
);


--
-- Name: TABLE hr_job_descriptions; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.hr_job_descriptions IS 'Job description library entry, source of job openings (tenant-owned root table).';


--
-- Name: COLUMN hr_job_descriptions.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_job_descriptions.id IS 'Primary key.';


--
-- Name: COLUMN hr_job_descriptions.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_job_descriptions.company_id IS 'Owning company; set from the login session, never from the client.';


--
-- Name: COLUMN hr_job_descriptions.jd_code; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_job_descriptions.jd_code IS 'Short code (JD-TC-01...), free text.';


--
-- Name: COLUMN hr_job_descriptions.title; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_job_descriptions.title IS 'Position title.';


--
-- Name: COLUMN hr_job_descriptions.dept_key; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_job_descriptions.dept_key IS 'Soft reference to hr_org_units.unit_key of the same company (kept when the unit is removed); empty = none.';


--
-- Name: COLUMN hr_job_descriptions.job_level; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_job_descriptions.job_level IS 'Level (frontend JD_LEVELS). Open list.';


--
-- Name: COLUMN hr_job_descriptions.salary_text; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_job_descriptions.salary_text IS 'Salary range as shown (e.g. "18–25 triệu"), free text.';


--
-- Name: COLUMN hr_job_descriptions.summary; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_job_descriptions.summary IS 'One-paragraph summary.';


--
-- Name: COLUMN hr_job_descriptions.duties; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_job_descriptions.duties IS 'Duties, one per element (display only).';


--
-- Name: COLUMN hr_job_descriptions.requirements; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_job_descriptions.requirements IS 'Requirements, one per element (display only).';


--
-- Name: COLUMN hr_job_descriptions.benefits; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_job_descriptions.benefits IS 'Benefits, one per element (display only).';


--
-- Name: COLUMN hr_job_descriptions.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_job_descriptions.created_at IS 'Row creation time.';


--
-- Name: COLUMN hr_job_descriptions.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_job_descriptions.updated_at IS 'Last change time (set by the service); shown as the JD update date.';


--
-- Name: hr_job_descriptions_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.hr_job_descriptions ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.hr_job_descriptions_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: hr_job_openings; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.hr_job_openings (
    id bigint NOT NULL,
    company_id uuid NOT NULL,
    jd_id bigint NOT NULL,
    title text NOT NULL,
    dept_key text DEFAULT ''::text NOT NULL,
    quantity integer DEFAULT 1 NOT NULL,
    work_site text DEFAULT ''::text NOT NULL,
    salary_text text DEFAULT ''::text NOT NULL,
    deadline_date date,
    opening_status text DEFAULT 'open'::text NOT NULL,
    channels text[] DEFAULT '{}'::text[] NOT NULL,
    description text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_hr_job_openings_opening_status CHECK ((opening_status = ANY (ARRAY['open'::text, 'paused'::text, 'closed'::text]))),
    CONSTRAINT ck_hr_job_openings_quantity CHECK (((quantity >= 1) AND (quantity <= 1000))),
    CONSTRAINT ck_hr_job_openings_title CHECK ((title <> ''::text))
);


--
-- Name: TABLE hr_job_openings; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.hr_job_openings IS 'Job opening posted from a JD (tenant-owned root table). JD in use cannot be deleted.';


--
-- Name: COLUMN hr_job_openings.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_job_openings.id IS 'Primary key.';


--
-- Name: COLUMN hr_job_openings.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_job_openings.company_id IS 'Owning company; set from the login session, never from the client.';


--
-- Name: COLUMN hr_job_openings.jd_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_job_openings.jd_id IS 'Source JD (same company, checked by the service); RESTRICT.';


--
-- Name: COLUMN hr_job_openings.title; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_job_openings.title IS 'Position title (copied from the JD, renamed with it).';


--
-- Name: COLUMN hr_job_openings.dept_key; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_job_openings.dept_key IS 'Soft reference to hr_org_units.unit_key (copied from the JD).';


--
-- Name: COLUMN hr_job_openings.quantity; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_job_openings.quantity IS 'Number of people to hire.';


--
-- Name: COLUMN hr_job_openings.work_site; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_job_openings.work_site IS 'Work location (open list).';


--
-- Name: COLUMN hr_job_openings.salary_text; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_job_openings.salary_text IS 'Salary as advertised, free text.';


--
-- Name: COLUMN hr_job_openings.deadline_date; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_job_openings.deadline_date IS 'Application deadline; null = none.';


--
-- Name: COLUMN hr_job_openings.opening_status; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_job_openings.opening_status IS 'open / paused / closed.';


--
-- Name: COLUMN hr_job_openings.channels; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_job_openings.channels IS 'Posting channels (LinkedIn, TopCV...), display only. Nothing is posted automatically.';


--
-- Name: COLUMN hr_job_openings.description; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_job_openings.description IS 'Short description.';


--
-- Name: COLUMN hr_job_openings.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_job_openings.created_at IS 'Row creation time.';


--
-- Name: COLUMN hr_job_openings.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_job_openings.updated_at IS 'Last change time (set by the service).';


--
-- Name: hr_job_openings_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.hr_job_openings ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.hr_job_openings_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: hr_learning_paths; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.hr_learning_paths (
    id bigint NOT NULL,
    company_id uuid NOT NULL,
    title text NOT NULL,
    audience text DEFAULT ''::text NOT NULL,
    course_ids bigint[] DEFAULT '{}'::bigint[] NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_hr_learning_paths_title CHECK ((title <> ''::text))
);


--
-- Name: TABLE hr_learning_paths; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.hr_learning_paths IS 'Learning path = ordered list of courses to enroll an employee in at once (tenant-owned root table).';


--
-- Name: COLUMN hr_learning_paths.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_learning_paths.id IS 'Primary key.';


--
-- Name: COLUMN hr_learning_paths.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_learning_paths.company_id IS 'Owning company; set from the login session, never from the client.';


--
-- Name: COLUMN hr_learning_paths.title; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_learning_paths.title IS 'Path title.';


--
-- Name: COLUMN hr_learning_paths.audience; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_learning_paths.audience IS 'Who it is for (free text).';


--
-- Name: COLUMN hr_learning_paths.course_ids; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_learning_paths.course_ids IS 'Ordered hr_courses.id of the same company (soft references, checked by the service; removed when a course is deleted). Display / one-click enrollment only.';


--
-- Name: COLUMN hr_learning_paths.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_learning_paths.created_at IS 'Row creation time.';


--
-- Name: COLUMN hr_learning_paths.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_learning_paths.updated_at IS 'Last change time (set by the service).';


--
-- Name: hr_learning_paths_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.hr_learning_paths ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.hr_learning_paths_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: hr_objectives; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.hr_objectives (
    id bigint NOT NULL,
    company_id uuid NOT NULL,
    period_label text NOT NULL,
    title text NOT NULL,
    owner_employee_id bigint,
    dept_key text DEFAULT ''::text NOT NULL,
    key_results jsonb DEFAULT '[]'::jsonb NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_hr_objectives_key_results CHECK ((jsonb_typeof(key_results) = 'array'::text)),
    CONSTRAINT ck_hr_objectives_period_label CHECK ((period_label <> ''::text)),
    CONSTRAINT ck_hr_objectives_title CHECK ((title <> ''::text))
);


--
-- Name: TABLE hr_objectives; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.hr_objectives IS 'OKR objective of a period with its key results (tenant-owned root table).';


--
-- Name: COLUMN hr_objectives.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_objectives.id IS 'Primary key.';


--
-- Name: COLUMN hr_objectives.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_objectives.company_id IS 'Owning company; set from the login session, never from the client.';


--
-- Name: COLUMN hr_objectives.period_label; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_objectives.period_label IS 'Period label (Q4/2026, Năm 2026...). Open list.';


--
-- Name: COLUMN hr_objectives.title; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_objectives.title IS 'Objective.';


--
-- Name: COLUMN hr_objectives.owner_employee_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_objectives.owner_employee_id IS 'Objective owner (same company); set null when deleted.';


--
-- Name: COLUMN hr_objectives.dept_key; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_objectives.dept_key IS 'Soft reference to hr_org_units.unit_key: the owner''s unit when created (snapshot).';


--
-- Name: COLUMN hr_objectives.key_results; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_objectives.key_results IS 'Document read/written by the service: [{"id","title","target","current","unit","owner","inverse"}]; owner = soft reference to hr_employees.id; only "current" changes after creation.';


--
-- Name: COLUMN hr_objectives.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_objectives.created_at IS 'Row creation time.';


--
-- Name: COLUMN hr_objectives.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_objectives.updated_at IS 'Last change time (set by the service).';


--
-- Name: hr_objectives_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.hr_objectives ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.hr_objectives_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: hr_org_units; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.hr_org_units (
    id bigint NOT NULL,
    company_id uuid NOT NULL,
    unit_key text NOT NULL,
    label text NOT NULL,
    unit_name text DEFAULT ''::text NOT NULL,
    unit_kind text NOT NULL,
    parent_key text,
    group_link text,
    head_employee_id bigint,
    tone text DEFAULT 'primary'::text NOT NULL,
    description text DEFAULT ''::text NOT NULL,
    is_appointed_from_parent boolean DEFAULT false NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_hr_org_units_group_link CHECK (((group_link IS NULL) OR ((group_link = ANY (ARRAY['holding'::text, 'mother'::text])) AND (parent_key IS NULL)))),
    CONSTRAINT ck_hr_org_units_label CHECK ((label <> ''::text)),
    CONSTRAINT ck_hr_org_units_parent_key CHECK (((parent_key IS NULL) OR (parent_key <> unit_key))),
    CONSTRAINT ck_hr_org_units_unit_key CHECK ((unit_key ~ '^[a-z0-9][a-z0-9_]{0,59}$'::text)),
    CONSTRAINT ck_hr_org_units_unit_kind CHECK ((unit_kind = ANY (ARRAY['governance'::text, 'board'::text, 'exec'::text, 'dept'::text, 'subsidiary'::text])))
);


--
-- Name: TABLE hr_org_units; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.hr_org_units IS 'Org-chart node of a company: governance, board, executive block, department or subsidiary (tenant-owned root table).';


--
-- Name: COLUMN hr_org_units.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_org_units.id IS 'Primary key.';


--
-- Name: COLUMN hr_org_units.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_org_units.company_id IS 'Owning company; set from the login session, never from the client.';


--
-- Name: COLUMN hr_org_units.unit_key; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_org_units.unit_key IS 'Stable key chosen when the unit is created (frontend uses it as the unit id); never changed afterwards.';


--
-- Name: COLUMN hr_org_units.label; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_org_units.label IS 'Short label drawn on the chart.';


--
-- Name: COLUMN hr_org_units.unit_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_org_units.unit_name IS 'Full name used in profiles and filters; empty = same as label.';


--
-- Name: COLUMN hr_org_units.unit_kind; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_org_units.unit_kind IS 'governance / board / exec / dept / subsidiary.';


--
-- Name: COLUMN hr_org_units.parent_key; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_org_units.parent_key IS 'Parent unit (same company); null = top level, see group_link.';


--
-- Name: COLUMN hr_org_units.group_link; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_org_units.group_link IS 'Only when parent_key is null: holding (member of the holding group) / mother (directly under the parent company); null = root or standalone.';


--
-- Name: COLUMN hr_org_units.head_employee_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_org_units.head_employee_id IS 'Head of the unit (same company); set null when the employee is deleted.';


--
-- Name: COLUMN hr_org_units.tone; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_org_units.tone IS 'Colour tone of the node (frontend palette key, open list).';


--
-- Name: COLUMN hr_org_units.description; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_org_units.description IS 'What the unit does.';


--
-- Name: COLUMN hr_org_units.is_appointed_from_parent; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_org_units.is_appointed_from_parent IS 'Board of a subsidiary whose members are appointed from the parent company.';


--
-- Name: COLUMN hr_org_units.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_org_units.created_at IS 'Row creation time.';


--
-- Name: COLUMN hr_org_units.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_org_units.updated_at IS 'Last change time (set by the service).';


--
-- Name: hr_org_units_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.hr_org_units ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.hr_org_units_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: hr_pay_adjustments; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.hr_pay_adjustments (
    id bigint NOT NULL,
    employee_id bigint NOT NULL,
    pay_month date NOT NULL,
    adjustment_kind text NOT NULL,
    label text NOT NULL,
    amount_vnd numeric(18,0) NOT NULL,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_hr_pay_adjustments_adjustment_kind CHECK ((adjustment_kind = ANY (ARRAY['bonus'::text, 'penalty'::text, 'sales'::text]))),
    CONSTRAINT ck_hr_pay_adjustments_amount_vnd CHECK ((amount_vnd > (0)::numeric)),
    CONSTRAINT ck_hr_pay_adjustments_label CHECK ((label <> ''::text)),
    CONSTRAINT ck_hr_pay_adjustments_pay_month CHECK ((EXTRACT(day FROM pay_month) = (1)::numeric))
);


--
-- Name: TABLE hr_pay_adjustments; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.hr_pay_adjustments IS 'Bonus / penalty / sales amount of an employee for one pay month (child of hr_employees).';


--
-- Name: COLUMN hr_pay_adjustments.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_pay_adjustments.id IS 'Primary key.';


--
-- Name: COLUMN hr_pay_adjustments.employee_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_pay_adjustments.employee_id IS 'Employee; rows are deleted with it.';


--
-- Name: COLUMN hr_pay_adjustments.pay_month; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_pay_adjustments.pay_month IS 'Pay month, always the first day of the month.';


--
-- Name: COLUMN hr_pay_adjustments.adjustment_kind; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_pay_adjustments.adjustment_kind IS 'bonus (added) / penalty (deducted) / sales (sales amount, commission = amount x commission rate).';


--
-- Name: COLUMN hr_pay_adjustments.label; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_pay_adjustments.label IS 'What it is for.';


--
-- Name: COLUMN hr_pay_adjustments.amount_vnd; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_pay_adjustments.amount_vnd IS 'Amount, VND, always positive (the kind gives the sign).';


--
-- Name: COLUMN hr_pay_adjustments.created_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_pay_adjustments.created_by IS 'User who entered it; set null if the user is deleted.';


--
-- Name: COLUMN hr_pay_adjustments.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_pay_adjustments.created_at IS 'Row creation time.';


--
-- Name: hr_pay_adjustments_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.hr_pay_adjustments ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.hr_pay_adjustments_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: hr_payroll_runs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.hr_payroll_runs (
    id bigint NOT NULL,
    company_id uuid NOT NULL,
    pay_month date NOT NULL,
    run_status text DEFAULT 'draft'::text NOT NULL,
    is_attendance_closed boolean DEFAULT false NOT NULL,
    payslips jsonb,
    approved_at timestamp with time zone,
    approved_by uuid,
    paid_at timestamp with time zone,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    sent_employee_ids jsonb DEFAULT '[]'::jsonb NOT NULL,
    CONSTRAINT ck_hr_payroll_runs_paid_at CHECK (((run_status = 'paid'::text) = (paid_at IS NOT NULL))),
    CONSTRAINT ck_hr_payroll_runs_pay_month CHECK ((EXTRACT(day FROM pay_month) = (1)::numeric)),
    CONSTRAINT ck_hr_payroll_runs_payslips CHECK ((((run_status = 'draft'::text) = (payslips IS NULL)) AND ((payslips IS NULL) OR (jsonb_typeof(payslips) = 'object'::text)))),
    CONSTRAINT ck_hr_payroll_runs_run_status CHECK ((run_status = ANY (ARRAY['draft'::text, 'approved'::text, 'paid'::text]))),
    CONSTRAINT ck_hr_payroll_runs_sent_employee_ids CHECK ((jsonb_typeof(sent_employee_ids) = 'array'::text))
);


--
-- Name: TABLE hr_payroll_runs; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.hr_payroll_runs IS 'Pay period of a company for one month: attendance closing, approval and payment (tenant-owned root table). No row = draft, attendance open.';


--
-- Name: COLUMN hr_payroll_runs.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_payroll_runs.id IS 'Primary key.';


--
-- Name: COLUMN hr_payroll_runs.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_payroll_runs.company_id IS 'Owning company; set from the login session, never from the client.';


--
-- Name: COLUMN hr_payroll_runs.pay_month; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_payroll_runs.pay_month IS 'Pay month, always the first day of the month.';


--
-- Name: COLUMN hr_payroll_runs.run_status; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_payroll_runs.run_status IS 'draft / approved / paid. Adjustments of the month are locked unless draft.';


--
-- Name: COLUMN hr_payroll_runs.is_attendance_closed; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_payroll_runs.is_attendance_closed IS 'Attendance of the month is closed: attendance records of that month can no longer be written.';


--
-- Name: COLUMN hr_payroll_runs.payslips; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_payroll_runs.payslips IS 'Snapshot taken at approval, read/written whole: {"<employee id>": {"emp": {...}, "att": {...}, "p": {...}}} - attendance summary and pay breakdown computed by the frontend (calcPay). Null while draft.';


--
-- Name: COLUMN hr_payroll_runs.approved_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_payroll_runs.approved_at IS 'Approval time; kept when paid, cleared on reopen.';


--
-- Name: COLUMN hr_payroll_runs.approved_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_payroll_runs.approved_by IS 'User who approved; set null if the user is deleted.';


--
-- Name: COLUMN hr_payroll_runs.paid_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_payroll_runs.paid_at IS 'Time it was marked paid (no email / bank transfer is sent by the system).';


--
-- Name: COLUMN hr_payroll_runs.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_payroll_runs.updated_at IS 'Last change time (set by the service).';


--
-- Name: COLUMN hr_payroll_runs.sent_employee_ids; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_payroll_runs.sent_employee_ids IS 'Employee ids whose payslip was sent (step "Gửi phiếu lương"); cleared when the run is reopened.';


--
-- Name: hr_payroll_runs_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.hr_payroll_runs ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.hr_payroll_runs_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: hr_payroll_settings; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.hr_payroll_settings (
    id bigint NOT NULL,
    company_id uuid NOT NULL,
    config jsonb NOT NULL,
    updated_by uuid,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_hr_payroll_settings_config CHECK ((jsonb_typeof(config) = 'object'::text))
);


--
-- Name: TABLE hr_payroll_settings; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.hr_payroll_settings IS 'Payroll formula settings of a company, one row per company (tenant-owned root table). No row = frontend defaults.';


--
-- Name: COLUMN hr_payroll_settings.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_payroll_settings.id IS 'Primary key.';


--
-- Name: COLUMN hr_payroll_settings.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_payroll_settings.company_id IS 'Owning company; set from the login session, never from the client.';


--
-- Name: COLUMN hr_payroll_settings.config; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_payroll_settings.config IS 'Document read/written whole: allowances, OT rate, commission rate, insurance cap and rates, tax deductions and brackets (frontend DEFAULT_PAYROLL_CONFIG). See data-dictionary.md.';


--
-- Name: COLUMN hr_payroll_settings.updated_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_payroll_settings.updated_by IS 'User who saved last; set null if the user is deleted.';


--
-- Name: COLUMN hr_payroll_settings.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_payroll_settings.updated_at IS 'Last change time (set by the service).';


--
-- Name: hr_payroll_settings_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.hr_payroll_settings ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.hr_payroll_settings_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: hr_performance_reviews; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.hr_performance_reviews (
    id bigint NOT NULL,
    employee_id bigint NOT NULL,
    review_period text NOT NULL,
    review_state text DEFAULT 'self'::text NOT NULL,
    self_scores jsonb,
    manager_scores jsonb,
    self_note text DEFAULT ''::text NOT NULL,
    manager_note text DEFAULT ''::text NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_hr_performance_reviews_review_state CHECK ((review_state = ANY (ARRAY['self'::text, 'manager'::text, 'done'::text]))),
    CONSTRAINT ck_hr_performance_reviews_scores CHECK ((((self_scores IS NULL) OR (jsonb_typeof(self_scores) = 'object'::text)) AND ((manager_scores IS NULL) OR (jsonb_typeof(manager_scores) = 'object'::text))))
);


--
-- Name: TABLE hr_performance_reviews; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.hr_performance_reviews IS 'Performance review of an employee for one period: self review then manager review (child of hr_employees).';


--
-- Name: COLUMN hr_performance_reviews.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_performance_reviews.id IS 'Primary key.';


--
-- Name: COLUMN hr_performance_reviews.employee_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_performance_reviews.employee_id IS 'Employee reviewed; rows are deleted with it.';


--
-- Name: COLUMN hr_performance_reviews.review_period; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_performance_reviews.review_period IS 'Period label (Q4/2026...).';


--
-- Name: COLUMN hr_performance_reviews.review_state; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_performance_reviews.review_state IS 'self (waiting for self review) / manager (waiting for manager) / done. No row = not started.';


--
-- Name: COLUMN hr_performance_reviews.self_scores; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_performance_reviews.self_scores IS 'Document: {skill key: 1-5} (frontend REVIEW_SKILLS); null until self review.';


--
-- Name: COLUMN hr_performance_reviews.manager_scores; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_performance_reviews.manager_scores IS 'Document: {skill key: 1-5}; null until manager review.';


--
-- Name: COLUMN hr_performance_reviews.self_note; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_performance_reviews.self_note IS 'Self review comment.';


--
-- Name: COLUMN hr_performance_reviews.manager_note; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_performance_reviews.manager_note IS 'Manager comment.';


--
-- Name: COLUMN hr_performance_reviews.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_performance_reviews.updated_at IS 'Last change time (set by the service).';


--
-- Name: hr_performance_reviews_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.hr_performance_reviews ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.hr_performance_reviews_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: hr_request_idempotency; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.hr_request_idempotency (
    id bigint NOT NULL,
    company_id uuid NOT NULL,
    actor_id uuid NOT NULL,
    idempotency_key uuid NOT NULL,
    fingerprint text NOT NULL,
    request_id bigint NOT NULL,
    employee_id bigint NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    CONSTRAINT ck_hr_request_idempotency_employee_id CHECK ((employee_id > 0)),
    CONSTRAINT ck_hr_request_idempotency_expires_after_created CHECK ((expires_at > created_at)),
    CONSTRAINT ck_hr_request_idempotency_fingerprint CHECK ((char_length(fingerprint) > 0)),
    CONSTRAINT ck_hr_request_idempotency_request_id CHECK ((request_id > 0))
);


--
-- Name: TABLE hr_request_idempotency; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.hr_request_idempotency IS 'Workbench HR request idempotency keys/tombstones per company+actor; soft references preserve keys after request/employee deletion pending C2/C5 retention decision.';


--
-- Name: COLUMN hr_request_idempotency.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_request_idempotency.id IS 'Primary key (identity bigint).';


--
-- Name: COLUMN hr_request_idempotency.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_request_idempotency.company_id IS 'Owning company (tenant); never from client body.';


--
-- Name: COLUMN hr_request_idempotency.actor_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_request_idempotency.actor_id IS 'Authenticated users.id that submitted the request.';


--
-- Name: COLUMN hr_request_idempotency.idempotency_key; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_request_idempotency.idempotency_key IS 'Client UUID v4 idempotency key; unique per company+actor; never logged.';


--
-- Name: COLUMN hr_request_idempotency.fingerprint; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_request_idempotency.fingerprint IS 'SHA-256 of normalized business payload (algorithm version in prefix).';


--
-- Name: COLUMN hr_request_idempotency.request_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_request_idempotency.request_id IS 'Soft reference to hr_requests.id; kept as tombstone if request is deleted.';


--
-- Name: COLUMN hr_request_idempotency.employee_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_request_idempotency.employee_id IS 'Soft reference to hr_employees.id resolved from UID/company at creation.';


--
-- Name: COLUMN hr_request_idempotency.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_request_idempotency.created_at IS 'Server time when key was claimed.';


--
-- Name: COLUMN hr_request_idempotency.expires_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_request_idempotency.expires_at IS 'Retry window end (default created_at + 7 days); expired keys are rejected as IDEMPOTENCY_EXPIRED.';


--
-- Name: hr_request_idempotency_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.hr_request_idempotency ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.hr_request_idempotency_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: hr_requests; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.hr_requests (
    id bigint NOT NULL,
    employee_id bigint NOT NULL,
    request_kind text NOT NULL,
    leave_kind text,
    title text NOT NULL,
    from_date date NOT NULL,
    to_date date NOT NULL,
    days numeric(5,1),
    hours numeric(5,1),
    reason text DEFAULT ''::text NOT NULL,
    approval_steps jsonb DEFAULT '[]'::jsonb NOT NULL,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    workbench_status text GENERATED ALWAYS AS (public.hr_request_workbench_status(approval_steps)) STORED,
    CONSTRAINT ck_hr_requests_approval_steps CHECK (((jsonb_typeof(approval_steps) = 'array'::text) AND (jsonb_array_length(approval_steps) > 0))),
    CONSTRAINT ck_hr_requests_dates CHECK ((to_date >= from_date)),
    CONSTRAINT ck_hr_requests_days CHECK (((days IS NULL) OR ((days > (0)::numeric) AND (days <= (366)::numeric)))),
    CONSTRAINT ck_hr_requests_hours CHECK (((hours IS NULL) OR ((hours > (0)::numeric) AND (hours <= (24)::numeric)))),
    CONSTRAINT ck_hr_requests_leave_kind CHECK ((((request_kind = 'leave'::text) = (leave_kind IS NOT NULL)) AND ((leave_kind IS NULL) OR (leave_kind = ANY (ARRAY['annual'::text, 'sick'::text, 'unpaid'::text, 'other'::text]))))),
    CONSTRAINT ck_hr_requests_request_kind CHECK ((request_kind = ANY (ARRAY['leave'::text, 'late'::text, 'ot'::text]))),
    CONSTRAINT ck_hr_requests_title CHECK ((title <> ''::text)),
    CONSTRAINT ck_hr_requests_workbench_status CHECK ((workbench_status = ANY (ARRAY['pending'::text, 'approved'::text, 'rejected'::text, 'unknown'::text])))
);


--
-- Name: TABLE hr_requests; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.hr_requests IS 'Leave / late-arrival / overtime request with its approval chain (child of hr_employees).';


--
-- Name: COLUMN hr_requests.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_requests.id IS 'Primary key.';


--
-- Name: COLUMN hr_requests.employee_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_requests.employee_id IS 'Employee who asks; rows are deleted with it.';


--
-- Name: COLUMN hr_requests.request_kind; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_requests.request_kind IS 'leave / late / ot.';


--
-- Name: COLUMN hr_requests.leave_kind; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_requests.leave_kind IS 'Only for leave: annual (deducts annual leave) / sick / other (paid) / unpaid.';


--
-- Name: COLUMN hr_requests.title; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_requests.title IS 'One-line summary built by the service (type + dates).';


--
-- Name: COLUMN hr_requests.from_date; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_requests.from_date IS 'First day concerned.';


--
-- Name: COLUMN hr_requests.to_date; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_requests.to_date IS 'Last day concerned (= from_date for late / ot).';


--
-- Name: COLUMN hr_requests.days; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_requests.days IS 'Leave only: days asked (0.5 steps); null otherwise.';


--
-- Name: COLUMN hr_requests.hours; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_requests.hours IS 'OT only: overtime hours; null otherwise.';


--
-- Name: COLUMN hr_requests.reason; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_requests.reason IS 'Reason written by the requester.';


--
-- Name: COLUMN hr_requests.approval_steps; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_requests.approval_steps IS 'Document read/written whole by the service: [{"name","role","state": done|active|waiting|rejected,"time","note"}] in approval order. Request status is derived from it (any rejected = rejected, all done = approved, else pending).';


--
-- Name: COLUMN hr_requests.created_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_requests.created_by IS 'User who entered the request; set null if the user is deleted.';


--
-- Name: COLUMN hr_requests.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_requests.created_at IS 'Row creation time.';


--
-- Name: COLUMN hr_requests.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_requests.updated_at IS 'Last change time (set by the service).';


--
-- Name: COLUMN hr_requests.workbench_status; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_requests.workbench_status IS 'Generated Workbench status from approval_steps (pending/approved/rejected/unknown); used for server-side filtering before pagination.';


--
-- Name: hr_requests_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.hr_requests ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.hr_requests_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: hr_schedule_overrides; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.hr_schedule_overrides (
    id bigint NOT NULL,
    employee_id bigint NOT NULL,
    work_date date NOT NULL,
    shift_id bigint,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: TABLE hr_schedule_overrides; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.hr_schedule_overrides IS 'Shift of one employee on one specific date, overriding the weekly pattern (child of hr_employees).';


--
-- Name: COLUMN hr_schedule_overrides.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_schedule_overrides.id IS 'Primary key.';


--
-- Name: COLUMN hr_schedule_overrides.employee_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_schedule_overrides.employee_id IS 'Employee; rows are deleted with it.';


--
-- Name: COLUMN hr_schedule_overrides.work_date; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_schedule_overrides.work_date IS 'Date overridden.';


--
-- Name: COLUMN hr_schedule_overrides.shift_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_schedule_overrides.shift_id IS 'Shift that day (same company, checked by the service); null = day off. Deleted with the shift (back to the weekly pattern).';


--
-- Name: COLUMN hr_schedule_overrides.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_schedule_overrides.created_at IS 'Row creation time.';


--
-- Name: hr_schedule_overrides_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.hr_schedule_overrides ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.hr_schedule_overrides_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: hr_security_settings; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.hr_security_settings (
    id bigint NOT NULL,
    company_id uuid NOT NULL,
    perms jsonb NOT NULL,
    mask_salary boolean DEFAULT true NOT NULL,
    updated_by uuid,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    ui_settings jsonb DEFAULT '{}'::jsonb NOT NULL,
    CONSTRAINT ck_hr_security_settings_perms CHECK ((jsonb_typeof(perms) = 'object'::text)),
    CONSTRAINT ck_hr_security_settings_ui_settings CHECK ((jsonb_typeof(ui_settings) = 'object'::text))
);


--
-- Name: TABLE hr_security_settings; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.hr_security_settings IS 'HR permission matrix and security options of a company, one row per company (tenant-owned root table). No row = built-in defaults.';


--
-- Name: COLUMN hr_security_settings.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_security_settings.id IS 'Primary key.';


--
-- Name: COLUMN hr_security_settings.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_security_settings.company_id IS 'Owning company; set from the login session, never from the client.';


--
-- Name: COLUMN hr_security_settings.perms; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_security_settings.perms IS 'Document read/written whole: {"hradmin"|"manager"|"employee": {"employees"|"attendance"|"payroll"|"recruit"|"performance"|"security": ["view","create","edit","delete","approve","export"]}}. sysadmin always has everything.';


--
-- Name: COLUMN hr_security_settings.mask_salary; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_security_settings.mask_salary IS 'Hide salary amounts by default in the payroll screens.';


--
-- Name: COLUMN hr_security_settings.updated_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_security_settings.updated_by IS 'User who saved last; set null if the user is deleted.';


--
-- Name: COLUMN hr_security_settings.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_security_settings.updated_at IS 'Last change time (set by the service).';


--
-- Name: COLUMN hr_security_settings.ui_settings; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_security_settings.ui_settings IS 'UI security settings document: {settings {key: {label, value}}, session, branches {employeeId: [branch]}, roleUsers {role: employeeId}}.';


--
-- Name: hr_security_settings_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.hr_security_settings ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.hr_security_settings_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: hr_shifts; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.hr_shifts (
    id bigint NOT NULL,
    company_id uuid NOT NULL,
    shift_code text NOT NULL,
    shift_name text NOT NULL,
    start_time time without time zone NOT NULL,
    end_time time without time zone NOT NULL,
    break_minutes integer DEFAULT 0 NOT NULL,
    tone text DEFAULT 'primary'::text NOT NULL,
    note text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_hr_shifts_break_minutes CHECK (((break_minutes >= 0) AND (break_minutes <= 600))),
    CONSTRAINT ck_hr_shifts_shift_code CHECK ((shift_code ~ '^[A-Z0-9]{1,8}$'::text)),
    CONSTRAINT ck_hr_shifts_shift_name CHECK ((shift_name <> ''::text))
);


--
-- Name: TABLE hr_shifts; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.hr_shifts IS 'Work shift definition of a company (tenant-owned root table).';


--
-- Name: COLUMN hr_shifts.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_shifts.id IS 'Primary key.';


--
-- Name: COLUMN hr_shifts.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_shifts.company_id IS 'Owning company; set from the login session, never from the client.';


--
-- Name: COLUMN hr_shifts.shift_code; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_shifts.shift_code IS 'Short code shown in the schedule grid (HC, CT...), unique within the company; may be renamed (patterns follow by id).';


--
-- Name: COLUMN hr_shifts.shift_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_shifts.shift_name IS 'Shift name.';


--
-- Name: COLUMN hr_shifts.start_time; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_shifts.start_time IS 'Start time; check-in later than start + 5 minutes counts as late.';


--
-- Name: COLUMN hr_shifts.end_time; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_shifts.end_time IS 'End time; earlier than start_time = overnight shift.';


--
-- Name: COLUMN hr_shifts.break_minutes; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_shifts.break_minutes IS 'Unpaid break inside the shift, minutes.';


--
-- Name: COLUMN hr_shifts.tone; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_shifts.tone IS 'Colour tone (frontend palette key, open list).';


--
-- Name: COLUMN hr_shifts.note; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_shifts.note IS 'Free note.';


--
-- Name: COLUMN hr_shifts.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_shifts.created_at IS 'Row creation time.';


--
-- Name: COLUMN hr_shifts.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_shifts.updated_at IS 'Last change time (set by the service).';


--
-- Name: hr_shifts_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.hr_shifts ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.hr_shifts_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: hr_unit_budgets; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.hr_unit_budgets (
    id bigint NOT NULL,
    unit_id bigint NOT NULL,
    monthly_fund_vnd numeric(18,0) DEFAULT 0 NOT NULL,
    cost_items jsonb DEFAULT '[]'::jsonb NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_hr_unit_budgets_cost_items CHECK ((jsonb_typeof(cost_items) = 'array'::text)),
    CONSTRAINT ck_hr_unit_budgets_monthly_fund_vnd CHECK ((monthly_fund_vnd >= (0)::numeric))
);


--
-- Name: TABLE hr_unit_budgets; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.hr_unit_budgets IS 'Planned monthly payroll fund and other fixed costs of an org unit (child of hr_org_units).';


--
-- Name: COLUMN hr_unit_budgets.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_unit_budgets.id IS 'Primary key.';


--
-- Name: COLUMN hr_unit_budgets.unit_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_unit_budgets.unit_id IS 'Org unit; the row is deleted with it.';


--
-- Name: COLUMN hr_unit_budgets.monthly_fund_vnd; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_unit_budgets.monthly_fund_vnd IS 'Planned payroll fund per month (salary, allowances, employer insurance), VND.';


--
-- Name: COLUMN hr_unit_budgets.cost_items; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_unit_budgets.cost_items IS 'Document read/written whole: [{"name": text, "amount": number}] - other fixed monthly costs, shown and summed only.';


--
-- Name: COLUMN hr_unit_budgets.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_unit_budgets.updated_at IS 'Last change time (set by the service).';


--
-- Name: hr_unit_budgets_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.hr_unit_budgets ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.hr_unit_budgets_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: hr_unit_members; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.hr_unit_members (
    id bigint NOT NULL,
    unit_id bigint NOT NULL,
    employee_id bigint NOT NULL,
    role_title text DEFAULT ''::text NOT NULL,
    time_pct numeric(5,2) DEFAULT 0 NOT NULL,
    allowance_vnd numeric(18,0) DEFAULT 0 NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_hr_unit_members_allowance_vnd CHECK ((allowance_vnd >= (0)::numeric)),
    CONSTRAINT ck_hr_unit_members_time_pct CHECK (((time_pct >= (0)::numeric) AND (time_pct <= (90)::numeric)))
);


--
-- Name: TABLE hr_unit_members; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.hr_unit_members IS 'Concurrent role of an employee in a board / governance body / other unit besides the main department (child of hr_org_units).';


--
-- Name: COLUMN hr_unit_members.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_unit_members.id IS 'Primary key.';


--
-- Name: COLUMN hr_unit_members.unit_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_unit_members.unit_id IS 'Unit the employee sits in concurrently; rows are deleted with it.';


--
-- Name: COLUMN hr_unit_members.employee_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_unit_members.employee_id IS 'Employee (same company as the unit, checked by the service); rows are deleted with it.';


--
-- Name: COLUMN hr_unit_members.role_title; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_unit_members.role_title IS 'Title in that unit (Thành viên, Chủ tịch HĐQT, ...).';


--
-- Name: COLUMN hr_unit_members.time_pct; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_unit_members.time_pct IS 'Share of working time given to this unit, 0-90; the main department keeps at least 10% (sum checked by the service).';


--
-- Name: COLUMN hr_unit_members.allowance_vnd; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_unit_members.allowance_vnd IS 'Monthly concurrent-role allowance, VND.';


--
-- Name: COLUMN hr_unit_members.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_unit_members.created_at IS 'Row creation time.';


--
-- Name: hr_unit_members_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.hr_unit_members ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.hr_unit_members_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: hr_work_patterns; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.hr_work_patterns (
    id bigint NOT NULL,
    employee_id bigint NOT NULL,
    weekday smallint NOT NULL,
    shift_id bigint NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_hr_work_patterns_weekday CHECK (((weekday >= 1) AND (weekday <= 7)))
);


--
-- Name: TABLE hr_work_patterns; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.hr_work_patterns IS 'Recurring weekly schedule: the shift an employee works on each weekday; no row = day off (child of hr_employees).';


--
-- Name: COLUMN hr_work_patterns.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_work_patterns.id IS 'Primary key.';


--
-- Name: COLUMN hr_work_patterns.employee_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_work_patterns.employee_id IS 'Employee; rows are deleted with it.';


--
-- Name: COLUMN hr_work_patterns.weekday; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_work_patterns.weekday IS '1 = Monday ... 7 = Sunday (ISO).';


--
-- Name: COLUMN hr_work_patterns.shift_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_work_patterns.shift_id IS 'Shift worked that day (same company, checked by the service); rows are deleted with the shift.';


--
-- Name: COLUMN hr_work_patterns.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_work_patterns.created_at IS 'Row creation time.';


--
-- Name: hr_work_patterns_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.hr_work_patterns ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.hr_work_patterns_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: hr_work_sites; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.hr_work_sites (
    id bigint NOT NULL,
    company_id uuid NOT NULL,
    site_name text NOT NULL,
    latitude numeric(9,6),
    longitude numeric(9,6),
    radius_m integer DEFAULT 200 NOT NULL,
    is_field_site boolean DEFAULT false NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_hr_work_sites_coords CHECK ((((latitude IS NULL) = (longitude IS NULL)) AND ((latitude IS NULL) OR (((latitude >= ('-90'::integer)::numeric) AND (latitude <= (90)::numeric)) AND ((longitude >= ('-180'::integer)::numeric) AND (longitude <= (180)::numeric)))))),
    CONSTRAINT ck_hr_work_sites_radius_m CHECK (((radius_m >= 10) AND (radius_m <= 100000))),
    CONSTRAINT ck_hr_work_sites_site_name CHECK ((site_name <> ''::text))
);


--
-- Name: TABLE hr_work_sites; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.hr_work_sites IS 'Work location of a company: name, GPS point and radius for self check-in, field-site flag (tenant-owned root table).';


--
-- Name: COLUMN hr_work_sites.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_work_sites.id IS 'Primary key.';


--
-- Name: COLUMN hr_work_sites.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_work_sites.company_id IS 'Owning company; set from the login session, never from the client.';


--
-- Name: COLUMN hr_work_sites.site_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_work_sites.site_name IS 'Location name; hr_employees.work_site / hr_job_openings.work_site refer to it by name (soft reference).';


--
-- Name: COLUMN hr_work_sites.latitude; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_work_sites.latitude IS 'GPS latitude; null = no GPS check-in at this site.';


--
-- Name: COLUMN hr_work_sites.longitude; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_work_sites.longitude IS 'GPS longitude; null together with latitude.';


--
-- Name: COLUMN hr_work_sites.radius_m; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_work_sites.radius_m IS 'Check-in radius, metres.';


--
-- Name: COLUMN hr_work_sites.is_field_site; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_work_sites.is_field_site IS 'Construction site: site allowance in payroll, Mon–Sat template schedule.';


--
-- Name: COLUMN hr_work_sites.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_work_sites.created_at IS 'Row creation time.';


--
-- Name: COLUMN hr_work_sites.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.hr_work_sites.updated_at IS 'Last change time (set by the service).';


--
-- Name: hr_work_sites_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.hr_work_sites ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.hr_work_sites_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: import_drafts; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.import_drafts (
    id bigint NOT NULL,
    company_id uuid NOT NULL,
    username text NOT NULL,
    items jsonb DEFAULT '[]'::jsonb NOT NULL,
    item_count integer DEFAULT 0 NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_import_drafts_item_count CHECK ((item_count = jsonb_array_length(items))),
    CONSTRAINT ck_import_drafts_items CHECK ((jsonb_typeof(items) = 'array'::text)),
    CONSTRAINT ck_import_drafts_username CHECK ((username <> ''::text))
);


--
-- Name: TABLE import_drafts; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.import_drafts IS 'Pending product import list of one account (QS import screen), synced so it follows the user across machines.';


--
-- Name: COLUMN import_drafts.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.import_drafts.id IS 'Primary key.';


--
-- Name: COLUMN import_drafts.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.import_drafts.company_id IS 'Owning company; set from the login session, never from the client.';


--
-- Name: COLUMN import_drafts.username; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.import_drafts.username IS 'Account username the list belongs to.';


--
-- Name: COLUMN import_drafts.items; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.import_drafts.items IS 'Whole pending list as the client keeps it: [{uid, kind: form|file, ten, ma, data | prod, ...}].';


--
-- Name: COLUMN import_drafts.item_count; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.import_drafts.item_count IS 'Number of entries in items (= jsonb_array_length(items)).';


--
-- Name: COLUMN import_drafts.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.import_drafts.updated_at IS 'Last save time.';


--
-- Name: import_drafts_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.import_drafts ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.import_drafts_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: it_assets; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.it_assets (
    id bigint NOT NULL,
    company_id uuid NOT NULL,
    asset_name text NOT NULL,
    asset_type text DEFAULT ''::text NOT NULL,
    holder text DEFAULT ''::text NOT NULL,
    status text DEFAULT 'active'::text NOT NULL,
    note text DEFAULT ''::text NOT NULL,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_it_assets_asset_name CHECK ((asset_name <> ''::text)),
    CONSTRAINT ck_it_assets_status CHECK ((status = ANY (ARRAY['active'::text, 'maintenance'::text, 'broken'::text])))
);


--
-- Name: TABLE it_assets; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.it_assets IS 'IT equipment / asset tracked by the IT department (tenant-owned root table).';


--
-- Name: COLUMN it_assets.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.it_assets.id IS 'Primary key.';


--
-- Name: COLUMN it_assets.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.it_assets.company_id IS 'Owning company; set from the login session, never from the client.';


--
-- Name: COLUMN it_assets.asset_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.it_assets.asset_name IS 'Device name / model, e.g. Dell Latitude 5420.';


--
-- Name: COLUMN it_assets.asset_type; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.it_assets.asset_type IS 'Device type (Laptop, Máy in, Thiết bị mạng...). Open list, no CHECK.';


--
-- Name: COLUMN it_assets.holder; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.it_assets.holder IS 'Person or location using the device, free text.';


--
-- Name: COLUMN it_assets.status; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.it_assets.status IS 'active (in use) / maintenance (needs maintenance) / broken (broken, waiting for repair).';


--
-- Name: COLUMN it_assets.note; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.it_assets.note IS 'Free note (serial number, warranty...).';


--
-- Name: COLUMN it_assets.created_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.it_assets.created_by IS 'Account that added the asset; null if that account was deleted.';


--
-- Name: COLUMN it_assets.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.it_assets.created_at IS 'Creation time.';


--
-- Name: COLUMN it_assets.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.it_assets.updated_at IS 'Last change time.';


--
-- Name: it_assets_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.it_assets ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.it_assets_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: it_ticket_comments; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.it_ticket_comments (
    id bigint NOT NULL,
    company_id uuid NOT NULL,
    ticket_id bigint NOT NULL,
    author_id uuid,
    author_name text DEFAULT ''::text NOT NULL,
    author_username text DEFAULT ''::text NOT NULL,
    body text DEFAULT ''::text NOT NULL,
    images jsonb DEFAULT '[]'::jsonb NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_it_ticket_comments_body CHECK (((char_length(body) <= 4000) AND ((body <> ''::text) OR (jsonb_array_length(images) > 0)))),
    CONSTRAINT ck_it_ticket_comments_images CHECK ((jsonb_typeof(images) = 'array'::text))
);


--
-- Name: TABLE it_ticket_comments; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.it_ticket_comments IS 'Comment on an IT support request (it_tickets), tenant-owned; deleted with its ticket.';


--
-- Name: COLUMN it_ticket_comments.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.it_ticket_comments.company_id IS 'Owning company (same as the ticket); set from the login session, never from the client.';


--
-- Name: COLUMN it_ticket_comments.ticket_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.it_ticket_comments.ticket_id IS 'The IT ticket this comment belongs to.';


--
-- Name: COLUMN it_ticket_comments.author_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.it_ticket_comments.author_id IS 'Account that wrote the comment; null after the account is deleted (name kept in author_name).';


--
-- Name: COLUMN it_ticket_comments.author_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.it_ticket_comments.author_name IS 'Display name of the author at the time of writing.';


--
-- Name: COLUMN it_ticket_comments.author_username; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.it_ticket_comments.author_username IS 'Login name of the author at the time of writing.';


--
-- Name: COLUMN it_ticket_comments.body; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.it_ticket_comments.body IS 'Comment text, up to 4000 characters; may be empty when the comment has images.';


--
-- Name: COLUMN it_ticket_comments.images; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.it_ticket_comments.images IS 'Attached images [{name, url: /files/it/...}], at most 8.';


--
-- Name: COLUMN it_ticket_comments.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.it_ticket_comments.created_at IS 'When the comment was written (UTC).';


--
-- Name: it_ticket_comments_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.it_ticket_comments ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.it_ticket_comments_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: it_tickets; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.it_tickets (
    id bigint NOT NULL,
    company_id uuid NOT NULL,
    title text NOT NULL,
    description text DEFAULT ''::text NOT NULL,
    priority text DEFAULT 'medium'::text NOT NULL,
    category text DEFAULT 'other'::text NOT NULL,
    status text DEFAULT 'moi'::text NOT NULL,
    deadline_date date,
    requester_name text DEFAULT ''::text NOT NULL,
    requester_username text DEFAULT ''::text NOT NULL,
    roles jsonb DEFAULT '[]'::jsonb NOT NULL,
    images jsonb DEFAULT '[]'::jsonb NOT NULL,
    stages jsonb,
    tasks jsonb,
    source text DEFAULT 'manual'::text NOT NULL,
    page_ref text DEFAULT ''::text NOT NULL,
    is_received boolean DEFAULT false NOT NULL,
    progress_pct smallint DEFAULT 0 NOT NULL,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    creator_name text DEFAULT ''::text NOT NULL,
    creator_username text DEFAULT ''::text NOT NULL,
    creator_department text DEFAULT ''::text NOT NULL,
    CONSTRAINT ck_it_tickets_category CHECK ((category = ANY (ARRAY['hardware'::text, 'software'::text, 'network'::text, 'account'::text, 'other'::text]))),
    CONSTRAINT ck_it_tickets_images CHECK ((jsonb_typeof(images) = 'array'::text)),
    CONSTRAINT ck_it_tickets_priority CHECK ((priority = ANY (ARRAY['urgent'::text, 'high'::text, 'medium'::text, 'low'::text]))),
    CONSTRAINT ck_it_tickets_progress_pct CHECK (((progress_pct >= 0) AND (progress_pct <= 100))),
    CONSTRAINT ck_it_tickets_roles CHECK ((jsonb_typeof(roles) = 'array'::text)),
    CONSTRAINT ck_it_tickets_source CHECK ((source = ANY (ARRAY['manual'::text, 'report'::text]))),
    CONSTRAINT ck_it_tickets_stages CHECK (((stages IS NULL) OR (jsonb_typeof(stages) = 'array'::text))),
    CONSTRAINT ck_it_tickets_status CHECK ((status = ANY (ARRAY['moi'::text, 'dangxuly'::text, 'chodoi'::text, 'hoanthanh'::text, 'dong'::text]))),
    CONSTRAINT ck_it_tickets_tasks CHECK (((tasks IS NULL) OR (jsonb_typeof(tasks) = 'array'::text))),
    CONSTRAINT ck_it_tickets_title CHECK ((title <> ''::text))
);


--
-- Name: TABLE it_tickets; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.it_tickets IS 'IT support request (helpdesk ticket), tenant-owned root table. id is the ticket number shown as #id.';


--
-- Name: COLUMN it_tickets.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.it_tickets.id IS 'Primary key; shown to users as the ticket number (#id).';


--
-- Name: COLUMN it_tickets.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.it_tickets.company_id IS 'Owning company; set from the login session, never from the client.';


--
-- Name: COLUMN it_tickets.title; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.it_tickets.title IS 'Short description of the problem / request.';


--
-- Name: COLUMN it_tickets.description; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.it_tickets.description IS 'Details: what happened, when, error messages.';


--
-- Name: COLUMN it_tickets.priority; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.it_tickets.priority IS 'urgent / high / medium / low.';


--
-- Name: COLUMN it_tickets.category; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.it_tickets.category IS 'hardware / software / network / account / other (frontend TICKET_CATEGORIES).';


--
-- Name: COLUMN it_tickets.status; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.it_tickets.status IS 'moi (open) / dangxuly (in progress) / chodoi (waiting) / hoanthanh (done) / dong (closed); derived from tasks on the board by the frontend.';


--
-- Name: COLUMN it_tickets.deadline_date; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.it_tickets.deadline_date IS 'Expected deadline; null = none.';


--
-- Name: COLUMN it_tickets.requester_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.it_tickets.requester_name IS 'Display name of the person who needs help.';


--
-- Name: COLUMN it_tickets.requester_username; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.it_tickets.requester_username IS 'Login name of the requester when picked from company accounts; empty = typed name.';


--
-- Name: COLUMN it_tickets.roles; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.it_tickets.roles IS 'People involved: [{label, people: [{name, username}]}] (approver, coordinator, executor, custom roles).';


--
-- Name: COLUMN it_tickets.images; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.it_tickets.images IS 'Attached images: [{name, url}] (url under /files/it/...).';


--
-- Name: COLUMN it_tickets.stages; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.it_tickets.stages IS 'Custom workflow columns of the ticket board; null = default IT workflow (frontend IT_STAGES).';


--
-- Name: COLUMN it_tickets.tasks; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.it_tickets.tasks IS 'Work items on the ticket board (FlowBoard items); null = not built yet (frontend builds defaults from category).';


--
-- Name: COLUMN it_tickets.source; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.it_tickets.source IS 'manual = created on the IT page; report = sent from the Báo lỗi (bug report) button.';


--
-- Name: COLUMN it_tickets.page_ref; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.it_tickets.page_ref IS 'Page the bug report was sent from (Báo lỗi), free text.';


--
-- Name: COLUMN it_tickets.is_received; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.it_tickets.is_received IS 'IT has opened the ticket (shown to the reporter as Đã tiếp nhận).';


--
-- Name: COLUMN it_tickets.progress_pct; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.it_tickets.progress_pct IS 'Share of live tasks done, 0-100 (shown to the reporter).';


--
-- Name: COLUMN it_tickets.created_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.it_tickets.created_by IS 'Account that created the ticket; null if that account was deleted.';


--
-- Name: COLUMN it_tickets.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.it_tickets.created_at IS 'Creation time.';


--
-- Name: COLUMN it_tickets.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.it_tickets.updated_at IS 'Last change time.';


--
-- Name: COLUMN it_tickets.creator_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.it_tickets.creator_name IS 'Display name of the creating account at creation time (snapshot; fallback username); empty = unknown / deleted account for old rows.';


--
-- Name: COLUMN it_tickets.creator_username; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.it_tickets.creator_username IS 'Login name of the creating account at creation time (snapshot, updated on username rename); empty = unknown.';


--
-- Name: COLUMN it_tickets.creator_department; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.it_tickets.creator_department IS 'Department of the creating account at creation time (snapshot); may be empty.';



--
-- Name: it_tickets_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.it_tickets ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.it_tickets_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: lark_report_channels; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.lark_report_channels (
    id bigint NOT NULL,
    company_id uuid NOT NULL,
    name text DEFAULT ''::text NOT NULL,
    webhook_url text NOT NULL,
    contents text[] DEFAULT '{}'::text[] NOT NULL,
    schedule jsonb DEFAULT '[]'::jsonb NOT NULL,
    is_active boolean DEFAULT true NOT NULL,
    last_slot text DEFAULT ''::text NOT NULL,
    last_sent_at timestamp with time zone,
    last_status text DEFAULT ''::text NOT NULL,
    last_error text DEFAULT ''::text NOT NULL,
    created_by text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_lark_report_channels_contents CHECK ((contents <@ ARRAY['du_an_moi'::text, 'du_an_cap_nhat'::text, 'sp_moi'::text, 'sp_cap_nhat'::text, 'ncc_moi'::text, 'bao_gia_tuan'::text, 'sp_ghi_danh'::text])),
    CONSTRAINT ck_lark_report_channels_last_status CHECK ((last_status = ANY (ARRAY[''::text, 'ok'::text, 'error'::text]))),
    CONSTRAINT ck_lark_report_channels_schedule CHECK ((jsonb_typeof(schedule) = 'array'::text))
);


--
-- Name: TABLE lark_report_channels; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.lark_report_channels IS 'Scheduled Lark notification channels (N26), managed by super admins per company. At each weekly slot the server posts a summary card of changes since the last send to the bot webhook.';


--
-- Name: COLUMN lark_report_channels.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.lark_report_channels.id IS 'Primary key.';


--
-- Name: COLUMN lark_report_channels.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.lark_report_channels.company_id IS 'Company whose data the channel reports; row deleted with the company.';


--
-- Name: COLUMN lark_report_channels.name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.lark_report_channels.name IS 'Display name of the channel (e.g. the Lark group).';


--
-- Name: COLUMN lark_report_channels.webhook_url; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.lark_report_channels.webhook_url IS 'Lark / Feishu custom bot webhook URL (secret: never returned by the API unmasked, never logged).';


--
-- Name: COLUMN lark_report_channels.contents; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.lark_report_channels.contents IS 'Content keys shown on the card, subset of du_an_moi, du_an_cap_nhat, sp_moi, sp_cap_nhat, ncc_moi, bao_gia_tuan, sp_ghi_danh.';


--
-- Name: COLUMN lark_report_channels.schedule; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.lark_report_channels.schedule IS 'Weekly send slots, JSON array of {"dow": 1..7 (1 = Monday, 7 = Sunday), "time": "HH:MM"} in Vietnam time.';


--
-- Name: COLUMN lark_report_channels.is_active; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.lark_report_channels.is_active IS 'false = channel paused (no scheduled sends).';


--
-- Name: COLUMN lark_report_channels.last_slot; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.lark_report_channels.last_slot IS 'Key of the last claimed slot (e.g. "2026-11-30 09:00", Vietnam time) so a slot is sent at most once.';


--
-- Name: COLUMN lark_report_channels.last_sent_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.lark_report_channels.last_sent_at IS 'Time of the last successful send; start of the next report window. Null = never sent.';


--
-- Name: COLUMN lark_report_channels.last_status; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.lark_report_channels.last_status IS 'Result of the last send attempt: ok | error | empty (never tried).';


--
-- Name: COLUMN lark_report_channels.last_error; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.lark_report_channels.last_error IS 'Error message of the last failed send (empty when ok).';


--
-- Name: COLUMN lark_report_channels.created_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.lark_report_channels.created_by IS 'Username of the super admin who created the channel.';


--
-- Name: COLUMN lark_report_channels.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.lark_report_channels.created_at IS 'Creation time.';


--
-- Name: COLUMN lark_report_channels.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.lark_report_channels.updated_at IS 'Last change time.';


--
-- Name: lark_report_channels_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.lark_report_channels ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.lark_report_channels_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: marketing_ads_kpis; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.marketing_ads_kpis (
    id bigint NOT NULL,
    staff_id bigint NOT NULL,
    effective_month date NOT NULL,
    min_leads integer NOT NULL,
    target_leads integer NOT NULL,
    target_bonus numeric(12,0) NOT NULL,
    progressive_from integer NOT NULL,
    linear_rate numeric(12,0) NOT NULL,
    quadratic_rate numeric(12,0) NOT NULL,
    page_keys jsonb DEFAULT '[]'::jsonb NOT NULL,
    updated_by uuid,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_marketing_ads_kpis_amounts CHECK ((((target_bonus >= (0)::numeric) AND (target_bonus <= ('10000000000'::bigint)::numeric)) AND ((linear_rate >= (0)::numeric) AND (linear_rate <= ('10000000000'::bigint)::numeric)) AND ((quadratic_rate >= (0)::numeric) AND (quadratic_rate <= ('10000000000'::bigint)::numeric)))),
    CONSTRAINT ck_marketing_ads_kpis_effective_month CHECK ((EXTRACT(day FROM effective_month) = (1)::numeric)),
    CONSTRAINT ck_marketing_ads_kpis_leads CHECK ((((min_leads >= 0) AND (min_leads <= 100000)) AND ((target_leads >= 0) AND (target_leads <= 100000)) AND ((progressive_from >= 0) AND (progressive_from <= 100000)))),
    CONSTRAINT ck_marketing_ads_kpis_page_keys CHECK ((jsonb_typeof(page_keys) = 'array'::text))
);


--
-- Name: TABLE marketing_ads_kpis; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.marketing_ads_kpis IS 'Bonus parameters and assigned pages of Marketing ads staff, one row per person and month of change. Month M uses the row with the greatest effective_month <= M; before the first row the defaults kept in code apply.';


--
-- Name: COLUMN marketing_ads_kpis.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_ads_kpis.id IS 'Primary key (identity).';


--
-- Name: COLUMN marketing_ads_kpis.staff_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_ads_kpis.staff_id IS 'Staff row (marketing_staff.id); company = company of that row.';


--
-- Name: COLUMN marketing_ads_kpis.effective_month; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_ads_kpis.effective_month IS 'First day of the month (Vietnam time) the values start to apply.';


--
-- Name: COLUMN marketing_ads_kpis.min_leads; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_ads_kpis.min_leads IS 'Leads of the month needed to receive the base salary.';


--
-- Name: COLUMN marketing_ads_kpis.target_leads; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_ads_kpis.target_leads IS 'Leads of the month needed to receive the bonus.';


--
-- Name: COLUMN marketing_ads_kpis.target_bonus; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_ads_kpis.target_bonus IS 'VND, bonus when target_leads is reached.';


--
-- Name: COLUMN marketing_ads_kpis.progressive_from; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_ads_kpis.progressive_from IS 'Leads above this number (x) add linear_rate * x + quadratic_rate * x^2.';


--
-- Name: COLUMN marketing_ads_kpis.linear_rate; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_ads_kpis.linear_rate IS 'VND per lead.';


--
-- Name: COLUMN marketing_ads_kpis.quadratic_rate; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_ads_kpis.quadratic_rate IS 'VND per squared lead.';


--
-- Name: COLUMN marketing_ads_kpis.page_keys; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_ads_kpis.page_keys IS 'Array of page keys (soft reference to marketing_pages.page_key of the same company) whose leads count for this person.';


--
-- Name: COLUMN marketing_ads_kpis.updated_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_ads_kpis.updated_by IS 'users.id of the last editor; NULL when the account was deleted.';


--
-- Name: COLUMN marketing_ads_kpis.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_ads_kpis.updated_at IS 'Last change.';


--
-- Name: marketing_ads_kpis_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.marketing_ads_kpis ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.marketing_ads_kpis_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: marketing_item_versions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.marketing_item_versions (
    id bigint NOT NULL,
    item_id bigint NOT NULL,
    effective_month date NOT NULL,
    item_name text NOT NULL,
    price numeric(12,0) NOT NULL,
    quantity integer,
    depreciation_years numeric(3,1),
    is_used_in_shoot boolean,
    billing_cycle text,
    CONSTRAINT ck_marketing_item_versions_billing_cycle CHECK ((billing_cycle = ANY (ARRAY['month'::text, 'year'::text]))),
    CONSTRAINT ck_marketing_item_versions_depreciation_years CHECK ((((depreciation_years >= 0.5) AND (depreciation_years <= (50)::numeric)) AND ((depreciation_years * (2)::numeric) = trunc((depreciation_years * (2)::numeric))))),
    CONSTRAINT ck_marketing_item_versions_effective_month CHECK ((EXTRACT(day FROM effective_month) = (1)::numeric)),
    CONSTRAINT ck_marketing_item_versions_item_name CHECK (((item_name <> ''::text) AND (char_length(item_name) <= 100))),
    CONSTRAINT ck_marketing_item_versions_kind_columns CHECK ((((billing_cycle IS NULL) AND (quantity IS NOT NULL) AND (depreciation_years IS NOT NULL) AND (is_used_in_shoot IS NOT NULL)) OR ((billing_cycle IS NOT NULL) AND (quantity IS NULL) AND (depreciation_years IS NULL) AND (is_used_in_shoot IS NULL)))),
    CONSTRAINT ck_marketing_item_versions_price CHECK (((price >= (1)::numeric) AND (price <= ('10000000000'::bigint)::numeric))),
    CONSTRAINT ck_marketing_item_versions_quantity CHECK (((quantity >= 1) AND (quantity <= 10000)))
);


--
-- Name: TABLE marketing_item_versions; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.marketing_item_versions IS 'Details of a marketing item from a month on, one row per month of change. Month M uses the row with the greatest effective_month <= M; before the first row the item does not exist.';


--
-- Name: COLUMN marketing_item_versions.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_item_versions.id IS 'Primary key (identity).';


--
-- Name: COLUMN marketing_item_versions.item_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_item_versions.item_id IS 'Parent item (marketing_items.id); company = company of that item.';


--
-- Name: COLUMN marketing_item_versions.effective_month; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_item_versions.effective_month IS 'First day of the month (Vietnam time) these details start to apply.';


--
-- Name: COLUMN marketing_item_versions.item_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_item_versions.item_name IS 'Display name, 1 to 100 characters.';


--
-- Name: COLUMN marketing_item_versions.price; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_item_versions.price IS 'VND, whole number: unit price of equipment, or price of one billing cycle of software.';


--
-- Name: COLUMN marketing_item_versions.quantity; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_item_versions.quantity IS 'Equipment only: number of units.';


--
-- Name: COLUMN marketing_item_versions.depreciation_years; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_item_versions.depreciation_years IS 'Equipment only: years of straight-line depreciation, multiples of 0.5.';


--
-- Name: COLUMN marketing_item_versions.is_used_in_shoot; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_item_versions.is_used_in_shoot IS 'Equipment only: used in shooting sessions.';


--
-- Name: COLUMN marketing_item_versions.billing_cycle; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_item_versions.billing_cycle IS 'Software only: month or year.';


--
-- Name: marketing_item_versions_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.marketing_item_versions ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.marketing_item_versions_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: marketing_items; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.marketing_items (
    id bigint NOT NULL,
    company_id uuid NOT NULL,
    item_kind text NOT NULL,
    removed_month date,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_by uuid,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_marketing_items_item_kind CHECK ((item_kind = ANY (ARRAY['equipment'::text, 'software'::text]))),
    CONSTRAINT ck_marketing_items_removed_month CHECK ((EXTRACT(day FROM removed_month) = (1)::numeric))
);


--
-- Name: TABLE marketing_items; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.marketing_items IS 'Equipment and software of the Marketing department; details per month in marketing_item_versions.';


--
-- Name: COLUMN marketing_items.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_items.id IS 'Primary key (identity).';


--
-- Name: COLUMN marketing_items.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_items.company_id IS 'Owner company (companies.id).';


--
-- Name: COLUMN marketing_items.item_kind; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_items.item_kind IS 'equipment (depreciated) or software (subscription).';


--
-- Name: COLUMN marketing_items.removed_month; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_items.removed_month IS 'First day of the month (Vietnam time) from which the item no longer counts; NULL = still in use.';


--
-- Name: COLUMN marketing_items.created_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_items.created_by IS 'users.id of the creator; NULL when the account was deleted.';


--
-- Name: COLUMN marketing_items.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_items.created_at IS 'When the item was added.';


--
-- Name: COLUMN marketing_items.updated_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_items.updated_by IS 'users.id of the last editor; NULL when the account was deleted.';


--
-- Name: COLUMN marketing_items.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_items.updated_at IS 'Last change of the item or any of its versions; used to detect concurrent edits.';


--
-- Name: marketing_items_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.marketing_items ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.marketing_items_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: marketing_pages; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.marketing_pages (
    id bigint NOT NULL,
    company_id uuid NOT NULL,
    page_key text NOT NULL,
    page_name text NOT NULL,
    team_key text NOT NULL,
    page_code text NOT NULL,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_marketing_pages_page_code CHECK (((char_length(page_code) >= 1) AND (char_length(page_code) <= 10))),
    CONSTRAINT ck_marketing_pages_page_key CHECK ((page_key <> ''::text)),
    CONSTRAINT ck_marketing_pages_page_name CHECK (((btrim(page_name) <> ''::text) AND (char_length(page_name) <= 60))),
    CONSTRAINT ck_marketing_pages_team_key CHECK ((team_key = ANY (ARRAY['BRANDS'::text, 'THAU'::text])))
);


--
-- Name: TABLE marketing_pages; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.marketing_pages IS 'Social pages a company assigns marketing tasks to.';


--
-- Name: COLUMN marketing_pages.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_pages.id IS 'Primary key (identity), also the display order.';


--
-- Name: COLUMN marketing_pages.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_pages.company_id IS 'Owner company (companies.id).';


--
-- Name: COLUMN marketing_pages.page_key; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_pages.page_key IS 'Stable key stored in marketing_tasks.page_key; never changes.';


--
-- Name: COLUMN marketing_pages.page_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_pages.page_name IS 'Display name, unique per company ignoring case, at most 60 characters.';


--
-- Name: COLUMN marketing_pages.team_key; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_pages.team_key IS 'Team that runs the page: BRANDS or THAU.';


--
-- Name: COLUMN marketing_pages.page_code; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_pages.page_code IS 'Short code used in task titles, e.g. D.F.';


--
-- Name: COLUMN marketing_pages.created_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_pages.created_by IS 'users.id of the person who added the page; NULL for seeded rows or when the account was deleted.';


--
-- Name: COLUMN marketing_pages.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_pages.created_at IS 'When the page was added.';


--
-- Name: marketing_pages_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.marketing_pages ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.marketing_pages_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: marketing_salaries; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.marketing_salaries (
    id bigint NOT NULL,
    staff_id bigint NOT NULL,
    effective_month date NOT NULL,
    pay_kind text NOT NULL,
    amount numeric(12,0),
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_marketing_salaries_amount CHECK (((amount >= (0)::numeric) AND (amount <= ('10000000000'::bigint)::numeric))),
    CONSTRAINT ck_marketing_salaries_effective_month CHECK ((EXTRACT(day FROM effective_month) = (1)::numeric)),
    CONSTRAINT ck_marketing_salaries_pay_kind CHECK ((pay_kind = ANY (ARRAY['month'::text, 'job'::text])))
);


--
-- Name: TABLE marketing_salaries; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.marketing_salaries IS 'Pay of Marketing staff, append-only: one row per change. The value of month M is the latest row (by effective_month, then id) with effective_month <= M.';


--
-- Name: COLUMN marketing_salaries.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_salaries.id IS 'Primary key (identity), also the order of changes of the same month.';


--
-- Name: COLUMN marketing_salaries.staff_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_salaries.staff_id IS 'Staff row (marketing_staff.id); the company of the pay is the company of that row.';


--
-- Name: COLUMN marketing_salaries.effective_month; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_salaries.effective_month IS 'First day of the month (Vietnam time) the amount starts to apply.';


--
-- Name: COLUMN marketing_salaries.pay_kind; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_salaries.pay_kind IS 'month = monthly salary, job = price per job (position ctv).';


--
-- Name: COLUMN marketing_salaries.amount; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_salaries.amount IS 'VND, whole number; 0 = no pay; NULL = not entered (e.g. after the pay kind changed).';


--
-- Name: COLUMN marketing_salaries.created_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_salaries.created_by IS 'users.id of the person who made the change; NULL when the account was deleted.';


--
-- Name: COLUMN marketing_salaries.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_salaries.created_at IS 'When the change was made.';


--
-- Name: marketing_salaries_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.marketing_salaries ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.marketing_salaries_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: marketing_staff; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.marketing_staff (
    id bigint NOT NULL,
    company_id uuid NOT NULL,
    user_id uuid,
    staff_name text NOT NULL,
    position_key text,
    team_key text,
    status text DEFAULT 'work'::text NOT NULL,
    trial_end_date date,
    left_date date,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_by uuid,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_marketing_staff_ads_team CHECK (((NOT (position_key IS DISTINCT FROM 'ads'::text)) = (NOT (team_key IS DISTINCT FROM 'ADS'::text)))),
    CONSTRAINT ck_marketing_staff_left_date CHECK (((left_date IS NOT NULL) = (status = 'left'::text))),
    CONSTRAINT ck_marketing_staff_position_key CHECK ((position_key <> ''::text)),
    CONSTRAINT ck_marketing_staff_staff_name CHECK ((btrim(staff_name) <> ''::text)),
    CONSTRAINT ck_marketing_staff_status CHECK ((status = ANY (ARRAY['work'::text, 'trial'::text, 'left'::text]))),
    CONSTRAINT ck_marketing_staff_team_key CHECK ((team_key = ANY (ARRAY['BRANDS'::text, 'THAU'::text, 'ALL'::text, 'ADS'::text]))),
    CONSTRAINT ck_marketing_staff_trial_end_date CHECK (((trial_end_date IS NULL) OR (status = 'trial'::text)))
);


--
-- Name: TABLE marketing_staff; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.marketing_staff IS 'Marketing department staff of a company: position, team and working status. Independent from accounts status and HR records.';


--
-- Name: COLUMN marketing_staff.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_staff.id IS 'Primary key (identity), also the display order of people without an account.';


--
-- Name: COLUMN marketing_staff.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_staff.company_id IS 'Owner company (companies.id).';


--
-- Name: COLUMN marketing_staff.user_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_staff.user_id IS 'Account of the person (users.id); NULL for people without an account or when the account was deleted.';


--
-- Name: COLUMN marketing_staff.staff_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_staff.staff_name IS 'Full name; for accounts it is a snapshot, the current name comes from users.';


--
-- Name: COLUMN marketing_staff.position_key; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_staff.position_key IS 'Position key defined in code (content, media, ads, ctv, head...); NULL = not assigned yet.';


--
-- Name: COLUMN marketing_staff.team_key; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_staff.team_key IS 'BRANDS, THAU, ALL (both teams) or ADS (only and always for position ads); NULL = not assigned yet.';


--
-- Name: COLUMN marketing_staff.status; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_staff.status IS 'work, trial or left. Does not lock the account.';


--
-- Name: COLUMN marketing_staff.trial_end_date; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_staff.trial_end_date IS 'Expected end of the trial period; only when status = trial, may be NULL.';


--
-- Name: COLUMN marketing_staff.left_date; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_staff.left_date IS 'First day the person no longer works; required when status = left.';


--
-- Name: COLUMN marketing_staff.created_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_staff.created_by IS 'users.id of the person who added the row; NULL when the account was deleted.';


--
-- Name: COLUMN marketing_staff.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_staff.created_at IS 'When the row was added.';


--
-- Name: COLUMN marketing_staff.updated_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_staff.updated_by IS 'users.id of the last editor; NULL when the account was deleted.';


--
-- Name: COLUMN marketing_staff.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_staff.updated_at IS 'Last change, compared on save to detect concurrent edits.';


--
-- Name: marketing_staff_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.marketing_staff ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.marketing_staff_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: marketing_standard_hours; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.marketing_standard_hours (
    id bigint NOT NULL,
    company_id uuid NOT NULL,
    type_key text NOT NULL,
    standard_hours numeric(5,1) NOT NULL,
    updated_by uuid,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_marketing_standard_hours_standard_hours CHECK ((((standard_hours >= (0)::numeric) AND (standard_hours <= (1000)::numeric)) AND ((standard_hours * (2)::numeric) = trunc((standard_hours * (2)::numeric))))),
    CONSTRAINT ck_marketing_standard_hours_type_key CHECK ((type_key = ANY (ARRAY['post'::text, 'video'::text, 'long'::text, 'quay'::text])))
);


--
-- Name: TABLE marketing_standard_hours; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.marketing_standard_hours IS 'Standard hours per task type of a company, one set for all months; types without a row use the defaults kept in code.';


--
-- Name: COLUMN marketing_standard_hours.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_standard_hours.id IS 'Primary key (identity).';


--
-- Name: COLUMN marketing_standard_hours.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_standard_hours.company_id IS 'Owner company (companies.id).';


--
-- Name: COLUMN marketing_standard_hours.type_key; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_standard_hours.type_key IS 'post, video, long or quay (shooting session).';


--
-- Name: COLUMN marketing_standard_hours.standard_hours; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_standard_hours.standard_hours IS '0 to 1000, multiples of 0.5.';


--
-- Name: COLUMN marketing_standard_hours.updated_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_standard_hours.updated_by IS 'users.id of the last editor; NULL when the account was deleted.';


--
-- Name: COLUMN marketing_standard_hours.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_standard_hours.updated_at IS 'Last change.';


--
-- Name: marketing_standard_hours_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.marketing_standard_hours ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.marketing_standard_hours_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: marketing_targets; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.marketing_targets (
    id bigint NOT NULL,
    company_id uuid NOT NULL,
    target_kind text NOT NULL,
    subject_key text DEFAULT ''::text NOT NULL,
    type_key text DEFAULT ''::text NOT NULL,
    effective_month date NOT NULL,
    target_value numeric(5,1) NOT NULL,
    updated_by uuid,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_marketing_targets_effective_month CHECK ((EXTRACT(day FROM effective_month) = (1)::numeric)),
    CONSTRAINT ck_marketing_targets_keys CHECK ((((subject_key <> ''::text) = (target_kind = ANY (ARRAY['page_kpi'::text, 'team_shoot'::text]))) AND ((type_key <> ''::text) = (target_kind = ANY (ARRAY['page_kpi'::text, 'points'::text]))))),
    CONSTRAINT ck_marketing_targets_target_kind CHECK ((target_kind = ANY (ARRAY['page_kpi'::text, 'team_shoot'::text, 'points'::text]))),
    CONSTRAINT ck_marketing_targets_target_value CHECK ((((target_value >= (0)::numeric) AND (target_value <= (1000)::numeric)) AND
CASE
    WHEN (target_kind = 'points'::text) THEN ((target_value * (2)::numeric) = trunc((target_value * (2)::numeric)))
    ELSE (target_value = trunc(target_value))
END))
);


--
-- Name: TABLE marketing_targets; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.marketing_targets IS 'Monthly KPI and conversion points of the Marketing department, one row per cell and month of change. A value applies from its month until the next row of the same cell; before the first row the defaults kept in code apply.';


--
-- Name: COLUMN marketing_targets.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_targets.id IS 'Primary key (identity).';


--
-- Name: COLUMN marketing_targets.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_targets.company_id IS 'Owner company (companies.id).';


--
-- Name: COLUMN marketing_targets.target_kind; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_targets.target_kind IS 'page_kpi (tasks per month of a page), team_shoot (shooting sessions per month of a team) or points (conversion points of a task type).';


--
-- Name: COLUMN marketing_targets.subject_key; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_targets.subject_key IS 'Page key (soft reference to marketing_pages.page_key of the same company, pages are never deleted) or team key; empty for points.';


--
-- Name: COLUMN marketing_targets.type_key; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_targets.type_key IS 'Built-in task type: post, video, long; empty for team_shoot.';


--
-- Name: COLUMN marketing_targets.effective_month; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_targets.effective_month IS 'First day of the month (Vietnam time) the value starts to apply.';


--
-- Name: COLUMN marketing_targets.target_value; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_targets.target_value IS '0 to 1000. KPI is a whole number, 0 = no KPI; points are multiples of 0.5.';


--
-- Name: COLUMN marketing_targets.updated_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_targets.updated_by IS 'users.id of the last editor; NULL when the account was deleted.';


--
-- Name: COLUMN marketing_targets.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_targets.updated_at IS 'Last change.';


--
-- Name: marketing_targets_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.marketing_targets ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.marketing_targets_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: marketing_task_comments; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.marketing_task_comments (
    id bigint NOT NULL,
    task_id bigint NOT NULL,
    author_id uuid,
    author_name text NOT NULL,
    body text NOT NULL,
    mention_labels jsonb DEFAULT '[]'::jsonb NOT NULL,
    created_at timestamp with time zone NOT NULL,
    CONSTRAINT ck_marketing_task_comments_author_name CHECK ((author_name <> ''::text)),
    CONSTRAINT ck_marketing_task_comments_body CHECK (((char_length(body) >= 1) AND (char_length(body) <= 2000))),
    CONSTRAINT ck_marketing_task_comments_mention_labels CHECK ((jsonb_typeof(mention_labels) = 'array'::text))
);


--
-- Name: TABLE marketing_task_comments; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.marketing_task_comments IS 'Discussion of a marketing task, one immutable row per message. Company = company of the parent task.';


--
-- Name: COLUMN marketing_task_comments.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_comments.id IS 'Primary key (identity), also the display order.';


--
-- Name: COLUMN marketing_task_comments.task_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_comments.task_id IS 'Parent task (marketing_tasks.id); deleting the task deletes its comments.';


--
-- Name: COLUMN marketing_task_comments.author_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_comments.author_id IS 'Account that wrote the message (users.id); NULL when the account was deleted.';


--
-- Name: COLUMN marketing_task_comments.author_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_comments.author_name IS 'Display name snapshot of the author, kept after the account is deleted.';


--
-- Name: COLUMN marketing_task_comments.body; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_comments.body IS 'Plain text message, 1 to 2000 characters, line breaks kept.';


--
-- Name: COLUMN marketing_task_comments.mention_labels; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_comments.mention_labels IS 'Array read and written as a whole: the @name fragments of body that matched an account, used for highlighting only.';


--
-- Name: COLUMN marketing_task_comments.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_comments.created_at IS 'When the message was sent (server time).';


--
-- Name: marketing_task_comments_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.marketing_task_comments ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.marketing_task_comments_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: marketing_task_costs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.marketing_task_costs (
    id bigint NOT NULL,
    task_id bigint NOT NULL,
    cost_label text NOT NULL,
    amount numeric(12,0) NOT NULL,
    created_by uuid,
    created_by_name text NOT NULL,
    created_at timestamp with time zone NOT NULL,
    CONSTRAINT ck_marketing_task_costs_amount CHECK (((amount >= (1)::numeric) AND (amount <= ('10000000000'::bigint)::numeric))),
    CONSTRAINT ck_marketing_task_costs_cost_label CHECK (((char_length(cost_label) >= 1) AND (char_length(cost_label) <= 60))),
    CONSTRAINT ck_marketing_task_costs_created_by_name CHECK ((created_by_name <> ''::text))
);


--
-- Name: TABLE marketing_task_costs; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.marketing_task_costs IS 'Extra costs of a marketing task, one immutable row per cost. Company = company of the parent task.';


--
-- Name: COLUMN marketing_task_costs.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_costs.id IS 'Primary key (identity), also the display order.';


--
-- Name: COLUMN marketing_task_costs.task_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_costs.task_id IS 'Parent task (marketing_tasks.id); hard-deleting the task deletes its costs.';


--
-- Name: COLUMN marketing_task_costs.cost_label; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_costs.cost_label IS 'Vietnamese name of the cost, one of the fixed list costLabels in the marketing module.';


--
-- Name: COLUMN marketing_task_costs.amount; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_costs.amount IS 'VND, whole number, 1 to 10 billion.';


--
-- Name: COLUMN marketing_task_costs.created_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_costs.created_by IS 'Account that added the cost (users.id); NULL when the account was deleted.';


--
-- Name: COLUMN marketing_task_costs.created_by_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_costs.created_by_name IS 'Display name snapshot of the person who added it, kept after the account is deleted.';


--
-- Name: COLUMN marketing_task_costs.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_costs.created_at IS 'When the cost was added (server time).';


--
-- Name: marketing_task_costs_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.marketing_task_costs ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.marketing_task_costs_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: marketing_task_events; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.marketing_task_events (
    id bigint NOT NULL,
    task_id bigint NOT NULL,
    actor_id uuid,
    actor_name text NOT NULL,
    summary text NOT NULL,
    created_at timestamp with time zone NOT NULL,
    CONSTRAINT ck_marketing_task_events_actor_name CHECK ((actor_name <> ''::text)),
    CONSTRAINT ck_marketing_task_events_summary CHECK (((char_length(summary) >= 1) AND (char_length(summary) <= 2000)))
);


--
-- Name: TABLE marketing_task_events; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.marketing_task_events IS 'Activity history of a marketing task, one immutable row per action. Company = company of the parent task.';


--
-- Name: COLUMN marketing_task_events.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_events.id IS 'Primary key (identity), also the time order.';


--
-- Name: COLUMN marketing_task_events.task_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_events.task_id IS 'Parent task (marketing_tasks.id); hard-deleting the task deletes its history.';


--
-- Name: COLUMN marketing_task_events.actor_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_events.actor_id IS 'Account that did the action (users.id); NULL when the account was deleted.';


--
-- Name: COLUMN marketing_task_events.actor_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_events.actor_name IS 'Display name snapshot of the actor, kept after the account is deleted.';


--
-- Name: COLUMN marketing_task_events.summary; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_events.summary IS 'Vietnamese sentence written at the time of the action, with old and new values, without the actor name.';


--
-- Name: COLUMN marketing_task_events.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_events.created_at IS 'When the action happened (server time).';


--
-- Name: marketing_task_events_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.marketing_task_events ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.marketing_task_events_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: marketing_task_members; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.marketing_task_members (
    id bigint NOT NULL,
    task_id bigint NOT NULL,
    user_id uuid,
    user_name text NOT NULL,
    member_role text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    staff_id bigint,
    CONSTRAINT ck_marketing_task_members_member_role CHECK ((member_role = ANY (ARRAY['doer'::text, 'content'::text]))),
    CONSTRAINT ck_marketing_task_members_one_person CHECK (((user_id IS NULL) OR (staff_id IS NULL))),
    CONSTRAINT ck_marketing_task_members_user_name CHECK ((user_name <> ''::text))
);


--
-- Name: TABLE marketing_task_members; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.marketing_task_members IS 'People of a marketing task: doers and the content writer. Company = company of the parent task.';


--
-- Name: COLUMN marketing_task_members.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_members.id IS 'Primary key (identity).';


--
-- Name: COLUMN marketing_task_members.task_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_members.task_id IS 'Parent task (marketing_tasks.id); deleting the task deletes its members.';


--
-- Name: COLUMN marketing_task_members.user_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_members.user_id IS 'Assigned account (users.id); NULL for people without an account (see staff_id) or when the account was deleted.';


--
-- Name: COLUMN marketing_task_members.user_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_members.user_name IS 'Display name snapshot at assignment time, kept after the account is deleted.';


--
-- Name: COLUMN marketing_task_members.member_role; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_members.member_role IS 'doer = does the task | content = writes the caption (at most one per task). The same account may have both.';


--
-- Name: COLUMN marketing_task_members.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_members.created_at IS 'When the person was assigned.';


--
-- Name: COLUMN marketing_task_members.staff_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_members.staff_id IS 'Staff row (marketing_staff.id) of a person without an account; NULL for accounts and for old rows whose name matched nobody.';


--
-- Name: marketing_task_members_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.marketing_task_members ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.marketing_task_members_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: marketing_task_sessions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.marketing_task_sessions (
    id bigint NOT NULL,
    task_id bigint NOT NULL,
    user_id uuid,
    user_name text NOT NULL,
    started_at timestamp with time zone NOT NULL,
    ended_at timestamp with time zone,
    CONSTRAINT ck_marketing_task_sessions_ended_at CHECK (((ended_at IS NULL) OR (ended_at >= started_at))),
    CONSTRAINT ck_marketing_task_sessions_user_name CHECK ((user_name <> ''::text))
);


--
-- Name: TABLE marketing_task_sessions; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.marketing_task_sessions IS 'Working time of a marketing task: one row per start-pause interval of one person. Company = company of the parent task.';


--
-- Name: COLUMN marketing_task_sessions.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_sessions.id IS 'Primary key (identity).';


--
-- Name: COLUMN marketing_task_sessions.task_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_sessions.task_id IS 'Parent task (marketing_tasks.id); deleting the task deletes its sessions.';


--
-- Name: COLUMN marketing_task_sessions.user_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_sessions.user_id IS 'Account that worked (users.id); NULL when the account was deleted.';


--
-- Name: COLUMN marketing_task_sessions.user_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_sessions.user_name IS 'Display name snapshot when the session started, kept after the account is deleted.';


--
-- Name: COLUMN marketing_task_sessions.started_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_sessions.started_at IS 'When the person pressed start (server time).';


--
-- Name: COLUMN marketing_task_sessions.ended_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_sessions.ended_at IS 'When the session ended (pause, another task started, or the task was submitted); NULL while running.';


--
-- Name: marketing_task_sessions_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.marketing_task_sessions ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.marketing_task_sessions_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: marketing_task_submissions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.marketing_task_submissions (
    id bigint NOT NULL,
    task_id bigint NOT NULL,
    version_no integer NOT NULL,
    caption text DEFAULT ''::text NOT NULL,
    note text DEFAULT ''::text NOT NULL,
    attachments jsonb DEFAULT '[]'::jsonb NOT NULL,
    submitted_by uuid,
    submitted_by_name text NOT NULL,
    submitted_at timestamp with time zone NOT NULL,
    decision text,
    stars smallint,
    return_reason text DEFAULT ''::text NOT NULL,
    reviewed_by uuid,
    reviewed_by_name text DEFAULT ''::text NOT NULL,
    reviewed_at timestamp with time zone,
    CONSTRAINT ck_marketing_task_submissions_attachments CHECK ((jsonb_typeof(attachments) = 'array'::text)),
    CONSTRAINT ck_marketing_task_submissions_caption CHECK ((char_length(caption) <= 10000)),
    CONSTRAINT ck_marketing_task_submissions_decision CHECK ((decision = ANY (ARRAY['approved'::text, 'returned'::text]))),
    CONSTRAINT ck_marketing_task_submissions_note CHECK ((char_length(note) <= 1000)),
    CONSTRAINT ck_marketing_task_submissions_return_reason CHECK ((char_length(return_reason) <= 1000)),
    CONSTRAINT ck_marketing_task_submissions_review CHECK (
CASE
    WHEN (decision IS NULL) THEN ((stars IS NULL) AND (return_reason = ''::text) AND (reviewed_by IS NULL) AND (reviewed_by_name = ''::text) AND (reviewed_at IS NULL))
    WHEN (decision = 'approved'::text) THEN ((stars IS NOT NULL) AND ((stars >= 1) AND (stars <= 5)) AND (return_reason = ''::text) AND (reviewed_by_name <> ''::text) AND (reviewed_at IS NOT NULL))
    ELSE ((stars IS NULL) AND (btrim(return_reason) <> ''::text) AND (reviewed_by_name <> ''::text) AND (reviewed_at IS NOT NULL))
END),
    CONSTRAINT ck_marketing_task_submissions_submitted_by_name CHECK ((submitted_by_name <> ''::text)),
    CONSTRAINT ck_marketing_task_submissions_version_no CHECK ((version_no >= 1))
);


--
-- Name: TABLE marketing_task_submissions; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.marketing_task_submissions IS 'Products submitted for approval of a marketing task, one row per version; the submitted content is never changed, only the review columns are filled once. Company = company of the parent task.';


--
-- Name: COLUMN marketing_task_submissions.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_submissions.id IS 'Primary key (identity).';


--
-- Name: COLUMN marketing_task_submissions.task_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_submissions.task_id IS 'Parent task (marketing_tasks.id); deleting the task deletes its submissions.';


--
-- Name: COLUMN marketing_task_submissions.version_no; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_submissions.version_no IS 'Version within the task: 1, 2, 3...';


--
-- Name: COLUMN marketing_task_submissions.caption; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_submissions.caption IS 'Post text ('''' when none, at most 10000 characters).';


--
-- Name: COLUMN marketing_task_submissions.note; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_submissions.note IS 'Note for the lead ('''' when none, at most 1000 characters).';


--
-- Name: COLUMN marketing_task_submissions.attachments; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_submissions.attachments IS 'Array read and written as a whole: [{kind: file | link, name, url, size (bytes or null)}], at most 20 items.';


--
-- Name: COLUMN marketing_task_submissions.submitted_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_submissions.submitted_by IS 'users.id of the person who submitted; NULL when the account was deleted.';


--
-- Name: COLUMN marketing_task_submissions.submitted_by_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_submissions.submitted_by_name IS 'Display name snapshot of the person who submitted.';


--
-- Name: COLUMN marketing_task_submissions.submitted_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_submissions.submitted_at IS 'When the version was submitted (server time).';


--
-- Name: COLUMN marketing_task_submissions.decision; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_submissions.decision IS 'Review result of this version: approved | returned; NULL while not reviewed.';


--
-- Name: COLUMN marketing_task_submissions.stars; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_submissions.stars IS 'Rating 1-5 given on approval; NULL otherwise.';


--
-- Name: COLUMN marketing_task_submissions.return_reason; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_submissions.return_reason IS 'What must be fixed (1-1000 characters) when returned; '''' otherwise.';


--
-- Name: COLUMN marketing_task_submissions.reviewed_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_submissions.reviewed_by IS 'users.id of the lead who reviewed; NULL when not reviewed or the account was deleted.';


--
-- Name: COLUMN marketing_task_submissions.reviewed_by_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_submissions.reviewed_by_name IS 'Display name snapshot of the reviewer; '''' while not reviewed.';


--
-- Name: COLUMN marketing_task_submissions.reviewed_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_submissions.reviewed_at IS 'When the version was approved or returned (server time).';


--
-- Name: marketing_task_submissions_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.marketing_task_submissions ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.marketing_task_submissions_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: marketing_task_types; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.marketing_task_types (
    id bigint NOT NULL,
    company_id uuid NOT NULL,
    type_key text NOT NULL,
    type_name text NOT NULL,
    points integer NOT NULL,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_marketing_task_types_points CHECK (((points >= 0) AND (points <= 1000))),
    CONSTRAINT ck_marketing_task_types_type_key CHECK (((type_key <> ''::text) AND (type_key <> ALL (ARRAY['post'::text, 'video'::text, 'long'::text])))),
    CONSTRAINT ck_marketing_task_types_type_name CHECK (((btrim(type_name) <> ''::text) AND (char_length(type_name) <= 60)))
);


--
-- Name: TABLE marketing_task_types; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.marketing_task_types IS 'Task types added by a company, besides the built-in post, video, long (kept in code).';


--
-- Name: COLUMN marketing_task_types.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_types.id IS 'Primary key (identity), also the display order.';


--
-- Name: COLUMN marketing_task_types.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_types.company_id IS 'Owner company (companies.id).';


--
-- Name: COLUMN marketing_task_types.type_key; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_types.type_key IS 'Stable key stored in marketing_tasks.type_key; never changes.';


--
-- Name: COLUMN marketing_task_types.type_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_types.type_name IS 'Display name, unique per company ignoring case, at most 60 characters.';


--
-- Name: COLUMN marketing_task_types.points; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_types.points IS 'Conversion points of one task of this type, 0 to 1000.';


--
-- Name: COLUMN marketing_task_types.created_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_types.created_by IS 'users.id of the person who added the type; NULL when the account was deleted.';


--
-- Name: COLUMN marketing_task_types.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_task_types.created_at IS 'When the type was added.';


--
-- Name: marketing_task_types_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.marketing_task_types ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.marketing_task_types_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: marketing_tasks; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.marketing_tasks (
    id bigint NOT NULL,
    company_id uuid NOT NULL,
    title text NOT NULL,
    page_key text NOT NULL,
    type_key text NOT NULL,
    status text DEFAULT 'todo'::text NOT NULL,
    deadline date NOT NULL,
    publish_date date,
    publish_time text DEFAULT ''::text NOT NULL,
    description text DEFAULT ''::text NOT NULL,
    created_by uuid,
    created_by_name text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    post_url text DEFAULT ''::text NOT NULL,
    posted_by uuid,
    posted_by_name text DEFAULT ''::text NOT NULL,
    posted_at timestamp with time zone,
    deleted_at timestamp with time zone,
    deleted_by uuid,
    completed_at timestamp with time zone,
    source_ref text,
    CONSTRAINT ck_marketing_tasks_completed_at CHECK (((completed_at IS NOT NULL) = (status = ANY (ARRAY['approved'::text, 'posted'::text])))),
    CONSTRAINT ck_marketing_tasks_deleted_by CHECK (((deleted_by IS NULL) OR (deleted_at IS NOT NULL))),
    CONSTRAINT ck_marketing_tasks_description CHECK ((char_length(description) <= 5000)),
    CONSTRAINT ck_marketing_tasks_page_key CHECK ((page_key <> ''::text)),
    CONSTRAINT ck_marketing_tasks_post_url CHECK ((char_length(post_url) <= 2000)),
    CONSTRAINT ck_marketing_tasks_posted CHECK (
CASE
    WHEN (status = 'posted'::text) THEN (((post_url <> ''::text) OR (source_ref IS NOT NULL)) AND (posted_by_name <> ''::text) AND (posted_at IS NOT NULL))
    ELSE ((post_url = ''::text) AND (posted_by IS NULL) AND (posted_by_name = ''::text) AND (posted_at IS NULL))
END),
    CONSTRAINT ck_marketing_tasks_publish_time CHECK (((publish_time = ''::text) OR ((publish_date IS NOT NULL) AND (publish_time ~ '^([01][0-9]|2[0-3]):[0-5][0-9]$'::text)))),
    CONSTRAINT ck_marketing_tasks_source_ref CHECK ((source_ref <> ''::text)),
    CONSTRAINT ck_marketing_tasks_status CHECK ((status = ANY (ARRAY['todo'::text, 'doing'::text, 'review'::text, 'fix'::text, 'approved'::text, 'posted'::text]))),
    CONSTRAINT ck_marketing_tasks_title CHECK (((btrim(title) <> ''::text) AND (char_length(title) <= 300))),
    CONSTRAINT ck_marketing_tasks_type_key CHECK ((type_key <> ''::text))
);


--
-- Name: TABLE marketing_tasks; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.marketing_tasks IS 'Content tasks assigned by a marketing lead to department members (Marketing page, Tasks tab).';


--
-- Name: COLUMN marketing_tasks.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_tasks.id IS 'Primary key (identity).';


--
-- Name: COLUMN marketing_tasks.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_tasks.company_id IS 'Owning company (tenant); set from the login session, never from the client.';


--
-- Name: COLUMN marketing_tasks.title; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_tasks.title IS 'Task title (1-300 characters).';


--
-- Name: COLUMN marketing_tasks.page_key; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_tasks.page_key IS 'Key of the fanpage the content is for; the list of pages is kept by the server (module marketing).';


--
-- Name: COLUMN marketing_tasks.type_key; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_tasks.type_key IS 'Key of the content type (post, video, long); the list is kept by the server (module marketing).';


--
-- Name: COLUMN marketing_tasks.status; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_tasks.status IS 'todo | doing | review (waiting for approval) | fix (returned) | approved | posted.';


--
-- Name: COLUMN marketing_tasks.deadline; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_tasks.deadline IS 'Date the product must be submitted for approval.';


--
-- Name: COLUMN marketing_tasks.publish_date; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_tasks.publish_date IS 'Planned publishing date; NULL when not planned.';


--
-- Name: COLUMN marketing_tasks.publish_time; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_tasks.publish_time IS 'Planned publishing time as HH:MM; '''' when not planned. Requires publish_date.';


--
-- Name: COLUMN marketing_tasks.description; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_tasks.description IS 'Brief ('''' when empty, at most 5000 characters).';


--
-- Name: COLUMN marketing_tasks.created_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_tasks.created_by IS 'users.id of the lead who created the task; NULL when the account was deleted.';


--
-- Name: COLUMN marketing_tasks.created_by_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_tasks.created_by_name IS 'Display name snapshot of the creator.';


--
-- Name: COLUMN marketing_tasks.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_tasks.created_at IS 'Creation time.';


--
-- Name: COLUMN marketing_tasks.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_tasks.updated_at IS 'Last change time; used as the version for optimistic concurrency.';


--
-- Name: COLUMN marketing_tasks.post_url; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_tasks.post_url IS 'Link of the published post (http/https, at most 2000 characters); '''' until status is posted.';


--
-- Name: COLUMN marketing_tasks.posted_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_tasks.posted_by IS 'users.id of the person who marked the task as posted; NULL when not posted or the account was deleted.';


--
-- Name: COLUMN marketing_tasks.posted_by_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_tasks.posted_by_name IS 'Display name snapshot of the person who marked the task as posted.';


--
-- Name: COLUMN marketing_tasks.posted_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_tasks.posted_at IS 'When the task was marked as posted (server time).';


--
-- Name: COLUMN marketing_tasks.deleted_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_tasks.deleted_at IS 'When a lead deleted the task; NULL = live. Deleted tasks are hidden everywhere and kept for undo.';


--
-- Name: COLUMN marketing_tasks.deleted_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_tasks.deleted_by IS 'users.id of the person who deleted the task; NULL when live or when the account was deleted.';


--
-- Name: COLUMN marketing_tasks.completed_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_tasks.completed_at IS 'Completion time used by performance figures: when the latest version was submitted, or when a lead moved a task without submissions to approved / posted. Set only while status is approved or posted.';


--
-- Name: COLUMN marketing_tasks.source_ref; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_tasks.source_ref IS 'Id of the task in the system it was imported from (lark:<id>), NULL for tasks created in the app. Only imported tasks may be posted without a link.';


--
-- Name: marketing_tasks_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.marketing_tasks ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.marketing_tasks_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: marketing_team_writers; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.marketing_team_writers (
    id bigint NOT NULL,
    company_id uuid NOT NULL,
    team_key text NOT NULL,
    user_id uuid NOT NULL,
    updated_by uuid,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_marketing_team_writers_team_key CHECK ((team_key = ANY (ARRAY['BRANDS'::text, 'THAU'::text])))
);


--
-- Name: TABLE marketing_team_writers; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.marketing_team_writers IS 'Content writer of each Marketing team: tasks created for a page of the team get this account as content writer.';


--
-- Name: COLUMN marketing_team_writers.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_team_writers.id IS 'Primary key (identity).';


--
-- Name: COLUMN marketing_team_writers.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_team_writers.company_id IS 'Owner company (companies.id).';


--
-- Name: COLUMN marketing_team_writers.team_key; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_team_writers.team_key IS 'BRANDS or THAU, the team of a page (marketing_pages.team_key).';


--
-- Name: COLUMN marketing_team_writers.user_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_team_writers.user_id IS 'users.id of the content writer; the row is removed with the account.';


--
-- Name: COLUMN marketing_team_writers.updated_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_team_writers.updated_by IS 'users.id of the last editor; NULL when the account was deleted.';


--
-- Name: COLUMN marketing_team_writers.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.marketing_team_writers.updated_at IS 'Last change.';


--
-- Name: marketing_team_writers_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.marketing_team_writers ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.marketing_team_writers_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: notifications; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.notifications (
    id bigint NOT NULL,
    user_id uuid,
    kind text,
    title text,
    body text,
    ref_id text,
    is_read boolean DEFAULT false NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    company_id uuid
);


--
-- Name: COLUMN notifications.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.notifications.id IS 'Notification primary key (identity)';


--
-- Name: COLUMN notifications.user_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.notifications.user_id IS 'Recipient user';


--
-- Name: COLUMN notifications.kind; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.notifications.kind IS 'Notification kind (delete_request, delete_approved, delete_rejected, purchase_request, purchase_approved, purchase_rejected, de_xuat, de_xuat_approved, de_xuat_rejected)';


--
-- Name: COLUMN notifications.title; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.notifications.title IS 'Short title shown in the notification list';


--
-- Name: COLUMN notifications.body; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.notifications.body IS 'Notification message text';


--
-- Name: COLUMN notifications.ref_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.notifications.ref_id IS 'Polymorphic text reference by kind: delete_requests.id, purchase_orders.order_code or purchase_proposals.proposal_code. No FK by design.';


--
-- Name: COLUMN notifications.is_read; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.notifications.is_read IS 'Whether the recipient has read the notification';


--
-- Name: COLUMN notifications.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.notifications.created_at IS 'When the notification was created';


--
-- Name: COLUMN notifications.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.notifications.company_id IS 'Company the notification belongs to (tenant scope)';


--
-- Name: notifications_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.notifications ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.notifications_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: paint_colors; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.paint_colors (
    id bigint NOT NULL,
    company_id uuid NOT NULL,
    brand text NOT NULL,
    code text NOT NULL,
    effect text,
    name text,
    original_name text,
    r integer,
    g integer,
    b integer,
    hex text,
    c numeric,
    m numeric,
    y numeric,
    k numeric,
    status text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_paint_colors_brand CHECK ((brand <> ''::text)),
    CONSTRAINT ck_paint_colors_cmyk CHECK ((((c >= (0)::numeric) AND (c <= (1)::numeric)) AND ((m >= (0)::numeric) AND (m <= (1)::numeric)) AND ((y >= (0)::numeric) AND (y <= (1)::numeric)) AND ((k >= (0)::numeric) AND (k <= (1)::numeric)))),
    CONSTRAINT ck_paint_colors_code CHECK ((code <> ''::text)),
    CONSTRAINT ck_paint_colors_hex CHECK ((hex ~ '^[0-9A-F]{6}$'::text)),
    CONSTRAINT ck_paint_colors_rgb CHECK ((((r >= 0) AND (r <= 255)) AND ((g >= 0) AND (g <= 255)) AND ((b >= 0) AND (b <= 255)))),
    CONSTRAINT ck_paint_colors_rgb_hex CHECK ((((hex IS NULL) = (r IS NULL)) AND ((hex IS NULL) = (g IS NULL)) AND ((hex IS NULL) = (b IS NULL))))
);


--
-- Name: TABLE paint_colors; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.paint_colors IS 'Paint colour palette of a brand (e.g. Dulux) for the colour picker in take-off (tenant-owned root table).';


--
-- Name: COLUMN paint_colors.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.paint_colors.id IS 'Primary key.';


--
-- Name: COLUMN paint_colors.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.paint_colors.company_id IS 'Owning company; set from the login session, never from the client.';


--
-- Name: COLUMN paint_colors.brand; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.paint_colors.brand IS 'Paint brand (e.g. Dulux); an import replaces every colour of that brand for the company.';


--
-- Name: COLUMN paint_colors.code; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.paint_colors.code IS 'Colour code of the brand (e.g. 00YY 41/475); not unique: the same code can have several RGB values or effects.';


--
-- Name: COLUMN paint_colors.effect; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.paint_colors.effect IS 'Finish / effect as given by the source (Thường, LINEN, MARBLE, METALLIC SILVER, METALLIC GOLD); null = not given.';


--
-- Name: COLUMN paint_colors.name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.paint_colors.name IS 'Colour name shown in the picker; null = not given.';


--
-- Name: COLUMN paint_colors.original_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.paint_colors.original_name IS 'Name as written in the source file (may include the effect, e.g. LINEN KHAKI).';


--
-- Name: COLUMN paint_colors.r; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.paint_colors.r IS 'Red 0-255; null when the source has no RGB (then g, b, hex are null too).';


--
-- Name: COLUMN paint_colors.g; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.paint_colors.g IS 'Green 0-255; null when the source has no RGB.';


--
-- Name: COLUMN paint_colors.b; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.paint_colors.b IS 'Blue 0-255; null when the source has no RGB.';


--
-- Name: COLUMN paint_colors.hex; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.paint_colors.hex IS 'RGB as 6 upper-case hex digits without #, matches r, g, b; null when the source has no RGB.';


--
-- Name: COLUMN paint_colors.c; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.paint_colors.c IS 'Cyan 0-1 as given by the source (not recomputed).';


--
-- Name: COLUMN paint_colors.m; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.paint_colors.m IS 'Magenta 0-1 as given by the source.';


--
-- Name: COLUMN paint_colors.y; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.paint_colors.y IS 'Yellow 0-1 as given by the source.';


--
-- Name: COLUMN paint_colors.k; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.paint_colors.k IS 'Black (key) 0-1 as given by the source.';


--
-- Name: COLUMN paint_colors.status; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.paint_colors.status IS 'Data quality note from the source, free text (e.g. "Mã trùng, RGB khác", "Thiếu RGB"); null = fine.';


--
-- Name: COLUMN paint_colors.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.paint_colors.created_at IS 'Import time.';


--
-- Name: paint_colors_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.paint_colors ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.paint_colors_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: platform_mod_companies; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.platform_mod_companies (
    id bigint NOT NULL,
    user_id uuid NOT NULL,
    company_id uuid NOT NULL,
    created_by text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: TABLE platform_mod_companies; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.platform_mod_companies IS 'Companies a platform moderator (users.is_platform_mod) is assigned to. Managed by super admins only; ignored when users.has_all_companies is true.';


--
-- Name: COLUMN platform_mod_companies.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.platform_mod_companies.id IS 'Primary key.';


--
-- Name: COLUMN platform_mod_companies.user_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.platform_mod_companies.user_id IS 'Platform moderator account.';


--
-- Name: COLUMN platform_mod_companies.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.platform_mod_companies.company_id IS 'Company the moderator may work in.';


--
-- Name: COLUMN platform_mod_companies.created_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.platform_mod_companies.created_by IS 'Username of the super admin who assigned the company.';


--
-- Name: COLUMN platform_mod_companies.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.platform_mod_companies.created_at IS 'Assignment time.';


--
-- Name: platform_mod_companies_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.platform_mod_companies ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.platform_mod_companies_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: product_door_specs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.product_door_specs (
    product_id bigint NOT NULL,
    leaf_core_material text,
    frame_system text,
    opening_type text,
    wall_opening_size text,
    leaf_thickness text,
    wall_thickness_range text,
    technical_gap text,
    material_standard text,
    door_accessory_type text,
    load_rating text,
    applicable_leaf_thickness text,
    max_opening_angle text,
    open_close_cycles text
);


--
-- Name: TABLE product_door_specs; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.product_door_specs IS 'Interior door (Cửa nội thất, sector cua) specifications of a product (1-1 with products; row exists only when at least one value is set).';


--
-- Name: COLUMN product_door_specs.product_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_door_specs.product_id IS 'Product (products.id); row deleted with the product.';


--
-- Name: COLUMN product_door_specs.leaf_core_material; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_door_specs.leaf_core_material IS 'Door spec: door leaf core material, e.g. MDF lõi xanh chống ẩm (code: cot_canh)';


--
-- Name: COLUMN product_door_specs.frame_system; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_door_specs.frame_system IS 'Door spec: frame system, e.g. Khung nhôm định hình âm tường 6063-T5 (code: khung_bao)';


--
-- Name: COLUMN product_door_specs.opening_type; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_door_specs.opening_type IS 'Door spec: opening type, e.g. Mở quay vào trong (Push) (code: kieu_mo)';


--
-- Name: COLUMN product_door_specs.wall_opening_size; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_door_specs.wall_opening_size IS 'Door spec: rough wall opening size W x H, free text (code: kt_o_cho)';


--
-- Name: COLUMN product_door_specs.leaf_thickness; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_door_specs.leaf_thickness IS 'Door spec: door leaf thickness, free text e.g. 45mm (code: day_canh)';


--
-- Name: COLUMN product_door_specs.wall_thickness_range; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_door_specs.wall_thickness_range IS 'Door spec: applicable wall thickness, e.g. Tường 100mm - 200mm (code: day_tuong)';


--
-- Name: COLUMN product_door_specs.technical_gap; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_door_specs.technical_gap IS 'Door spec: technical clearance gaps, free text (code: khe_ho)';


--
-- Name: COLUMN product_door_specs.material_standard; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_door_specs.material_standard IS 'Door spec: material standard, e.g. Chuẩn E1 An Cường (code: tieu_chuan_vl)';


--
-- Name: COLUMN product_door_specs.door_accessory_type; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_door_specs.door_accessory_type IS 'Door accessory spec: accessory type, e.g. Bản lề âm 3D (code: loai_pk_cua)';


--
-- Name: COLUMN product_door_specs.load_rating; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_door_specs.load_rating IS 'Door accessory spec: load rating / key parameter, free text (code: tai_trong)';


--
-- Name: COLUMN product_door_specs.applicable_leaf_thickness; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_door_specs.applicable_leaf_thickness IS 'Door accessory spec: applicable door leaf thickness, free text (code: day_canh_ad)';


--
-- Name: COLUMN product_door_specs.max_opening_angle; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_door_specs.max_opening_angle IS 'Door accessory spec: maximum opening angle, e.g. 180° (code: goc_mo)';


--
-- Name: COLUMN product_door_specs.open_close_cycles; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_door_specs.open_close_cycles IS 'Door accessory spec: open / close durability, free text e.g. 200.000 lần (code: do_ben_mo)';


--
-- Name: product_hvac_specs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.product_hvac_specs (
    product_id bigint NOT NULL,
    unit_type text,
    cooling_capacity_kw text,
    capacity_hp text,
    capacity_btu text,
    operation_mode text,
    compressor_type text,
    refrigerant text,
    hvac_power_supply text,
    origin_country text,
    power_input_kw text,
    energy_efficiency text,
    energy_label text,
    airflow_m3h text,
    indoor_noise_db text,
    outdoor_noise_db text,
    cooling_area text,
    air_filtration text,
    hvac_control_type text,
    liquid_pipe text,
    gas_pipe text,
    max_pipe_length_m text,
    max_height_diff_m text,
    drain_pipe text,
    power_cable text,
    control_cable text,
    panel_model text,
    max_indoor_units text,
    refrigerant_charge text,
    indoor_unit_dimensions text,
    indoor_unit_weight_kg text,
    outdoor_unit_dimensions text,
    outdoor_unit_weight_kg text,
    panel_cutout_size text,
    installation_location text,
    outdoor_bracket text,
    min_clearance text,
    installation_note text,
    material_spec text
);


--
-- Name: TABLE product_hvac_specs; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.product_hvac_specs IS 'HVAC (Điện lạnh) specifications of a product: air conditioners, installation materials, ventilation (1-1 with products; row exists only when at least one value is set).';


--
-- Name: COLUMN product_hvac_specs.product_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_hvac_specs.product_id IS 'Product (products.id); row deleted with the product.';


--
-- Name: COLUMN product_hvac_specs.unit_type; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_hvac_specs.unit_type IS 'HVAC spec (code: loai_may)';


--
-- Name: COLUMN product_hvac_specs.cooling_capacity_kw; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_hvac_specs.cooling_capacity_kw IS 'HVAC spec (code: cs_lanh_kw)';


--
-- Name: COLUMN product_hvac_specs.capacity_hp; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_hvac_specs.capacity_hp IS 'HVAC spec (code: cs_hp)';


--
-- Name: COLUMN product_hvac_specs.capacity_btu; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_hvac_specs.capacity_btu IS 'HVAC spec (code: cs_btu)';


--
-- Name: COLUMN product_hvac_specs.operation_mode; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_hvac_specs.operation_mode IS 'HVAC spec (code: che_do_van_hanh)';


--
-- Name: COLUMN product_hvac_specs.compressor_type; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_hvac_specs.compressor_type IS 'HVAC spec (code: may_nen)';


--
-- Name: COLUMN product_hvac_specs.refrigerant; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_hvac_specs.refrigerant IS 'HVAC spec (code: moi_chat_lanh)';


--
-- Name: COLUMN product_hvac_specs.hvac_power_supply; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_hvac_specs.hvac_power_supply IS 'HVAC spec (code: dien_nguon_dl)';


--
-- Name: COLUMN product_hvac_specs.origin_country; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_hvac_specs.origin_country IS 'HVAC spec (code: xuat_xu)';


--
-- Name: COLUMN product_hvac_specs.power_input_kw; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_hvac_specs.power_input_kw IS 'HVAC spec (code: cs_dien_kw)';


--
-- Name: COLUMN product_hvac_specs.energy_efficiency; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_hvac_specs.energy_efficiency IS 'HVAC spec (code: hieu_suat_nl)';


--
-- Name: COLUMN product_hvac_specs.energy_label; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_hvac_specs.energy_label IS 'HVAC spec (code: nhan_nang_luong)';


--
-- Name: COLUMN product_hvac_specs.airflow_m3h; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_hvac_specs.airflow_m3h IS 'HVAC spec (code: luu_luong_gio)';


--
-- Name: COLUMN product_hvac_specs.indoor_noise_db; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_hvac_specs.indoor_noise_db IS 'HVAC spec (code: do_on_dan_lanh)';


--
-- Name: COLUMN product_hvac_specs.outdoor_noise_db; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_hvac_specs.outdoor_noise_db IS 'HVAC spec (code: do_on_dan_nong)';


--
-- Name: COLUMN product_hvac_specs.cooling_area; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_hvac_specs.cooling_area IS 'HVAC spec (code: pham_vi_lam_lanh)';


--
-- Name: COLUMN product_hvac_specs.air_filtration; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_hvac_specs.air_filtration IS 'HVAC spec (code: loc_khi)';


--
-- Name: COLUMN product_hvac_specs.hvac_control_type; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_hvac_specs.hvac_control_type IS 'HVAC spec (code: dk_dieu_hoa)';


--
-- Name: COLUMN product_hvac_specs.liquid_pipe; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_hvac_specs.liquid_pipe IS 'HVAC spec (code: ong_long)';


--
-- Name: COLUMN product_hvac_specs.gas_pipe; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_hvac_specs.gas_pipe IS 'HVAC spec (code: ong_hoi)';


--
-- Name: COLUMN product_hvac_specs.max_pipe_length_m; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_hvac_specs.max_pipe_length_m IS 'HVAC spec (code: ong_dai_max)';


--
-- Name: COLUMN product_hvac_specs.max_height_diff_m; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_hvac_specs.max_height_diff_m IS 'HVAC spec (code: chenh_cao_max)';


--
-- Name: COLUMN product_hvac_specs.drain_pipe; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_hvac_specs.drain_pipe IS 'HVAC spec (code: ong_thoat_nuoc)';


--
-- Name: COLUMN product_hvac_specs.power_cable; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_hvac_specs.power_cable IS 'HVAC spec (code: day_nguon)';


--
-- Name: COLUMN product_hvac_specs.control_cable; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_hvac_specs.control_cable IS 'HVAC spec (code: day_dieu_khien)';


--
-- Name: COLUMN product_hvac_specs.panel_model; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_hvac_specs.panel_model IS 'HVAC spec (code: mat_na)';


--
-- Name: COLUMN product_hvac_specs.max_indoor_units; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_hvac_specs.max_indoor_units IS 'HVAC spec (code: so_dan_lanh_max)';


--
-- Name: COLUMN product_hvac_specs.refrigerant_charge; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_hvac_specs.refrigerant_charge IS 'HVAC spec (code: gas_nap)';


--
-- Name: COLUMN product_hvac_specs.indoor_unit_dimensions; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_hvac_specs.indoor_unit_dimensions IS 'HVAC spec (code: kt_dan_lanh)';


--
-- Name: COLUMN product_hvac_specs.indoor_unit_weight_kg; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_hvac_specs.indoor_unit_weight_kg IS 'HVAC spec (code: kl_dan_lanh)';


--
-- Name: COLUMN product_hvac_specs.outdoor_unit_dimensions; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_hvac_specs.outdoor_unit_dimensions IS 'HVAC spec (code: kt_dan_nong)';


--
-- Name: COLUMN product_hvac_specs.outdoor_unit_weight_kg; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_hvac_specs.outdoor_unit_weight_kg IS 'HVAC spec (code: kl_dan_nong)';


--
-- Name: COLUMN product_hvac_specs.panel_cutout_size; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_hvac_specs.panel_cutout_size IS 'HVAC spec (code: kt_mat_na)';


--
-- Name: COLUMN product_hvac_specs.installation_location; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_hvac_specs.installation_location IS 'HVAC spec (code: vi_tri_lap_dat)';


--
-- Name: COLUMN product_hvac_specs.outdoor_bracket; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_hvac_specs.outdoor_bracket IS 'HVAC spec (code: gia_do_dan_nong)';


--
-- Name: COLUMN product_hvac_specs.min_clearance; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_hvac_specs.min_clearance IS 'HVAC spec (code: kc_lap_min)';


--
-- Name: COLUMN product_hvac_specs.installation_note; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_hvac_specs.installation_note IS 'HVAC spec (code: gc_lap_dat)';


--
-- Name: COLUMN product_hvac_specs.material_spec; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_hvac_specs.material_spec IS 'HVAC spec (code: quy_cach_vt)';


--
-- Name: product_lighting_specs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.product_lighting_specs (
    product_id bigint NOT NULL,
    luminous_flux_lm numeric,
    tilt_angle_deg text,
    height_mm numeric,
    diameter_mm numeric,
    cutout_mm text,
    cri text,
    luminous_efficacy_lm_w numeric,
    ugr text,
    sdcm text,
    coi text,
    lifespan text,
    led_chip_type text,
    protection_class text,
    has_separate_driver boolean,
    driver_name text,
    driver_code text,
    driver_brand text,
    driver_mounting_position text,
    control_compatibility text,
    max_output_current_ma numeric,
    led_chip_name text,
    driver_price numeric,
    CONSTRAINT ck_product_lighting_specs_diameter_mm CHECK ((diameter_mm >= (0)::numeric)),
    CONSTRAINT ck_product_lighting_specs_driver_price CHECK ((driver_price >= (0)::numeric)),
    CONSTRAINT ck_product_lighting_specs_luminous_efficacy_lm_w CHECK ((luminous_efficacy_lm_w >= (0)::numeric)),
    CONSTRAINT ck_product_lighting_specs_luminous_flux_lm CHECK ((luminous_flux_lm >= (0)::numeric)),
    CONSTRAINT ck_product_lighting_specs_max_output_current_ma CHECK ((max_output_current_ma >= (0)::numeric))
);


--
-- Name: TABLE product_lighting_specs; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.product_lighting_specs IS 'Lighting specifications of a product (1-1 with products; row exists only when at least one value is set).';


--
-- Name: COLUMN product_lighting_specs.luminous_flux_lm; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_lighting_specs.luminous_flux_lm IS 'Luminous flux in lumens';


--
-- Name: COLUMN product_lighting_specs.tilt_angle_deg; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_lighting_specs.tilt_angle_deg IS 'Tilt angle in degrees; free text';


--
-- Name: COLUMN product_lighting_specs.height_mm; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_lighting_specs.height_mm IS 'Height in millimetres';


--
-- Name: COLUMN product_lighting_specs.diameter_mm; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_lighting_specs.diameter_mm IS 'Diameter in millimetres';


--
-- Name: COLUMN product_lighting_specs.cutout_mm; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_lighting_specs.cutout_mm IS 'Ceiling cut-out size in millimetres; free text';


--
-- Name: COLUMN product_lighting_specs.cri; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_lighting_specs.cri IS 'Color rendering index; free text';


--
-- Name: COLUMN product_lighting_specs.luminous_efficacy_lm_w; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_lighting_specs.luminous_efficacy_lm_w IS 'Luminous efficacy in lm/W';


--
-- Name: COLUMN product_lighting_specs.ugr; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_lighting_specs.ugr IS 'Unified glare rating';


--
-- Name: COLUMN product_lighting_specs.sdcm; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_lighting_specs.sdcm IS 'Color consistency (SDCM / MacAdam steps)';


--
-- Name: COLUMN product_lighting_specs.coi; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_lighting_specs.coi IS 'COI lighting index as entered on the form';


--
-- Name: COLUMN product_lighting_specs.lifespan; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_lighting_specs.lifespan IS 'Rated lifespan; free text';


--
-- Name: COLUMN product_lighting_specs.led_chip_type; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_lighting_specs.led_chip_type IS 'LED chip package type (COB / SMD / module)';


--
-- Name: COLUMN product_lighting_specs.protection_class; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_lighting_specs.protection_class IS 'Electrical protection class (Class I/II/III)';


--
-- Name: COLUMN product_lighting_specs.has_separate_driver; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_lighting_specs.has_separate_driver IS 'True when the luminaire uses a separately mounted driver';


--
-- Name: COLUMN product_lighting_specs.driver_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_lighting_specs.driver_name IS 'Driver (power supply) name';


--
-- Name: COLUMN product_lighting_specs.driver_code; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_lighting_specs.driver_code IS 'Driver model code';


--
-- Name: COLUMN product_lighting_specs.driver_brand; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_lighting_specs.driver_brand IS 'Driver manufacturer';


--
-- Name: COLUMN product_lighting_specs.driver_mounting_position; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_lighting_specs.driver_mounting_position IS 'Where the driver is mounted';


--
-- Name: COLUMN product_lighting_specs.control_compatibility; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_lighting_specs.control_compatibility IS 'Compatible control / dimming protocols';


--
-- Name: COLUMN product_lighting_specs.max_output_current_ma; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_lighting_specs.max_output_current_ma IS 'Maximum driver output current in mA';


--
-- Name: COLUMN product_lighting_specs.led_chip_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_lighting_specs.led_chip_name IS 'LED chip maker / model (Bridgelux, Cree, ...)';


--
-- Name: COLUMN product_lighting_specs.driver_price; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_lighting_specs.driver_price IS 'Selling price of the driver (VND)';


--
-- Name: product_paint_specs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.product_paint_specs (
    product_id bigint NOT NULL,
    coverage text,
    drying_time text,
    coat_count text,
    physical_state text,
    odor text,
    odor_threshold text,
    ph_value text,
    melting_freezing_point text,
    boiling_point text,
    flash_point text,
    flammability text,
    explosive_limits text,
    vapor_pressure text,
    vapor_density text,
    water_solubility text,
    viscosity text,
    particle_characteristics text,
    relative_density text,
    market_segment text,
    coat_role text,
    coverage_min text,
    coverage_max text,
    coverage_unit text,
    coverage_basis text,
    coverage_calc text,
    consumption_rate text,
    consumption_unit text,
    coats_min text,
    coats_max text
);


--
-- Name: TABLE product_paint_specs; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.product_paint_specs IS 'Paint specifications of a product (1-1 with products; row exists only when at least one value is set).';


--
-- Name: COLUMN product_paint_specs.coverage; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_paint_specs.coverage IS 'Paint: coverage (e.g. 13 m2/litre/coat)';


--
-- Name: COLUMN product_paint_specs.drying_time; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_paint_specs.drying_time IS 'Paint: drying time';


--
-- Name: COLUMN product_paint_specs.coat_count; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_paint_specs.coat_count IS 'Paint: recommended number of coats (text option 1/2/3)';


--
-- Name: COLUMN product_paint_specs.physical_state; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_paint_specs.physical_state IS 'Paint SDS: physical state (liquid / powder / paste)';


--
-- Name: COLUMN product_paint_specs.odor; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_paint_specs.odor IS 'Paint SDS: odor';


--
-- Name: COLUMN product_paint_specs.odor_threshold; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_paint_specs.odor_threshold IS 'Paint SDS: odor threshold';


--
-- Name: COLUMN product_paint_specs.ph_value; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_paint_specs.ph_value IS 'Paint SDS: pH';


--
-- Name: COLUMN product_paint_specs.melting_freezing_point; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_paint_specs.melting_freezing_point IS 'Paint SDS: melting / freezing point';


--
-- Name: COLUMN product_paint_specs.boiling_point; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_paint_specs.boiling_point IS 'Paint SDS: boiling point and range';


--
-- Name: COLUMN product_paint_specs.flash_point; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_paint_specs.flash_point IS 'Paint SDS: flash point';


--
-- Name: COLUMN product_paint_specs.flammability; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_paint_specs.flammability IS 'Paint SDS: flammability';


--
-- Name: COLUMN product_paint_specs.explosive_limits; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_paint_specs.explosive_limits IS 'Paint SDS: lower and upper explosive limits';


--
-- Name: COLUMN product_paint_specs.vapor_pressure; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_paint_specs.vapor_pressure IS 'Paint SDS: vapor pressure';


--
-- Name: COLUMN product_paint_specs.vapor_density; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_paint_specs.vapor_density IS 'Paint SDS: relative vapor density';


--
-- Name: COLUMN product_paint_specs.water_solubility; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_paint_specs.water_solubility IS 'Paint SDS: solubility in water';


--
-- Name: COLUMN product_paint_specs.viscosity; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_paint_specs.viscosity IS 'Paint SDS: viscosity (e.g. 2477 mm2/s)';


--
-- Name: COLUMN product_paint_specs.particle_characteristics; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_paint_specs.particle_characteristics IS 'Paint SDS: particle characteristics';


--
-- Name: COLUMN product_paint_specs.relative_density; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_paint_specs.relative_density IS 'Paint SDS: relative density (distinct from vapor density)';


--
-- Name: COLUMN product_paint_specs.market_segment; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_paint_specs.market_segment IS 'Market segment of a paint product (Phổ thông / Trung cấp / Cao cấp / Siêu cao cấp), free text';


--
-- Name: COLUMN product_paint_specs.coat_role; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_paint_specs.coat_role IS 'Role of the product in a paint system (lót / phủ / bả / chống thấm / dung môi), free text';


--
-- Name: COLUMN product_paint_specs.coverage_min; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_paint_specs.coverage_min IS 'Minimum spreading rate as a number (unit in coverage_unit), free text';


--
-- Name: COLUMN product_paint_specs.coverage_max; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_paint_specs.coverage_max IS 'Maximum spreading rate as a number (unit in coverage_unit), free text';


--
-- Name: COLUMN product_paint_specs.coverage_unit; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_paint_specs.coverage_unit IS 'Unit of coverage_min / coverage_max / coverage_calc (m2/L or m2/kg), free text';


--
-- Name: COLUMN product_paint_specs.coverage_basis; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_paint_specs.coverage_basis IS 'Whether the coverage figures are per coat or for all coats (Mỗi lớp / Tổng các lớp), free text';


--
-- Name: COLUMN product_paint_specs.coverage_calc; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_paint_specs.coverage_calc IS 'Spreading rate used for quantity take-off (unit in coverage_unit), free text';


--
-- Name: COLUMN product_paint_specs.consumption_rate; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_paint_specs.consumption_rate IS 'Consumption per m2 used for quantity take-off (unit in consumption_unit), free text';


--
-- Name: COLUMN product_paint_specs.consumption_unit; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_paint_specs.consumption_unit IS 'Unit of consumption_rate (L/m2 or kg/m2), free text';


--
-- Name: COLUMN product_paint_specs.coats_min; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_paint_specs.coats_min IS 'Minimum number of coats (1 / 2 / 3), free text; coat_count stays the single recommended value';


--
-- Name: COLUMN product_paint_specs.coats_max; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_paint_specs.coats_max IS 'Maximum number of coats (1 / 2 / 3), free text';


--
-- Name: product_sanitary_specs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.product_sanitary_specs (
    product_id bigint NOT NULL,
    flush_system text,
    flush_volume text,
    design text,
    rough_in_distance text,
    water_pressure text,
    lid_type text,
    faucet_type text,
    shower_type text,
    control_type text,
    massage_function text,
    bowl_count text,
    flow_rate text,
    valve_cartridge text,
    shower_head_size text,
    spray_modes text,
    faucet_hole_count text,
    overflow_hole text,
    capacity text,
    power_supply text,
    compatible_toilet text,
    thickness text
);


--
-- Name: TABLE product_sanitary_specs; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.product_sanitary_specs IS 'Sanitary ware specifications of a product (1-1 with products; row exists only when at least one value is set).';


--
-- Name: COLUMN product_sanitary_specs.flush_system; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_sanitary_specs.flush_system IS 'Sanitary: flush system (e.g. Tornado)';


--
-- Name: COLUMN product_sanitary_specs.flush_volume; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_sanitary_specs.flush_volume IS 'Sanitary: flush water volume (e.g. 4.5/3L)';


--
-- Name: COLUMN product_sanitary_specs.design; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_sanitary_specs.design IS 'Sanitary: design description';


--
-- Name: COLUMN product_sanitary_specs.rough_in_distance; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_sanitary_specs.rough_in_distance IS 'Sanitary: drain rough-in distance (e.g. 305 mm)';


--
-- Name: COLUMN product_sanitary_specs.water_pressure; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_sanitary_specs.water_pressure IS 'Sanitary: working water pressure range';


--
-- Name: COLUMN product_sanitary_specs.lid_type; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_sanitary_specs.lid_type IS 'Sanitary: toilet lid / seat type';


--
-- Name: COLUMN product_sanitary_specs.faucet_type; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_sanitary_specs.faucet_type IS 'Sanitary: faucet type';


--
-- Name: COLUMN product_sanitary_specs.shower_type; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_sanitary_specs.shower_type IS 'Sanitary: shower type';


--
-- Name: COLUMN product_sanitary_specs.control_type; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_sanitary_specs.control_type IS 'Sanitary: control type (e.g. remote, side panel)';


--
-- Name: COLUMN product_sanitary_specs.massage_function; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_sanitary_specs.massage_function IS 'Sanitary: massage function (yes/no text)';


--
-- Name: COLUMN product_sanitary_specs.bowl_count; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_sanitary_specs.bowl_count IS 'Sanitary: number of sink bowls (text option)';


--
-- Name: COLUMN product_sanitary_specs.flow_rate; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_sanitary_specs.flow_rate IS 'Sanitary: water flow rate (e.g. 6 L/min)';


--
-- Name: COLUMN product_sanitary_specs.valve_cartridge; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_sanitary_specs.valve_cartridge IS 'Sanitary: valve cartridge';


--
-- Name: COLUMN product_sanitary_specs.shower_head_size; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_sanitary_specs.shower_head_size IS 'Sanitary: shower head size';


--
-- Name: COLUMN product_sanitary_specs.spray_modes; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_sanitary_specs.spray_modes IS 'Sanitary: spray modes';


--
-- Name: COLUMN product_sanitary_specs.faucet_hole_count; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_sanitary_specs.faucet_hole_count IS 'Sanitary: number of faucet holes (text option)';


--
-- Name: COLUMN product_sanitary_specs.overflow_hole; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_sanitary_specs.overflow_hole IS 'Sanitary: overflow hole (yes/no text)';


--
-- Name: COLUMN product_sanitary_specs.capacity; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_sanitary_specs.capacity IS 'Sanitary: capacity (e.g. 220 L)';


--
-- Name: COLUMN product_sanitary_specs.power_supply; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_sanitary_specs.power_supply IS 'Sanitary: electrical supply (e.g. 220V/50Hz)';


--
-- Name: COLUMN product_sanitary_specs.compatible_toilet; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_sanitary_specs.compatible_toilet IS 'Sanitary: toilets the electronic seat fits';


--
-- Name: COLUMN product_sanitary_specs.thickness; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_sanitary_specs.thickness IS 'Material thickness (e.g. 1.2 mm)';


--
-- Name: product_switch_socket_specs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.product_switch_socket_specs (
    product_id bigint NOT NULL,
    component_type text,
    socket_count text,
    plug_type text,
    gang_count text,
    circuit_type text,
    operation_type text,
    indicator_light text,
    safety_shutter text,
    pack_quantity text,
    rated_current_a text,
    rated_voltage_v text,
    max_power_w text,
    max_load_power_w text,
    min_load_power_w text,
    load_type text,
    operation_cycles text,
    frequency_hz text,
    contact_material text,
    flame_resistance text,
    standards text,
    certifications text,
    usb_a_port_count text,
    usb_c_port_count text,
    usb_charging_power_w text,
    usb_output text,
    signal_connector_type text,
    smart_integration text,
    connectivity_protocol text,
    compatible_ecosystem text,
    neutral_wire text,
    sensor_type text,
    smart_features text,
    module_count text,
    face_width_mm text,
    face_height_mm text,
    face_depth_mm text,
    mounting_box_type text,
    min_box_depth_mm text,
    max_wire_cross_section text,
    pole_count text,
    breaking_capacity text,
    residual_current text,
    trip_curve text,
    overall_dimensions text,
    mounting_method text,
    endurance_cycles text,
    operating_temperature text,
    weight_text text,
    warranty_text text,
    module_capacity text,
    cutout_dimensions text,
    material_thickness text,
    included_accessories text
);


--
-- Name: TABLE product_switch_socket_specs; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.product_switch_socket_specs IS 'Switch / socket specifications of a product (1-1 with products; row exists only when at least one value is set).';


--
-- Name: COLUMN product_switch_socket_specs.component_type; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.component_type IS 'Switch/socket spec (was: thanh_phan)';


--
-- Name: COLUMN product_switch_socket_specs.socket_count; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.socket_count IS 'Switch/socket spec (was: so_o_cam)';


--
-- Name: COLUMN product_switch_socket_specs.plug_type; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.plug_type IS 'Switch/socket spec (was: kieu_chau)';


--
-- Name: COLUMN product_switch_socket_specs.gang_count; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.gang_count IS 'Switch/socket spec (was: so_nut)';


--
-- Name: COLUMN product_switch_socket_specs.circuit_type; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.circuit_type IS 'Switch/socket spec (was: kieu_mach)';


--
-- Name: COLUMN product_switch_socket_specs.operation_type; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.operation_type IS 'Switch/socket spec (was: kieu_thao_tac)';


--
-- Name: COLUMN product_switch_socket_specs.indicator_light; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.indicator_light IS 'Switch/socket spec (was: den_bao)';


--
-- Name: COLUMN product_switch_socket_specs.safety_shutter; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.safety_shutter IS 'Switch/socket spec (was: man_che)';


--
-- Name: COLUMN product_switch_socket_specs.pack_quantity; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.pack_quantity IS 'Switch/socket spec (was: quy_cach)';


--
-- Name: COLUMN product_switch_socket_specs.rated_current_a; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.rated_current_a IS 'Switch/socket spec (was: dong_dm_a)';


--
-- Name: COLUMN product_switch_socket_specs.rated_voltage_v; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.rated_voltage_v IS 'Switch/socket spec (was: dien_ap_v)';


--
-- Name: COLUMN product_switch_socket_specs.max_power_w; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.max_power_w IS 'Switch/socket spec (was: cong_suat_max_w)';


--
-- Name: COLUMN product_switch_socket_specs.max_load_power_w; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.max_load_power_w IS 'Switch/socket spec (was: cong_suat_tai_max_w)';


--
-- Name: COLUMN product_switch_socket_specs.min_load_power_w; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.min_load_power_w IS 'Switch/socket spec (was: cong_suat_tai_min_w)';


--
-- Name: COLUMN product_switch_socket_specs.load_type; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.load_type IS 'Switch/socket spec (was: loai_tai)';


--
-- Name: COLUMN product_switch_socket_specs.operation_cycles; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.operation_cycles IS 'Switch/socket spec (was: tuoi_tho_lan)';


--
-- Name: COLUMN product_switch_socket_specs.frequency_hz; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.frequency_hz IS 'Switch/socket spec (was: tan_so_hz)';


--
-- Name: COLUMN product_switch_socket_specs.contact_material; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.contact_material IS 'Switch/socket spec (was: vat_lieu_tiep_diem)';


--
-- Name: COLUMN product_switch_socket_specs.flame_resistance; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.flame_resistance IS 'Switch/socket spec (was: chong_chay)';


--
-- Name: COLUMN product_switch_socket_specs.standards; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.standards IS 'Switch/socket spec (was: tieu_chuan)';


--
-- Name: COLUMN product_switch_socket_specs.certifications; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.certifications IS 'Switch/socket spec (was: chung_nhan)';


--
-- Name: COLUMN product_switch_socket_specs.usb_a_port_count; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.usb_a_port_count IS 'Switch/socket spec (was: so_usb_a)';


--
-- Name: COLUMN product_switch_socket_specs.usb_c_port_count; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.usb_c_port_count IS 'Switch/socket spec (was: so_usb_c)';


--
-- Name: COLUMN product_switch_socket_specs.usb_charging_power_w; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.usb_charging_power_w IS 'Switch/socket spec (was: cong_suat_sac_w)';


--
-- Name: COLUMN product_switch_socket_specs.usb_output; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.usb_output IS 'Switch/socket spec (was: usb_ra)';


--
-- Name: COLUMN product_switch_socket_specs.signal_connector_type; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.signal_connector_type IS 'Switch/socket spec (was: loai_tin_hieu)';


--
-- Name: COLUMN product_switch_socket_specs.smart_integration; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.smart_integration IS 'Switch/socket spec (was: thong_minh)';


--
-- Name: COLUMN product_switch_socket_specs.connectivity_protocol; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.connectivity_protocol IS 'Switch/socket spec (was: giao_thuc)';


--
-- Name: COLUMN product_switch_socket_specs.compatible_ecosystem; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.compatible_ecosystem IS 'Switch/socket spec (was: he_sinh_thai)';


--
-- Name: COLUMN product_switch_socket_specs.neutral_wire; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.neutral_wire IS 'Switch/socket spec (was: day_trung_tinh)';


--
-- Name: COLUMN product_switch_socket_specs.sensor_type; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.sensor_type IS 'Switch/socket spec (was: loai_cam_bien)';


--
-- Name: COLUMN product_switch_socket_specs.smart_features; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.smart_features IS 'Switch/socket spec (was: tinh_nang_tm)';


--
-- Name: COLUMN product_switch_socket_specs.module_count; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.module_count IS 'Switch/socket spec (was: so_module)';


--
-- Name: COLUMN product_switch_socket_specs.face_width_mm; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.face_width_mm IS 'Switch/socket spec (was: rong_mm)';


--
-- Name: COLUMN product_switch_socket_specs.face_height_mm; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.face_height_mm IS 'Switch/socket spec (was: cao_mm)';


--
-- Name: COLUMN product_switch_socket_specs.face_depth_mm; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.face_depth_mm IS 'Switch/socket spec (was: sau_mm)';


--
-- Name: COLUMN product_switch_socket_specs.mounting_box_type; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.mounting_box_type IS 'Switch/socket spec (was: loai_de)';


--
-- Name: COLUMN product_switch_socket_specs.min_box_depth_mm; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.min_box_depth_mm IS 'Switch/socket spec (was: sau_hop_am_mm)';


--
-- Name: COLUMN product_switch_socket_specs.max_wire_cross_section; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.max_wire_cross_section IS 'Switch/socket spec (was: tiet_dien_day)';


--
-- Name: COLUMN product_switch_socket_specs.pole_count; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.pole_count IS 'Number of poles of a circuit breaker (1P, 1P+N, 2P, 3P, 3P+N, 4P), free text';


--
-- Name: COLUMN product_switch_socket_specs.breaking_capacity; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.breaking_capacity IS 'Short-circuit breaking capacity (e.g. 6kA), free text';


--
-- Name: COLUMN product_switch_socket_specs.residual_current; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.residual_current IS 'Residual (leakage) trip current of RCBO / RCCB / ELCB (e.g. 30mA); empty for MCB';


--
-- Name: COLUMN product_switch_socket_specs.trip_curve; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.trip_curve IS 'Tripping curve (Loại B / C / D), free text';


--
-- Name: COLUMN product_switch_socket_specs.overall_dimensions; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.overall_dimensions IS 'Overall dimensions L x W x H of a breaker / enclosure, free text';


--
-- Name: COLUMN product_switch_socket_specs.mounting_method; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.mounting_method IS 'Mounting method of a breaker (DIN rail 35mm, screw fixed...), free text';


--
-- Name: COLUMN product_switch_socket_specs.endurance_cycles; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.endurance_cycles IS 'Mechanical / electrical endurance (e.g. 20.000 / 10.000 operations), free text';


--
-- Name: COLUMN product_switch_socket_specs.operating_temperature; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.operating_temperature IS 'Operating temperature range, free text';


--
-- Name: COLUMN product_switch_socket_specs.weight_text; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.weight_text IS 'Product weight as entered (e.g. 0.11 kg), free text';


--
-- Name: COLUMN product_switch_socket_specs.warranty_text; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.warranty_text IS 'Warranty period as entered (e.g. 12 tháng), free text; warranty_years stays the numeric field';


--
-- Name: COLUMN product_switch_socket_specs.module_capacity; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.module_capacity IS 'Enclosure capacity in modules (e.g. 8 Module), free text';


--
-- Name: COLUMN product_switch_socket_specs.cutout_dimensions; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.cutout_dimensions IS 'Flush-mount cut-out dimensions of an enclosure; empty for surface boxes, free text';


--
-- Name: COLUMN product_switch_socket_specs.material_thickness; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.material_thickness IS 'Enclosure material thickness, free text';


--
-- Name: COLUMN product_switch_socket_specs.included_accessories; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_switch_socket_specs.included_accessories IS 'Accessories included with an enclosure (DIN rail, N/PE busbar...), free text';


--
-- Name: product_tile_specs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.product_tile_specs (
    product_id bigint NOT NULL,
    tile_body text,
    water_absorption text,
    slip_resistance text,
    box_packing text
);


--
-- Name: TABLE product_tile_specs; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.product_tile_specs IS 'Tile (Gạch ốp lát) specifications of a product (1-1 with products; row exists only when at least one value is set).';


--
-- Name: COLUMN product_tile_specs.product_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_tile_specs.product_id IS 'Product (products.id); row deleted with the product.';


--
-- Name: COLUMN product_tile_specs.tile_body; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_tile_specs.tile_body IS 'Tile spec (code: xuong_gach)';


--
-- Name: COLUMN product_tile_specs.water_absorption; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_tile_specs.water_absorption IS 'Tile spec (code: do_hut_nuoc)';


--
-- Name: COLUMN product_tile_specs.slip_resistance; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_tile_specs.slip_resistance IS 'Tile spec (code: chong_tron)';


--
-- Name: COLUMN product_tile_specs.box_packing; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_tile_specs.box_packing IS 'Tile spec (code: quy_cach_hop)';


--
-- Name: products; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.products (
    id bigint NOT NULL,
    product_code text,
    product_name text NOT NULL,
    product_line text,
    category text,
    product_group text,
    brand text,
    supplier_name text,
    power_w text,
    color_temperature_k text,
    beam_angle_deg text,
    color text,
    material text,
    ip_rating text,
    warranty_years numeric,
    unit text,
    retail_price numeric,
    dealer_discount_pct numeric,
    image_urls text,
    datasheet_url text,
    status text,
    note text,
    updated_at timestamp with time zone DEFAULT now(),
    company_id uuid,
    is_approved boolean DEFAULT false,
    approved_by text,
    approved_at timestamp with time zone,
    created_by text,
    created_at timestamp with time zone DEFAULT now(),
    updated_by text,
    variant_group text,
    sector text,
    size text,
    caution text,
    features text,
    installation_type text,
    surface_finish text,
    spec_sheet_url text,
    installation_guide_url text,
    drawing_file_url text,
    dealer_price numeric GENERATED ALWAYS AS (round((COALESCE(retail_price, (0)::numeric) * ((1)::numeric - (COALESCE(dealer_discount_pct, (0)::numeric) / 100.0))))) STORED,
    CONSTRAINT ck_products_dealer_discount_pct CHECK (((dealer_discount_pct >= (0)::numeric) AND (dealer_discount_pct <= (100)::numeric))),
    CONSTRAINT ck_products_dealer_price CHECK ((dealer_price >= (0)::numeric)),
    CONSTRAINT ck_products_product_name CHECK ((btrim(product_name) <> ''::text)),
    CONSTRAINT ck_products_retail_price CHECK ((retail_price >= (0)::numeric)),
    CONSTRAINT ck_products_warranty_years CHECK ((warranty_years >= (0)::numeric))
);


--
-- Name: COLUMN products.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.products.id IS 'Surrogate primary key (identity); one row per product variant';


--
-- Name: COLUMN products.product_code; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.products.product_code IS 'Product code; NOT unique - variants share one code';


--
-- Name: COLUMN products.product_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.products.product_name IS 'Product name (required by the entry form)';


--
-- Name: COLUMN products.product_line; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.products.product_line IS 'Product line / series';


--
-- Name: COLUMN products.category; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.products.category IS 'Category within the sector (e.g. toilet, interior paint, downlight)';


--
-- Name: COLUMN products.product_group; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.products.product_group IS 'Product group (catalog sheet); falls back to product line when empty';


--
-- Name: COLUMN products.brand; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.products.brand IS 'Brand';


--
-- Name: COLUMN products.supplier_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.products.supplier_name IS 'Supplier name';


--
-- Name: COLUMN products.power_w; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.products.power_w IS 'Power in watts; free text (e.g. ''2x5W''), variant axis';


--
-- Name: COLUMN products.color_temperature_k; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.products.color_temperature_k IS 'Color temperature in kelvin; text so lists like ''3000, 4000'' are allowed, variant axis';


--
-- Name: COLUMN products.beam_angle_deg; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.products.beam_angle_deg IS 'Beam angle in degrees; free text (e.g. ''24/38''), variant axis';


--
-- Name: COLUMN products.color; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.products.color IS 'Color / finish color, variant axis';


--
-- Name: COLUMN products.material; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.products.material IS 'Material';


--
-- Name: COLUMN products.ip_rating; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.products.ip_rating IS 'Ingress protection (IP) rating';


--
-- Name: COLUMN products.warranty_years; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.products.warranty_years IS 'Warranty period in years';


--
-- Name: COLUMN products.unit; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.products.unit IS 'Unit of measure (app shows ''Cái'' when empty)';


--
-- Name: COLUMN products.retail_price; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.products.retail_price IS 'Retail list price (VND)';


--
-- Name: COLUMN products.dealer_discount_pct; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.products.dealer_discount_pct IS 'Dealer discount percent off the retail price';


--
-- Name: COLUMN products.image_urls; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.products.image_urls IS 'Image URLs, newline separated; the first one is the main image';


--
-- Name: COLUMN products.datasheet_url; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.products.datasheet_url IS 'Link to the datasheet / catalogue';


--
-- Name: COLUMN products.status; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.products.status IS 'Sales status (e.g. ''Đang kinh doanh'')';


--
-- Name: COLUMN products.note; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.products.note IS 'Free-form note, appended to the product description';


--
-- Name: COLUMN products.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.products.updated_at IS 'Last update time (DEFAULT now(); inserts rely on the default)';


--
-- Name: COLUMN products.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.products.company_id IS 'Owning company (tenant); NULL when the row was inserted without a company context (super admin session)';


--
-- Name: COLUMN products.is_approved; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.products.is_approved IS 'True when the product has been approved; reset on content edits (DEFAULT false; inserts rely on the default)';


--
-- Name: COLUMN products.approved_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.products.approved_by IS 'Username of the approver';


--
-- Name: COLUMN products.approved_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.products.approved_at IS 'Approval time';


--
-- Name: COLUMN products.created_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.products.created_by IS 'Username of the creator';


--
-- Name: COLUMN products.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.products.created_at IS 'Creation time (DEFAULT now())';


--
-- Name: COLUMN products.updated_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.products.updated_by IS 'Username of the last editor';


--
-- Name: COLUMN products.variant_group; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.products.variant_group IS 'User-defined variant group key (e.g. BT-1412); NULL = group by product code';


--
-- Name: COLUMN products.sector; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.products.sector IS 'Product sector: ''den'' lighting (assumed when NULL), ''vs'' sanitary ware, ''son'' paint';


--
-- Name: COLUMN products.size; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.products.size IS 'Dimensions or pack size (e.g. ''L580 x W380 x H335'', ''18L''); variant axis';


--
-- Name: COLUMN products.caution; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.products.caution IS 'Usage / installation caution shown on the spec sheet';


--
-- Name: COLUMN products.features; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.products.features IS 'Feature list, one bullet per line';


--
-- Name: COLUMN products.installation_type; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.products.installation_type IS 'Installation / mounting type';


--
-- Name: COLUMN products.surface_finish; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.products.surface_finish IS 'Surface finish (shared by sanitary ware and paint)';


--
-- Name: COLUMN products.spec_sheet_url; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.products.spec_sheet_url IS 'Link to the technical specification file';


--
-- Name: COLUMN products.installation_guide_url; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.products.installation_guide_url IS 'Link to the installation guide';


--
-- Name: COLUMN products.drawing_file_url; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.products.drawing_file_url IS 'Link to the drawing file';


--
-- Name: COLUMN products.dealer_price; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.products.dealer_price IS 'Dealer price, GENERATED = round(retail_price * (1 - dealer_discount_pct/100)). Never written by the app.';


--
-- Name: product_catalog; Type: VIEW; Schema: public; Owner: -
--

CREATE VIEW public.product_catalog AS
 SELECT p.id,
    p.product_code,
    p.product_name,
    p.product_line,
    p.category,
    p.product_group,
    p.brand,
    p.supplier_name,
    p.power_w,
    p.color_temperature_k,
    p.beam_angle_deg,
    p.color,
    p.material,
    p.ip_rating,
    p.warranty_years,
    p.unit,
    p.retail_price,
    p.dealer_discount_pct,
    p.image_urls,
    p.datasheet_url,
    p.status,
    p.note,
    p.updated_at,
    p.company_id,
    p.is_approved,
    p.approved_by,
    p.approved_at,
    p.created_by,
    p.created_at,
    p.updated_by,
    p.variant_group,
    p.sector,
    p.size,
    p.caution,
    p.features,
    p.installation_type,
    p.surface_finish,
    p.spec_sheet_url,
    p.installation_guide_url,
    p.drawing_file_url,
    p.dealer_price,
    s0.luminous_flux_lm,
    s0.tilt_angle_deg,
    s0.height_mm,
    s0.diameter_mm,
    s0.cutout_mm,
    s0.cri,
    s0.luminous_efficacy_lm_w,
    s0.ugr,
    s0.sdcm,
    s0.coi,
    s0.lifespan,
    s0.led_chip_type,
    s0.protection_class,
    s0.has_separate_driver,
    s0.driver_name,
    s0.driver_code,
    s0.driver_brand,
    s0.driver_mounting_position,
    s0.control_compatibility,
    s0.max_output_current_ma,
    s0.led_chip_name,
    s0.driver_price,
    s1.flush_system,
    s1.flush_volume,
    s1.design,
    s1.rough_in_distance,
    s1.water_pressure,
    s1.lid_type,
    s1.faucet_type,
    s1.shower_type,
    s1.control_type,
    s1.massage_function,
    s1.bowl_count,
    s1.flow_rate,
    s1.valve_cartridge,
    s1.shower_head_size,
    s1.spray_modes,
    s1.faucet_hole_count,
    s1.overflow_hole,
    s1.capacity,
    s1.power_supply,
    s1.compatible_toilet,
    s1.thickness,
    s2.coverage,
    s2.drying_time,
    s2.coat_count,
    s2.physical_state,
    s2.odor,
    s2.odor_threshold,
    s2.ph_value,
    s2.melting_freezing_point,
    s2.boiling_point,
    s2.flash_point,
    s2.flammability,
    s2.explosive_limits,
    s2.vapor_pressure,
    s2.vapor_density,
    s2.water_solubility,
    s2.viscosity,
    s2.particle_characteristics,
    s2.relative_density,
    s3.component_type,
    s3.socket_count,
    s3.plug_type,
    s3.gang_count,
    s3.circuit_type,
    s3.operation_type,
    s3.indicator_light,
    s3.safety_shutter,
    s3.pack_quantity,
    s3.rated_current_a,
    s3.rated_voltage_v,
    s3.max_power_w,
    s3.max_load_power_w,
    s3.min_load_power_w,
    s3.load_type,
    s3.operation_cycles,
    s3.frequency_hz,
    s3.contact_material,
    s3.flame_resistance,
    s3.standards,
    s3.certifications,
    s3.usb_a_port_count,
    s3.usb_c_port_count,
    s3.usb_charging_power_w,
    s3.usb_output,
    s3.signal_connector_type,
    s3.smart_integration,
    s3.connectivity_protocol,
    s3.compatible_ecosystem,
    s3.neutral_wire,
    s3.sensor_type,
    s3.smart_features,
    s3.module_count,
    s3.face_width_mm,
    s3.face_height_mm,
    s3.face_depth_mm,
    s3.mounting_box_type,
    s3.min_box_depth_mm,
    s3.max_wire_cross_section,
    s4.unit_type,
    s4.cooling_capacity_kw,
    s4.capacity_hp,
    s4.capacity_btu,
    s4.operation_mode,
    s4.compressor_type,
    s4.refrigerant,
    s4.hvac_power_supply,
    s4.origin_country,
    s4.power_input_kw,
    s4.energy_efficiency,
    s4.energy_label,
    s4.airflow_m3h,
    s4.indoor_noise_db,
    s4.outdoor_noise_db,
    s4.cooling_area,
    s4.air_filtration,
    s4.hvac_control_type,
    s4.liquid_pipe,
    s4.gas_pipe,
    s4.max_pipe_length_m,
    s4.max_height_diff_m,
    s4.drain_pipe,
    s4.power_cable,
    s4.control_cable,
    s4.panel_model,
    s4.max_indoor_units,
    s4.refrigerant_charge,
    s4.indoor_unit_dimensions,
    s4.indoor_unit_weight_kg,
    s4.outdoor_unit_dimensions,
    s4.outdoor_unit_weight_kg,
    s4.panel_cutout_size,
    s4.installation_location,
    s4.outdoor_bracket,
    s4.min_clearance,
    s4.installation_note,
    s4.material_spec,
    s5.tile_body,
    s5.water_absorption,
    s5.slip_resistance,
    s5.box_packing,
    s3.pole_count,
    s3.breaking_capacity,
    s3.residual_current,
    s3.trip_curve,
    s3.overall_dimensions,
    s3.mounting_method,
    s3.endurance_cycles,
    s3.operating_temperature,
    s3.weight_text,
    s3.warranty_text,
    s3.module_capacity,
    s3.cutout_dimensions,
    s3.material_thickness,
    s3.included_accessories,
    s2.market_segment,
    s2.coat_role,
    s2.coverage_min,
    s2.coverage_max,
    s2.coverage_unit,
    s2.coverage_basis,
    s2.coverage_calc,
    s2.consumption_rate,
    s2.consumption_unit,
    s2.coats_min,
    s2.coats_max,
    s6.leaf_core_material,
    s6.frame_system,
    s6.opening_type,
    s6.wall_opening_size,
    s6.leaf_thickness,
    s6.wall_thickness_range,
    s6.technical_gap,
    s6.material_standard,
    s6.door_accessory_type,
    s6.load_rating,
    s6.applicable_leaf_thickness,
    s6.max_opening_angle,
    s6.open_close_cycles
   FROM (((((((public.products p
     LEFT JOIN public.product_lighting_specs s0 ON ((s0.product_id = p.id)))
     LEFT JOIN public.product_sanitary_specs s1 ON ((s1.product_id = p.id)))
     LEFT JOIN public.product_paint_specs s2 ON ((s2.product_id = p.id)))
     LEFT JOIN public.product_switch_socket_specs s3 ON ((s3.product_id = p.id)))
     LEFT JOIN public.product_hvac_specs s4 ON ((s4.product_id = p.id)))
     LEFT JOIN public.product_tile_specs s5 ON ((s5.product_id = p.id)))
     LEFT JOIN public.product_door_specs s6 ON ((s6.product_id = p.id)));


--
-- Name: VIEW product_catalog; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON VIEW public.product_catalog IS 'products + the 7 per-sector spec tables, one row per product with every column. Read-only: writes go to the base tables (the data layer splits them). Recreate this view (drop + create) whenever a column is added to products or to any product_*_specs table.';


--
-- Name: product_combos; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.product_combos (
    id bigint NOT NULL,
    product_id bigint NOT NULL,
    companion_product_id bigint NOT NULL,
    quantity numeric DEFAULT 1,
    note text,
    sort_order integer DEFAULT 0,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_product_combos_product_id CHECK ((product_id <> companion_product_id)),
    CONSTRAINT ck_product_combos_quantity CHECK ((quantity > (0)::numeric)),
    CONSTRAINT ck_product_combos_sort_order CHECK ((sort_order >= 0))
);


--
-- Name: COLUMN product_combos.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_combos.id IS 'Surrogate primary key (identity)';


--
-- Name: COLUMN product_combos.product_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_combos.product_id IS 'Main product (products.id)';


--
-- Name: COLUMN product_combos.companion_product_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_combos.companion_product_id IS 'Companion product sold/installed with the main one (products.id)';


--
-- Name: COLUMN product_combos.quantity; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_combos.quantity IS 'Companion units needed per one main product (DEFAULT 1)';


--
-- Name: COLUMN product_combos.note; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_combos.note IS 'Note for the companion-product link (M10.2): entered on the product that owns the link, shown read-only on the reverse (two-way) link.';


--
-- Name: COLUMN product_combos.sort_order; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_combos.sort_order IS 'Display order of the companion within the main product''s combo (DEFAULT 0)';


--
-- Name: COLUMN product_combos.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_combos.created_at IS 'Creation time (DEFAULT now())';


--
-- Name: product_combos_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.product_combos ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.product_combos_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: product_histories; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.product_histories (
    id bigint NOT NULL,
    product_code text,
    field text,
    old_value text,
    new_value text,
    changed_by_id uuid,
    changed_by_name text,
    changed_at timestamp with time zone DEFAULT now() NOT NULL,
    company_id uuid
);


--
-- Name: COLUMN product_histories.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_histories.id IS 'Surrogate primary key (identity)';


--
-- Name: COLUMN product_histories.product_code; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_histories.product_code IS 'Product code (or product name when the product has no code). Soft reference - no FK by design: history outlives the product.';


--
-- Name: COLUMN product_histories.field; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_histories.field IS 'Label of the changed field or event (e.g. ''GIÁ BÁN LẺ'', ''TẠO SẢN PHẨM'')';


--
-- Name: COLUMN product_histories.old_value; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_histories.old_value IS 'Value before the change, as text ('''' when none)';


--
-- Name: COLUMN product_histories.new_value; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_histories.new_value IS 'Value after the change, as text ('''' when none)';


--
-- Name: COLUMN product_histories.changed_by_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_histories.changed_by_id IS 'users.id of the person who made the change; NULL when there is no actor';


--
-- Name: COLUMN product_histories.changed_by_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_histories.changed_by_name IS 'Username snapshot of the person who made the change (''ẩn danh'' when unknown)';


--
-- Name: COLUMN product_histories.changed_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_histories.changed_at IS 'When the change happened (DEFAULT now(); never written by the app)';


--
-- Name: COLUMN product_histories.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.product_histories.company_id IS 'Owning company (tenant); NULL when logged without a company context (super admin session)';


--
-- Name: product_histories_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.product_histories ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.product_histories_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: products_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.products ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.products_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: project_data_entries; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.project_data_entries (
    project_code text NOT NULL,
    data_key text NOT NULL,
    data_value jsonb,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_by text,
    CONSTRAINT ck_project_data_entries_project_code CHECK ((project_code <> ''::text))
);


--
-- Name: COLUMN project_data_entries.project_code; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.project_data_entries.project_code IS 'Scope of the entry: a project code (projects.project_code), or the sentinel ''__cty:<company id>'' (legacy ''__cty'') for company-wide entries. Part of the primary key';


--
-- Name: COLUMN project_data_entries.data_key; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.project_data_entries.data_key IS 'Kind of data stored: phanTho (rough-construction estimate), area (area table), ptInfo (work-item info, company-wide), ptVat (VAT of the rough-construction estimate), cpCfg (cost tab settings), bgCfg (quotation summary and terms), bgHist (finalised quotation versions), bgOrg (company info printed on the quotation, company-wide), mhPay (purchase payments), btFmt (sheet cell formats). Part of the primary key';


--
-- Name: COLUMN project_data_entries.data_value; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.project_data_entries.data_value IS 'JSON payload for the key (array, object or number depending on data_key)';


--
-- Name: COLUMN project_data_entries.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.project_data_entries.updated_at IS 'Last update time';


--
-- Name: COLUMN project_data_entries.updated_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.project_data_entries.updated_by IS 'Username of the user who last saved this entry ('''' when unknown)';


--
-- Name: project_edit_requests; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.project_edit_requests (
    id bigint NOT NULL,
    company_id uuid NOT NULL,
    project_code text NOT NULL,
    project_name text DEFAULT ''::text NOT NULL,
    requester_id uuid,
    requester_name text DEFAULT ''::text NOT NULL,
    changes jsonb NOT NULL,
    old_values jsonb DEFAULT '{}'::jsonb NOT NULL,
    status text DEFAULT 'pending'::text NOT NULL,
    note text,
    resolver_name text,
    resolved_at timestamp with time zone,
    resolution_note text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_project_edit_requests_changes CHECK ((jsonb_typeof(changes) = 'object'::text)),
    CONSTRAINT ck_project_edit_requests_old_values CHECK ((jsonb_typeof(old_values) = 'object'::text)),
    CONSTRAINT ck_project_edit_requests_status CHECK ((status = ANY (ARRAY['pending'::text, 'approved'::text, 'rejected'::text])))
);


--
-- Name: TABLE project_edit_requests; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.project_edit_requests IS 'Request from a staff member to change a project''s info; applied to projects only after approval (tenant-owned).';


--
-- Name: COLUMN project_edit_requests.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.project_edit_requests.id IS 'Primary key.';


--
-- Name: COLUMN project_edit_requests.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.project_edit_requests.company_id IS 'Owning company; set from the login session, never from the client.';


--
-- Name: COLUMN project_edit_requests.project_code; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.project_edit_requests.project_code IS 'Project (projects.project_code) the change is for.';


--
-- Name: COLUMN project_edit_requests.project_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.project_edit_requests.project_name IS 'Project name when the request was sent (shown in lists / notifications).';


--
-- Name: COLUMN project_edit_requests.requester_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.project_edit_requests.requester_id IS 'User who sent the request; NULL after that user is deleted.';


--
-- Name: COLUMN project_edit_requests.requester_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.project_edit_requests.requester_name IS 'Display name of the requester when sent.';


--
-- Name: COLUMN project_edit_requests.changes; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.project_edit_requests.changes IS 'Requested new values {clientKey: value}, only fields that differ from the project at send time.';


--
-- Name: COLUMN project_edit_requests.old_values; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.project_edit_requests.old_values IS 'Project values of the same keys at send time (to show old -> new).';


--
-- Name: COLUMN project_edit_requests.status; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.project_edit_requests.status IS 'pending | approved (changes applied) | rejected.';


--
-- Name: COLUMN project_edit_requests.note; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.project_edit_requests.note IS 'Optional reason from the requester.';


--
-- Name: COLUMN project_edit_requests.resolver_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.project_edit_requests.resolver_name IS 'Display name of the approver / rejecter.';


--
-- Name: COLUMN project_edit_requests.resolved_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.project_edit_requests.resolved_at IS 'When the request was approved / rejected.';


--
-- Name: COLUMN project_edit_requests.resolution_note; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.project_edit_requests.resolution_note IS 'Optional reason given when rejecting.';


--
-- Name: COLUMN project_edit_requests.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.project_edit_requests.created_at IS 'When the request was sent.';


--
-- Name: project_edit_requests_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.project_edit_requests ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.project_edit_requests_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: project_enroll_requests; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.project_enroll_requests (
    id bigint NOT NULL,
    company_id uuid NOT NULL,
    project_code text NOT NULL,
    project_company_id uuid NOT NULL,
    product_code text NOT NULL,
    product_name text DEFAULT ''::text NOT NULL,
    brand text DEFAULT ''::text NOT NULL,
    quantity numeric DEFAULT 1 NOT NULL,
    product jsonb DEFAULT '{}'::jsonb NOT NULL,
    requester_id uuid,
    requester_name text,
    status text DEFAULT 'pending'::text NOT NULL,
    resolution_note text DEFAULT ''::text NOT NULL,
    resolver_id uuid,
    resolver_name text DEFAULT ''::text NOT NULL,
    resolved_at timestamp with time zone,
    line_id bigint,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    kind text DEFAULT 'sp'::text NOT NULL,
    CONSTRAINT ck_project_enroll_requests_kind CHECK ((kind = ANY (ARRAY['sp'::text, 'ncc'::text]))),
    CONSTRAINT ck_project_enroll_requests_product CHECK ((jsonb_typeof(product) = 'object'::text)),
    CONSTRAINT ck_project_enroll_requests_quantity CHECK ((quantity > (0)::numeric)),
    CONSTRAINT ck_project_enroll_requests_status CHECK ((status = ANY (ARRAY['pending'::text, 'approved'::text, 'rejected'::text])))
);


--
-- Name: TABLE project_enroll_requests; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.project_enroll_requests IS 'Request from a supplier company (companies.company_type = ncc) to enroll one product into a project shared with it (main company project or approved shared project of another company). Only super admins approve; on approval the server adds a quotation line to the target project under the owning company (tenant-owned by the supplier company).';


--
-- Name: COLUMN project_enroll_requests.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.project_enroll_requests.id IS 'Primary key.';


--
-- Name: COLUMN project_enroll_requests.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.project_enroll_requests.company_id IS 'Supplier company that sent the request; set from the login session, never from the client.';


--
-- Name: COLUMN project_enroll_requests.project_code; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.project_enroll_requests.project_code IS 'Target project (projects.project_code). Soft reference: the project belongs to another company and may be deleted; the request is kept as history.';


--
-- Name: COLUMN project_enroll_requests.project_company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.project_enroll_requests.project_company_id IS 'Company owning the target project; the line is added under this company on approval.';


--
-- Name: COLUMN project_enroll_requests.product_code; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.project_enroll_requests.product_code IS 'kind sp: product code (products.product_code) of the supplier company at send time. kind ncc: supplier name lower-cased with collapsed spaces (duplicate key).';


--
-- Name: COLUMN project_enroll_requests.product_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.project_enroll_requests.product_name IS 'kind sp: product name at send time (snapshot, shown in lists / notifications). kind ncc: supplier name as typed.';


--
-- Name: COLUMN project_enroll_requests.brand; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.project_enroll_requests.brand IS 'Product brand at send time (snapshot).';


--
-- Name: COLUMN project_enroll_requests.quantity; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.project_enroll_requests.quantity IS 'Quantity to add to the project (> 0).';


--
-- Name: COLUMN project_enroll_requests.product; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.project_enroll_requests.product IS 'Snapshot of the product fields used to build the quotation line (keys read by AddLine); hidden price groups of the requester are zeroed / removed.';


--
-- Name: COLUMN project_enroll_requests.requester_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.project_enroll_requests.requester_id IS 'User who sent the request; NULL after that user is deleted.';


--
-- Name: COLUMN project_enroll_requests.requester_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.project_enroll_requests.requester_name IS 'Display name of the requester when sent.';


--
-- Name: COLUMN project_enroll_requests.status; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.project_enroll_requests.status IS 'pending | approved (line added to the project) | rejected (resolution_note = reason).';


--
-- Name: COLUMN project_enroll_requests.resolution_note; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.project_enroll_requests.resolution_note IS 'Rejection reason (required when rejecting, up to 500 characters).';


--
-- Name: COLUMN project_enroll_requests.resolver_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.project_enroll_requests.resolver_id IS 'Super admin who approved / rejected; NULL after that user is deleted.';


--
-- Name: COLUMN project_enroll_requests.resolver_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.project_enroll_requests.resolver_name IS 'Display name of the approver / rejecter.';


--
-- Name: COLUMN project_enroll_requests.resolved_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.project_enroll_requests.resolved_at IS 'When the request was approved / rejected.';


--
-- Name: COLUMN project_enroll_requests.line_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.project_enroll_requests.line_id IS 'Quotation line (quotation_lines.id) created on approval of a kind sp request; NULL for kind ncc. Soft reference: the line may be deleted later in the project.';


--
-- Name: COLUMN project_enroll_requests.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.project_enroll_requests.created_at IS 'When the request was sent.';


--
-- Name: COLUMN project_enroll_requests.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.project_enroll_requests.updated_at IS 'Last change time.';


--
-- Name: COLUMN project_enroll_requests.kind; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.project_enroll_requests.kind IS 'sp = enroll one product into the project (N67) | ncc = add one supplier name to the project supplier list (project_data key nccThem, N68).';


--
-- Name: project_enroll_requests_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.project_enroll_requests ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.project_enroll_requests_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: project_histories; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.project_histories (
    id bigint NOT NULL,
    company_id uuid NOT NULL,
    project_code text NOT NULL,
    field text NOT NULL,
    old_value text,
    new_value text,
    changed_by_id uuid,
    changed_by_name text,
    changed_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: TABLE project_histories; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.project_histories IS 'Append-only change log of project information (one row per changed field of projects). Written by the projects module, read by the Lark report.';


--
-- Name: COLUMN project_histories.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.project_histories.id IS 'Surrogate primary key (identity).';


--
-- Name: COLUMN project_histories.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.project_histories.company_id IS 'Owning company (tenant) = company of the project.';


--
-- Name: COLUMN project_histories.project_code; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.project_histories.project_code IS 'Project code (projects.project_code). Soft reference - no FK by design: history outlives the project.';


--
-- Name: COLUMN project_histories.field; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.project_histories.field IS 'Vietnamese label of the changed field (e.g. ''Tên dự án'', ''Trạng thái'').';


--
-- Name: COLUMN project_histories.old_value; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.project_histories.old_value IS 'Value before the change, as text ('''' when empty).';


--
-- Name: COLUMN project_histories.new_value; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.project_histories.new_value IS 'Value after the change, as text ('''' when empty).';


--
-- Name: COLUMN project_histories.changed_by_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.project_histories.changed_by_id IS 'users.id of the person who made the change; NULL when unknown or the account was deleted.';


--
-- Name: COLUMN project_histories.changed_by_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.project_histories.changed_by_name IS 'Username snapshot of the person who made the change ('''' when unknown).';


--
-- Name: COLUMN project_histories.changed_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.project_histories.changed_at IS 'When the change happened (DEFAULT now(); never written by the app).';


--
-- Name: project_histories_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.project_histories ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.project_histories_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: projects; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.projects (
    id bigint NOT NULL,
    project_code text,
    project_name text,
    customer_name text,
    address text,
    phone text,
    status text,
    vat_pct numeric DEFAULT 0,
    progress_pct numeric DEFAULT 0,
    note text,
    project_scale text,
    total_area text,
    quoted_area text,
    requirements text,
    segment text,
    quotation_code text,
    custom_groups text,
    custom_floors text,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    draft_name text,
    company_id uuid,
    dezon_url text,
    current_condition text,
    architect text,
    studio text,
    design_team text,
    photographer text,
    contractor text,
    completion_year text,
    platform text,
    created_by text,
    updated_by text,
    project_type text,
    introduction text,
    CONSTRAINT ck_projects_progress_pct CHECK (((progress_pct >= (0)::numeric) AND (progress_pct <= (100)::numeric))),
    CONSTRAINT ck_projects_project_code CHECK ((project_code <> ''::text)),
    CONSTRAINT ck_projects_status CHECK ((status = ANY (ARRAY['Bản nháp'::text, 'Đang thực hiện'::text, 'Hoàn thành'::text]))),
    CONSTRAINT ck_projects_vat_pct CHECK (((vat_pct >= (0)::numeric) AND (vat_pct <= (100)::numeric)))
);


--
-- Name: COLUMN projects.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.projects.id IS 'Surrogate primary key';


--
-- Name: COLUMN projects.project_code; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.projects.project_code IS 'Natural project/draft code generated by the app (DA-YYYYMMDD-HHMMSS plus 2 random chars), globally unique; referenced by child tables';


--
-- Name: COLUMN projects.project_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.projects.project_name IS 'Project name';


--
-- Name: COLUMN projects.customer_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.projects.customer_name IS 'Customer name';


--
-- Name: COLUMN projects.address; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.projects.address IS 'Project / customer address';


--
-- Name: COLUMN projects.phone; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.projects.phone IS 'Customer phone number';


--
-- Name: COLUMN projects.status; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.projects.status IS 'Project status: ''Bản nháp'' (draft, default) | ''Đang thực hiện'' (in progress) | ''Hoàn thành'' (done) - list from public/app.js:2229';


--
-- Name: COLUMN projects.vat_pct; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.projects.vat_pct IS 'VAT rate in percent applied to the quotation';


--
-- Name: COLUMN projects.progress_pct; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.projects.progress_pct IS 'Project progress in percent (0-100)';


--
-- Name: COLUMN projects.note; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.projects.note IS 'Free-text note';


--
-- Name: COLUMN projects.project_scale; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.projects.project_scale IS 'Building scale / size description shown on the quotation cover (free text)';


--
-- Name: COLUMN projects.total_area; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.projects.total_area IS 'Total floor area in m2 (free text typed by the user)';


--
-- Name: COLUMN projects.quoted_area; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.projects.quoted_area IS 'Area used for the quotation in m2 (free text)';


--
-- Name: COLUMN projects.requirements; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.projects.requirements IS 'Customer needs / requirements shown on the cover';


--
-- Name: COLUMN projects.segment; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.projects.segment IS 'Market segment of the project shown on the cover';


--
-- Name: COLUMN projects.quotation_code; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.projects.quotation_code IS 'Quotation number printed on the quotation';


--
-- Name: COLUMN projects.custom_groups; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.projects.custom_groups IS 'User-defined takeoff groups, ''|''-separated list';


--
-- Name: COLUMN projects.custom_floors; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.projects.custom_floors IS 'User-defined floors / rooms in display order, ''|''-separated list (e.g. ''TẦNG 1|TẦNG 2'')';


--
-- Name: COLUMN projects.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.projects.created_at IS 'Creation time';


--
-- Name: COLUMN projects.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.projects.updated_at IS 'Last update time (set by the app on every update)';


--
-- Name: COLUMN projects.draft_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.projects.draft_name IS 'Custom name of this draft';


--
-- Name: COLUMN projects.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.projects.company_id IS 'Owning company (tenant); NULL on 5 legacy rows created before multi-tenancy';


--
-- Name: COLUMN projects.dezon_url; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.projects.dezon_url IS 'URL of the project article on dezon.vn';


--
-- Name: COLUMN projects.current_condition; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.projects.current_condition IS 'Current condition of the site / building shown on the quotation cover (free text); NULL = not entered';


--
-- Name: COLUMN projects.architect; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.projects.architect IS 'Architect of the project (free text, name of person / firm); NULL = not entered';


--
-- Name: COLUMN projects.studio; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.projects.studio IS 'Design studio of the project (free text); NULL = not entered';


--
-- Name: COLUMN projects.design_team; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.projects.design_team IS 'Design team members of the project (free text, comma separated); NULL = not entered';


--
-- Name: COLUMN projects.photographer; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.projects.photographer IS 'Photographer of the project photos (free text); NULL = not entered';


--
-- Name: COLUMN projects.contractor; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.projects.contractor IS 'Construction / fit-out contractor (free text); NULL = not entered';


--
-- Name: COLUMN projects.completion_year; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.projects.completion_year IS 'Year the project was completed (free text, e.g. 2025); NULL = not entered';


--
-- Name: COLUMN projects.platform; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.projects.platform IS 'Platform of the project (free text); NULL = not entered';


--
-- Name: COLUMN projects.created_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.projects.created_by IS 'Username of the account that created the project (null for projects created before 0060).';


--
-- Name: COLUMN projects.updated_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.projects.updated_by IS 'Username of the account that last updated the project row (null when unknown).';


--
-- Name: COLUMN projects.project_type; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.projects.project_type IS 'Kind of building (townhouse, villa, apartment, office...), free text; NULL = not entered';


--
-- Name: COLUMN projects.introduction; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.projects.introduction IS 'Project introduction (free multi-line text, shown on the project detail page); NULL = not entered';


--
-- Name: projects_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.projects ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.projects_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: proposal_discount_items; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.proposal_discount_items (
    id bigint NOT NULL,
    proposal_code text NOT NULL,
    sort_order integer DEFAULT 0,
    product_code text,
    product_name text,
    brand text,
    room text,
    unit text,
    quantity numeric DEFAULT 0,
    original_unit_price numeric DEFAULT 0,
    rate_pct numeric DEFAULT 0,
    unit_price numeric DEFAULT 0,
    amount numeric DEFAULT 0,
    image_urls text,
    CONSTRAINT ck_proposal_discount_items_amount CHECK ((amount >= (0)::numeric)),
    CONSTRAINT ck_proposal_discount_items_original_unit_price CHECK ((original_unit_price >= (0)::numeric)),
    CONSTRAINT ck_proposal_discount_items_quantity CHECK ((quantity >= (0)::numeric)),
    CONSTRAINT ck_proposal_discount_items_sort_order CHECK ((sort_order >= 0)),
    CONSTRAINT ck_proposal_discount_items_unit_price CHECK ((unit_price >= (0)::numeric))
);


--
-- Name: TABLE proposal_discount_items; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.proposal_discount_items IS 'Product lines of a discount proposal (purchase_proposals.proposal_type = ''ck''). Immutable snapshot. Company = company of the parent proposal.';


--
-- Name: COLUMN proposal_discount_items.product_code; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.proposal_discount_items.product_code IS 'Product code snapshot (soft reference - no FK by design).';


--
-- Name: COLUMN proposal_discount_items.original_unit_price; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.proposal_discount_items.original_unit_price IS 'Unit price before the proposed discount.';


--
-- Name: COLUMN proposal_discount_items.rate_pct; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.proposal_discount_items.rate_pct IS 'Proposed supplier discount, percent.';


--
-- Name: COLUMN proposal_discount_items.unit_price; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.proposal_discount_items.unit_price IS 'Unit price after the proposed discount.';


--
-- Name: COLUMN proposal_discount_items.amount; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.proposal_discount_items.amount IS 'round(quantity * unit_price).';


--
-- Name: proposal_discount_items_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.proposal_discount_items ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.proposal_discount_items_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: proposal_payment_installments; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.proposal_payment_installments (
    id bigint NOT NULL,
    proposal_code text NOT NULL,
    sort_order integer DEFAULT 0,
    label text,
    rate_pct numeric DEFAULT 0,
    amount numeric DEFAULT 0,
    due_date date,
    note text,
    CONSTRAINT ck_proposal_payment_installments_amount CHECK ((amount >= (0)::numeric)),
    CONSTRAINT ck_proposal_payment_installments_sort_order CHECK ((sort_order >= 0))
);


--
-- Name: TABLE proposal_payment_installments; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.proposal_payment_installments IS 'Instalments of a payment proposal (purchase_proposals.proposal_type = ''tt''). Immutable snapshot. Company = company of the parent proposal.';


--
-- Name: COLUMN proposal_payment_installments.label; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.proposal_payment_installments.label IS 'Instalment label, e.g. ''Đợt 1''.';


--
-- Name: COLUMN proposal_payment_installments.rate_pct; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.proposal_payment_installments.rate_pct IS 'Share of the order total paid in this instalment, percent.';


--
-- Name: COLUMN proposal_payment_installments.amount; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.proposal_payment_installments.amount IS 'Instalment amount.';


--
-- Name: COLUMN proposal_payment_installments.due_date; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.proposal_payment_installments.due_date IS 'Expected payment date.';


--
-- Name: proposal_payment_installments_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.proposal_payment_installments ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.proposal_payment_installments_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: purchase_order_items; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.purchase_order_items (
    id bigint NOT NULL,
    order_code text,
    product_code text,
    product_name text,
    brand text,
    room text,
    unit text,
    quantity numeric DEFAULT 0,
    unit_price numeric DEFAULT 0,
    amount numeric DEFAULT 0,
    image_urls text,
    sort_order integer DEFAULT 0,
    CONSTRAINT ck_purchase_order_items_amount CHECK ((amount >= (0)::numeric)),
    CONSTRAINT ck_purchase_order_items_amount_formula CHECK ((abs((amount - (quantity * unit_price))) <= GREATEST((1)::numeric, (abs((quantity * unit_price)) * 0.000000001)))),
    CONSTRAINT ck_purchase_order_items_quantity CHECK ((quantity >= (0)::numeric)),
    CONSTRAINT ck_purchase_order_items_sort_order CHECK ((sort_order >= 0)),
    CONSTRAINT ck_purchase_order_items_unit_price CHECK ((unit_price >= (0)::numeric))
);


--
-- Name: COLUMN purchase_order_items.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_order_items.id IS 'Surrogate primary key';


--
-- Name: COLUMN purchase_order_items.order_code; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_order_items.order_code IS 'Parent purchase order code (purchase_orders.order_code)';


--
-- Name: COLUMN purchase_order_items.product_code; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_order_items.product_code IS 'Product code snapshot. Soft reference - no FK by design.';


--
-- Name: COLUMN purchase_order_items.product_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_order_items.product_name IS 'Product name snapshot';


--
-- Name: COLUMN purchase_order_items.brand; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_order_items.brand IS 'Brand snapshot';


--
-- Name: COLUMN purchase_order_items.room; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_order_items.room IS 'Room(s) / location(s) in the project the product is for, comma-separated when merged from several lines';


--
-- Name: COLUMN purchase_order_items.unit; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_order_items.unit IS 'Unit of measure (app falls back to ''Cái'')';


--
-- Name: COLUMN purchase_order_items.quantity; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_order_items.quantity IS 'Ordered quantity';


--
-- Name: COLUMN purchase_order_items.unit_price; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_order_items.unit_price IS 'Purchase unit price';


--
-- Name: COLUMN purchase_order_items.amount; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_order_items.amount IS 'Line amount = quantity * unit_price';


--
-- Name: COLUMN purchase_order_items.image_urls; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_order_items.image_urls IS 'Product image URL snapshot (first image only)';


--
-- Name: COLUMN purchase_order_items.sort_order; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_order_items.sort_order IS 'Zero-based position of the line within the order';


--
-- Name: purchase_order_items_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.purchase_order_items ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.purchase_order_items_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: purchase_orders; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.purchase_orders (
    id bigint NOT NULL,
    order_code text,
    project_code text,
    project_name text,
    category text,
    supplier_name text,
    product_count integer DEFAULT 0,
    subtotal_before_vat numeric DEFAULT 0,
    vat_pct numeric DEFAULT 0,
    vat_amount numeric DEFAULT 0,
    total_amount numeric DEFAULT 0,
    status text DEFAULT 'Đã gửi'::text,
    send_channel text DEFAULT 'Lark'::text,
    send_result text,
    sender_name text,
    department text,
    note text,
    sent_at timestamp with time zone DEFAULT now(),
    requester_id uuid,
    company_id uuid,
    resolver_name text,
    resolved_at timestamp with time zone,
    CONSTRAINT ck_purchase_orders_order_code CHECK ((order_code <> ''::text)),
    CONSTRAINT ck_purchase_orders_product_count CHECK ((product_count >= 0)),
    CONSTRAINT ck_purchase_orders_status CHECK ((status = ANY (ARRAY['Chờ duyệt'::text, 'Đã duyệt'::text, 'Từ chối'::text, 'Đã đặt hàng'::text, 'Đã nhận hàng'::text, 'Đã gửi'::text]))),
    CONSTRAINT ck_purchase_orders_subtotal_before_vat CHECK ((subtotal_before_vat >= (0)::numeric)),
    CONSTRAINT ck_purchase_orders_total_amount CHECK ((total_amount >= (0)::numeric)),
    CONSTRAINT ck_purchase_orders_total_formula CHECK ((abs((total_amount - (subtotal_before_vat + vat_amount))) <= GREATEST((1)::numeric, (abs(total_amount) * 0.000000001)))),
    CONSTRAINT ck_purchase_orders_vat_amount CHECK ((vat_amount >= (0)::numeric)),
    CONSTRAINT ck_purchase_orders_vat_pct CHECK (((vat_pct >= (0)::numeric) AND (vat_pct <= (100)::numeric)))
);


--
-- Name: COLUMN purchase_orders.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_orders.id IS 'Surrogate primary key';


--
-- Name: COLUMN purchase_orders.order_code; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_orders.order_code IS 'Generated purchase order code (MH-...), unique; natural key referenced by order items';


--
-- Name: COLUMN purchase_orders.project_code; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_orders.project_code IS 'Project code at the time of sending. Soft reference - no FK by design: orders outlive their project (project_name keeps the snapshot).';


--
-- Name: COLUMN purchase_orders.project_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_orders.project_name IS 'Project name snapshot at send time';


--
-- Name: COLUMN purchase_orders.category; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_orders.category IS 'Name of the take-off category (node) the order was raised from, e.g. lighting equipment';


--
-- Name: COLUMN purchase_orders.supplier_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_orders.supplier_name IS 'Supplier name (one order per supplier)';


--
-- Name: COLUMN purchase_orders.product_count; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_orders.product_count IS 'Number of product lines in the order';


--
-- Name: COLUMN purchase_orders.subtotal_before_vat; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_orders.subtotal_before_vat IS 'Order total before VAT';


--
-- Name: COLUMN purchase_orders.vat_pct; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_orders.vat_pct IS 'VAT rate in percent';


--
-- Name: COLUMN purchase_orders.vat_amount; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_orders.vat_amount IS 'VAT amount';


--
-- Name: COLUMN purchase_orders.total_amount; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_orders.total_amount IS 'Grand total = subtotal_before_vat + vat_amount';


--
-- Name: COLUMN purchase_orders.status; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_orders.status IS 'Workflow status: Chờ duyệt (pending) -> Đã duyệt (approved) / Từ chối (rejected) -> Đã đặt hàng (ordered) -> Đã nhận hàng (received); ''Đã gửi'' (sent) is the legacy column default';


--
-- Name: COLUMN purchase_orders.send_channel; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_orders.send_channel IS 'Channel the request was sent through (Lark)';


--
-- Name: COLUMN purchase_orders.send_result; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_orders.send_result IS 'Lark send result: pending (saved, not sent yet) / ok (card sent) / loi (send failed). Rows "ok" created before M9.1 are a save-time default, not a confirmed delivery';


--
-- Name: COLUMN purchase_orders.sender_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_orders.sender_name IS 'Free-text name of the person who sent the order';


--
-- Name: COLUMN purchase_orders.department; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_orders.department IS 'Sender''s department';


--
-- Name: COLUMN purchase_orders.note; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_orders.note IS 'Note';


--
-- Name: COLUMN purchase_orders.sent_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_orders.sent_at IS 'When the order was sent / created (default now())';


--
-- Name: COLUMN purchase_orders.requester_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_orders.requester_id IS 'User who requested the order (users.id); notified on approval or rejection';


--
-- Name: COLUMN purchase_orders.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_orders.company_id IS 'Owning company (tenant)';


--
-- Name: COLUMN purchase_orders.resolver_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_orders.resolver_name IS 'Snapshot of the name of the admin who approved or rejected the order; NULL = not resolved yet, or resolved before migration 0009';


--
-- Name: COLUMN purchase_orders.resolved_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_orders.resolved_at IS 'When the order was approved or rejected; NULL = not resolved yet, or resolved before migration 0009';


--
-- Name: purchase_orders_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.purchase_orders ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.purchase_orders_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: purchase_proposals; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.purchase_proposals (
    id bigint NOT NULL,
    proposal_code text NOT NULL,
    proposal_type text DEFAULT 'ck'::text NOT NULL,
    project_code text,
    project_name text,
    category text,
    supplier_name text,
    line_count integer DEFAULT 0,
    original_total numeric DEFAULT 0,
    proposed_total numeric DEFAULT 0,
    discount_amount numeric DEFAULT 0,
    vat_pct numeric DEFAULT 0,
    vat_amount numeric DEFAULT 0,
    total_amount numeric DEFAULT 0,
    status text DEFAULT 'Chờ duyệt'::text,
    sender_name text,
    department text,
    note text,
    resolver_name text,
    resolved_at timestamp with time zone,
    requester_id uuid,
    company_id uuid,
    sent_at timestamp with time zone DEFAULT now(),
    CONSTRAINT ck_purchase_proposals_discount_amount CHECK ((discount_amount >= (0)::numeric)),
    CONSTRAINT ck_purchase_proposals_line_count CHECK ((line_count >= 0)),
    CONSTRAINT ck_purchase_proposals_original_total CHECK ((original_total >= (0)::numeric)),
    CONSTRAINT ck_purchase_proposals_proposal_code CHECK ((proposal_code <> ''::text)),
    CONSTRAINT ck_purchase_proposals_proposal_type CHECK ((proposal_type = ANY (ARRAY['ck'::text, 'tt'::text]))),
    CONSTRAINT ck_purchase_proposals_proposed_total CHECK ((proposed_total >= (0)::numeric)),
    CONSTRAINT ck_purchase_proposals_status CHECK ((status = ANY (ARRAY['Chờ duyệt'::text, 'Đã duyệt'::text, 'Từ chối'::text]))),
    CONSTRAINT ck_purchase_proposals_total_amount CHECK ((total_amount >= (0)::numeric)),
    CONSTRAINT ck_purchase_proposals_vat_amount CHECK ((vat_amount >= (0)::numeric)),
    CONSTRAINT ck_purchase_proposals_vat_pct CHECK (((vat_pct >= (0)::numeric) AND (vat_pct <= (100)::numeric)))
);


--
-- Name: COLUMN purchase_proposals.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_proposals.id IS 'Surrogate primary key';


--
-- Name: COLUMN purchase_proposals.proposal_code; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_proposals.proposal_code IS 'Generated proposal code (CK-... discount, TT-... payment), unique';


--
-- Name: COLUMN purchase_proposals.proposal_type; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_proposals.proposal_type IS 'Proposal type: ''ck'' = discount proposal to supplier, ''tt'' = instalment payment proposal';


--
-- Name: COLUMN purchase_proposals.project_code; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_proposals.project_code IS 'Project code at the time of sending. Soft reference - no FK by design: proposals outlive their project.';


--
-- Name: COLUMN purchase_proposals.project_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_proposals.project_name IS 'Project name snapshot';


--
-- Name: COLUMN purchase_proposals.category; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_proposals.category IS 'Name of the take-off category (node) the proposal was raised from';


--
-- Name: COLUMN purchase_proposals.supplier_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_proposals.supplier_name IS 'Supplier name';


--
-- Name: COLUMN purchase_proposals.line_count; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_proposals.line_count IS 'Number of detail lines (products for ''ck'', instalments for ''tt'')';


--
-- Name: COLUMN purchase_proposals.original_total; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_proposals.original_total IS 'Value before the proposal is applied';


--
-- Name: COLUMN purchase_proposals.proposed_total; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_proposals.proposed_total IS 'Value after the proposal is applied, before VAT (''tt'': sum of instalments)';


--
-- Name: COLUMN purchase_proposals.discount_amount; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_proposals.discount_amount IS 'Amount saved = max(0, original_total - proposed_total)';


--
-- Name: COLUMN purchase_proposals.vat_pct; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_proposals.vat_pct IS 'VAT rate in percent';


--
-- Name: COLUMN purchase_proposals.vat_amount; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_proposals.vat_amount IS 'VAT amount (0 for payment proposals)';


--
-- Name: COLUMN purchase_proposals.total_amount; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_proposals.total_amount IS 'Grand total = proposed_total + vat_amount';


--
-- Name: COLUMN purchase_proposals.status; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_proposals.status IS 'Approval status: Chờ duyệt (pending), Đã duyệt (approved), Từ chối (rejected)';


--
-- Name: COLUMN purchase_proposals.sender_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_proposals.sender_name IS 'Free-text name of the person who sent the proposal';


--
-- Name: COLUMN purchase_proposals.department; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_proposals.department IS 'Sender''s department';


--
-- Name: COLUMN purchase_proposals.note; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_proposals.note IS 'Note';


--
-- Name: COLUMN purchase_proposals.resolver_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_proposals.resolver_name IS 'Display name of the admin who resolved the proposal; written on approval AND on rejection (de-xuat.service.js:44-45)';


--
-- Name: COLUMN purchase_proposals.resolved_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_proposals.resolved_at IS 'When the proposal was approved or rejected';


--
-- Name: COLUMN purchase_proposals.requester_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_proposals.requester_id IS 'User who submitted the proposal (users.id); notified of the decision';


--
-- Name: COLUMN purchase_proposals.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_proposals.company_id IS 'Owning company (tenant)';


--
-- Name: COLUMN purchase_proposals.sent_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.purchase_proposals.sent_at IS 'When the proposal was sent / created (default now())';


--
-- Name: purchase_proposals_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.purchase_proposals ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.purchase_proposals_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: quotation_lines; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.quotation_lines (
    id bigint NOT NULL,
    project_code text,
    line_no text,
    zone text,
    room text,
    drawing_code text,
    product_code text,
    product_name text,
    brand text,
    unit text,
    quantity numeric DEFAULT 0,
    dealer_price numeric DEFAULT 0,
    profit_pct numeric DEFAULT 0,
    selling_price numeric DEFAULT 0,
    customer_discount_pct numeric DEFAULT 0,
    unit_price numeric DEFAULT 0,
    amount numeric DEFAULT 0,
    markup_pct numeric DEFAULT 0,
    margin_pct numeric DEFAULT 0,
    profit_amount numeric DEFAULT 0,
    status text,
    note text,
    sort_order numeric DEFAULT 0,
    created_at timestamp with time zone DEFAULT now(),
    group_code text,
    category text,
    floor text,
    supplier_name text,
    description text,
    size text,
    image_urls text,
    retail_price numeric,
    dealer_discount_pct numeric,
    is_manual_entry bigint,
    is_saved_to_catalog bigint,
    extra jsonb,
    supplier_discount_pct numeric,
    CONSTRAINT ck_quotation_lines_amount CHECK ((amount >= (0)::numeric)),
    CONSTRAINT ck_quotation_lines_amount_formula CHECK ((abs((amount - (quantity * unit_price))) <= GREATEST((1)::numeric, (abs((quantity * unit_price)) * 0.000000001)))),
    CONSTRAINT ck_quotation_lines_customer_discount_pct CHECK (((customer_discount_pct >= (0)::numeric) AND (customer_discount_pct <= (100)::numeric))),
    CONSTRAINT ck_quotation_lines_dealer_discount_pct CHECK (((dealer_discount_pct >= (0)::numeric) AND (dealer_discount_pct <= (100)::numeric))),
    CONSTRAINT ck_quotation_lines_dealer_price CHECK ((dealer_price >= (0)::numeric)),
    CONSTRAINT ck_quotation_lines_dealer_price_formula CHECK ((abs((dealer_price - (retail_price * ((1)::numeric - (dealer_discount_pct / 100.0))))) <= GREATEST((1)::numeric, (abs(retail_price) * 0.000000001)))),
    CONSTRAINT ck_quotation_lines_is_manual_entry CHECK ((is_manual_entry = ANY (ARRAY[(0)::bigint, (1)::bigint]))),
    CONSTRAINT ck_quotation_lines_is_saved_to_catalog CHECK ((is_saved_to_catalog = ANY (ARRAY[(0)::bigint, (1)::bigint]))),
    CONSTRAINT ck_quotation_lines_project_code CHECK ((project_code <> ''::text)),
    CONSTRAINT ck_quotation_lines_quantity CHECK ((quantity >= (0)::numeric)),
    CONSTRAINT ck_quotation_lines_retail_price CHECK ((retail_price >= (0)::numeric)),
    CONSTRAINT ck_quotation_lines_selling_price CHECK ((selling_price >= (0)::numeric)),
    CONSTRAINT ck_quotation_lines_supplier_discount_pct CHECK (((supplier_discount_pct >= (0)::numeric) AND (supplier_discount_pct <= (100)::numeric))),
    CONSTRAINT ck_quotation_lines_unit_price CHECK ((unit_price >= (0)::numeric)),
    CONSTRAINT ck_quotation_lines_unit_price_formula CHECK ((abs((unit_price - (selling_price * ((1)::numeric - (customer_discount_pct / 100.0))))) <= GREATEST((1)::numeric, (abs(selling_price) * 0.000000001))))
);


--
-- Name: COLUMN quotation_lines.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.quotation_lines.id IS 'Surrogate primary key (line id used by the UI)';


--
-- Name: COLUMN quotation_lines.project_code; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.quotation_lines.project_code IS 'Code of the project/draft this takeoff line belongs to (projects.project_code)';


--
-- Name: COLUMN quotation_lines.line_no; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.quotation_lines.line_no IS 'DEPRECATED: always String(sort_order); written, never read.';


--
-- Name: COLUMN quotation_lines.zone; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.quotation_lines.zone IS 'DEPRECATED: never referenced by the app (the API field khuVuc maps to room).';


--
-- Name: COLUMN quotation_lines.room; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.quotation_lines.room IS 'Room / area where the item is installed (app field khuVuc)';


--
-- Name: COLUMN quotation_lines.drawing_code; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.quotation_lines.drawing_code IS 'Reference code of the item on the design drawing';


--
-- Name: COLUMN quotation_lines.product_code; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.quotation_lines.product_code IS 'Product code snapshot, user-editable. Soft reference - no FK by design: product codes are not unique (variants share one code).';


--
-- Name: COLUMN quotation_lines.product_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.quotation_lines.product_name IS 'Product / item name (snapshot)';


--
-- Name: COLUMN quotation_lines.brand; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.quotation_lines.brand IS 'Brand (snapshot)';


--
-- Name: COLUMN quotation_lines.unit; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.quotation_lines.unit IS 'Unit of measure (default ''Cái'')';


--
-- Name: COLUMN quotation_lines.quantity; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.quotation_lines.quantity IS 'Quantity';


--
-- Name: COLUMN quotation_lines.dealer_price; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.quotation_lines.dealer_price IS 'Cost price = list_price * (1 - dealer_discount_pct/100), rounded to VND';


--
-- Name: COLUMN quotation_lines.profit_pct; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.quotation_lines.profit_pct IS 'Profit percent applied on list price to get selling price (can be negative)';


--
-- Name: COLUMN quotation_lines.selling_price; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.quotation_lines.selling_price IS 'Selling price per unit before customer discount';


--
-- Name: COLUMN quotation_lines.customer_discount_pct; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.quotation_lines.customer_discount_pct IS 'Discount percent given to the customer';


--
-- Name: COLUMN quotation_lines.unit_price; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.quotation_lines.unit_price IS 'Net unit price = selling_price * (1 - customer_discount_pct/100)';


--
-- Name: COLUMN quotation_lines.amount; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.quotation_lines.amount IS 'Line total = quantity * unit_price (VND)';


--
-- Name: COLUMN quotation_lines.markup_pct; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.quotation_lines.markup_pct IS 'DEPRECATED: derived, written by calc_, never read (the client recomputes it).';


--
-- Name: COLUMN quotation_lines.margin_pct; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.quotation_lines.margin_pct IS 'DEPRECATED: derived, written by calc_, never read (the client recomputes it).';


--
-- Name: COLUMN quotation_lines.profit_amount; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.quotation_lines.profit_amount IS 'DEPRECATED: derived, written by calc_, never read (the client recomputes it).';


--
-- Name: COLUMN quotation_lines.status; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.quotation_lines.status IS 'Free-text status of the line (currently always empty)';


--
-- Name: COLUMN quotation_lines.note; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.quotation_lines.note IS 'Free-text note';


--
-- Name: COLUMN quotation_lines.sort_order; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.quotation_lines.sort_order IS 'Sort position of the line inside the project (app field stt)';


--
-- Name: COLUMN quotation_lines.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.quotation_lines.created_at IS 'Creation time';


--
-- Name: COLUMN quotation_lines.group_code; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.quotation_lines.group_code IS 'Takeoff tree node of the line: cover-sheet item code such as ''3.2.6.1'' or a user-defined group name';


--
-- Name: COLUMN quotation_lines.category; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.quotation_lines.category IS 'Product category / work item of the line, copied from the product''s hang_muc (e.g. ''Thiết bị đèn'', ''Thiết bị vệ sinh'', ''Sơn nước'')';


--
-- Name: COLUMN quotation_lines.floor; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.quotation_lines.floor IS 'Floor / room section the line is placed under (e.g. ''TẦNG 1'', ''WC MASTER'')';


--
-- Name: COLUMN quotation_lines.supplier_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.quotation_lines.supplier_name IS 'Supplier name (snapshot)';


--
-- Name: COLUMN quotation_lines.description; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.quotation_lines.description IS 'Product description / technical info (snapshot)';


--
-- Name: COLUMN quotation_lines.size; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.quotation_lines.size IS 'Dimensions / specification text (snapshot)';


--
-- Name: COLUMN quotation_lines.image_urls; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.quotation_lines.image_urls IS 'Product image URLs (snapshot); one or several URLs separated by newlines';


--
-- Name: COLUMN quotation_lines.retail_price; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.quotation_lines.retail_price IS 'Supplier list / retail price per unit before dealer discount (app field donGiaVon)';


--
-- Name: COLUMN quotation_lines.dealer_discount_pct; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.quotation_lines.dealer_discount_pct IS 'Dealer discount percent received from the supplier';


--
-- Name: COLUMN quotation_lines.is_manual_entry; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.quotation_lines.is_manual_entry IS 'DEPRECATED: always 0; no client code reads or sets it.';


--
-- Name: COLUMN quotation_lines.is_saved_to_catalog; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.quotation_lines.is_saved_to_catalog IS 'DEPRECATED: always 0; no client code reads or sets it.';


--
-- Name: COLUMN quotation_lines.extra; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.quotation_lines.extra IS 'Extra per-line attributes as JSON object (keys seen: nganh = trade, dxGiam)';


--
-- Name: COLUMN quotation_lines.supplier_discount_pct; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.quotation_lines.supplier_discount_pct IS 'Extra discount percent from the supplier at purchase time';


--
-- Name: quotation_lines_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.quotation_lines ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.quotation_lines_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: request_advances; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.request_advances (
    request_id bigint NOT NULL,
    needed_date date NOT NULL,
    amount_vnd numeric(18,0) NOT NULL,
    CONSTRAINT ck_request_advances_amount CHECK ((amount_vnd > (0)::numeric))
);


--
-- Name: TABLE request_advances; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.request_advances IS 'Request-only advance details (one row per submission); no ledger/payroll effect.';


--
-- Name: request_approval_steps; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.request_approval_steps (
    id bigint NOT NULL,
    request_id bigint NOT NULL,
    step_no integer NOT NULL,
    label text NOT NULL,
    state text NOT NULL,
    approvers jsonb NOT NULL,
    requester_id uuid NOT NULL,
    request_created_at timestamp with time zone NOT NULL,
    decided_by uuid,
    decided_by_name text,
    decided_at timestamp with time zone,
    note text,
    CONSTRAINT ck_request_approval_steps_approvers CHECK (((jsonb_typeof(approvers) = 'array'::text) AND (jsonb_array_length(approvers) > 0))),
    CONSTRAINT ck_request_approval_steps_decision CHECK ((((state = ANY (ARRAY['done'::text, 'rejected'::text])) AND (decided_by IS NOT NULL) AND (decided_by_name IS NOT NULL) AND ((char_length(decided_by_name) >= 1) AND (char_length(decided_by_name) <= 200)) AND (decided_at IS NOT NULL)) OR ((state = ANY (ARRAY['waiting'::text, 'active'::text, 'skipped'::text])) AND (decided_by IS NULL) AND (decided_by_name IS NULL) AND (decided_at IS NULL) AND (note IS NULL)))),
    CONSTRAINT ck_request_approval_steps_label CHECK (((char_length(label) >= 1) AND (char_length(label) <= 200))),
    CONSTRAINT ck_request_approval_steps_note CHECK (((note IS NULL) OR (char_length(note) <= 2000))),
    CONSTRAINT ck_request_approval_steps_state CHECK ((state = ANY (ARRAY['waiting'::text, 'active'::text, 'done'::text, 'rejected'::text, 'skipped'::text]))),
    CONSTRAINT ck_request_approval_steps_step_no CHECK ((step_no > 0))
);


--
-- Name: TABLE request_approval_steps; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.request_approval_steps IS 'Snapshot of approval steps at submission time; approvers is [{id,name}] (requester removed), state transitions are transactional.';


--
-- Name: COLUMN request_approval_steps.approvers; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.request_approval_steps.approvers IS 'JSON array [{id, name}] of active same-company users assigned at submit time; requester excluded.';


--
-- Name: COLUMN request_approval_steps.requester_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.request_approval_steps.requester_id IS 'Immutable snapshot of parent requester_id; used to exclude own requests from inbox without joining.';


--
-- Name: COLUMN request_approval_steps.request_created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.request_approval_steps.request_created_at IS 'Immutable snapshot of parent created_at; used for inbox server-side ordering/cursor.';


--
-- Name: request_approval_steps_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.request_approval_steps ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.request_approval_steps_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: request_asset_details; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.request_asset_details (
    request_id bigint NOT NULL,
    asset_kind text NOT NULL,
    description text NOT NULL,
    need_by_date date NOT NULL,
    CONSTRAINT ck_request_asset_details_desc CHECK (((char_length(description) >= 1) AND (char_length(description) <= 300))),
    CONSTRAINT ck_request_asset_details_kind CHECK ((asset_kind = ANY (ARRAY['Laptop'::text, 'Màn hình'::text, 'Điện thoại'::text, 'Đồ bảo hộ lao động'::text, 'Dụng cụ thi công'::text, 'Khác'::text])))
);


--
-- Name: TABLE request_asset_details; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.request_asset_details IS 'Request-only equipment assignment details; does not touch it_assets or holder.';


--
-- Name: request_attendance_corrections; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.request_attendance_corrections (
    request_id bigint NOT NULL,
    work_date date NOT NULL,
    check_in text,
    check_out text,
    CONSTRAINT ck_request_attendance_corrections_any CHECK (((check_in IS NOT NULL) OR (check_out IS NOT NULL))),
    CONSTRAINT ck_request_attendance_corrections_check_in CHECK (((check_in IS NULL) OR (check_in ~ '^([01][0-9]|2[0-3]):[0-5][0-9]$'::text))),
    CONSTRAINT ck_request_attendance_corrections_check_out CHECK (((check_out IS NULL) OR (check_out ~ '^([01][0-9]|2[0-3]):[0-5][0-9]$'::text))),
    CONSTRAINT ck_request_attendance_corrections_order CHECK (((check_in IS NULL) OR (check_out IS NULL) OR (check_out > check_in)))
);


--
-- Name: TABLE request_attendance_corrections; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.request_attendance_corrections IS 'Request-only attendance explanation details (one row per submission); does not edit attendance logs.';


--
-- Name: request_events; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.request_events (
    id bigint NOT NULL,
    request_id bigint NOT NULL,
    event text NOT NULL,
    step_no integer,
    actor_id uuid NOT NULL,
    actor_name text NOT NULL,
    note text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_request_events_actor_name CHECK (((char_length(actor_name) >= 1) AND (char_length(actor_name) <= 200))),
    CONSTRAINT ck_request_events_event CHECK ((event = ANY (ARRAY['created'::text, 'approved'::text, 'rejected'::text]))),
    CONSTRAINT ck_request_events_note CHECK (((note IS NULL) OR (char_length(note) <= 2000))),
    CONSTRAINT ck_request_events_step CHECK ((((event = 'created'::text) AND (step_no IS NULL)) OR ((event = ANY (ARRAY['approved'::text, 'rejected'::text])) AND (step_no IS NOT NULL)))),
    CONSTRAINT ck_request_events_step_no CHECK (((step_no IS NULL) OR (step_no > 0)))
);


--
-- Name: TABLE request_events; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.request_events IS 'Append-only request audit events written in the same transaction as create/decision; no PII payload beyond actor name snapshot/note.';


--
-- Name: request_events_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.request_events ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.request_events_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: request_idempotency; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.request_idempotency (
    id bigint NOT NULL,
    company_id uuid NOT NULL,
    actor_id uuid NOT NULL,
    idempotency_key uuid NOT NULL,
    fingerprint text NOT NULL,
    request_id bigint NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_request_idempotency_fingerprint CHECK ((char_length(fingerprint) > 0)),
    CONSTRAINT ck_request_idempotency_request_id CHECK ((request_id > 0))
);


--
-- Name: TABLE request_idempotency; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.request_idempotency IS 'Per company+actor+idempotency key claim for request creation; fingerprint hides payload.';


--
-- Name: request_idempotency_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.request_idempotency ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.request_idempotency_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: request_payments; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.request_payments (
    request_id bigint NOT NULL,
    payee text NOT NULL,
    amount_vnd numeric(18,0) NOT NULL,
    due_date date NOT NULL,
    CONSTRAINT ck_request_payments_amount CHECK ((amount_vnd > (0)::numeric)),
    CONSTRAINT ck_request_payments_payee CHECK (((char_length(payee) >= 1) AND (char_length(payee) <= 300)))
);


--
-- Name: TABLE request_payments; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.request_payments IS 'Request-only payment request details; not supplier purchase payment proposals.';


--
-- Name: request_policies; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.request_policies (
    id bigint NOT NULL,
    company_id uuid NOT NULL,
    request_type text NOT NULL,
    enabled boolean DEFAULT false NOT NULL,
    steps jsonb DEFAULT '[]'::jsonb NOT NULL,
    version integer NOT NULL,
    updated_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_request_policies_steps_array CHECK (((jsonb_typeof(steps) = 'array'::text) AND (jsonb_array_length(steps) <= 10))),
    CONSTRAINT ck_request_policies_type CHECK ((request_type = ANY (ARRAY['attendance_explain'::text, 'business_trip'::text, 'advance'::text, 'reimbursement'::text, 'payment_request'::text, 'purchase_request'::text, 'equipment_request'::text, 'resignation'::text]))),
    CONSTRAINT ck_request_policies_version CHECK ((version > 0))
);


--
-- Name: TABLE request_policies; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.request_policies IS 'Company-scoped request-type approval policy; default off (no row = disabled). steps is a bounded JSON array [{label, approverIds}] validated by backend.';


--
-- Name: COLUMN request_policies.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.request_policies.id IS 'Primary key (identity bigint).';


--
-- Name: COLUMN request_policies.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.request_policies.company_id IS 'Owning company (tenant); from session/effective company, never client body.';


--
-- Name: COLUMN request_policies.request_type; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.request_policies.request_type IS 'One of the 8 request-only types.';


--
-- Name: COLUMN request_policies.enabled; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.request_policies.enabled IS 'Whether employees may submit this type; false by default.';


--
-- Name: COLUMN request_policies.steps; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.request_policies.steps IS 'Ordered approval steps snapshot source: [{label, approverIds:[uuid]}]; max 10; active same-company users validated by service.';


--
-- Name: COLUMN request_policies.version; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.request_policies.version IS 'Optimistic locking version for PUT; starts at 1.';


--
-- Name: COLUMN request_policies.updated_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.request_policies.updated_by IS 'Soft reference to users.id of the last company admin; null when deleted.';


--
-- Name: COLUMN request_policies.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.request_policies.created_at IS 'Row creation time.';


--
-- Name: COLUMN request_policies.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.request_policies.updated_at IS 'Last policy change time.';


--
-- Name: request_policies_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.request_policies ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.request_policies_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: request_purchase_details; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.request_purchase_details (
    request_id bigint NOT NULL,
    item text NOT NULL,
    quantity_text text NOT NULL,
    estimated_amount_vnd numeric(18,0),
    need_by_date date NOT NULL,
    CONSTRAINT ck_request_purchase_details_amount CHECK (((estimated_amount_vnd IS NULL) OR (estimated_amount_vnd > (0)::numeric))),
    CONSTRAINT ck_request_purchase_details_item CHECK (((char_length(item) >= 1) AND (char_length(item) <= 300))),
    CONSTRAINT ck_request_purchase_details_qty CHECK (((char_length(quantity_text) >= 1) AND (char_length(quantity_text) <= 100)))
);


--
-- Name: TABLE request_purchase_details; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.request_purchase_details IS 'Request-only purchase request details; does not create purchase orders/proposals.';


--
-- Name: request_reimbursements; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.request_reimbursements (
    request_id bigint NOT NULL,
    event_date date NOT NULL,
    amount_vnd numeric(18,0) NOT NULL,
    related_advance_id bigint,
    CONSTRAINT ck_request_reimbursements_advance CHECK (((related_advance_id IS NULL) OR (related_advance_id > 0))),
    CONSTRAINT ck_request_reimbursements_amount CHECK ((amount_vnd > (0)::numeric))
);


--
-- Name: TABLE request_reimbursements; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.request_reimbursements IS 'Request-only reimbursement details; related_advance_id is a soft reference to an owned advance submission in the same company.';


--
-- Name: request_resignations; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.request_resignations (
    request_id bigint NOT NULL,
    requested_last_day date NOT NULL,
    handover_note text,
    CONSTRAINT ck_request_resignations_note CHECK (((handover_note IS NULL) OR (char_length(handover_note) <= 2000)))
);


--
-- Name: TABLE request_resignations; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.request_resignations IS 'Request-only resignation notice details; does not change employee profile/account/payroll.';


--
-- Name: request_submissions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.request_submissions (
    id bigint NOT NULL,
    company_id uuid NOT NULL,
    request_type text NOT NULL,
    requester_id uuid NOT NULL,
    requester_name text NOT NULL,
    title text NOT NULL,
    reason text DEFAULT ''::text NOT NULL,
    status text NOT NULL,
    version integer DEFAULT 1 NOT NULL,
    policy_version integer NOT NULL,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    resolved_at timestamp with time zone,
    CONSTRAINT ck_request_submissions_policy_version CHECK ((policy_version > 0)),
    CONSTRAINT ck_request_submissions_reason CHECK ((char_length(reason) <= 2000)),
    CONSTRAINT ck_request_submissions_requester_name CHECK (((char_length(requester_name) >= 1) AND (char_length(requester_name) <= 200))),
    CONSTRAINT ck_request_submissions_resolved CHECK ((((status = 'pending'::text) AND (resolved_at IS NULL)) OR ((status = ANY (ARRAY['approved'::text, 'rejected'::text])) AND (resolved_at IS NOT NULL)))),
    CONSTRAINT ck_request_submissions_status CHECK ((status = ANY (ARRAY['pending'::text, 'approved'::text, 'rejected'::text]))),
    CONSTRAINT ck_request_submissions_title CHECK (((char_length(title) >= 1) AND (char_length(title) <= 500))),
    CONSTRAINT ck_request_submissions_type CHECK ((request_type = ANY (ARRAY['attendance_explain'::text, 'business_trip'::text, 'advance'::text, 'reimbursement'::text, 'payment_request'::text, 'purchase_request'::text, 'equipment_request'::text, 'resignation'::text]))),
    CONSTRAINT ck_request_submissions_version CHECK ((version > 0))
);


--
-- Name: TABLE request_submissions; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.request_submissions IS 'Request-only submissions by one company user; source of truth for status/version. Effects to HR/finance/purchasing/IT are intentionally absent.';


--
-- Name: COLUMN request_submissions.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.request_submissions.id IS 'Primary key (identity bigint); API returns decimal string.';


--
-- Name: COLUMN request_submissions.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.request_submissions.company_id IS 'Owning company (tenant); set from session/effective company.';


--
-- Name: COLUMN request_submissions.request_type; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.request_submissions.request_type IS 'Type key (8 allowed values).';


--
-- Name: COLUMN request_submissions.requester_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.request_submissions.requester_id IS 'Soft reference to users.id (submitter snapshot; may outlive account).';


--
-- Name: COLUMN request_submissions.requester_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.request_submissions.requester_name IS 'Display-name snapshot of submitter at creation.';


--
-- Name: COLUMN request_submissions.title; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.request_submissions.title IS 'Server-generated summary shown in lists; never accepted from client.';


--
-- Name: COLUMN request_submissions.reason; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.request_submissions.reason IS 'Trimmed reason/description, 0..2000 Unicode code points.';


--
-- Name: COLUMN request_submissions.status; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.request_submissions.status IS 'pending -> approved | rejected.';


--
-- Name: COLUMN request_submissions.version; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.request_submissions.version IS 'Optimistic locking version; starts at 1, increments on each decision.';


--
-- Name: COLUMN request_submissions.policy_version; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.request_submissions.policy_version IS 'Snapshot of policy version used when submitted.';


--
-- Name: COLUMN request_submissions.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.request_submissions.created_at IS 'Submission time (UTC).';


--
-- Name: COLUMN request_submissions.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.request_submissions.updated_at IS 'Last status/step change time (UTC).';


--
-- Name: COLUMN request_submissions.resolved_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.request_submissions.resolved_at IS 'Decision finish time; non-null iff status is approved/rejected.';


--
-- Name: request_submissions_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.request_submissions ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.request_submissions_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: request_trips; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.request_trips (
    request_id bigint NOT NULL,
    place text NOT NULL,
    from_date date NOT NULL,
    to_date date NOT NULL,
    estimated_amount_vnd numeric(18,0),
    CONSTRAINT ck_request_trips_amount CHECK (((estimated_amount_vnd IS NULL) OR (estimated_amount_vnd > (0)::numeric))),
    CONSTRAINT ck_request_trips_dates CHECK ((to_date >= from_date)),
    CONSTRAINT ck_request_trips_place CHECK (((char_length(place) >= 1) AND (char_length(place) <= 300)))
);


--
-- Name: TABLE request_trips; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.request_trips IS 'Request-only business trip details (one row per submission).';


--
-- Name: sales_bid_registrations; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.sales_bid_registrations (
    id bigint NOT NULL,
    lead_id bigint NOT NULL,
    contractor_name text NOT NULL,
    phone text NOT NULL,
    ref text DEFAULT ''::text NOT NULL,
    source text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_sales_bid_registrations_contractor_name CHECK (((char_length(contractor_name) >= 2) AND (char_length(contractor_name) <= 200))),
    CONSTRAINT ck_sales_bid_registrations_phone CHECK ((phone ~ '^[0-9]{9,12}$'::text)),
    CONSTRAINT ck_sales_bid_registrations_ref CHECK ((char_length(ref) <= 100)),
    CONSTRAINT ck_sales_bid_registrations_source CHECK ((char_length(source) <= 100))
);


--
-- Name: TABLE sales_bid_registrations; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.sales_bid_registrations IS 'Contractors who registered for a bid invitation on bid.vuathau.com.vn, written back by that site (child of sales_leads, company comes from the lead).';


--
-- Name: COLUMN sales_bid_registrations.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_bid_registrations.id IS 'Primary key.';


--
-- Name: COLUMN sales_bid_registrations.lead_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_bid_registrations.lead_id IS 'Lead (bid invitation) the contractor registered for; rows are deleted with it.';


--
-- Name: COLUMN sales_bid_registrations.contractor_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_bid_registrations.contractor_name IS 'Contractor (company or person) name as typed on the public site.';


--
-- Name: COLUMN sales_bid_registrations.phone; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_bid_registrations.phone IS 'Contact phone, digits only (spaces, dots and "+" removed by the service).';


--
-- Name: COLUMN sales_bid_registrations.ref; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_bid_registrations.ref IS 'Reference of the registration on the public site (its own id / code); empty = none.';


--
-- Name: COLUMN sales_bid_registrations.source; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_bid_registrations.source IS 'Site that sent the registration, e.g. "Vua Thầu"; empty = unknown.';


--
-- Name: COLUMN sales_bid_registrations.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_bid_registrations.created_at IS 'When the registration was received.';


--
-- Name: sales_bid_registrations_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.sales_bid_registrations ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.sales_bid_registrations_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: sales_lead_activities; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.sales_lead_activities (
    id bigint NOT NULL,
    lead_id bigint NOT NULL,
    activity_date date NOT NULL,
    activity_kind text NOT NULL,
    title text NOT NULL,
    content text DEFAULT ''::text NOT NULL,
    outcome text DEFAULT ''::text NOT NULL,
    next_follow_up_date date,
    next_note text DEFAULT ''::text NOT NULL,
    author_name text DEFAULT ''::text NOT NULL,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_sales_lead_activities_activity_kind CHECK ((activity_kind = ANY (ARRAY['call'::text, 'meeting'::text, 'site'::text, 'zalo'::text, 'email'::text, 'quote'::text, 'note'::text]))),
    CONSTRAINT ck_sales_lead_activities_outcome CHECK ((outcome = ANY (ARRAY[''::text, 'good'::text, 'neutral'::text, 'bad'::text]))),
    CONSTRAINT ck_sales_lead_activities_title CHECK ((title <> ''::text))
);


--
-- Name: TABLE sales_lead_activities; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.sales_lead_activities IS 'Customer-care log of a sales lead (child of sales_leads; company comes from the lead).';


--
-- Name: COLUMN sales_lead_activities.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_activities.id IS 'Primary key.';


--
-- Name: COLUMN sales_lead_activities.lead_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_activities.lead_id IS 'Owning lead; rows are deleted with it.';


--
-- Name: COLUMN sales_lead_activities.activity_date; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_activities.activity_date IS 'Business date of the contact.';


--
-- Name: COLUMN sales_lead_activities.activity_kind; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_activities.activity_kind IS 'call / meeting / site / zalo / email / quote / note.';


--
-- Name: COLUMN sales_lead_activities.title; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_activities.title IS 'Short title.';


--
-- Name: COLUMN sales_lead_activities.content; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_activities.content IS 'What happened.';


--
-- Name: COLUMN sales_lead_activities.outcome; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_activities.outcome IS 'Customer reaction: good / neutral / bad, empty for plain notes.';


--
-- Name: COLUMN sales_lead_activities.next_follow_up_date; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_activities.next_follow_up_date IS 'Planned next contact date; null = none.';


--
-- Name: COLUMN sales_lead_activities.next_note; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_activities.next_note IS 'What to do at the next contact.';


--
-- Name: COLUMN sales_lead_activities.author_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_activities.author_name IS 'Display name of the writer at the time (snapshot).';


--
-- Name: COLUMN sales_lead_activities.created_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_activities.created_by IS 'User who wrote the row; set null if the user is deleted.';


--
-- Name: COLUMN sales_lead_activities.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_activities.created_at IS 'Row creation time.';


--
-- Name: sales_lead_activities_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.sales_lead_activities ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.sales_lead_activities_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: sales_lead_appointments; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.sales_lead_appointments (
    id bigint NOT NULL,
    lead_id bigint NOT NULL,
    appointment_date date NOT NULL,
    start_time text DEFAULT ''::text NOT NULL,
    end_time text DEFAULT ''::text NOT NULL,
    title text NOT NULL,
    meeting_mode text DEFAULT ''::text NOT NULL,
    place text DEFAULT ''::text NOT NULL,
    goal text DEFAULT ''::text NOT NULL,
    members jsonb DEFAULT '[]'::jsonb NOT NULL,
    prep_items jsonb DEFAULT '[]'::jsonb NOT NULL,
    status text DEFAULT 'planned'::text NOT NULL,
    author_name text DEFAULT ''::text NOT NULL,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_sales_lead_appointments_end_time CHECK (((end_time = ''::text) OR (end_time ~ '^([01][0-9]|2[0-3]):[0-5][0-9]$'::text))),
    CONSTRAINT ck_sales_lead_appointments_end_time_after_start CHECK (((start_time = ''::text) OR (end_time = ''::text) OR (end_time > start_time))),
    CONSTRAINT ck_sales_lead_appointments_members CHECK ((jsonb_typeof(members) = 'array'::text)),
    CONSTRAINT ck_sales_lead_appointments_prep_items CHECK ((jsonb_typeof(prep_items) = 'array'::text)),
    CONSTRAINT ck_sales_lead_appointments_start_time CHECK (((start_time = ''::text) OR (start_time ~ '^([01][0-9]|2[0-3]):[0-5][0-9]$'::text))),
    CONSTRAINT ck_sales_lead_appointments_status CHECK ((status = ANY (ARRAY['planned'::text, 'done'::text, 'cancelled'::text]))),
    CONSTRAINT ck_sales_lead_appointments_title CHECK ((title <> ''::text))
);


--
-- Name: TABLE sales_lead_appointments; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.sales_lead_appointments IS 'Planned meetings with a sales lead (Việc tiếp theo; child of sales_leads, company comes from the lead).';


--
-- Name: COLUMN sales_lead_appointments.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_appointments.id IS 'Primary key.';


--
-- Name: COLUMN sales_lead_appointments.lead_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_appointments.lead_id IS 'Owning lead; rows are deleted with it.';


--
-- Name: COLUMN sales_lead_appointments.appointment_date; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_appointments.appointment_date IS 'Meeting date.';


--
-- Name: COLUMN sales_lead_appointments.start_time; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_appointments.start_time IS 'Start time HH:MM (local Vietnam time); empty = not set.';


--
-- Name: COLUMN sales_lead_appointments.end_time; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_appointments.end_time IS 'End time HH:MM; empty = not set.';


--
-- Name: COLUMN sales_lead_appointments.title; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_appointments.title IS 'Short title.';


--
-- Name: COLUMN sales_lead_appointments.meeting_mode; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_appointments.meeting_mode IS 'How the meeting happens (Họp trực tiếp, Online, ...). Open list, no CHECK.';


--
-- Name: COLUMN sales_lead_appointments.place; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_appointments.place IS 'Meeting place / link.';


--
-- Name: COLUMN sales_lead_appointments.goal; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_appointments.goal IS 'Goal of the meeting.';


--
-- Name: COLUMN sales_lead_appointments.members; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_appointments.members IS 'Document read/written whole: ["display name", ...] - attendees.';


--
-- Name: COLUMN sales_lead_appointments.prep_items; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_appointments.prep_items IS 'Document read/written whole: [{"text": text, "done": bool}] - preparation checklist.';


--
-- Name: COLUMN sales_lead_appointments.status; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_appointments.status IS 'planned / done / cancelled.';


--
-- Name: COLUMN sales_lead_appointments.author_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_appointments.author_name IS 'Display name of the writer at the time (snapshot).';


--
-- Name: COLUMN sales_lead_appointments.created_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_appointments.created_by IS 'User who created the row; set null if the user is deleted.';


--
-- Name: COLUMN sales_lead_appointments.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_appointments.created_at IS 'Row creation time.';


--
-- Name: COLUMN sales_lead_appointments.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_appointments.updated_at IS 'Last change time (set by the service).';


--
-- Name: sales_lead_appointments_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.sales_lead_appointments ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.sales_lead_appointments_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: sales_lead_insights; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.sales_lead_insights (
    id bigint NOT NULL,
    lead_id bigint NOT NULL,
    content jsonb NOT NULL,
    engine text NOT NULL,
    model_name text DEFAULT ''::text NOT NULL,
    sources jsonb DEFAULT '[]'::jsonb NOT NULL,
    warning text DEFAULT ''::text NOT NULL,
    created_by uuid,
    generated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_sales_lead_insights_content CHECK ((jsonb_typeof(content) = 'object'::text)),
    CONSTRAINT ck_sales_lead_insights_engine CHECK ((engine = ANY (ARRAY['gemini'::text, 'rules'::text]))),
    CONSTRAINT ck_sales_lead_insights_sources CHECK ((jsonb_typeof(sources) = 'array'::text))
);


--
-- Name: TABLE sales_lead_insights; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.sales_lead_insights IS 'Generated analyses of a sales lead (AI or rule based); the newest row is shown (child of sales_leads).';


--
-- Name: COLUMN sales_lead_insights.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_insights.id IS 'Primary key.';


--
-- Name: COLUMN sales_lead_insights.lead_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_insights.lead_id IS 'Owning lead; rows are deleted with it.';


--
-- Name: COLUMN sales_lead_insights.content; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_insights.content IS 'Document read/written whole: {"actions","strategy","ideas","roadmap"} as returned to the UI.';


--
-- Name: COLUMN sales_lead_insights.engine; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_insights.engine IS 'gemini = Gemini API answer; rules = server-side rule-based fallback.';


--
-- Name: COLUMN sales_lead_insights.model_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_insights.model_name IS 'Gemini model used; empty for rules.';


--
-- Name: COLUMN sales_lead_insights.sources; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_insights.sources IS 'Document read/written whole: [{"kind","date","summary","by"}] - data the analysis was built from.';


--
-- Name: COLUMN sales_lead_insights.warning; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_insights.warning IS 'Why the rule-based fallback was used (Vietnamese, shown to the user); empty when Gemini answered.';


--
-- Name: COLUMN sales_lead_insights.created_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_insights.created_by IS 'User who asked for the analysis; set null if the user is deleted.';


--
-- Name: COLUMN sales_lead_insights.generated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_insights.generated_at IS 'Generation time.';


--
-- Name: sales_lead_insights_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.sales_lead_insights ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.sales_lead_insights_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: sales_lead_recordings; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.sales_lead_recordings (
    id bigint NOT NULL,
    lead_id bigint NOT NULL,
    kind text DEFAULT 'meeting'::text NOT NULL,
    title text DEFAULT ''::text NOT NULL,
    duration_sec integer DEFAULT 0 NOT NULL,
    status text DEFAULT 'processing'::text NOT NULL,
    engine text DEFAULT 'live'::text NOT NULL,
    model text DEFAULT ''::text NOT NULL,
    error_message text DEFAULT ''::text NOT NULL,
    summary text DEFAULT ''::text NOT NULL,
    lines jsonb DEFAULT '[]'::jsonb NOT NULL,
    live_lines jsonb DEFAULT '[]'::jsonb NOT NULL,
    audio_path text DEFAULT ''::text NOT NULL,
    audio_mime text DEFAULT ''::text NOT NULL,
    audio_bytes bigint DEFAULT 0 NOT NULL,
    staff_name text DEFAULT ''::text NOT NULL,
    customer_name text DEFAULT ''::text NOT NULL,
    author_name text DEFAULT ''::text NOT NULL,
    activity_id bigint,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    audio_complete boolean DEFAULT false NOT NULL,
    CONSTRAINT ck_sales_lead_recordings_audio_bytes CHECK ((audio_bytes >= 0)),
    CONSTRAINT ck_sales_lead_recordings_duration_sec CHECK ((duration_sec >= 0)),
    CONSTRAINT ck_sales_lead_recordings_engine CHECK ((engine = ANY (ARRAY['gemini'::text, 'live'::text]))),
    CONSTRAINT ck_sales_lead_recordings_kind CHECK ((kind = ANY (ARRAY['meeting'::text, 'call'::text]))),
    CONSTRAINT ck_sales_lead_recordings_lines CHECK ((jsonb_typeof(lines) = 'array'::text)),
    CONSTRAINT ck_sales_lead_recordings_live_lines CHECK ((jsonb_typeof(live_lines) = 'array'::text)),
    CONSTRAINT ck_sales_lead_recordings_status CHECK ((status = ANY (ARRAY['processing'::text, 'done'::text, 'failed'::text])))
);


--
-- Name: TABLE sales_lead_recordings; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.sales_lead_recordings IS 'Conversations recorded from the Live panel of a sales lead: audio file + speaker-separated transcript (staff / customer) and summary made by Gemini in the background (child of sales_leads, company comes from the lead).';


--
-- Name: COLUMN sales_lead_recordings.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_recordings.id IS 'Primary key.';


--
-- Name: COLUMN sales_lead_recordings.lead_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_recordings.lead_id IS 'Owning lead; rows are deleted with it.';


--
-- Name: COLUMN sales_lead_recordings.kind; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_recordings.kind IS 'meeting / call (same values as sales_lead_activities.activity_kind).';


--
-- Name: COLUMN sales_lead_recordings.title; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_recordings.title IS 'Title shown in the list (same as the linked care activity title).';


--
-- Name: COLUMN sales_lead_recordings.duration_sec; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_recordings.duration_sec IS 'Recording length in seconds (reported by the browser).';


--
-- Name: COLUMN sales_lead_recordings.status; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_recordings.status IS 'processing (Gemini running in background) / done / failed.';


--
-- Name: COLUMN sales_lead_recordings.engine; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_recordings.engine IS 'gemini (lines from Gemini, or Gemini attempted) / live (lines = browser live transcript, no AI configured).';


--
-- Name: COLUMN sales_lead_recordings.model; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_recordings.model IS 'Gemini model used; empty when engine = live.';


--
-- Name: COLUMN sales_lead_recordings.error_message; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_recordings.error_message IS 'Short Vietnamese error of the last failed AI run; empty otherwise.';


--
-- Name: COLUMN sales_lead_recordings.summary; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_recordings.summary IS 'Short Vietnamese summary from Gemini; empty when none.';


--
-- Name: COLUMN sales_lead_recordings.lines; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_recordings.lines IS 'Document read/written whole: [{"who": "nv"|"kh", "t": text, "at": seconds}] - final transcript (AI result or manual fix).';


--
-- Name: COLUMN sales_lead_recordings.live_lines; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_recordings.live_lines IS 'Document read/written whole: same shape as lines - transcript captured live in the browser (kept as the AI hint / fallback).';


--
-- Name: COLUMN sales_lead_recordings.audio_path; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_recordings.audio_path IS 'Path of the audio file inside the file store (UPLOAD_DIR, served at /files/<path>); empty = no audio.';


--
-- Name: COLUMN sales_lead_recordings.audio_mime; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_recordings.audio_mime IS 'MIME type of the uploaded audio (without codecs parameter); empty = no audio.';


--
-- Name: COLUMN sales_lead_recordings.audio_bytes; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_recordings.audio_bytes IS 'Size of the audio file in bytes; 0 = no audio.';


--
-- Name: COLUMN sales_lead_recordings.staff_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_recordings.staff_name IS 'Display name of the staff speaker at the time (snapshot).';


--
-- Name: COLUMN sales_lead_recordings.customer_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_recordings.customer_name IS 'Display name of the customer speaker at the time (snapshot).';


--
-- Name: COLUMN sales_lead_recordings.author_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_recordings.author_name IS 'Display name of the user who saved the recording (snapshot).';


--
-- Name: COLUMN sales_lead_recordings.activity_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_recordings.activity_id IS 'Care activity created for this recording (content rewritten when the transcript changes); set null if that activity is deleted.';


--
-- Name: COLUMN sales_lead_recordings.created_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_recordings.created_by IS 'User who created the row; set null if the user is deleted.';


--
-- Name: COLUMN sales_lead_recordings.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_recordings.created_at IS 'Row creation time.';


--
-- Name: COLUMN sales_lead_recordings.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_recordings.updated_at IS 'Last change time (set by the service; also used to detect a stuck processing run).';


--
-- Name: COLUMN sales_lead_recordings.audio_complete; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_recordings.audio_complete IS 'true = the browser reported the audio file covers the whole conversation (AI transcribes from audio); false = partial or no audio (AI works from live_lines when present).';


--
-- Name: sales_lead_recordings_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.sales_lead_recordings ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.sales_lead_recordings_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: sales_lead_scopes; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.sales_lead_scopes (
    id bigint NOT NULL,
    company_id uuid NOT NULL,
    user_id uuid NOT NULL,
    lead_ids bigint[] DEFAULT '{}'::bigint[] NOT NULL,
    updated_by text DEFAULT ''::text NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: TABLE sales_lead_scopes; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.sales_lead_scopes IS 'Sales leads an account may see (N25). No row = every lead of the company; a row = only the leads in lead_ids. Company admins / super are never restricted.';


--
-- Name: COLUMN sales_lead_scopes.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_scopes.id IS 'Primary key.';


--
-- Name: COLUMN sales_lead_scopes.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_scopes.company_id IS 'Owning company.';


--
-- Name: COLUMN sales_lead_scopes.user_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_scopes.user_id IS 'Restricted account (staff / subadmin); row deleted with the account.';


--
-- Name: COLUMN sales_lead_scopes.lead_ids; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_scopes.lead_ids IS 'Ids of sales_leads the account may see (no foreign key: ids of deleted leads are ignored). Empty = sees no lead.';


--
-- Name: COLUMN sales_lead_scopes.updated_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_scopes.updated_by IS 'Username of the last editor (or of the account itself when a lead it created was appended).';


--
-- Name: COLUMN sales_lead_scopes.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_scopes.updated_at IS 'Last change time.';


--
-- Name: sales_lead_scopes_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.sales_lead_scopes ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.sales_lead_scopes_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: sales_lead_scores; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.sales_lead_scores (
    lead_id bigint NOT NULL,
    checks jsonb DEFAULT '{}'::jsonb NOT NULL,
    history jsonb DEFAULT '[]'::jsonb NOT NULL,
    updated_by text DEFAULT ''::text NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_sales_lead_scores_checks CHECK ((jsonb_typeof(checks) = 'object'::text)),
    CONSTRAINT ck_sales_lead_scores_history CHECK ((jsonb_typeof(history) = 'array'::text))
);


--
-- Name: TABLE sales_lead_scores; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.sales_lead_scores IS 'Deal score checklist of a sales lead: 6 criteria x 4 questions (child of sales_leads, one row per lead).';


--
-- Name: COLUMN sales_lead_scores.lead_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_scores.lead_id IS 'Owning lead (primary key); row is deleted with it.';


--
-- Name: COLUMN sales_lead_scores.checks; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_scores.checks IS 'Document read/written whole: {"<criterion key>": [bool x4]} - which questions are answered yes.';


--
-- Name: COLUMN sales_lead_scores.history; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_scores.history IS 'Document read/written whole: [{"at": ISO time, "score": deal score}] appended on each save (capped by the service).';


--
-- Name: COLUMN sales_lead_scores.updated_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_scores.updated_by IS 'Display name of the last editor (snapshot).';


--
-- Name: COLUMN sales_lead_scores.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_scores.updated_at IS 'Last save time.';


--
-- Name: sales_lead_tasks; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.sales_lead_tasks (
    id bigint NOT NULL,
    lead_id bigint NOT NULL,
    title text NOT NULL,
    due_date date,
    assignees jsonb DEFAULT '[]'::jsonb NOT NULL,
    note text DEFAULT ''::text NOT NULL,
    is_done boolean DEFAULT false NOT NULL,
    done_at timestamp with time zone,
    task_source text DEFAULT ''::text NOT NULL,
    author_name text DEFAULT ''::text NOT NULL,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_sales_lead_tasks_assignees CHECK ((jsonb_typeof(assignees) = 'array'::text)),
    CONSTRAINT ck_sales_lead_tasks_done_at CHECK ((is_done OR (done_at IS NULL))),
    CONSTRAINT ck_sales_lead_tasks_task_source CHECK ((task_source = ANY (ARRAY[''::text, 'ai'::text]))),
    CONSTRAINT ck_sales_lead_tasks_title CHECK ((title <> ''::text))
);


--
-- Name: TABLE sales_lead_tasks; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.sales_lead_tasks IS 'To-do items of a sales lead (Danh sách Task; child of sales_leads, company comes from the lead).';


--
-- Name: COLUMN sales_lead_tasks.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_tasks.id IS 'Primary key.';


--
-- Name: COLUMN sales_lead_tasks.lead_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_tasks.lead_id IS 'Owning lead; rows are deleted with it.';


--
-- Name: COLUMN sales_lead_tasks.title; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_tasks.title IS 'What to do.';


--
-- Name: COLUMN sales_lead_tasks.due_date; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_tasks.due_date IS 'Deadline; null = none.';


--
-- Name: COLUMN sales_lead_tasks.assignees; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_tasks.assignees IS 'Document read/written whole: [{"name": text, "username": text}] - people doing it.';


--
-- Name: COLUMN sales_lead_tasks.note; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_tasks.note IS 'Free note.';


--
-- Name: COLUMN sales_lead_tasks.is_done; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_tasks.is_done IS 'True when finished.';


--
-- Name: COLUMN sales_lead_tasks.done_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_tasks.done_at IS 'When it was marked done; null while open.';


--
-- Name: COLUMN sales_lead_tasks.task_source; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_tasks.task_source IS 'Empty = typed by a user; ai = created from an AI suggestion.';


--
-- Name: COLUMN sales_lead_tasks.author_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_tasks.author_name IS 'Display name of the writer at the time (snapshot).';


--
-- Name: COLUMN sales_lead_tasks.created_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_tasks.created_by IS 'User who created the row; set null if the user is deleted.';


--
-- Name: COLUMN sales_lead_tasks.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_tasks.created_at IS 'Row creation time.';


--
-- Name: COLUMN sales_lead_tasks.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_lead_tasks.updated_at IS 'Last change time (set by the service).';


--
-- Name: sales_lead_tasks_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.sales_lead_tasks ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.sales_lead_tasks_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: sales_leads; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.sales_leads (
    id bigint NOT NULL,
    company_id uuid NOT NULL,
    customer_name text NOT NULL,
    phone text DEFAULT ''::text NOT NULL,
    email text DEFAULT ''::text NOT NULL,
    address text DEFAULT ''::text NOT NULL,
    lead_source text DEFAULT ''::text NOT NULL,
    sales_unit text DEFAULT 'dan-dung'::text NOT NULL,
    stage text DEFAULT 'tiep-can'::text NOT NULL,
    board_stage text,
    project_type text DEFAULT ''::text NOT NULL,
    scale_note text DEFAULT ''::text NOT NULL,
    estimated_value_vnd numeric(18,0) DEFAULT 0 NOT NULL,
    categories text[] DEFAULT '{}'::text[] NOT NULL,
    concept_note text DEFAULT ''::text NOT NULL,
    note text DEFAULT ''::text NOT NULL,
    is_partner_handover boolean DEFAULT false NOT NULL,
    creator_name text DEFAULT ''::text NOT NULL,
    manager_name text DEFAULT ''::text NOT NULL,
    assignees jsonb DEFAULT '[]'::jsonb NOT NULL,
    handoff jsonb,
    boq_file_name text DEFAULT ''::text NOT NULL,
    project_code text,
    won_at timestamp with time zone,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    stage_changed_at timestamp with time zone DEFAULT now() NOT NULL,
    bid_title text DEFAULT ''::text NOT NULL,
    bid_province text DEFAULT ''::text NOT NULL,
    bid_ward text DEFAULT ''::text NOT NULL,
    bid_description text DEFAULT ''::text NOT NULL,
    bid_result text DEFAULT ''::text NOT NULL,
    bid_open_date date,
    bid_deadline date,
    bid_start_date date,
    bid_finish_date date,
    CONSTRAINT ck_sales_leads_assignees CHECK ((jsonb_typeof(assignees) = 'array'::text)),
    CONSTRAINT ck_sales_leads_board_stage CHECK (((board_stage IS NULL) OR (board_stage = ANY (ARRAY['intake'::text, 'concept'::text, 'drafting'::text, 'review'::text, 'approved'::text, 'prep'::text, 'structure'::text, 'finishing'::text, 'acceptance'::text, 'handover'::text])))),
    CONSTRAINT ck_sales_leads_customer_name CHECK ((customer_name <> ''::text)),
    CONSTRAINT ck_sales_leads_estimated_value_vnd CHECK ((estimated_value_vnd >= (0)::numeric)),
    CONSTRAINT ck_sales_leads_handoff CHECK (((handoff IS NULL) OR (jsonb_typeof(handoff) = 'object'::text))),
    CONSTRAINT ck_sales_leads_sales_unit CHECK ((sales_unit = ANY (ARRAY['dan-dung'::text, 'du-an'::text]))),
    CONSTRAINT ck_sales_leads_stage CHECK ((stage = ANY (ARRAY['tiep-can'::text, 'giao-ns'::text, 'tu-van'::text, 'bao-gia'::text, 'dam-phan'::text, 'chot-hd'::text, 'bao-gia-thi-cong'::text, 'thiet-ke'::text, 'thi-cong'::text, 'khong-tham-gia'::text, 'truot-thau'::text, 'spam'::text])))
);


--
-- Name: TABLE sales_leads; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.sales_leads IS 'Sales lead / opportunity in the Kinh doanh pipeline (tenant-owned root table).';


--
-- Name: COLUMN sales_leads.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_leads.id IS 'Primary key.';


--
-- Name: COLUMN sales_leads.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_leads.company_id IS 'Owning company; set from the login session, never from the client.';


--
-- Name: COLUMN sales_leads.customer_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_leads.customer_name IS 'Customer (person or company) name shown on the card.';


--
-- Name: COLUMN sales_leads.phone; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_leads.phone IS 'Customer phone, free text.';


--
-- Name: COLUMN sales_leads.email; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_leads.email IS 'Customer email, free text.';


--
-- Name: COLUMN sales_leads.address; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_leads.address IS 'Project / customer address.';


--
-- Name: COLUMN sales_leads.lead_source; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_leads.lead_source IS 'Where the lead came from (Giới thiệu, Website, ...). Open list, no CHECK.';


--
-- Name: COLUMN sales_leads.sales_unit; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_leads.sales_unit IS 'Sales department: dan-dung (residential) / du-an (projects).';


--
-- Name: COLUMN sales_leads.stage; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_leads.stage IS 'Pipeline stage key (frontend STAGES in kinhDoanhData.js).';


--
-- Name: COLUMN sales_leads.board_stage; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_leads.board_stage IS 'Sub-stage on the Thiết kế / Thi công boards; null = not placed on a board yet.';


--
-- Name: COLUMN sales_leads.project_type; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_leads.project_type IS 'Building type (Nhà phố, Biệt thự, ...).';


--
-- Name: COLUMN sales_leads.scale_note; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_leads.scale_note IS 'Free-text scale, e.g. "200m2 x 3 tầng".';


--
-- Name: COLUMN sales_leads.estimated_value_vnd; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_leads.estimated_value_vnd IS 'Value typed by sales, VND. Ignored for display when project_code is set (quote total wins).';


--
-- Name: COLUMN sales_leads.categories; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_leads.categories IS 'Work categories requested (display only, never filtered on).';


--
-- Name: COLUMN sales_leads.concept_note; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_leads.concept_note IS 'Design concept / style wishes.';


--
-- Name: COLUMN sales_leads.note; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_leads.note IS 'General note.';


--
-- Name: COLUMN sales_leads.is_partner_handover; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_leads.is_partner_handover IS 'True when the signed job is handed to a partner company.';


--
-- Name: COLUMN sales_leads.creator_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_leads.creator_name IS 'Display name of the salesperson who created the lead (free text, may differ from created_by).';


--
-- Name: COLUMN sales_leads.manager_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_leads.manager_name IS 'Display name of the managing salesperson (free text).';


--
-- Name: COLUMN sales_leads.assignees; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_leads.assignees IS 'Document read/written whole: [{"name": text, "role": text}] - people on the card.';


--
-- Name: COLUMN sales_leads.handoff; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_leads.handoff IS 'Document read/written whole: last handoff slip {"status","dept","requestedAt","assignee"}; null = none.';


--
-- Name: COLUMN sales_leads.boq_file_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_leads.boq_file_name IS 'Name of the BOQ file the customer sent (name only, no upload yet).';


--
-- Name: COLUMN sales_leads.project_code; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_leads.project_code IS 'Linked QS project (projects.project_code); its quote total is shown as the lead value.';


--
-- Name: COLUMN sales_leads.won_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_leads.won_at IS 'Set by the service when the lead first enters a won stage (chot-hd, thiet-ke, thi-cong, bao-gia-thi-cong); cleared when moved back.';


--
-- Name: COLUMN sales_leads.created_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_leads.created_by IS 'User who created the row; set null if the user is deleted.';


--
-- Name: COLUMN sales_leads.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_leads.created_at IS 'Row creation time.';


--
-- Name: COLUMN sales_leads.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_leads.updated_at IS 'Last change time (set by the service).';


--
-- Name: COLUMN sales_leads.stage_changed_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_leads.stage_changed_at IS 'When the lead entered its current stage (set by the service when stage changes; backfilled from updated_at).';


--
-- Name: COLUMN sales_leads.bid_title; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_leads.bid_title IS 'Public project title of the bid invitation; empty = "<project_type> – <customer_name>".';


--
-- Name: COLUMN sales_leads.bid_province; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_leads.bid_province IS 'Province / city shown publicly on bid.vuathau.com.vn.';


--
-- Name: COLUMN sales_leads.bid_ward; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_leads.bid_ward IS 'Ward / commune shown publicly; never the detailed address.';


--
-- Name: COLUMN sales_leads.bid_description; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_leads.bid_description IS 'Public description: lines "1. ..." are headings, lines "- ..." are bullets.';


--
-- Name: COLUMN sales_leads.bid_result; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_leads.bid_result IS 'Public announcement of the bid result; empty = not announced.';


--
-- Name: COLUMN sales_leads.bid_open_date; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_leads.bid_open_date IS 'Date bidding opens (business date, Vietnam time); null = the day the lead was switched to Mời thầu.';


--
-- Name: COLUMN sales_leads.bid_deadline; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_leads.bid_deadline IS 'Last day to join the bid (business date, Vietnam time); null = 30 days after the lead was switched to Mời thầu.';


--
-- Name: COLUMN sales_leads.bid_start_date; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_leads.bid_start_date IS 'Expected construction start date; null = not set.';


--
-- Name: COLUMN sales_leads.bid_finish_date; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_leads.bid_finish_date IS 'Expected completion date; null = not set.';


--
-- Name: sales_leads_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.sales_leads ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.sales_leads_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: sales_live_suggestions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.sales_live_suggestions (
    id bigint NOT NULL,
    lead_id bigint NOT NULL,
    content jsonb DEFAULT '{}'::jsonb NOT NULL,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_sales_live_suggestions_content CHECK ((jsonb_typeof(content) = 'object'::text))
);


--
-- Name: TABLE sales_live_suggestions; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.sales_live_suggestions IS 'AI suggestions shown to staff during a Live conversation with a sales lead, one row per suggestion round (child of sales_leads, company comes from the lead).';


--
-- Name: COLUMN sales_live_suggestions.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_live_suggestions.id IS 'Primary key.';


--
-- Name: COLUMN sales_live_suggestions.lead_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_live_suggestions.lead_id IS 'Owning lead; rows are deleted with it.';


--
-- Name: COLUMN sales_live_suggestions.content; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_live_suggestions.content IS 'Document read/written whole: {"stage", "insight", "answers": [{"q", "a"}], "ask": [text], "missing": [text], "model"}.';


--
-- Name: COLUMN sales_live_suggestions.created_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_live_suggestions.created_by IS 'User running the Live session; set null if the user is deleted.';


--
-- Name: COLUMN sales_live_suggestions.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.sales_live_suggestions.created_at IS 'When the AI finished this round.';


--
-- Name: sales_live_suggestions_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.sales_live_suggestions ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.sales_live_suggestions_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: schema_migrations; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.schema_migrations (
    version text NOT NULL,
    name text NOT NULL,
    checksum text NOT NULL,
    applied_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: system_settings; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.system_settings (
    setting_key text NOT NULL,
    setting_value jsonb,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_by text,
    CONSTRAINT ck_system_settings_setting_key CHECK ((setting_key <> ''::text))
);


--
-- Name: TABLE system_settings; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.system_settings IS 'System-wide default settings saved by a super admin, readable by every signed-in user (not per company).';


--
-- Name: COLUMN system_settings.setting_key; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.system_settings.setting_key IS 'Section key: appearance, general or display.';


--
-- Name: COLUMN system_settings.setting_value; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.system_settings.setting_value IS 'JSON object of default values for the section; replaced as a whole on every save.';


--
-- Name: COLUMN system_settings.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.system_settings.updated_at IS 'Time of the last save.';


--
-- Name: COLUMN system_settings.updated_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.system_settings.updated_by IS 'Username of the last editor.';


--
-- Name: user_dezon_suppliers; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.user_dezon_suppliers (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    company_id uuid NOT NULL,
    user_id uuid NOT NULL,
    supplier_names text[] DEFAULT '{}'::text[] NOT NULL,
    updated_by text,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    supplier_brands jsonb DEFAULT '{}'::jsonb NOT NULL,
    CONSTRAINT ck_user_dezon_suppliers_supplier_brands CHECK ((jsonb_typeof(supplier_brands) = 'object'::text))
);


--
-- Name: TABLE user_dezon_suppliers; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.user_dezon_suppliers IS 'Suppliers of the main company catalog designated to one account of a supplier company (N62): the account always sees products of these suppliers with prices in every place (read only, nothing copied), bypassing the company type ceiling. Other accounts of the company are not affected. No row = nothing designated. Only effective while companies.company_type = ncc.';


--
-- Name: COLUMN user_dezon_suppliers.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.user_dezon_suppliers.id IS 'Primary key.';


--
-- Name: COLUMN user_dezon_suppliers.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.user_dezon_suppliers.company_id IS 'Company of the account (users.company_id) when the row was saved; rows of another company are ignored.';


--
-- Name: COLUMN user_dezon_suppliers.user_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.user_dezon_suppliers.user_id IS 'Account the suppliers are designated to; one row per account.';


--
-- Name: COLUMN user_dezon_suppliers.supplier_names; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.user_dezon_suppliers.supplier_names IS 'Supplier names (products.supplier_name of the main company catalog), matched ignoring case and extra spaces. Same-brand products of other suppliers are not affected.';


--
-- Name: COLUMN user_dezon_suppliers.updated_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.user_dezon_suppliers.updated_by IS 'Username of the account that last changed the row.';


--
-- Name: COLUMN user_dezon_suppliers.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.user_dezon_suppliers.updated_at IS 'Last change time.';


--
-- Name: COLUMN user_dezon_suppliers.supplier_brands; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.user_dezon_suppliers.supplier_brands IS 'Brand limits per designated supplier (N65): {"<supplier name as in supplier_names>": ["<brand>", ...]}. A supplier without a key (or with an empty list) = every brand of that supplier, including brands added later; with a key = only products whose brand is in the list (matched ignoring case and extra spaces), products of that supplier without a brand are not designated. {} = no limits.';


--
-- Name: user_product_scopes; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.user_product_scopes (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    company_id uuid NOT NULL,
    user_id uuid NOT NULL,
    mode text DEFAULT 'all'::text NOT NULL,
    show_dezon boolean DEFAULT true NOT NULL,
    updated_by text,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_user_product_scopes_mode CHECK ((mode = ANY (ARRAY['all'::text, 'own'::text, 'none'::text])))
);


--
-- Name: TABLE user_product_scopes; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.user_product_scopes IS 'Which catalog products a staff account may see (N60): all, only products the account created in its company (own), or none; plus whether shared Dezon catalog products are visible. No row = all + show_dezon true. Super, company admins and platform Mods are never limited.';


--
-- Name: COLUMN user_product_scopes.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.user_product_scopes.id IS 'Primary key.';


--
-- Name: COLUMN user_product_scopes.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.user_product_scopes.company_id IS 'Company of the account (users.company_id) when the row was saved; rows of another company are ignored.';


--
-- Name: COLUMN user_product_scopes.user_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.user_product_scopes.user_id IS 'Staff account the scope applies to; one row per account.';


--
-- Name: COLUMN user_product_scopes.mode; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.user_product_scopes.mode IS 'all = every catalog product, own = only products of the company created by this account (products.created_by = username), none = no product.';


--
-- Name: COLUMN user_product_scopes.show_dezon; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.user_product_scopes.show_dezon IS 'Whether shared Dezon catalog products are visible (ignored when mode = none).';


--
-- Name: COLUMN user_product_scopes.updated_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.user_product_scopes.updated_by IS 'Username of the account that last changed the row.';


--
-- Name: COLUMN user_product_scopes.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.user_product_scopes.updated_at IS 'Last change time.';


--
-- Name: user_sessions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.user_sessions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    CONSTRAINT ck_user_sessions_expires_at CHECK ((expires_at > created_at))
);


--
-- Name: TABLE user_sessions; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.user_sessions IS 'Server-side login sessions (M1.2): one row per login; the signed token carries the row id (sid). Logout deletes the row so the token stops working immediately. Cross-company table, always accessed without company scope.';


--
-- Name: COLUMN user_sessions.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.user_sessions.id IS 'Session id, embedded in the token payload as "sid"';


--
-- Name: COLUMN user_sessions.user_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.user_sessions.user_id IS 'Account that logged in; sessions are deleted with the account';


--
-- Name: COLUMN user_sessions.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.user_sessions.created_at IS 'Login time';


--
-- Name: COLUMN user_sessions.expires_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.user_sessions.expires_at IS 'Same as the token expiry (login time + 7 days); rows past this time are ignored and cleaned up at the next login of the account';


--
-- Name: users; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.users (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    username text NOT NULL,
    full_name text DEFAULT ''::text,
    password_hash text NOT NULL,
    role text DEFAULT 'staff'::text NOT NULL,
    is_active boolean DEFAULT true NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    last_login_at timestamp with time zone,
    permissions text DEFAULT ''::text,
    company_id uuid,
    email text,
    department text,
    ui_preferences jsonb DEFAULT '{}'::jsonb NOT NULL,
    has_product_approval boolean DEFAULT false NOT NULL,
    custom_role_id uuid,
    is_platform_mod boolean DEFAULT false NOT NULL,
    has_all_companies boolean DEFAULT false NOT NULL,
    is_dev boolean DEFAULT false NOT NULL,
    CONSTRAINT ck_users_all_companies CHECK (((NOT has_all_companies) OR is_platform_mod)),
    CONSTRAINT ck_users_is_dev CHECK (((NOT is_dev) OR (role = 'super'::text))),
    CONSTRAINT ck_users_platform_mod CHECK (((NOT is_platform_mod) OR ((company_id IS NULL) AND (role = 'staff'::text) AND (custom_role_id IS NOT NULL)))),
    CONSTRAINT ck_users_role CHECK ((role = ANY (ARRAY['super'::text, 'admin'::text, 'subadmin'::text, 'staff'::text]))),
    CONSTRAINT ck_users_username CHECK ((username = lower(username)))
);


--
-- Name: COLUMN users.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.users.id IS 'User primary key';


--
-- Name: COLUMN users.username; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.users.username IS 'Login name, always lowercase';


--
-- Name: COLUMN users.full_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.users.full_name IS 'Full name of the user ('''' when not provided)';


--
-- Name: COLUMN users.password_hash; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.users.password_hash IS 'bcrypt hash of the password';


--
-- Name: COLUMN users.role; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.users.role IS 'Access role: super (system admin), admin (company owner), subadmin (manages staff accounts within own rights), staff';


--
-- Name: COLUMN users.is_active; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.users.is_active IS 'False when the account is locked';


--
-- Name: COLUMN users.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.users.created_at IS 'When the account was created';


--
-- Name: COLUMN users.last_login_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.users.last_login_at IS 'Time of the most recent successful login';


--
-- Name: COLUMN users.permissions; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.users.permissions IS 'Comma-separated permission keys for staff ('''' for admin/super = unrestricted)';


--
-- Name: COLUMN users.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.users.company_id IS 'Company the user belongs to; null = not assigned to any company (non-super accounts cannot log in until assigned, migration 0088).';


--
-- Name: COLUMN users.email; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.users.email IS 'User email; can be used to log in instead of the username';


--
-- Name: COLUMN users.department; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.users.department IS 'Department of the user (shown in the new-product Lark report)';


--
-- Name: COLUMN users.ui_preferences; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.users.ui_preferences IS 'Per-user UI preferences (saved column sets etc.); inner keys are not renamed';


--
-- Name: COLUMN users.has_product_approval; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.users.has_product_approval IS 'Company admin may approve products and grant sp_duyet to staff; set only by system super admin';


--
-- Name: COLUMN users.custom_role_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.users.custom_role_id IS 'Custom access role (access_roles); null = permissions from access_grants / legacy permissions as before.';


--
-- Name: COLUMN users.is_platform_mod; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.users.is_platform_mod IS 'Platform (Dezon Pro) moderator: belongs to no company, works as staff inside one assigned company per request with the rights of its custom role.';


--
-- Name: COLUMN users.has_all_companies; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.users.has_all_companies IS 'Platform moderator may work in every company, including companies created later; false = only platform_mod_companies rows.';


--
-- Name: COLUMN users.is_dev; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.users.is_dev IS 'Dezon Pro developer: a super admin (role super) that cannot create, edit, lock, delete or reset the password of super admins without this flag. Only super admins without this flag may set or clear it.';


--
-- Name: work_item_histories; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.work_item_histories (
    id bigint NOT NULL,
    work_item_id uuid NOT NULL,
    field text,
    old_value text,
    new_value text,
    changed_by_id uuid,
    changed_by_name text,
    changed_at timestamp with time zone DEFAULT now(),
    company_id uuid
);


--
-- Name: COLUMN work_item_histories.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.work_item_histories.id IS 'Surrogate primary key';


--
-- Name: COLUMN work_item_histories.work_item_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.work_item_histories.work_item_id IS 'Work item. Soft reference - no FK by design: the "deleted" history row is written after the work item is removed.';


--
-- Name: COLUMN work_item_histories.field; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.work_item_histories.field IS 'Human-readable (Vietnamese) label of the changed field or event, e.g. ''GHI CHÚ'', ''TẠO CÔNG TÁC'', ''XOÁ CÔNG TÁC''';


--
-- Name: COLUMN work_item_histories.old_value; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.work_item_histories.old_value IS 'Value before the change';


--
-- Name: COLUMN work_item_histories.new_value; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.work_item_histories.new_value IS 'Value after the change';


--
-- Name: COLUMN work_item_histories.changed_by_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.work_item_histories.changed_by_id IS 'User who made the change (users.id)';


--
-- Name: COLUMN work_item_histories.changed_by_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.work_item_histories.changed_by_name IS 'Username snapshot of who made the change';


--
-- Name: COLUMN work_item_histories.changed_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.work_item_histories.changed_at IS 'When the change was made (default now())';


--
-- Name: COLUMN work_item_histories.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.work_item_histories.company_id IS 'Owning company (tenant)';


--
-- Name: work_item_histories_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.work_item_histories ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.work_item_histories_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: work_items; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.work_items (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    company_id uuid,
    quotation_type text DEFAULT 'kt_chitiet'::text NOT NULL,
    calculation_mode text DEFAULT 'item'::text NOT NULL,
    group_code text,
    category text DEFAULT ''::text NOT NULL,
    name text DEFAULT ''::text NOT NULL,
    unit text,
    quantity numeric,
    area numeric,
    coefficient numeric,
    contractor_unit_price numeric,
    unit_price numeric,
    note text,
    image_urls text,
    specifications text,
    scope text,
    document_url text,
    is_approved boolean DEFAULT false NOT NULL,
    approved_by text,
    approved_at timestamp with time zone,
    created_by text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_by text,
    updated_at timestamp with time zone,
    sort_order integer DEFAULT 0 NOT NULL,
    supplier_name text,
    is_favorite boolean DEFAULT false NOT NULL,
    takeoff_section text,
    product_code text,
    cost_price numeric,
    contractor_discount_pct numeric,
    target_markup_pct numeric,
    customer_discount_pct numeric,
    CONSTRAINT ck_work_items_area CHECK ((area >= (0)::numeric)),
    CONSTRAINT ck_work_items_calculation_mode CHECK ((calculation_mode = ANY (ARRAY['item'::text, 'area'::text, 'area0'::text, 'none'::text]))),
    CONSTRAINT ck_work_items_coefficient CHECK ((coefficient >= (0)::numeric)),
    CONSTRAINT ck_work_items_contractor_discount_pct CHECK (((contractor_discount_pct >= (0)::numeric) AND (contractor_discount_pct <= (100)::numeric))),
    CONSTRAINT ck_work_items_contractor_unit_price CHECK ((contractor_unit_price >= (0)::numeric)),
    CONSTRAINT ck_work_items_cost_price CHECK ((cost_price >= (0)::numeric)),
    CONSTRAINT ck_work_items_customer_discount_pct CHECK (((customer_discount_pct >= (0)::numeric) AND (customer_discount_pct <= (100)::numeric))),
    CONSTRAINT ck_work_items_name CHECK ((name <> ''::text)),
    CONSTRAINT ck_work_items_quantity CHECK ((quantity >= (0)::numeric)),
    CONSTRAINT ck_work_items_quotation_type CHECK ((quotation_type = ANY (ARRAY['kt_chitiet'::text, 'kt_sobo'::text, 'dt_nhancong'::text, 'dt_vattu'::text]))),
    CONSTRAINT ck_work_items_sort_order CHECK ((sort_order >= 0)),
    CONSTRAINT ck_work_items_target_markup_pct CHECK ((target_markup_pct >= (0)::numeric)),
    CONSTRAINT ck_work_items_unit_price CHECK ((unit_price >= (0)::numeric))
);


--
-- Name: COLUMN work_items.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.work_items.id IS 'Primary key';


--
-- Name: COLUMN work_items.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.work_items.company_id IS 'Owning company (tenant)';


--
-- Name: COLUMN work_items.quotation_type; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.work_items.quotation_type IS 'Quotation library the work item belongs to: kt_chitiet (detailed estimate), kt_sobo (preliminary estimate), dt_nhancong (labour budget), dt_vattu (material budget)';


--
-- Name: COLUMN work_items.calculation_mode; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.work_items.calculation_mode IS 'How the line is computed: item (direct quantity x price), area (quantity = area x coefficient), area0 (quantity = area x coefficient but not included in the quote, amount 0), none (listed only, not included)';


--
-- Name: COLUMN work_items.group_code; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.work_items.group_code IS 'Group number, normally Roman numerals (I, II, III...)';


--
-- Name: COLUMN work_items.category; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.work_items.category IS 'Work category / section heading the item is listed under';


--
-- Name: COLUMN work_items.name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.work_items.name IS 'Work item name';


--
-- Name: COLUMN work_items.unit; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.work_items.unit IS 'Unit of measure';


--
-- Name: COLUMN work_items.quantity; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.work_items.quantity IS 'Default work quantity (volume) for item mode';


--
-- Name: COLUMN work_items.area; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.work_items.area IS 'Default area for area modes';


--
-- Name: COLUMN work_items.coefficient; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.work_items.coefficient IS 'Multiplier applied to the area (quantity = area x coefficient)';


--
-- Name: COLUMN work_items.contractor_unit_price; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.work_items.contractor_unit_price IS 'Contractor (cost) unit price';


--
-- Name: COLUMN work_items.unit_price; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.work_items.unit_price IS 'Selling unit price';


--
-- Name: COLUMN work_items.note; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.work_items.note IS 'Note / material description';


--
-- Name: COLUMN work_items.image_urls; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.work_items.image_urls IS 'Image URLs, one per line (several images allowed)';


--
-- Name: COLUMN work_items.specifications; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.work_items.specifications IS 'Technical specifications';


--
-- Name: COLUMN work_items.scope; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.work_items.scope IS 'Scope of work';


--
-- Name: COLUMN work_items.document_url; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.work_items.document_url IS 'Link to reference documents';


--
-- Name: COLUMN work_items.is_approved; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.work_items.is_approved IS 'Whether the work item is approved; reset to false on every edit';


--
-- Name: COLUMN work_items.approved_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.work_items.approved_by IS 'Username of the approver (cleared when approval is revoked or the item is edited)';


--
-- Name: COLUMN work_items.approved_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.work_items.approved_at IS 'When the item was approved';


--
-- Name: COLUMN work_items.created_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.work_items.created_by IS 'Username of the creator';


--
-- Name: COLUMN work_items.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.work_items.created_at IS 'Creation time';


--
-- Name: COLUMN work_items.updated_by; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.work_items.updated_by IS 'Username of the last editor';


--
-- Name: COLUMN work_items.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.work_items.updated_at IS 'Last update time';


--
-- Name: COLUMN work_items.sort_order; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.work_items.sort_order IS 'Display order within the quotation type';


--
-- Name: COLUMN work_items.supplier_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.work_items.supplier_name IS 'Contractor / supplier name';


--
-- Name: COLUMN work_items.is_favorite; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.work_items.is_favorite IS 'Marked as favourite for the company';


--
-- Name: COLUMN work_items.takeoff_section; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.work_items.takeoff_section IS 'Pinned take-off section code: empty = auto-detect from the category name, ''0'' = rough-work section (3.1) only, e.g. ''3.2.2'' = also shown under that section';


--
-- Name: COLUMN work_items.product_code; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.work_items.product_code IS 'Product / item code shown in the "Mã sản phẩm" column of the rough-work table (e.g. KSHT); NULL = not entered';


--
-- Name: COLUMN work_items.cost_price; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.work_items.cost_price IS 'Contractor cost price (VND) before the contractor discount; NULL = not entered. Hidden with the "pt" secure group';


--
-- Name: COLUMN work_items.contractor_discount_pct; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.work_items.contractor_discount_pct IS 'Contractor discount, whole-number percent (10 = 10%); dealer price = round(cost_price * (1 - pct/100)). Hidden with the "pt" secure group';


--
-- Name: COLUMN work_items.target_markup_pct; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.work_items.target_markup_pct IS 'Target profit over cost, whole-number percent; unit price = MROUND(dealer price * (1 + pct/100), 1000). Hidden with the "pt" secure group';


--
-- Name: COLUMN work_items.customer_discount_pct; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.work_items.customer_discount_pct IS 'Discount for the customer, whole-number percent; NULL = not entered';


--
-- Name: workbench_personal_tasks; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.workbench_personal_tasks (
    id bigint NOT NULL,
    company_id uuid NOT NULL,
    user_id uuid NOT NULL,
    title text NOT NULL,
    note text DEFAULT ''::text NOT NULL,
    due_date date,
    priority text DEFAULT 'med'::text NOT NULL,
    is_done boolean DEFAULT false NOT NULL,
    done_at timestamp with time zone,
    version integer DEFAULT 1 NOT NULL,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    department_id bigint,
    CONSTRAINT ck_workbench_personal_tasks_department_id CHECK (((department_id IS NULL) OR (department_id > 0))),
    CONSTRAINT ck_workbench_personal_tasks_done_at CHECK ((is_done = (done_at IS NOT NULL))),
    CONSTRAINT ck_workbench_personal_tasks_note CHECK ((char_length(note) <= 2000)),
    CONSTRAINT ck_workbench_personal_tasks_priority CHECK ((priority = ANY (ARRAY['high'::text, 'med'::text, 'low'::text]))),
    CONSTRAINT ck_workbench_personal_tasks_title CHECK ((((char_length(title) >= 1) AND (char_length(title) <= 300)) AND (char_length(btrim(title, ((((((((((((((((((((((((chr(9) || chr(10)) || chr(11)) || chr(12)) || chr(13)) || chr(32)) || chr(133)) || chr(160)) || chr(5760)) || chr(8192)) || chr(8193)) || chr(8194)) || chr(8195)) || chr(8196)) || chr(8197)) || chr(8198)) || chr(8199)) || chr(8200)) || chr(8201)) || chr(8202)) || chr(8232)) || chr(8233)) || chr(8239)) || chr(8287)) || chr(12288)))) > 0))),
    CONSTRAINT ck_workbench_personal_tasks_version CHECK ((version > 0))
);


--
-- Name: TABLE workbench_personal_tasks; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.workbench_personal_tasks IS 'Personal workbench tasks owned by one user inside one company; company_id/user_id are soft references pending C2/C5 lifecycle decision.';


--
-- Name: COLUMN workbench_personal_tasks.id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.workbench_personal_tasks.id IS 'Primary key (identity bigint); API returns decimal string.';


--
-- Name: COLUMN workbench_personal_tasks.company_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.workbench_personal_tasks.company_id IS 'Company scope; soft reference to companies(id), FK lifecycle pending C2/C5.';


--
-- Name: COLUMN workbench_personal_tasks.user_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.workbench_personal_tasks.user_id IS 'Owner account (users.id); soft reference, FK lifecycle pending C2/C5.';


--
-- Name: COLUMN workbench_personal_tasks.title; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.workbench_personal_tasks.title IS 'Trimmed title, 1..300 Unicode characters.';


--
-- Name: COLUMN workbench_personal_tasks.note; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.workbench_personal_tasks.note IS 'Optional note, 0..2000 Unicode characters, stored as-is.';


--
-- Name: COLUMN workbench_personal_tasks.due_date; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.workbench_personal_tasks.due_date IS 'Optional business due date.';


--
-- Name: COLUMN workbench_personal_tasks.priority; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.workbench_personal_tasks.priority IS 'high | med | low.';


--
-- Name: COLUMN workbench_personal_tasks.is_done; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.workbench_personal_tasks.is_done IS 'Done flag; done_at is non-null iff is_done is true.';


--
-- Name: COLUMN workbench_personal_tasks.done_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.workbench_personal_tasks.done_at IS 'Server time when marked done; null when open.';


--
-- Name: COLUMN workbench_personal_tasks.version; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.workbench_personal_tasks.version IS 'Optimistic locking version, starts at 1, increments on real changes.';


--
-- Name: COLUMN workbench_personal_tasks.created_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.workbench_personal_tasks.created_at IS 'Server time when created.';


--
-- Name: COLUMN workbench_personal_tasks.updated_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.workbench_personal_tasks.updated_at IS 'Server time of last real change.';


--
-- Name: COLUMN workbench_personal_tasks.department_id; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.workbench_personal_tasks.department_id IS 'Optional soft reference to hr_org_units.id within the same company; name is resolved from HR only while the actor may see that department.';


--
-- Name: workbench_personal_tasks_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.workbench_personal_tasks ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.workbench_personal_tasks_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: cost_estimate_lines; Type: TABLE; Schema: quarantine; Owner: -
--

CREATE TABLE quarantine.cost_estimate_lines (
    id bigint NOT NULL,
    project_code text,
    item_no text,
    item_name text,
    description text,
    cost numeric,
    sort_order numeric,
    company_id uuid,
    quarantine_reason text NOT NULL,
    quarantined_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: favorite_products; Type: TABLE; Schema: quarantine; Owner: -
--

CREATE TABLE quarantine.favorite_products (
    id bigint NOT NULL,
    company_id uuid,
    product_id bigint NOT NULL,
    product_code text,
    created_by text,
    created_at timestamp with time zone NOT NULL,
    quarantine_reason text NOT NULL,
    quarantined_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: fix_log; Type: TABLE; Schema: quarantine; Owner: -
--

CREATE TABLE quarantine.fix_log (
    id bigint NOT NULL,
    table_name text NOT NULL,
    row_key text NOT NULL,
    column_name text NOT NULL,
    old_value text,
    new_value text,
    reason text NOT NULL,
    fixed_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: fix_log_id_seq; Type: SEQUENCE; Schema: quarantine; Owner: -
--

ALTER TABLE quarantine.fix_log ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME quarantine.fix_log_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: notifications; Type: TABLE; Schema: quarantine; Owner: -
--

CREATE TABLE quarantine.notifications (
    id bigint NOT NULL,
    user_id uuid,
    kind text,
    title text,
    body text,
    ref_id text,
    is_read boolean NOT NULL,
    created_at timestamp with time zone NOT NULL,
    company_id uuid,
    quarantine_reason text NOT NULL,
    quarantined_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: product_combos; Type: TABLE; Schema: quarantine; Owner: -
--

CREATE TABLE quarantine.product_combos (
    id bigint NOT NULL,
    company_id uuid,
    product_id bigint NOT NULL,
    companion_product_id bigint NOT NULL,
    quantity numeric,
    note text,
    sort_order integer,
    created_at timestamp with time zone NOT NULL,
    quarantine_reason text NOT NULL,
    quarantined_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: product_paint_specs; Type: TABLE; Schema: quarantine; Owner: -
--

CREATE TABLE quarantine.product_paint_specs (
    product_id bigint NOT NULL,
    coverage text,
    drying_time text,
    coat_count text,
    physical_state text,
    odor text,
    odor_threshold text,
    ph_value text,
    melting_freezing_point text,
    boiling_point text,
    flash_point text,
    flammability text,
    explosive_limits text,
    vapor_pressure text,
    vapor_density text,
    water_solubility text,
    viscosity text,
    particle_characteristics text,
    relative_density text,
    market_segment text,
    coat_role text,
    coverage_min text,
    coverage_max text,
    coverage_unit text,
    coverage_basis text,
    coverage_calc text,
    consumption_rate text,
    consumption_unit text,
    coats_min text,
    coats_max text,
    quarantine_reason text,
    quarantined_at timestamp with time zone
);


--
-- Name: TABLE product_paint_specs; Type: COMMENT; Schema: quarantine; Owner: -
--

COMMENT ON TABLE quarantine.product_paint_specs IS 'Paint specs of the rows in quarantine.products';


--
-- Name: products; Type: TABLE; Schema: quarantine; Owner: -
--

CREATE TABLE quarantine.products (
    id bigint NOT NULL,
    product_code text,
    product_name text,
    product_line text,
    category text,
    product_group text,
    brand text,
    supplier_name text,
    power_w text,
    color_temperature_k text,
    beam_angle_deg text,
    color text,
    material text,
    ip_rating text,
    warranty_years numeric,
    unit text,
    retail_price numeric,
    dealer_discount_pct numeric,
    image_urls text,
    datasheet_url text,
    status text,
    note text,
    updated_at timestamp with time zone,
    company_id uuid,
    is_approved boolean,
    approved_by text,
    approved_at timestamp with time zone,
    created_by text,
    created_at timestamp with time zone,
    updated_by text,
    variant_group text,
    sector text,
    size text,
    caution text,
    features text,
    installation_type text,
    surface_finish text,
    spec_sheet_url text,
    installation_guide_url text,
    drawing_file_url text,
    dealer_price numeric,
    quarantine_reason text,
    quarantined_at timestamp with time zone
);


--
-- Name: TABLE products; Type: COMMENT; Schema: quarantine; Owner: -
--

COMMENT ON TABLE quarantine.products IS 'Products removed from the live catalog by a migration, kept for recovery (see quarantine_reason)';


--
-- Name: project_data_entries; Type: TABLE; Schema: quarantine; Owner: -
--

CREATE TABLE quarantine.project_data_entries (
    project_code text NOT NULL,
    data_key text NOT NULL,
    data_value jsonb,
    company_id uuid,
    updated_at timestamp with time zone NOT NULL,
    updated_by text,
    quarantine_reason text NOT NULL,
    quarantined_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: purchase_order_items; Type: TABLE; Schema: quarantine; Owner: -
--

CREATE TABLE quarantine.purchase_order_items (
    id bigint NOT NULL,
    order_code text,
    product_code text,
    product_name text,
    brand text,
    room text,
    unit text,
    quantity numeric,
    unit_price numeric,
    amount numeric,
    image_urls text,
    sort_order integer,
    company_id uuid,
    quarantine_reason text NOT NULL,
    quarantined_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: purchase_proposal_items; Type: TABLE; Schema: quarantine; Owner: -
--

CREATE TABLE quarantine.purchase_proposal_items (
    id bigint NOT NULL,
    proposal_code text NOT NULL,
    sort_order integer,
    product_code text,
    product_name text,
    brand text,
    room text,
    unit text,
    quantity numeric,
    original_unit_price numeric,
    rate_pct numeric,
    unit_price numeric,
    amount numeric,
    expected_payment_date date,
    note text,
    image_urls text,
    company_id uuid,
    quarantine_reason text NOT NULL,
    quarantined_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: quotation_lines; Type: TABLE; Schema: quarantine; Owner: -
--

CREATE TABLE quarantine.quotation_lines (
    id bigint NOT NULL,
    project_code text,
    line_no text,
    zone text,
    room text,
    drawing_code text,
    product_code text,
    product_name text,
    brand text,
    unit text,
    quantity numeric,
    dealer_price numeric,
    profit_pct numeric,
    selling_price numeric,
    customer_discount_pct numeric,
    unit_price numeric,
    amount numeric,
    markup_pct numeric,
    margin_pct numeric,
    profit_amount numeric,
    status text,
    note text,
    sort_order numeric,
    created_at timestamp with time zone,
    group_code text,
    category text,
    floor text,
    supplier_name text,
    description text,
    size text,
    image_urls text,
    retail_price numeric,
    dealer_discount_pct numeric,
    is_manual_entry bigint,
    is_saved_to_catalog bigint,
    extra jsonb,
    supplier_discount_pct numeric,
    company_id uuid,
    quarantine_reason text NOT NULL,
    quarantined_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: users; Type: TABLE; Schema: quarantine; Owner: -
--

CREATE TABLE quarantine.users (
    id uuid NOT NULL,
    username text NOT NULL,
    full_name text,
    password_hash text NOT NULL,
    role text NOT NULL,
    is_active boolean NOT NULL,
    created_at timestamp with time zone NOT NULL,
    last_login_at timestamp with time zone,
    permissions text,
    company_id uuid,
    email text,
    department text,
    ui_preferences jsonb NOT NULL,
    quarantine_reason text NOT NULL,
    quarantined_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: dezon_reviews id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.dezon_reviews ALTER COLUMN id SET DEFAULT nextval('public.dezon_reviews_id_seq'::regclass);


--
-- Name: access_grants pk_access_grants; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.access_grants
    ADD CONSTRAINT pk_access_grants PRIMARY KEY (id);


--
-- Name: access_owner_grants pk_access_owner_grants; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.access_owner_grants
    ADD CONSTRAINT pk_access_owner_grants PRIMARY KEY (id);


--
-- Name: access_roles pk_access_roles; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.access_roles
    ADD CONSTRAINT pk_access_roles PRIMARY KEY (id);


--
-- Name: access_supplier_scopes pk_access_supplier_scopes; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.access_supplier_scopes
    ADD CONSTRAINT pk_access_supplier_scopes PRIMARY KEY (id);


--
-- Name: audit_logs pk_audit_logs; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.audit_logs
    ADD CONSTRAINT pk_audit_logs PRIMARY KEY (id);


--
-- Name: calendar_event_guests pk_calendar_event_guests; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.calendar_event_guests
    ADD CONSTRAINT pk_calendar_event_guests PRIMARY KEY (id);


--
-- Name: calendar_events pk_calendar_events; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.calendar_events
    ADD CONSTRAINT pk_calendar_events PRIMARY KEY (id);


--
-- Name: chat_conversation_members pk_chat_conversation_members; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_conversation_members
    ADD CONSTRAINT pk_chat_conversation_members PRIMARY KEY (conversation_id, user_id);


--
-- Name: chat_conversations pk_chat_conversations; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_conversations
    ADD CONSTRAINT pk_chat_conversations PRIMARY KEY (id);


--
-- Name: chat_devices pk_chat_devices; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_devices
    ADD CONSTRAINT pk_chat_devices PRIMARY KEY (id);


--
-- Name: chat_direct_pairs pk_chat_direct_pairs; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_direct_pairs
    ADD CONSTRAINT pk_chat_direct_pairs PRIMARY KEY (user_low, user_high);


--
-- Name: chat_friendships pk_chat_friendships; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_friendships
    ADD CONSTRAINT pk_chat_friendships PRIMARY KEY (user_id, friend_id);


--
-- Name: chat_group_invite_links pk_chat_group_invite_links; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_group_invite_links
    ADD CONSTRAINT pk_chat_group_invite_links PRIMARY KEY (id);


--
-- Name: chat_group_join_requests pk_chat_group_join_requests; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_group_join_requests
    ADD CONSTRAINT pk_chat_group_join_requests PRIMARY KEY (id);


--
-- Name: chat_media pk_chat_media; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_media
    ADD CONSTRAINT pk_chat_media PRIMARY KEY (id);


--
-- Name: chat_message_reactions pk_chat_message_reactions; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_message_reactions
    ADD CONSTRAINT pk_chat_message_reactions PRIMARY KEY (message_id, user_id);


--
-- Name: chat_messages pk_chat_messages; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_messages
    ADD CONSTRAINT pk_chat_messages PRIMARY KEY (id);


--
-- Name: chat_otp_codes pk_chat_otp_codes; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_otp_codes
    ADD CONSTRAINT pk_chat_otp_codes PRIMARY KEY (id);


--
-- Name: chat_pinned_messages pk_chat_pinned_messages; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_pinned_messages
    ADD CONSTRAINT pk_chat_pinned_messages PRIMARY KEY (conversation_id, message_id);


--
-- Name: chat_qr_login_sessions pk_chat_qr_login_sessions; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_qr_login_sessions
    ADD CONSTRAINT pk_chat_qr_login_sessions PRIMARY KEY (id);


--
-- Name: chat_refresh_tokens pk_chat_refresh_tokens; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_refresh_tokens
    ADD CONSTRAINT pk_chat_refresh_tokens PRIMARY KEY (id);


--
-- Name: chat_scheduled_messages pk_chat_scheduled_messages; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_scheduled_messages
    ADD CONSTRAINT pk_chat_scheduled_messages PRIMARY KEY (id);


--
-- Name: chat_users pk_chat_users; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_users
    ADD CONSTRAINT pk_chat_users PRIMARY KEY (id);


--
-- Name: companies pk_companies; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.companies
    ADD CONSTRAINT pk_companies PRIMARY KEY (id);


--
-- Name: company_settings pk_company_settings; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.company_settings
    ADD CONSTRAINT pk_company_settings PRIMARY KEY (id);


--
-- Name: cost_estimate_lines pk_cost_estimate_lines; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.cost_estimate_lines
    ADD CONSTRAINT pk_cost_estimate_lines PRIMARY KEY (id);


--
-- Name: delete_requests pk_delete_requests; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.delete_requests
    ADD CONSTRAINT pk_delete_requests PRIMARY KEY (id);


--
-- Name: delivery_phases pk_delivery_phases; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.delivery_phases
    ADD CONSTRAINT pk_delivery_phases PRIMARY KEY (id);


--
-- Name: delivery_project_members pk_delivery_project_members; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.delivery_project_members
    ADD CONSTRAINT pk_delivery_project_members PRIMARY KEY (id);


--
-- Name: delivery_projects pk_delivery_projects; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.delivery_projects
    ADD CONSTRAINT pk_delivery_projects PRIMARY KEY (id);


--
-- Name: delivery_subcontractors pk_delivery_subcontractors; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.delivery_subcontractors
    ADD CONSTRAINT pk_delivery_subcontractors PRIMARY KEY (id);


--
-- Name: delivery_task_comments pk_delivery_task_comments; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.delivery_task_comments
    ADD CONSTRAINT pk_delivery_task_comments PRIMARY KEY (id);


--
-- Name: delivery_tasks pk_delivery_tasks; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.delivery_tasks
    ADD CONSTRAINT pk_delivery_tasks PRIMARY KEY (id);


--
-- Name: dezon_reviews pk_dezon_reviews; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.dezon_reviews
    ADD CONSTRAINT pk_dezon_reviews PRIMARY KEY (id);


--
-- Name: dezon_shares pk_dezon_shares; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.dezon_shares
    ADD CONSTRAINT pk_dezon_shares PRIMARY KEY (id);


--
-- Name: favorite_products pk_favorite_products; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.favorite_products
    ADD CONSTRAINT pk_favorite_products PRIMARY KEY (id);


--
-- Name: floorplan_libraries pk_floorplan_libraries; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.floorplan_libraries
    ADD CONSTRAINT pk_floorplan_libraries PRIMARY KEY (id);


--
-- Name: floorplan_samples pk_floorplan_samples; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.floorplan_samples
    ADD CONSTRAINT pk_floorplan_samples PRIMARY KEY (id);


--
-- Name: hr_attendance_logs pk_hr_attendance_logs; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_attendance_logs
    ADD CONSTRAINT pk_hr_attendance_logs PRIMARY KEY (id);


--
-- Name: hr_candidates pk_hr_candidates; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_candidates
    ADD CONSTRAINT pk_hr_candidates PRIMARY KEY (id);


--
-- Name: hr_course_enrollments pk_hr_course_enrollments; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_course_enrollments
    ADD CONSTRAINT pk_hr_course_enrollments PRIMARY KEY (id);


--
-- Name: hr_courses pk_hr_courses; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_courses
    ADD CONSTRAINT pk_hr_courses PRIMARY KEY (id);


--
-- Name: hr_employees pk_hr_employees; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_employees
    ADD CONSTRAINT pk_hr_employees PRIMARY KEY (id);


--
-- Name: hr_job_descriptions pk_hr_job_descriptions; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_job_descriptions
    ADD CONSTRAINT pk_hr_job_descriptions PRIMARY KEY (id);


--
-- Name: hr_job_openings pk_hr_job_openings; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_job_openings
    ADD CONSTRAINT pk_hr_job_openings PRIMARY KEY (id);


--
-- Name: hr_learning_paths pk_hr_learning_paths; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_learning_paths
    ADD CONSTRAINT pk_hr_learning_paths PRIMARY KEY (id);


--
-- Name: hr_objectives pk_hr_objectives; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_objectives
    ADD CONSTRAINT pk_hr_objectives PRIMARY KEY (id);


--
-- Name: hr_org_units pk_hr_org_units; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_org_units
    ADD CONSTRAINT pk_hr_org_units PRIMARY KEY (id);


--
-- Name: hr_pay_adjustments pk_hr_pay_adjustments; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_pay_adjustments
    ADD CONSTRAINT pk_hr_pay_adjustments PRIMARY KEY (id);


--
-- Name: hr_payroll_runs pk_hr_payroll_runs; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_payroll_runs
    ADD CONSTRAINT pk_hr_payroll_runs PRIMARY KEY (id);


--
-- Name: hr_payroll_settings pk_hr_payroll_settings; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_payroll_settings
    ADD CONSTRAINT pk_hr_payroll_settings PRIMARY KEY (id);


--
-- Name: hr_performance_reviews pk_hr_performance_reviews; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_performance_reviews
    ADD CONSTRAINT pk_hr_performance_reviews PRIMARY KEY (id);


--
-- Name: hr_request_idempotency pk_hr_request_idempotency; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_request_idempotency
    ADD CONSTRAINT pk_hr_request_idempotency PRIMARY KEY (id);


--
-- Name: hr_requests pk_hr_requests; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_requests
    ADD CONSTRAINT pk_hr_requests PRIMARY KEY (id);


--
-- Name: hr_schedule_overrides pk_hr_schedule_overrides; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_schedule_overrides
    ADD CONSTRAINT pk_hr_schedule_overrides PRIMARY KEY (id);


--
-- Name: hr_security_settings pk_hr_security_settings; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_security_settings
    ADD CONSTRAINT pk_hr_security_settings PRIMARY KEY (id);


--
-- Name: hr_shifts pk_hr_shifts; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_shifts
    ADD CONSTRAINT pk_hr_shifts PRIMARY KEY (id);


--
-- Name: hr_unit_budgets pk_hr_unit_budgets; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_unit_budgets
    ADD CONSTRAINT pk_hr_unit_budgets PRIMARY KEY (id);


--
-- Name: hr_unit_members pk_hr_unit_members; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_unit_members
    ADD CONSTRAINT pk_hr_unit_members PRIMARY KEY (id);


--
-- Name: hr_work_patterns pk_hr_work_patterns; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_work_patterns
    ADD CONSTRAINT pk_hr_work_patterns PRIMARY KEY (id);


--
-- Name: hr_work_sites pk_hr_work_sites; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_work_sites
    ADD CONSTRAINT pk_hr_work_sites PRIMARY KEY (id);


--
-- Name: import_drafts pk_import_drafts; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.import_drafts
    ADD CONSTRAINT pk_import_drafts PRIMARY KEY (id);


--
-- Name: it_assets pk_it_assets; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.it_assets
    ADD CONSTRAINT pk_it_assets PRIMARY KEY (id);


--
-- Name: it_ticket_comments pk_it_ticket_comments; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.it_ticket_comments
    ADD CONSTRAINT pk_it_ticket_comments PRIMARY KEY (id);


--
-- Name: it_tickets pk_it_tickets; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.it_tickets
    ADD CONSTRAINT pk_it_tickets PRIMARY KEY (id);


--
-- Name: lark_report_channels pk_lark_report_channels; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lark_report_channels
    ADD CONSTRAINT pk_lark_report_channels PRIMARY KEY (id);


--
-- Name: marketing_ads_kpis pk_marketing_ads_kpis; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_ads_kpis
    ADD CONSTRAINT pk_marketing_ads_kpis PRIMARY KEY (id);


--
-- Name: marketing_item_versions pk_marketing_item_versions; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_item_versions
    ADD CONSTRAINT pk_marketing_item_versions PRIMARY KEY (id);


--
-- Name: marketing_items pk_marketing_items; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_items
    ADD CONSTRAINT pk_marketing_items PRIMARY KEY (id);


--
-- Name: marketing_pages pk_marketing_pages; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_pages
    ADD CONSTRAINT pk_marketing_pages PRIMARY KEY (id);


--
-- Name: marketing_salaries pk_marketing_salaries; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_salaries
    ADD CONSTRAINT pk_marketing_salaries PRIMARY KEY (id);


--
-- Name: marketing_staff pk_marketing_staff; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_staff
    ADD CONSTRAINT pk_marketing_staff PRIMARY KEY (id);


--
-- Name: marketing_standard_hours pk_marketing_standard_hours; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_standard_hours
    ADD CONSTRAINT pk_marketing_standard_hours PRIMARY KEY (id);


--
-- Name: marketing_targets pk_marketing_targets; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_targets
    ADD CONSTRAINT pk_marketing_targets PRIMARY KEY (id);


--
-- Name: marketing_task_comments pk_marketing_task_comments; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_task_comments
    ADD CONSTRAINT pk_marketing_task_comments PRIMARY KEY (id);


--
-- Name: marketing_task_costs pk_marketing_task_costs; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_task_costs
    ADD CONSTRAINT pk_marketing_task_costs PRIMARY KEY (id);


--
-- Name: marketing_task_events pk_marketing_task_events; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_task_events
    ADD CONSTRAINT pk_marketing_task_events PRIMARY KEY (id);


--
-- Name: marketing_task_members pk_marketing_task_members; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_task_members
    ADD CONSTRAINT pk_marketing_task_members PRIMARY KEY (id);


--
-- Name: marketing_task_sessions pk_marketing_task_sessions; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_task_sessions
    ADD CONSTRAINT pk_marketing_task_sessions PRIMARY KEY (id);


--
-- Name: marketing_task_submissions pk_marketing_task_submissions; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_task_submissions
    ADD CONSTRAINT pk_marketing_task_submissions PRIMARY KEY (id);


--
-- Name: marketing_task_types pk_marketing_task_types; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_task_types
    ADD CONSTRAINT pk_marketing_task_types PRIMARY KEY (id);


--
-- Name: marketing_tasks pk_marketing_tasks; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_tasks
    ADD CONSTRAINT pk_marketing_tasks PRIMARY KEY (id);


--
-- Name: marketing_team_writers pk_marketing_team_writers; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_team_writers
    ADD CONSTRAINT pk_marketing_team_writers PRIMARY KEY (id);


--
-- Name: notifications pk_notifications; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.notifications
    ADD CONSTRAINT pk_notifications PRIMARY KEY (id);


--
-- Name: paint_colors pk_paint_colors; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.paint_colors
    ADD CONSTRAINT pk_paint_colors PRIMARY KEY (id);


--
-- Name: platform_mod_companies pk_platform_mod_companies; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.platform_mod_companies
    ADD CONSTRAINT pk_platform_mod_companies PRIMARY KEY (id);


--
-- Name: product_combos pk_product_combos; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.product_combos
    ADD CONSTRAINT pk_product_combos PRIMARY KEY (id);


--
-- Name: product_door_specs pk_product_door_specs; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.product_door_specs
    ADD CONSTRAINT pk_product_door_specs PRIMARY KEY (product_id);


--
-- Name: product_histories pk_product_histories; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.product_histories
    ADD CONSTRAINT pk_product_histories PRIMARY KEY (id);


--
-- Name: product_hvac_specs pk_product_hvac_specs; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.product_hvac_specs
    ADD CONSTRAINT pk_product_hvac_specs PRIMARY KEY (product_id);


--
-- Name: product_lighting_specs pk_product_lighting_specs; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.product_lighting_specs
    ADD CONSTRAINT pk_product_lighting_specs PRIMARY KEY (product_id);


--
-- Name: product_paint_specs pk_product_paint_specs; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.product_paint_specs
    ADD CONSTRAINT pk_product_paint_specs PRIMARY KEY (product_id);


--
-- Name: product_sanitary_specs pk_product_sanitary_specs; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.product_sanitary_specs
    ADD CONSTRAINT pk_product_sanitary_specs PRIMARY KEY (product_id);


--
-- Name: product_switch_socket_specs pk_product_switch_socket_specs; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.product_switch_socket_specs
    ADD CONSTRAINT pk_product_switch_socket_specs PRIMARY KEY (product_id);


--
-- Name: product_tile_specs pk_product_tile_specs; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.product_tile_specs
    ADD CONSTRAINT pk_product_tile_specs PRIMARY KEY (product_id);


--
-- Name: products pk_products; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.products
    ADD CONSTRAINT pk_products PRIMARY KEY (id);


--
-- Name: project_data_entries pk_project_data_entries; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_data_entries
    ADD CONSTRAINT pk_project_data_entries PRIMARY KEY (project_code, data_key);


--
-- Name: project_edit_requests pk_project_edit_requests; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_edit_requests
    ADD CONSTRAINT pk_project_edit_requests PRIMARY KEY (id);


--
-- Name: project_enroll_requests pk_project_enroll_requests; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_enroll_requests
    ADD CONSTRAINT pk_project_enroll_requests PRIMARY KEY (id);


--
-- Name: project_histories pk_project_histories; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_histories
    ADD CONSTRAINT pk_project_histories PRIMARY KEY (id);


--
-- Name: projects pk_projects; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.projects
    ADD CONSTRAINT pk_projects PRIMARY KEY (id);


--
-- Name: proposal_discount_items pk_proposal_discount_items; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.proposal_discount_items
    ADD CONSTRAINT pk_proposal_discount_items PRIMARY KEY (id);


--
-- Name: proposal_payment_installments pk_proposal_payment_installments; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.proposal_payment_installments
    ADD CONSTRAINT pk_proposal_payment_installments PRIMARY KEY (id);


--
-- Name: purchase_order_items pk_purchase_order_items; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.purchase_order_items
    ADD CONSTRAINT pk_purchase_order_items PRIMARY KEY (id);


--
-- Name: purchase_orders pk_purchase_orders; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.purchase_orders
    ADD CONSTRAINT pk_purchase_orders PRIMARY KEY (id);


--
-- Name: purchase_proposals pk_purchase_proposals; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.purchase_proposals
    ADD CONSTRAINT pk_purchase_proposals PRIMARY KEY (id);


--
-- Name: quotation_lines pk_quotation_lines; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.quotation_lines
    ADD CONSTRAINT pk_quotation_lines PRIMARY KEY (id);


--
-- Name: request_approval_steps pk_request_approval_steps; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.request_approval_steps
    ADD CONSTRAINT pk_request_approval_steps PRIMARY KEY (id);


--
-- Name: request_events pk_request_events; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.request_events
    ADD CONSTRAINT pk_request_events PRIMARY KEY (id);


--
-- Name: request_idempotency pk_request_idempotency; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.request_idempotency
    ADD CONSTRAINT pk_request_idempotency PRIMARY KEY (id);


--
-- Name: request_policies pk_request_policies; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.request_policies
    ADD CONSTRAINT pk_request_policies PRIMARY KEY (id);


--
-- Name: request_submissions pk_request_submissions; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.request_submissions
    ADD CONSTRAINT pk_request_submissions PRIMARY KEY (id);


--
-- Name: sales_bid_registrations pk_sales_bid_registrations; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sales_bid_registrations
    ADD CONSTRAINT pk_sales_bid_registrations PRIMARY KEY (id);


--
-- Name: sales_lead_activities pk_sales_lead_activities; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sales_lead_activities
    ADD CONSTRAINT pk_sales_lead_activities PRIMARY KEY (id);


--
-- Name: sales_lead_appointments pk_sales_lead_appointments; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sales_lead_appointments
    ADD CONSTRAINT pk_sales_lead_appointments PRIMARY KEY (id);


--
-- Name: sales_lead_insights pk_sales_lead_insights; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sales_lead_insights
    ADD CONSTRAINT pk_sales_lead_insights PRIMARY KEY (id);


--
-- Name: sales_lead_recordings pk_sales_lead_recordings; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sales_lead_recordings
    ADD CONSTRAINT pk_sales_lead_recordings PRIMARY KEY (id);


--
-- Name: sales_lead_scopes pk_sales_lead_scopes; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sales_lead_scopes
    ADD CONSTRAINT pk_sales_lead_scopes PRIMARY KEY (id);


--
-- Name: sales_lead_scores pk_sales_lead_scores; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sales_lead_scores
    ADD CONSTRAINT pk_sales_lead_scores PRIMARY KEY (lead_id);


--
-- Name: sales_lead_tasks pk_sales_lead_tasks; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sales_lead_tasks
    ADD CONSTRAINT pk_sales_lead_tasks PRIMARY KEY (id);


--
-- Name: sales_leads pk_sales_leads; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sales_leads
    ADD CONSTRAINT pk_sales_leads PRIMARY KEY (id);


--
-- Name: sales_live_suggestions pk_sales_live_suggestions; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sales_live_suggestions
    ADD CONSTRAINT pk_sales_live_suggestions PRIMARY KEY (id);


--
-- Name: system_settings pk_system_settings; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.system_settings
    ADD CONSTRAINT pk_system_settings PRIMARY KEY (setting_key);


--
-- Name: user_dezon_suppliers pk_user_dezon_suppliers; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_dezon_suppliers
    ADD CONSTRAINT pk_user_dezon_suppliers PRIMARY KEY (id);


--
-- Name: user_product_scopes pk_user_product_scopes; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_product_scopes
    ADD CONSTRAINT pk_user_product_scopes PRIMARY KEY (id);


--
-- Name: user_sessions pk_user_sessions; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_sessions
    ADD CONSTRAINT pk_user_sessions PRIMARY KEY (id);


--
-- Name: users pk_users; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT pk_users PRIMARY KEY (id);


--
-- Name: work_item_histories pk_work_item_histories; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.work_item_histories
    ADD CONSTRAINT pk_work_item_histories PRIMARY KEY (id);


--
-- Name: work_items pk_work_items; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.work_items
    ADD CONSTRAINT pk_work_items PRIMARY KEY (id);


--
-- Name: workbench_personal_tasks pk_workbench_personal_tasks; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.workbench_personal_tasks
    ADD CONSTRAINT pk_workbench_personal_tasks PRIMARY KEY (id);


--
-- Name: request_advances request_advances_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.request_advances
    ADD CONSTRAINT request_advances_pkey PRIMARY KEY (request_id);


--
-- Name: request_asset_details request_asset_details_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.request_asset_details
    ADD CONSTRAINT request_asset_details_pkey PRIMARY KEY (request_id);


--
-- Name: request_attendance_corrections request_attendance_corrections_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.request_attendance_corrections
    ADD CONSTRAINT request_attendance_corrections_pkey PRIMARY KEY (request_id);


--
-- Name: request_payments request_payments_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.request_payments
    ADD CONSTRAINT request_payments_pkey PRIMARY KEY (request_id);


--
-- Name: request_purchase_details request_purchase_details_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.request_purchase_details
    ADD CONSTRAINT request_purchase_details_pkey PRIMARY KEY (request_id);


--
-- Name: request_reimbursements request_reimbursements_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.request_reimbursements
    ADD CONSTRAINT request_reimbursements_pkey PRIMARY KEY (request_id);


--
-- Name: request_resignations request_resignations_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.request_resignations
    ADD CONSTRAINT request_resignations_pkey PRIMARY KEY (request_id);


--
-- Name: request_trips request_trips_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.request_trips
    ADD CONSTRAINT request_trips_pkey PRIMARY KEY (request_id);


--
-- Name: schema_migrations schema_migrations_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.schema_migrations
    ADD CONSTRAINT schema_migrations_pkey PRIMARY KEY (version);


--
-- Name: access_grants uq_access_grants_company_id_user_id; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.access_grants
    ADD CONSTRAINT uq_access_grants_company_id_user_id UNIQUE NULLS NOT DISTINCT (company_id, user_id);


--
-- Name: access_owner_grants uq_access_owner_grants_company_id_viewer_user_id_owner_user_id; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.access_owner_grants
    ADD CONSTRAINT uq_access_owner_grants_company_id_viewer_user_id_owner_user_id UNIQUE (company_id, viewer_user_id, owner_user_id);


--
-- Name: access_supplier_scopes uq_access_supplier_scopes_company_id_user_id; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.access_supplier_scopes
    ADD CONSTRAINT uq_access_supplier_scopes_company_id_user_id UNIQUE (company_id, user_id);


--
-- Name: calendar_event_guests uq_calendar_event_guests_event_id_user_id; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.calendar_event_guests
    ADD CONSTRAINT uq_calendar_event_guests_event_id_user_id UNIQUE (event_id, user_id);


--
-- Name: chat_direct_pairs uq_chat_direct_pairs_conversation_id; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_direct_pairs
    ADD CONSTRAINT uq_chat_direct_pairs_conversation_id UNIQUE (conversation_id);


--
-- Name: chat_group_invite_links uq_chat_group_invite_links_token_hash; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_group_invite_links
    ADD CONSTRAINT uq_chat_group_invite_links_token_hash UNIQUE (token_hash);


--
-- Name: chat_media uq_chat_media_object_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_media
    ADD CONSTRAINT uq_chat_media_object_key UNIQUE (object_key);


--
-- Name: chat_media uq_chat_media_uploader_id_sha256_media_type; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_media
    ADD CONSTRAINT uq_chat_media_uploader_id_sha256_media_type UNIQUE (uploader_id, sha256, media_type);


--
-- Name: chat_messages uq_chat_messages_conversation_id_sender_id_client_msg_id; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_messages
    ADD CONSTRAINT uq_chat_messages_conversation_id_sender_id_client_msg_id UNIQUE (conversation_id, sender_id, client_msg_id);


--
-- Name: chat_messages uq_chat_messages_conversation_id_seq; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_messages
    ADD CONSTRAINT uq_chat_messages_conversation_id_seq UNIQUE (conversation_id, seq);


--
-- Name: chat_qr_login_sessions uq_chat_qr_login_sessions_code_hash; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_qr_login_sessions
    ADD CONSTRAINT uq_chat_qr_login_sessions_code_hash UNIQUE (code_hash);


--
-- Name: chat_refresh_tokens uq_chat_refresh_tokens_token_hash; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_refresh_tokens
    ADD CONSTRAINT uq_chat_refresh_tokens_token_hash UNIQUE (token_hash);


--
-- Name: chat_users uq_chat_users_email; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_users
    ADD CONSTRAINT uq_chat_users_email UNIQUE (email);


--
-- Name: chat_users uq_chat_users_phone; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_users
    ADD CONSTRAINT uq_chat_users_phone UNIQUE (phone);


--
-- Name: chat_users uq_chat_users_qs_user_id; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_users
    ADD CONSTRAINT uq_chat_users_qs_user_id UNIQUE (qs_user_id);


--
-- Name: companies uq_companies_code; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.companies
    ADD CONSTRAINT uq_companies_code UNIQUE (code);


--
-- Name: company_settings uq_company_settings_company_id_setting_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.company_settings
    ADD CONSTRAINT uq_company_settings_company_id_setting_key UNIQUE NULLS NOT DISTINCT (company_id, setting_key);


--
-- Name: delivery_phases uq_delivery_phases_id_project_id; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.delivery_phases
    ADD CONSTRAINT uq_delivery_phases_id_project_id UNIQUE (id, project_id);


--
-- Name: delivery_tasks uq_delivery_tasks_id_project_id; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.delivery_tasks
    ADD CONSTRAINT uq_delivery_tasks_id_project_id UNIQUE (id, project_id);


--
-- Name: dezon_reviews uq_dezon_reviews_company_id_kind_ref_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.dezon_reviews
    ADD CONSTRAINT uq_dezon_reviews_company_id_kind_ref_key UNIQUE (company_id, kind, ref_key);


--
-- Name: dezon_shares uq_dezon_shares_company_id; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.dezon_shares
    ADD CONSTRAINT uq_dezon_shares_company_id UNIQUE (company_id);


--
-- Name: hr_attendance_logs uq_hr_attendance_logs_employee_id_work_date; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_attendance_logs
    ADD CONSTRAINT uq_hr_attendance_logs_employee_id_work_date UNIQUE (employee_id, work_date);


--
-- Name: hr_course_enrollments uq_hr_course_enrollments_employee_id_course_id; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_course_enrollments
    ADD CONSTRAINT uq_hr_course_enrollments_employee_id_course_id UNIQUE (employee_id, course_id);


--
-- Name: hr_employees uq_hr_employees_company_id_employee_code; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_employees
    ADD CONSTRAINT uq_hr_employees_company_id_employee_code UNIQUE (company_id, employee_code);


--
-- Name: hr_employees uq_hr_employees_id_company_id; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_employees
    ADD CONSTRAINT uq_hr_employees_id_company_id UNIQUE (id, company_id);


--
-- Name: hr_job_openings uq_hr_job_openings_id_company_id; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_job_openings
    ADD CONSTRAINT uq_hr_job_openings_id_company_id UNIQUE (id, company_id);


--
-- Name: hr_org_units uq_hr_org_units_company_id_unit_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_org_units
    ADD CONSTRAINT uq_hr_org_units_company_id_unit_key UNIQUE (company_id, unit_key);


--
-- Name: hr_payroll_runs uq_hr_payroll_runs_company_id_pay_month; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_payroll_runs
    ADD CONSTRAINT uq_hr_payroll_runs_company_id_pay_month UNIQUE (company_id, pay_month);


--
-- Name: hr_payroll_settings uq_hr_payroll_settings_company_id; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_payroll_settings
    ADD CONSTRAINT uq_hr_payroll_settings_company_id UNIQUE (company_id);


--
-- Name: hr_performance_reviews uq_hr_performance_reviews_employee_id_review_period; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_performance_reviews
    ADD CONSTRAINT uq_hr_performance_reviews_employee_id_review_period UNIQUE (employee_id, review_period);


--
-- Name: hr_request_idempotency uq_hr_request_idempotency_company_actor_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_request_idempotency
    ADD CONSTRAINT uq_hr_request_idempotency_company_actor_key UNIQUE (company_id, actor_id, idempotency_key);


--
-- Name: hr_schedule_overrides uq_hr_schedule_overrides_employee_id_work_date; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_schedule_overrides
    ADD CONSTRAINT uq_hr_schedule_overrides_employee_id_work_date UNIQUE (employee_id, work_date);


--
-- Name: hr_security_settings uq_hr_security_settings_company_id; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_security_settings
    ADD CONSTRAINT uq_hr_security_settings_company_id UNIQUE (company_id);


--
-- Name: hr_shifts uq_hr_shifts_company_id_shift_code; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_shifts
    ADD CONSTRAINT uq_hr_shifts_company_id_shift_code UNIQUE (company_id, shift_code);


--
-- Name: hr_unit_budgets uq_hr_unit_budgets_unit_id; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_unit_budgets
    ADD CONSTRAINT uq_hr_unit_budgets_unit_id UNIQUE (unit_id);


--
-- Name: hr_unit_members uq_hr_unit_members_unit_id_employee_id; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_unit_members
    ADD CONSTRAINT uq_hr_unit_members_unit_id_employee_id UNIQUE (unit_id, employee_id);


--
-- Name: hr_work_patterns uq_hr_work_patterns_employee_id_weekday; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_work_patterns
    ADD CONSTRAINT uq_hr_work_patterns_employee_id_weekday UNIQUE (employee_id, weekday);


--
-- Name: hr_work_sites uq_hr_work_sites_company_id_site_name; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_work_sites
    ADD CONSTRAINT uq_hr_work_sites_company_id_site_name UNIQUE (company_id, site_name);


--
-- Name: import_drafts uq_import_drafts_company_id_username; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.import_drafts
    ADD CONSTRAINT uq_import_drafts_company_id_username UNIQUE (company_id, username);


--
-- Name: marketing_ads_kpis uq_marketing_ads_kpis_staff_id_effective_month; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_ads_kpis
    ADD CONSTRAINT uq_marketing_ads_kpis_staff_id_effective_month UNIQUE (staff_id, effective_month);


--
-- Name: marketing_item_versions uq_marketing_item_versions_item_id_effective_month; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_item_versions
    ADD CONSTRAINT uq_marketing_item_versions_item_id_effective_month UNIQUE (item_id, effective_month);


--
-- Name: marketing_pages uq_marketing_pages_company_id_page_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_pages
    ADD CONSTRAINT uq_marketing_pages_company_id_page_key UNIQUE (company_id, page_key);


--
-- Name: marketing_staff uq_marketing_staff_company_id_user_id; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_staff
    ADD CONSTRAINT uq_marketing_staff_company_id_user_id UNIQUE (company_id, user_id);


--
-- Name: marketing_standard_hours uq_marketing_standard_hours_company_id_type_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_standard_hours
    ADD CONSTRAINT uq_marketing_standard_hours_company_id_type_key UNIQUE (company_id, type_key);


--
-- Name: marketing_targets uq_marketing_targets_cell_month; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_targets
    ADD CONSTRAINT uq_marketing_targets_cell_month UNIQUE (company_id, target_kind, subject_key, type_key, effective_month);


--
-- Name: marketing_task_members uq_marketing_task_members_task_id_member_role_user_id; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_task_members
    ADD CONSTRAINT uq_marketing_task_members_task_id_member_role_user_id UNIQUE (task_id, member_role, user_id);


--
-- Name: marketing_task_submissions uq_marketing_task_submissions_task_id_version_no; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_task_submissions
    ADD CONSTRAINT uq_marketing_task_submissions_task_id_version_no UNIQUE (task_id, version_no);


--
-- Name: marketing_task_types uq_marketing_task_types_company_id_type_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_task_types
    ADD CONSTRAINT uq_marketing_task_types_company_id_type_key UNIQUE (company_id, type_key);


--
-- Name: marketing_tasks uq_marketing_tasks_company_id_source_ref; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_tasks
    ADD CONSTRAINT uq_marketing_tasks_company_id_source_ref UNIQUE (company_id, source_ref);


--
-- Name: marketing_team_writers uq_marketing_team_writers_company_id_team_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_team_writers
    ADD CONSTRAINT uq_marketing_team_writers_company_id_team_key UNIQUE (company_id, team_key);


--
-- Name: platform_mod_companies uq_platform_mod_companies_user_id_company_id; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.platform_mod_companies
    ADD CONSTRAINT uq_platform_mod_companies_user_id_company_id UNIQUE (user_id, company_id);


--
-- Name: projects uq_projects_project_code; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.projects
    ADD CONSTRAINT uq_projects_project_code UNIQUE (project_code);


--
-- Name: purchase_orders uq_purchase_orders_order_code; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.purchase_orders
    ADD CONSTRAINT uq_purchase_orders_order_code UNIQUE (order_code);


--
-- Name: purchase_proposals uq_purchase_proposals_proposal_code; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.purchase_proposals
    ADD CONSTRAINT uq_purchase_proposals_proposal_code UNIQUE (proposal_code);


--
-- Name: request_approval_steps uq_request_approval_steps_request_step; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.request_approval_steps
    ADD CONSTRAINT uq_request_approval_steps_request_step UNIQUE (request_id, step_no);


--
-- Name: request_idempotency uq_request_idempotency_company_actor_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.request_idempotency
    ADD CONSTRAINT uq_request_idempotency_company_actor_key UNIQUE (company_id, actor_id, idempotency_key);


--
-- Name: request_policies uq_request_policies_company_type; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.request_policies
    ADD CONSTRAINT uq_request_policies_company_type UNIQUE (company_id, request_type);


--
-- Name: sales_lead_scopes uq_sales_lead_scopes_company_id_user_id; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sales_lead_scopes
    ADD CONSTRAINT uq_sales_lead_scopes_company_id_user_id UNIQUE (company_id, user_id);


--
-- Name: user_dezon_suppliers uq_user_dezon_suppliers_user_id; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_dezon_suppliers
    ADD CONSTRAINT uq_user_dezon_suppliers_user_id UNIQUE (user_id);


--
-- Name: user_product_scopes uq_user_product_scopes_user_id; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_product_scopes
    ADD CONSTRAINT uq_user_product_scopes_user_id UNIQUE (user_id);


--
-- Name: fix_log fix_log_pkey; Type: CONSTRAINT; Schema: quarantine; Owner: -
--

ALTER TABLE ONLY quarantine.fix_log
    ADD CONSTRAINT fix_log_pkey PRIMARY KEY (id);


--
-- Name: product_paint_specs pk_quarantine_product_paint_specs; Type: CONSTRAINT; Schema: quarantine; Owner: -
--

ALTER TABLE ONLY quarantine.product_paint_specs
    ADD CONSTRAINT pk_quarantine_product_paint_specs PRIMARY KEY (product_id);


--
-- Name: products pk_quarantine_products; Type: CONSTRAINT; Schema: quarantine; Owner: -
--

ALTER TABLE ONLY quarantine.products
    ADD CONSTRAINT pk_quarantine_products PRIMARY KEY (id);


--
-- Name: idx_access_grants_granted_by; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_access_grants_granted_by ON public.access_grants USING btree (granted_by);


--
-- Name: idx_access_grants_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_access_grants_user_id ON public.access_grants USING btree (user_id);


--
-- Name: idx_access_owner_grants_owner_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_access_owner_grants_owner_user_id ON public.access_owner_grants USING btree (owner_user_id);


--
-- Name: idx_access_owner_grants_viewer_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_access_owner_grants_viewer_user_id ON public.access_owner_grants USING btree (viewer_user_id);


--
-- Name: idx_access_supplier_scopes_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_access_supplier_scopes_user_id ON public.access_supplier_scopes USING btree (user_id);


--
-- Name: idx_audit_logs_action_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_audit_logs_action_id ON public.audit_logs USING btree (action, id);


--
-- Name: idx_audit_logs_company_id_created_at_desc; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_audit_logs_company_id_created_at_desc ON public.audit_logs USING btree (company_id, created_at DESC);


--
-- Name: idx_audit_logs_created_at_desc; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_audit_logs_created_at_desc ON public.audit_logs USING btree (created_at DESC);


--
-- Name: idx_audit_logs_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_audit_logs_user_id ON public.audit_logs USING btree (user_id);


--
-- Name: idx_calendar_event_guests_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_calendar_event_guests_user_id ON public.calendar_event_guests USING btree (user_id);


--
-- Name: idx_calendar_events_company_id_event_date; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_calendar_events_company_id_event_date ON public.calendar_events USING btree (company_id, event_date);


--
-- Name: idx_calendar_events_created_by; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_calendar_events_created_by ON public.calendar_events USING btree (created_by);


--
-- Name: idx_chat_conversation_members_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_chat_conversation_members_user_id ON public.chat_conversation_members USING btree (user_id);


--
-- Name: idx_chat_conversations_avatar_media_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_chat_conversations_avatar_media_id ON public.chat_conversations USING btree (avatar_media_id) WHERE (avatar_media_id IS NOT NULL);


--
-- Name: idx_chat_devices_push_token; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_chat_devices_push_token ON public.chat_devices USING btree (push_token) WHERE (push_token IS NOT NULL);


--
-- Name: idx_chat_devices_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_chat_devices_user_id ON public.chat_devices USING btree (user_id);


--
-- Name: idx_chat_friendships_friend_id_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_chat_friendships_friend_id_status ON public.chat_friendships USING btree (friend_id, status);


--
-- Name: idx_chat_media_status_updated_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_chat_media_status_updated_at ON public.chat_media USING btree (status, updated_at);


--
-- Name: idx_chat_media_uploader_id_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_chat_media_uploader_id_created_at ON public.chat_media USING btree (uploader_id, created_at);


--
-- Name: idx_chat_message_reactions_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_chat_message_reactions_user_id ON public.chat_message_reactions USING btree (user_id);


--
-- Name: idx_chat_messages_content_file_name; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_chat_messages_content_file_name ON public.chat_messages USING gin (to_tsvector('simple'::regconfig, public.chat_search_fold(((content || ' '::text) || COALESCE(file_name, ''::text))))) WHERE ((message_type <> 'system'::text) AND (recalled_at IS NULL));


--
-- Name: idx_chat_messages_conversation_id_updated_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_chat_messages_conversation_id_updated_at ON public.chat_messages USING btree (conversation_id, updated_at, id) WHERE (updated_at IS NOT NULL);


--
-- Name: idx_chat_messages_media_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_chat_messages_media_id ON public.chat_messages USING btree (media_id) WHERE (media_id IS NOT NULL);


--
-- Name: idx_chat_messages_reply_to_message_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_chat_messages_reply_to_message_id ON public.chat_messages USING btree (reply_to_message_id) WHERE (reply_to_message_id IS NOT NULL);


--
-- Name: idx_chat_otp_codes_email_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_chat_otp_codes_email_created_at ON public.chat_otp_codes USING btree (email, created_at DESC) WHERE (email IS NOT NULL);


--
-- Name: idx_chat_otp_codes_phone_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_chat_otp_codes_phone_created_at ON public.chat_otp_codes USING btree (phone, created_at DESC);


--
-- Name: idx_chat_otp_codes_request_ip_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_chat_otp_codes_request_ip_created_at ON public.chat_otp_codes USING btree (request_ip, created_at DESC);


--
-- Name: idx_chat_pinned_messages_message_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_chat_pinned_messages_message_id ON public.chat_pinned_messages USING btree (message_id);


--
-- Name: idx_chat_qr_login_sessions_request_ip_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_chat_qr_login_sessions_request_ip_created_at ON public.chat_qr_login_sessions USING btree (request_ip, created_at DESC);


--
-- Name: idx_chat_refresh_tokens_device_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_chat_refresh_tokens_device_id ON public.chat_refresh_tokens USING btree (device_id);


--
-- Name: idx_chat_scheduled_messages_conversation_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_chat_scheduled_messages_conversation_id ON public.chat_scheduled_messages USING btree (conversation_id);


--
-- Name: idx_chat_scheduled_messages_send_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_chat_scheduled_messages_send_at ON public.chat_scheduled_messages USING btree (send_at) WHERE (status = 'pending'::text);


--
-- Name: idx_chat_scheduled_messages_user_id_conversation_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_chat_scheduled_messages_user_id_conversation_id ON public.chat_scheduled_messages USING btree (user_id, conversation_id);


--
-- Name: idx_chat_users_phone_hash; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_chat_users_phone_hash ON public.chat_users USING btree (phone_hash);


--
-- Name: idx_cost_estimate_lines_project_code_sort_order; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_cost_estimate_lines_project_code_sort_order ON public.cost_estimate_lines USING btree (project_code, sort_order);


--
-- Name: idx_delete_requests_company_id_created_at_desc; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_delete_requests_company_id_created_at_desc ON public.delete_requests USING btree (company_id, created_at DESC);


--
-- Name: idx_delete_requests_requester_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_delete_requests_requester_id ON public.delete_requests USING btree (requester_id);


--
-- Name: idx_delivery_phases_project_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_delivery_phases_project_id ON public.delivery_phases USING btree (project_id);


--
-- Name: idx_delivery_project_members_project_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_delivery_project_members_project_id ON public.delivery_project_members USING btree (project_id);


--
-- Name: idx_delivery_projects_company_id_kind; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_delivery_projects_company_id_kind ON public.delivery_projects USING btree (company_id, kind);


--
-- Name: idx_delivery_projects_project_code; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_delivery_projects_project_code ON public.delivery_projects USING btree (project_code);


--
-- Name: idx_delivery_subcontractors_project_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_delivery_subcontractors_project_id ON public.delivery_subcontractors USING btree (project_id);


--
-- Name: idx_delivery_task_comments_project_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_delivery_task_comments_project_id ON public.delivery_task_comments USING btree (project_id);


--
-- Name: idx_delivery_task_comments_task_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_delivery_task_comments_task_id ON public.delivery_task_comments USING btree (task_id);


--
-- Name: idx_delivery_tasks_phase_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_delivery_tasks_phase_id ON public.delivery_tasks USING btree (phase_id);


--
-- Name: idx_delivery_tasks_project_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_delivery_tasks_project_id ON public.delivery_tasks USING btree (project_id);


--
-- Name: idx_dezon_reviews_company_id_kind_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_dezon_reviews_company_id_kind_status ON public.dezon_reviews USING btree (company_id, kind, status);


--
-- Name: idx_dezon_reviews_ref_key; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_dezon_reviews_ref_key ON public.dezon_reviews USING btree (ref_key) WHERE ((kind = 'da'::text) AND (status = 'approved'::text));


--
-- Name: idx_favorite_products_product_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_favorite_products_product_id ON public.favorite_products USING btree (product_id);


--
-- Name: idx_floorplan_libraries_company_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_floorplan_libraries_company_id ON public.floorplan_libraries USING btree (company_id);


--
-- Name: idx_floorplan_libraries_created_by; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_floorplan_libraries_created_by ON public.floorplan_libraries USING btree (created_by);


--
-- Name: idx_floorplan_samples_company_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_floorplan_samples_company_id ON public.floorplan_samples USING btree (company_id);


--
-- Name: idx_floorplan_samples_created_by; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_floorplan_samples_created_by ON public.floorplan_samples USING btree (created_by);


--
-- Name: idx_hr_attendance_logs_work_date; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_hr_attendance_logs_work_date ON public.hr_attendance_logs USING btree (work_date);


--
-- Name: idx_hr_candidates_hired_employee_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_hr_candidates_hired_employee_id ON public.hr_candidates USING btree (hired_employee_id);


--
-- Name: idx_hr_candidates_job_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_hr_candidates_job_id ON public.hr_candidates USING btree (job_id);


--
-- Name: idx_hr_courses_company_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_hr_courses_company_id ON public.hr_courses USING btree (company_id);


--
-- Name: idx_hr_employees_company_id_dept_key; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_hr_employees_company_id_dept_key ON public.hr_employees USING btree (company_id, dept_key);


--
-- Name: idx_hr_employees_manager_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_hr_employees_manager_id ON public.hr_employees USING btree (manager_id);


--
-- Name: idx_hr_job_descriptions_company_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_hr_job_descriptions_company_id ON public.hr_job_descriptions USING btree (company_id);


--
-- Name: idx_hr_job_openings_company_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_hr_job_openings_company_id ON public.hr_job_openings USING btree (company_id);


--
-- Name: idx_hr_job_openings_jd_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_hr_job_openings_jd_id ON public.hr_job_openings USING btree (jd_id);


--
-- Name: idx_hr_learning_paths_company_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_hr_learning_paths_company_id ON public.hr_learning_paths USING btree (company_id);


--
-- Name: idx_hr_objectives_company_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_hr_objectives_company_id ON public.hr_objectives USING btree (company_id);


--
-- Name: idx_hr_objectives_owner_employee_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_hr_objectives_owner_employee_id ON public.hr_objectives USING btree (owner_employee_id);


--
-- Name: idx_hr_org_units_head_employee_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_hr_org_units_head_employee_id ON public.hr_org_units USING btree (head_employee_id);


--
-- Name: idx_hr_pay_adjustments_employee_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_hr_pay_adjustments_employee_id ON public.hr_pay_adjustments USING btree (employee_id);


--
-- Name: idx_hr_request_idempotency_company_actor_key; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_hr_request_idempotency_company_actor_key ON public.hr_request_idempotency USING btree (company_id, actor_id, idempotency_key);


--
-- Name: idx_hr_requests_employee_created_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_hr_requests_employee_created_id ON public.hr_requests USING btree (employee_id, created_at DESC, id DESC);


--
-- Name: idx_hr_requests_employee_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_hr_requests_employee_id ON public.hr_requests USING btree (employee_id);


--
-- Name: idx_hr_requests_employee_workbench_status_created_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_hr_requests_employee_workbench_status_created_id ON public.hr_requests USING btree (employee_id, workbench_status, created_at DESC, id DESC);


--
-- Name: idx_hr_schedule_overrides_shift_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_hr_schedule_overrides_shift_id ON public.hr_schedule_overrides USING btree (shift_id);


--
-- Name: idx_hr_schedule_overrides_work_date; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_hr_schedule_overrides_work_date ON public.hr_schedule_overrides USING btree (work_date);


--
-- Name: idx_hr_unit_members_employee_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_hr_unit_members_employee_id ON public.hr_unit_members USING btree (employee_id);


--
-- Name: idx_hr_work_patterns_shift_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_hr_work_patterns_shift_id ON public.hr_work_patterns USING btree (shift_id);


--
-- Name: idx_it_assets_company_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_it_assets_company_id ON public.it_assets USING btree (company_id);


--
-- Name: idx_it_assets_created_by; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_it_assets_created_by ON public.it_assets USING btree (created_by);


--
-- Name: idx_it_ticket_comments_author_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_it_ticket_comments_author_id ON public.it_ticket_comments USING btree (author_id);


--
-- Name: idx_it_ticket_comments_company_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_it_ticket_comments_company_id ON public.it_ticket_comments USING btree (company_id);


--
-- Name: idx_it_ticket_comments_ticket_id_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_it_ticket_comments_ticket_id_id ON public.it_ticket_comments USING btree (ticket_id, id);


--
-- Name: idx_it_tickets_company_id_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_it_tickets_company_id_created_at ON public.it_tickets USING btree (company_id, created_at DESC);


--
-- Name: idx_it_tickets_created_by; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_it_tickets_created_by ON public.it_tickets USING btree (created_by);


--
-- Name: idx_lark_report_channels_company_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_lark_report_channels_company_id ON public.lark_report_channels USING btree (company_id);


--
-- Name: idx_marketing_ads_kpis_updated_by; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_marketing_ads_kpis_updated_by ON public.marketing_ads_kpis USING btree (updated_by);


--
-- Name: idx_marketing_items_company_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_marketing_items_company_id ON public.marketing_items USING btree (company_id);


--
-- Name: idx_marketing_items_created_by; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_marketing_items_created_by ON public.marketing_items USING btree (created_by);


--
-- Name: idx_marketing_items_updated_by; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_marketing_items_updated_by ON public.marketing_items USING btree (updated_by);


--
-- Name: idx_marketing_pages_created_by; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_marketing_pages_created_by ON public.marketing_pages USING btree (created_by);


--
-- Name: idx_marketing_salaries_created_by; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_marketing_salaries_created_by ON public.marketing_salaries USING btree (created_by);


--
-- Name: idx_marketing_salaries_staff_id_effective_month; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_marketing_salaries_staff_id_effective_month ON public.marketing_salaries USING btree (staff_id, effective_month);


--
-- Name: idx_marketing_staff_created_by; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_marketing_staff_created_by ON public.marketing_staff USING btree (created_by);


--
-- Name: idx_marketing_staff_updated_by; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_marketing_staff_updated_by ON public.marketing_staff USING btree (updated_by);


--
-- Name: idx_marketing_staff_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_marketing_staff_user_id ON public.marketing_staff USING btree (user_id);


--
-- Name: idx_marketing_standard_hours_updated_by; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_marketing_standard_hours_updated_by ON public.marketing_standard_hours USING btree (updated_by);


--
-- Name: idx_marketing_targets_updated_by; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_marketing_targets_updated_by ON public.marketing_targets USING btree (updated_by);


--
-- Name: idx_marketing_task_comments_author_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_marketing_task_comments_author_id ON public.marketing_task_comments USING btree (author_id);


--
-- Name: idx_marketing_task_comments_task_id_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_marketing_task_comments_task_id_id ON public.marketing_task_comments USING btree (task_id, id);


--
-- Name: idx_marketing_task_costs_created_by; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_marketing_task_costs_created_by ON public.marketing_task_costs USING btree (created_by);


--
-- Name: idx_marketing_task_costs_task_id_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_marketing_task_costs_task_id_id ON public.marketing_task_costs USING btree (task_id, id);


--
-- Name: idx_marketing_task_events_actor_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_marketing_task_events_actor_id ON public.marketing_task_events USING btree (actor_id);


--
-- Name: idx_marketing_task_events_task_id_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_marketing_task_events_task_id_id ON public.marketing_task_events USING btree (task_id, id);


--
-- Name: idx_marketing_task_members_staff_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_marketing_task_members_staff_id ON public.marketing_task_members USING btree (staff_id);


--
-- Name: idx_marketing_task_members_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_marketing_task_members_user_id ON public.marketing_task_members USING btree (user_id);


--
-- Name: idx_marketing_task_sessions_task_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_marketing_task_sessions_task_id ON public.marketing_task_sessions USING btree (task_id);


--
-- Name: idx_marketing_task_sessions_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_marketing_task_sessions_user_id ON public.marketing_task_sessions USING btree (user_id);


--
-- Name: idx_marketing_task_submissions_reviewed_by; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_marketing_task_submissions_reviewed_by ON public.marketing_task_submissions USING btree (reviewed_by);


--
-- Name: idx_marketing_task_submissions_submitted_by; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_marketing_task_submissions_submitted_by ON public.marketing_task_submissions USING btree (submitted_by);


--
-- Name: idx_marketing_task_types_created_by; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_marketing_task_types_created_by ON public.marketing_task_types USING btree (created_by);


--
-- Name: idx_marketing_tasks_company_id_completed_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_marketing_tasks_company_id_completed_at ON public.marketing_tasks USING btree (company_id, completed_at) WHERE (completed_at IS NOT NULL);


--
-- Name: idx_marketing_tasks_company_id_deadline; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_marketing_tasks_company_id_deadline ON public.marketing_tasks USING btree (company_id, deadline);


--
-- Name: idx_marketing_tasks_created_by; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_marketing_tasks_created_by ON public.marketing_tasks USING btree (created_by);


--
-- Name: idx_marketing_tasks_deleted_by; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_marketing_tasks_deleted_by ON public.marketing_tasks USING btree (deleted_by);


--
-- Name: idx_marketing_tasks_posted_by; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_marketing_tasks_posted_by ON public.marketing_tasks USING btree (posted_by);


--
-- Name: idx_marketing_team_writers_updated_by; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_marketing_team_writers_updated_by ON public.marketing_team_writers USING btree (updated_by);


--
-- Name: idx_marketing_team_writers_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_marketing_team_writers_user_id ON public.marketing_team_writers USING btree (user_id);


--
-- Name: idx_notifications_company_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_notifications_company_id ON public.notifications USING btree (company_id);


--
-- Name: idx_notifications_user_id_is_read_created_at_desc; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_notifications_user_id_is_read_created_at_desc ON public.notifications USING btree (user_id, is_read, created_at DESC);


--
-- Name: idx_platform_mod_companies_company_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_platform_mod_companies_company_id ON public.platform_mod_companies USING btree (company_id);


--
-- Name: idx_product_combos_companion_product_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_product_combos_companion_product_id ON public.product_combos USING btree (companion_product_id);


--
-- Name: idx_product_histories_changed_by_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_product_histories_changed_by_id ON public.product_histories USING btree (changed_by_id);


--
-- Name: idx_product_histories_company_id_product_code_changed_at_desc; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_product_histories_company_id_product_code_changed_at_desc ON public.product_histories USING btree (company_id, product_code, changed_at DESC);


--
-- Name: idx_products_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_products_created_at ON public.products USING btree (created_at);


--
-- Name: idx_products_product_code; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_products_product_code ON public.products USING btree (product_code);


--
-- Name: idx_products_variant_group_part; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_products_variant_group_part ON public.products USING btree (variant_group) WHERE (variant_group IS NOT NULL);


--
-- Name: idx_project_edit_requests_company_id_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_project_edit_requests_company_id_status ON public.project_edit_requests USING btree (company_id, status);


--
-- Name: idx_project_edit_requests_project_code; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_project_edit_requests_project_code ON public.project_edit_requests USING btree (project_code);


--
-- Name: idx_project_edit_requests_requester_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_project_edit_requests_requester_id ON public.project_edit_requests USING btree (requester_id);


--
-- Name: idx_project_enroll_requests_company_id_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_project_enroll_requests_company_id_status ON public.project_enroll_requests USING btree (company_id, status);


--
-- Name: idx_project_enroll_requests_status_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_project_enroll_requests_status_created_at ON public.project_enroll_requests USING btree (status, created_at);


--
-- Name: idx_project_histories_changed_by_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_project_histories_changed_by_id ON public.project_histories USING btree (changed_by_id);


--
-- Name: idx_project_histories_company_id_project_code_changed_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_project_histories_company_id_project_code_changed_at ON public.project_histories USING btree (company_id, project_code, changed_at);


--
-- Name: idx_projects_company_id_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_projects_company_id_created_at ON public.projects USING btree (company_id, created_at);


--
-- Name: idx_proposal_discount_items_proposal_code_sort_order; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_proposal_discount_items_proposal_code_sort_order ON public.proposal_discount_items USING btree (proposal_code, sort_order);


--
-- Name: idx_proposal_payment_installments_proposal_code_sort_order; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_proposal_payment_installments_proposal_code_sort_order ON public.proposal_payment_installments USING btree (proposal_code, sort_order);


--
-- Name: idx_purchase_order_items_order_code_sort_order; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_purchase_order_items_order_code_sort_order ON public.purchase_order_items USING btree (order_code, sort_order);


--
-- Name: idx_purchase_orders_company_id_sent_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_purchase_orders_company_id_sent_at ON public.purchase_orders USING btree (company_id, sent_at);


--
-- Name: idx_purchase_orders_project_code; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_purchase_orders_project_code ON public.purchase_orders USING btree (project_code);


--
-- Name: idx_purchase_orders_requester_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_purchase_orders_requester_id ON public.purchase_orders USING btree (requester_id);


--
-- Name: idx_purchase_proposals_company_id_sent_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_purchase_proposals_company_id_sent_at ON public.purchase_proposals USING btree (company_id, sent_at);


--
-- Name: idx_purchase_proposals_project_code; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_purchase_proposals_project_code ON public.purchase_proposals USING btree (project_code);


--
-- Name: idx_purchase_proposals_requester_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_purchase_proposals_requester_id ON public.purchase_proposals USING btree (requester_id);


--
-- Name: idx_quotation_lines_project_code_sort_order; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_quotation_lines_project_code_sort_order ON public.quotation_lines USING btree (project_code, sort_order);


--
-- Name: idx_request_approval_steps_approvers_gin; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_request_approval_steps_approvers_gin ON public.request_approval_steps USING gin (approvers jsonb_path_ops);


--
-- Name: idx_request_approval_steps_inbox; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_request_approval_steps_inbox ON public.request_approval_steps USING btree (state, request_created_at DESC, request_id DESC);


--
-- Name: idx_request_events_request_created_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_request_events_request_created_id ON public.request_events USING btree (request_id, created_at, id);


--
-- Name: idx_request_idempotency_request_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_request_idempotency_request_id ON public.request_idempotency USING btree (request_id);


--
-- Name: idx_request_submissions_company_requester_created_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_request_submissions_company_requester_created_id ON public.request_submissions USING btree (company_id, requester_id, created_at DESC, id DESC);


--
-- Name: idx_request_submissions_company_requester_status_created_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_request_submissions_company_requester_status_created_id ON public.request_submissions USING btree (company_id, requester_id, status, created_at DESC, id DESC);


--
-- Name: idx_sales_bid_registrations_lead_id_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_sales_bid_registrations_lead_id_created_at ON public.sales_bid_registrations USING btree (lead_id, created_at DESC);


--
-- Name: idx_sales_lead_activities_lead_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_sales_lead_activities_lead_id ON public.sales_lead_activities USING btree (lead_id);


--
-- Name: idx_sales_lead_appointments_lead_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_sales_lead_appointments_lead_id ON public.sales_lead_appointments USING btree (lead_id);


--
-- Name: idx_sales_lead_insights_lead_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_sales_lead_insights_lead_id ON public.sales_lead_insights USING btree (lead_id);


--
-- Name: idx_sales_lead_recordings_activity_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_sales_lead_recordings_activity_id ON public.sales_lead_recordings USING btree (activity_id) WHERE (activity_id IS NOT NULL);


--
-- Name: idx_sales_lead_recordings_lead_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_sales_lead_recordings_lead_id ON public.sales_lead_recordings USING btree (lead_id);


--
-- Name: idx_sales_lead_scopes_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_sales_lead_scopes_user_id ON public.sales_lead_scopes USING btree (user_id);


--
-- Name: idx_sales_lead_tasks_lead_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_sales_lead_tasks_lead_id ON public.sales_lead_tasks USING btree (lead_id);


--
-- Name: idx_sales_leads_company_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_sales_leads_company_id ON public.sales_leads USING btree (company_id);


--
-- Name: idx_sales_leads_project_code; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_sales_leads_project_code ON public.sales_leads USING btree (project_code);


--
-- Name: idx_sales_live_suggestions_lead_id_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_sales_live_suggestions_lead_id_created_at ON public.sales_live_suggestions USING btree (lead_id, created_at DESC);


--
-- Name: idx_user_dezon_suppliers_company_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_user_dezon_suppliers_company_id ON public.user_dezon_suppliers USING btree (company_id);


--
-- Name: idx_user_product_scopes_company_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_user_product_scopes_company_id ON public.user_product_scopes USING btree (company_id);


--
-- Name: idx_user_sessions_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_user_sessions_user_id ON public.user_sessions USING btree (user_id);


--
-- Name: idx_users_custom_role_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_users_custom_role_id ON public.users USING btree (custom_role_id);


--
-- Name: idx_users_username; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_users_username ON public.users USING btree (username);


--
-- Name: idx_work_item_histories_changed_by_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_work_item_histories_changed_by_id ON public.work_item_histories USING btree (changed_by_id);


--
-- Name: idx_work_item_histories_company_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_work_item_histories_company_id ON public.work_item_histories USING btree (company_id);


--
-- Name: idx_work_item_histories_work_item_id_changed_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_work_item_histories_work_item_id_changed_at ON public.work_item_histories USING btree (work_item_id, changed_at);


--
-- Name: idx_work_items_company_id_quotation_type_sort_order_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_work_items_company_id_quotation_type_sort_order_created_at ON public.work_items USING btree (company_id, quotation_type, sort_order, created_at);


--
-- Name: idx_workbench_personal_tasks_company_id_user_id_created_at_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_workbench_personal_tasks_company_id_user_id_created_at_id ON public.workbench_personal_tasks USING btree (company_id, user_id, created_at DESC, id DESC);


--
-- Name: uq_access_roles_lower_name; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_access_roles_lower_name ON public.access_roles USING btree (lower(name));


--
-- Name: uq_chat_group_invite_links_conversation_id; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_chat_group_invite_links_conversation_id ON public.chat_group_invite_links USING btree (conversation_id) WHERE (revoked_at IS NULL);


--
-- Name: uq_chat_group_join_requests_conversation_id_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_chat_group_join_requests_conversation_id_user_id ON public.chat_group_join_requests USING btree (conversation_id, user_id) WHERE (status = 'pending'::text);


--
-- Name: uq_companies_is_main; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_companies_is_main ON public.companies USING btree (is_main) WHERE is_main;


--
-- Name: uq_delivery_projects_lead_id_kind; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_delivery_projects_lead_id_kind ON public.delivery_projects USING btree (lead_id, kind) WHERE (lead_id IS NOT NULL);


--
-- Name: uq_favorite_products_company_id_product_id; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_favorite_products_company_id_product_id ON public.favorite_products USING btree (company_id, product_id);


--
-- Name: uq_hr_employees_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_hr_employees_user_id ON public.hr_employees USING btree (user_id) WHERE (user_id IS NOT NULL);


--
-- Name: uq_marketing_pages_company_id_page_name; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_marketing_pages_company_id_page_name ON public.marketing_pages USING btree (company_id, lower(page_name));


--
-- Name: uq_marketing_task_members_content; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_marketing_task_members_content ON public.marketing_task_members USING btree (task_id) WHERE (member_role = 'content'::text);


--
-- Name: uq_marketing_task_sessions_running; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_marketing_task_sessions_running ON public.marketing_task_sessions USING btree (user_id) WHERE (ended_at IS NULL);


--
-- Name: uq_marketing_task_types_company_id_type_name; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_marketing_task_types_company_id_type_name ON public.marketing_task_types USING btree (company_id, lower(type_name));


--
-- Name: uq_paint_colors_company_id_brand_code_effect_name_hex; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_paint_colors_company_id_brand_code_effect_name_hex ON public.paint_colors USING btree (company_id, brand, code, COALESCE(effect, ''::text), lower(COALESCE(name, ''::text)), COALESCE(hex, ''::text));


--
-- Name: uq_product_combos_product_id_companion_product_id; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_product_combos_product_id_companion_product_id ON public.product_combos USING btree (product_id, companion_product_id);


--
-- Name: uq_products_company_code_variant_brand_supplier_sector; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_products_company_code_variant_brand_supplier_sector ON public.products USING btree (company_id, product_code, COALESCE(color_temperature_k, ''::text), COALESCE(power_w, ''::text), COALESCE(beam_angle_deg, ''::text), COALESCE(color, ''::text), COALESCE(size, ''::text), COALESCE(brand, ''::text), COALESCE(supplier_name, ''::text), COALESCE(sector, ''::text));


--
-- Name: uq_project_enroll_requests_pending; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_project_enroll_requests_pending ON public.project_enroll_requests USING btree (company_id, kind, project_code, product_code) WHERE (status = 'pending'::text);


--
-- Name: uq_users_company_id_username; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_users_company_id_username ON public.users USING btree (company_id, username);


--
-- Name: uq_users_lower_username; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_users_lower_username ON public.users USING btree (lower(username));


--
-- Name: access_grants fk_access_grants_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.access_grants
    ADD CONSTRAINT fk_access_grants_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: access_grants fk_access_grants_granted_by; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.access_grants
    ADD CONSTRAINT fk_access_grants_granted_by FOREIGN KEY (granted_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: access_grants fk_access_grants_user_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.access_grants
    ADD CONSTRAINT fk_access_grants_user_id FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: access_owner_grants fk_access_owner_grants_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.access_owner_grants
    ADD CONSTRAINT fk_access_owner_grants_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: access_owner_grants fk_access_owner_grants_owner_user_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.access_owner_grants
    ADD CONSTRAINT fk_access_owner_grants_owner_user_id FOREIGN KEY (owner_user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: access_owner_grants fk_access_owner_grants_viewer_user_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.access_owner_grants
    ADD CONSTRAINT fk_access_owner_grants_viewer_user_id FOREIGN KEY (viewer_user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: access_supplier_scopes fk_access_supplier_scopes_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.access_supplier_scopes
    ADD CONSTRAINT fk_access_supplier_scopes_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: access_supplier_scopes fk_access_supplier_scopes_user_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.access_supplier_scopes
    ADD CONSTRAINT fk_access_supplier_scopes_user_id FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: calendar_event_guests fk_calendar_event_guests_event_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.calendar_event_guests
    ADD CONSTRAINT fk_calendar_event_guests_event_id FOREIGN KEY (event_id) REFERENCES public.calendar_events(id) ON DELETE CASCADE;


--
-- Name: calendar_event_guests fk_calendar_event_guests_user_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.calendar_event_guests
    ADD CONSTRAINT fk_calendar_event_guests_user_id FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: calendar_events fk_calendar_events_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.calendar_events
    ADD CONSTRAINT fk_calendar_events_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: calendar_events fk_calendar_events_created_by; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.calendar_events
    ADD CONSTRAINT fk_calendar_events_created_by FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: chat_conversation_members fk_chat_conversation_members_conversation_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_conversation_members
    ADD CONSTRAINT fk_chat_conversation_members_conversation_id FOREIGN KEY (conversation_id) REFERENCES public.chat_conversations(id) ON DELETE CASCADE;


--
-- Name: chat_conversation_members fk_chat_conversation_members_user_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_conversation_members
    ADD CONSTRAINT fk_chat_conversation_members_user_id FOREIGN KEY (user_id) REFERENCES public.chat_users(id) ON DELETE CASCADE;


--
-- Name: chat_conversations fk_chat_conversations_avatar_media_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_conversations
    ADD CONSTRAINT fk_chat_conversations_avatar_media_id FOREIGN KEY (avatar_media_id) REFERENCES public.chat_media(id) ON DELETE RESTRICT;


--
-- Name: chat_conversations fk_chat_conversations_created_by; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_conversations
    ADD CONSTRAINT fk_chat_conversations_created_by FOREIGN KEY (created_by) REFERENCES public.chat_users(id) ON DELETE RESTRICT;


--
-- Name: chat_devices fk_chat_devices_user_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_devices
    ADD CONSTRAINT fk_chat_devices_user_id FOREIGN KEY (user_id) REFERENCES public.chat_users(id) ON DELETE CASCADE;


--
-- Name: chat_direct_pairs fk_chat_direct_pairs_conversation_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_direct_pairs
    ADD CONSTRAINT fk_chat_direct_pairs_conversation_id FOREIGN KEY (conversation_id) REFERENCES public.chat_conversations(id) ON DELETE CASCADE;


--
-- Name: chat_direct_pairs fk_chat_direct_pairs_user_high; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_direct_pairs
    ADD CONSTRAINT fk_chat_direct_pairs_user_high FOREIGN KEY (user_high) REFERENCES public.chat_users(id) ON DELETE CASCADE;


--
-- Name: chat_direct_pairs fk_chat_direct_pairs_user_low; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_direct_pairs
    ADD CONSTRAINT fk_chat_direct_pairs_user_low FOREIGN KEY (user_low) REFERENCES public.chat_users(id) ON DELETE CASCADE;


--
-- Name: chat_friendships fk_chat_friendships_friend_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_friendships
    ADD CONSTRAINT fk_chat_friendships_friend_id FOREIGN KEY (friend_id) REFERENCES public.chat_users(id) ON DELETE CASCADE;


--
-- Name: chat_friendships fk_chat_friendships_user_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_friendships
    ADD CONSTRAINT fk_chat_friendships_user_id FOREIGN KEY (user_id) REFERENCES public.chat_users(id) ON DELETE CASCADE;


--
-- Name: chat_group_invite_links fk_chat_group_invite_links_conversation_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_group_invite_links
    ADD CONSTRAINT fk_chat_group_invite_links_conversation_id FOREIGN KEY (conversation_id) REFERENCES public.chat_conversations(id) ON DELETE CASCADE;


--
-- Name: chat_group_invite_links fk_chat_group_invite_links_created_by; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_group_invite_links
    ADD CONSTRAINT fk_chat_group_invite_links_created_by FOREIGN KEY (created_by) REFERENCES public.chat_users(id) ON DELETE RESTRICT;


--
-- Name: chat_group_join_requests fk_chat_group_join_requests_conversation_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_group_join_requests
    ADD CONSTRAINT fk_chat_group_join_requests_conversation_id FOREIGN KEY (conversation_id) REFERENCES public.chat_conversations(id) ON DELETE CASCADE;


--
-- Name: chat_group_join_requests fk_chat_group_join_requests_invite_link_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_group_join_requests
    ADD CONSTRAINT fk_chat_group_join_requests_invite_link_id FOREIGN KEY (invite_link_id) REFERENCES public.chat_group_invite_links(id) ON DELETE CASCADE;


--
-- Name: chat_group_join_requests fk_chat_group_join_requests_resolved_by; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_group_join_requests
    ADD CONSTRAINT fk_chat_group_join_requests_resolved_by FOREIGN KEY (resolved_by) REFERENCES public.chat_users(id) ON DELETE RESTRICT;


--
-- Name: chat_group_join_requests fk_chat_group_join_requests_user_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_group_join_requests
    ADD CONSTRAINT fk_chat_group_join_requests_user_id FOREIGN KEY (user_id) REFERENCES public.chat_users(id) ON DELETE CASCADE;


--
-- Name: chat_media fk_chat_media_uploader_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_media
    ADD CONSTRAINT fk_chat_media_uploader_id FOREIGN KEY (uploader_id) REFERENCES public.chat_users(id) ON DELETE RESTRICT;


--
-- Name: chat_message_reactions fk_chat_message_reactions_message_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_message_reactions
    ADD CONSTRAINT fk_chat_message_reactions_message_id FOREIGN KEY (message_id) REFERENCES public.chat_messages(id) ON DELETE CASCADE;


--
-- Name: chat_message_reactions fk_chat_message_reactions_user_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_message_reactions
    ADD CONSTRAINT fk_chat_message_reactions_user_id FOREIGN KEY (user_id) REFERENCES public.chat_users(id) ON DELETE CASCADE;


--
-- Name: chat_messages fk_chat_messages_conversation_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_messages
    ADD CONSTRAINT fk_chat_messages_conversation_id FOREIGN KEY (conversation_id) REFERENCES public.chat_conversations(id) ON DELETE CASCADE;


--
-- Name: chat_messages fk_chat_messages_media_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_messages
    ADD CONSTRAINT fk_chat_messages_media_id FOREIGN KEY (media_id) REFERENCES public.chat_media(id) ON DELETE RESTRICT;


--
-- Name: chat_messages fk_chat_messages_recalled_by; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_messages
    ADD CONSTRAINT fk_chat_messages_recalled_by FOREIGN KEY (recalled_by) REFERENCES public.chat_users(id) ON DELETE RESTRICT;


--
-- Name: chat_messages fk_chat_messages_reply_to_message_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_messages
    ADD CONSTRAINT fk_chat_messages_reply_to_message_id FOREIGN KEY (reply_to_message_id) REFERENCES public.chat_messages(id) ON DELETE SET NULL;


--
-- Name: chat_messages fk_chat_messages_sender_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_messages
    ADD CONSTRAINT fk_chat_messages_sender_id FOREIGN KEY (sender_id) REFERENCES public.chat_users(id) ON DELETE RESTRICT;


--
-- Name: chat_pinned_messages fk_chat_pinned_messages_conversation_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_pinned_messages
    ADD CONSTRAINT fk_chat_pinned_messages_conversation_id FOREIGN KEY (conversation_id) REFERENCES public.chat_conversations(id) ON DELETE CASCADE;


--
-- Name: chat_pinned_messages fk_chat_pinned_messages_message_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_pinned_messages
    ADD CONSTRAINT fk_chat_pinned_messages_message_id FOREIGN KEY (message_id) REFERENCES public.chat_messages(id) ON DELETE CASCADE;


--
-- Name: chat_pinned_messages fk_chat_pinned_messages_pinned_by; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_pinned_messages
    ADD CONSTRAINT fk_chat_pinned_messages_pinned_by FOREIGN KEY (pinned_by) REFERENCES public.chat_users(id) ON DELETE RESTRICT;


--
-- Name: chat_qr_login_sessions fk_chat_qr_login_sessions_user_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_qr_login_sessions
    ADD CONSTRAINT fk_chat_qr_login_sessions_user_id FOREIGN KEY (user_id) REFERENCES public.chat_users(id) ON DELETE CASCADE;


--
-- Name: chat_refresh_tokens fk_chat_refresh_tokens_device_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_refresh_tokens
    ADD CONSTRAINT fk_chat_refresh_tokens_device_id FOREIGN KEY (device_id) REFERENCES public.chat_devices(id) ON DELETE CASCADE;


--
-- Name: chat_scheduled_messages fk_chat_scheduled_messages_conversation_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_scheduled_messages
    ADD CONSTRAINT fk_chat_scheduled_messages_conversation_id FOREIGN KEY (conversation_id) REFERENCES public.chat_conversations(id) ON DELETE CASCADE;


--
-- Name: chat_scheduled_messages fk_chat_scheduled_messages_user_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chat_scheduled_messages
    ADD CONSTRAINT fk_chat_scheduled_messages_user_id FOREIGN KEY (user_id) REFERENCES public.chat_users(id) ON DELETE CASCADE;


--
-- Name: company_settings fk_company_settings_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.company_settings
    ADD CONSTRAINT fk_company_settings_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: cost_estimate_lines fk_cost_estimate_lines_project_code; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.cost_estimate_lines
    ADD CONSTRAINT fk_cost_estimate_lines_project_code FOREIGN KEY (project_code) REFERENCES public.projects(project_code) ON DELETE CASCADE;


--
-- Name: delete_requests fk_delete_requests_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.delete_requests
    ADD CONSTRAINT fk_delete_requests_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: delete_requests fk_delete_requests_requester_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.delete_requests
    ADD CONSTRAINT fk_delete_requests_requester_id FOREIGN KEY (requester_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: delivery_phases fk_delivery_phases_project_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.delivery_phases
    ADD CONSTRAINT fk_delivery_phases_project_id FOREIGN KEY (project_id) REFERENCES public.delivery_projects(id) ON DELETE CASCADE;


--
-- Name: delivery_project_members fk_delivery_project_members_project_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.delivery_project_members
    ADD CONSTRAINT fk_delivery_project_members_project_id FOREIGN KEY (project_id) REFERENCES public.delivery_projects(id) ON DELETE CASCADE;


--
-- Name: delivery_projects fk_delivery_projects_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.delivery_projects
    ADD CONSTRAINT fk_delivery_projects_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: delivery_projects fk_delivery_projects_created_by; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.delivery_projects
    ADD CONSTRAINT fk_delivery_projects_created_by FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: delivery_projects fk_delivery_projects_lead_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.delivery_projects
    ADD CONSTRAINT fk_delivery_projects_lead_id FOREIGN KEY (lead_id) REFERENCES public.sales_leads(id) ON DELETE SET NULL;


--
-- Name: delivery_projects fk_delivery_projects_project_code; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.delivery_projects
    ADD CONSTRAINT fk_delivery_projects_project_code FOREIGN KEY (project_code) REFERENCES public.projects(project_code) ON DELETE SET NULL;


--
-- Name: delivery_subcontractors fk_delivery_subcontractors_project_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.delivery_subcontractors
    ADD CONSTRAINT fk_delivery_subcontractors_project_id FOREIGN KEY (project_id) REFERENCES public.delivery_projects(id) ON DELETE CASCADE;


--
-- Name: delivery_task_comments fk_delivery_task_comments_created_by; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.delivery_task_comments
    ADD CONSTRAINT fk_delivery_task_comments_created_by FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: delivery_task_comments fk_delivery_task_comments_project_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.delivery_task_comments
    ADD CONSTRAINT fk_delivery_task_comments_project_id FOREIGN KEY (project_id) REFERENCES public.delivery_projects(id) ON DELETE CASCADE;


--
-- Name: delivery_task_comments fk_delivery_task_comments_task; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.delivery_task_comments
    ADD CONSTRAINT fk_delivery_task_comments_task FOREIGN KEY (task_id, project_id) REFERENCES public.delivery_tasks(id, project_id) ON DELETE CASCADE;


--
-- Name: delivery_tasks fk_delivery_tasks_phase; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.delivery_tasks
    ADD CONSTRAINT fk_delivery_tasks_phase FOREIGN KEY (phase_id, project_id) REFERENCES public.delivery_phases(id, project_id) ON DELETE CASCADE;


--
-- Name: delivery_tasks fk_delivery_tasks_project_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.delivery_tasks
    ADD CONSTRAINT fk_delivery_tasks_project_id FOREIGN KEY (project_id) REFERENCES public.delivery_projects(id) ON DELETE CASCADE;


--
-- Name: dezon_reviews fk_dezon_reviews_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.dezon_reviews
    ADD CONSTRAINT fk_dezon_reviews_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: dezon_shares fk_dezon_shares_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.dezon_shares
    ADD CONSTRAINT fk_dezon_shares_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: favorite_products fk_favorite_products_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.favorite_products
    ADD CONSTRAINT fk_favorite_products_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: favorite_products fk_favorite_products_product_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.favorite_products
    ADD CONSTRAINT fk_favorite_products_product_id FOREIGN KEY (product_id) REFERENCES public.products(id) ON DELETE CASCADE;


--
-- Name: floorplan_libraries fk_floorplan_libraries_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.floorplan_libraries
    ADD CONSTRAINT fk_floorplan_libraries_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: floorplan_libraries fk_floorplan_libraries_created_by; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.floorplan_libraries
    ADD CONSTRAINT fk_floorplan_libraries_created_by FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: floorplan_samples fk_floorplan_samples_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.floorplan_samples
    ADD CONSTRAINT fk_floorplan_samples_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: floorplan_samples fk_floorplan_samples_created_by; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.floorplan_samples
    ADD CONSTRAINT fk_floorplan_samples_created_by FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: hr_attendance_logs fk_hr_attendance_logs_created_by; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_attendance_logs
    ADD CONSTRAINT fk_hr_attendance_logs_created_by FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: hr_attendance_logs fk_hr_attendance_logs_employee_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_attendance_logs
    ADD CONSTRAINT fk_hr_attendance_logs_employee_id FOREIGN KEY (employee_id) REFERENCES public.hr_employees(id) ON DELETE CASCADE;


--
-- Name: hr_candidates fk_hr_candidates_created_by; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_candidates
    ADD CONSTRAINT fk_hr_candidates_created_by FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: hr_candidates fk_hr_candidates_hired_employee_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_candidates
    ADD CONSTRAINT fk_hr_candidates_hired_employee_id FOREIGN KEY (hired_employee_id) REFERENCES public.hr_employees(id) ON DELETE SET NULL;


--
-- Name: hr_candidates fk_hr_candidates_job_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_candidates
    ADD CONSTRAINT fk_hr_candidates_job_id FOREIGN KEY (job_id) REFERENCES public.hr_job_openings(id) ON DELETE CASCADE;


--
-- Name: hr_course_enrollments fk_hr_course_enrollments_employee_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_course_enrollments
    ADD CONSTRAINT fk_hr_course_enrollments_employee_id FOREIGN KEY (employee_id) REFERENCES public.hr_employees(id) ON DELETE CASCADE;


--
-- Name: hr_courses fk_hr_courses_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_courses
    ADD CONSTRAINT fk_hr_courses_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: hr_employees fk_hr_employees_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_employees
    ADD CONSTRAINT fk_hr_employees_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: hr_employees fk_hr_employees_created_by; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_employees
    ADD CONSTRAINT fk_hr_employees_created_by FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: hr_employees fk_hr_employees_dept; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_employees
    ADD CONSTRAINT fk_hr_employees_dept FOREIGN KEY (company_id, dept_key) REFERENCES public.hr_org_units(company_id, unit_key);


--
-- Name: hr_employees fk_hr_employees_manager; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_employees
    ADD CONSTRAINT fk_hr_employees_manager FOREIGN KEY (manager_id, company_id) REFERENCES public.hr_employees(id, company_id) ON DELETE SET NULL (manager_id);


--
-- Name: hr_employees fk_hr_employees_user_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_employees
    ADD CONSTRAINT fk_hr_employees_user_id FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: hr_job_descriptions fk_hr_job_descriptions_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_job_descriptions
    ADD CONSTRAINT fk_hr_job_descriptions_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: hr_job_openings fk_hr_job_openings_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_job_openings
    ADD CONSTRAINT fk_hr_job_openings_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: hr_job_openings fk_hr_job_openings_jd; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_job_openings
    ADD CONSTRAINT fk_hr_job_openings_jd FOREIGN KEY (jd_id) REFERENCES public.hr_job_descriptions(id) ON DELETE RESTRICT;


--
-- Name: hr_learning_paths fk_hr_learning_paths_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_learning_paths
    ADD CONSTRAINT fk_hr_learning_paths_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: hr_objectives fk_hr_objectives_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_objectives
    ADD CONSTRAINT fk_hr_objectives_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: hr_objectives fk_hr_objectives_owner; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_objectives
    ADD CONSTRAINT fk_hr_objectives_owner FOREIGN KEY (owner_employee_id, company_id) REFERENCES public.hr_employees(id, company_id) ON DELETE SET NULL (owner_employee_id);


--
-- Name: hr_org_units fk_hr_org_units_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_org_units
    ADD CONSTRAINT fk_hr_org_units_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: hr_org_units fk_hr_org_units_head; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_org_units
    ADD CONSTRAINT fk_hr_org_units_head FOREIGN KEY (head_employee_id, company_id) REFERENCES public.hr_employees(id, company_id) ON DELETE SET NULL (head_employee_id);


--
-- Name: hr_org_units fk_hr_org_units_parent; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_org_units
    ADD CONSTRAINT fk_hr_org_units_parent FOREIGN KEY (company_id, parent_key) REFERENCES public.hr_org_units(company_id, unit_key);


--
-- Name: hr_pay_adjustments fk_hr_pay_adjustments_created_by; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_pay_adjustments
    ADD CONSTRAINT fk_hr_pay_adjustments_created_by FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: hr_pay_adjustments fk_hr_pay_adjustments_employee_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_pay_adjustments
    ADD CONSTRAINT fk_hr_pay_adjustments_employee_id FOREIGN KEY (employee_id) REFERENCES public.hr_employees(id) ON DELETE CASCADE;


--
-- Name: hr_payroll_runs fk_hr_payroll_runs_approved_by; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_payroll_runs
    ADD CONSTRAINT fk_hr_payroll_runs_approved_by FOREIGN KEY (approved_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: hr_payroll_runs fk_hr_payroll_runs_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_payroll_runs
    ADD CONSTRAINT fk_hr_payroll_runs_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: hr_payroll_settings fk_hr_payroll_settings_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_payroll_settings
    ADD CONSTRAINT fk_hr_payroll_settings_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: hr_payroll_settings fk_hr_payroll_settings_updated_by; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_payroll_settings
    ADD CONSTRAINT fk_hr_payroll_settings_updated_by FOREIGN KEY (updated_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: hr_performance_reviews fk_hr_performance_reviews_employee_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_performance_reviews
    ADD CONSTRAINT fk_hr_performance_reviews_employee_id FOREIGN KEY (employee_id) REFERENCES public.hr_employees(id) ON DELETE CASCADE;


--
-- Name: hr_requests fk_hr_requests_created_by; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_requests
    ADD CONSTRAINT fk_hr_requests_created_by FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: hr_requests fk_hr_requests_employee_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_requests
    ADD CONSTRAINT fk_hr_requests_employee_id FOREIGN KEY (employee_id) REFERENCES public.hr_employees(id) ON DELETE CASCADE;


--
-- Name: hr_schedule_overrides fk_hr_schedule_overrides_employee_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_schedule_overrides
    ADD CONSTRAINT fk_hr_schedule_overrides_employee_id FOREIGN KEY (employee_id) REFERENCES public.hr_employees(id) ON DELETE CASCADE;


--
-- Name: hr_schedule_overrides fk_hr_schedule_overrides_shift_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_schedule_overrides
    ADD CONSTRAINT fk_hr_schedule_overrides_shift_id FOREIGN KEY (shift_id) REFERENCES public.hr_shifts(id) ON DELETE CASCADE;


--
-- Name: hr_security_settings fk_hr_security_settings_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_security_settings
    ADD CONSTRAINT fk_hr_security_settings_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: hr_security_settings fk_hr_security_settings_updated_by; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_security_settings
    ADD CONSTRAINT fk_hr_security_settings_updated_by FOREIGN KEY (updated_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: hr_shifts fk_hr_shifts_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_shifts
    ADD CONSTRAINT fk_hr_shifts_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: hr_unit_budgets fk_hr_unit_budgets_unit_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_unit_budgets
    ADD CONSTRAINT fk_hr_unit_budgets_unit_id FOREIGN KEY (unit_id) REFERENCES public.hr_org_units(id) ON DELETE CASCADE;


--
-- Name: hr_unit_members fk_hr_unit_members_employee_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_unit_members
    ADD CONSTRAINT fk_hr_unit_members_employee_id FOREIGN KEY (employee_id) REFERENCES public.hr_employees(id) ON DELETE CASCADE;


--
-- Name: hr_unit_members fk_hr_unit_members_unit_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_unit_members
    ADD CONSTRAINT fk_hr_unit_members_unit_id FOREIGN KEY (unit_id) REFERENCES public.hr_org_units(id) ON DELETE CASCADE;


--
-- Name: hr_work_patterns fk_hr_work_patterns_employee_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_work_patterns
    ADD CONSTRAINT fk_hr_work_patterns_employee_id FOREIGN KEY (employee_id) REFERENCES public.hr_employees(id) ON DELETE CASCADE;


--
-- Name: hr_work_patterns fk_hr_work_patterns_shift_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_work_patterns
    ADD CONSTRAINT fk_hr_work_patterns_shift_id FOREIGN KEY (shift_id) REFERENCES public.hr_shifts(id) ON DELETE CASCADE;


--
-- Name: hr_work_sites fk_hr_work_sites_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hr_work_sites
    ADD CONSTRAINT fk_hr_work_sites_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: import_drafts fk_import_drafts_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.import_drafts
    ADD CONSTRAINT fk_import_drafts_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: it_assets fk_it_assets_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.it_assets
    ADD CONSTRAINT fk_it_assets_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: it_assets fk_it_assets_created_by; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.it_assets
    ADD CONSTRAINT fk_it_assets_created_by FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: it_ticket_comments fk_it_ticket_comments_author_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.it_ticket_comments
    ADD CONSTRAINT fk_it_ticket_comments_author_id FOREIGN KEY (author_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: it_ticket_comments fk_it_ticket_comments_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.it_ticket_comments
    ADD CONSTRAINT fk_it_ticket_comments_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: it_ticket_comments fk_it_ticket_comments_ticket_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.it_ticket_comments
    ADD CONSTRAINT fk_it_ticket_comments_ticket_id FOREIGN KEY (ticket_id) REFERENCES public.it_tickets(id) ON DELETE CASCADE;


--
-- Name: it_tickets fk_it_tickets_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.it_tickets
    ADD CONSTRAINT fk_it_tickets_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: it_tickets fk_it_tickets_created_by; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.it_tickets
    ADD CONSTRAINT fk_it_tickets_created_by FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: lark_report_channels fk_lark_report_channels_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lark_report_channels
    ADD CONSTRAINT fk_lark_report_channels_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: marketing_ads_kpis fk_marketing_ads_kpis_staff_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_ads_kpis
    ADD CONSTRAINT fk_marketing_ads_kpis_staff_id FOREIGN KEY (staff_id) REFERENCES public.marketing_staff(id) ON DELETE CASCADE;


--
-- Name: marketing_ads_kpis fk_marketing_ads_kpis_updated_by; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_ads_kpis
    ADD CONSTRAINT fk_marketing_ads_kpis_updated_by FOREIGN KEY (updated_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: marketing_item_versions fk_marketing_item_versions_item_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_item_versions
    ADD CONSTRAINT fk_marketing_item_versions_item_id FOREIGN KEY (item_id) REFERENCES public.marketing_items(id) ON DELETE CASCADE;


--
-- Name: marketing_items fk_marketing_items_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_items
    ADD CONSTRAINT fk_marketing_items_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: marketing_items fk_marketing_items_created_by; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_items
    ADD CONSTRAINT fk_marketing_items_created_by FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: marketing_items fk_marketing_items_updated_by; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_items
    ADD CONSTRAINT fk_marketing_items_updated_by FOREIGN KEY (updated_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: marketing_pages fk_marketing_pages_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_pages
    ADD CONSTRAINT fk_marketing_pages_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: marketing_pages fk_marketing_pages_created_by; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_pages
    ADD CONSTRAINT fk_marketing_pages_created_by FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: marketing_salaries fk_marketing_salaries_created_by; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_salaries
    ADD CONSTRAINT fk_marketing_salaries_created_by FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: marketing_salaries fk_marketing_salaries_staff_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_salaries
    ADD CONSTRAINT fk_marketing_salaries_staff_id FOREIGN KEY (staff_id) REFERENCES public.marketing_staff(id) ON DELETE CASCADE;


--
-- Name: marketing_staff fk_marketing_staff_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_staff
    ADD CONSTRAINT fk_marketing_staff_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: marketing_staff fk_marketing_staff_created_by; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_staff
    ADD CONSTRAINT fk_marketing_staff_created_by FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: marketing_staff fk_marketing_staff_updated_by; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_staff
    ADD CONSTRAINT fk_marketing_staff_updated_by FOREIGN KEY (updated_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: marketing_staff fk_marketing_staff_user_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_staff
    ADD CONSTRAINT fk_marketing_staff_user_id FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: marketing_standard_hours fk_marketing_standard_hours_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_standard_hours
    ADD CONSTRAINT fk_marketing_standard_hours_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: marketing_standard_hours fk_marketing_standard_hours_updated_by; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_standard_hours
    ADD CONSTRAINT fk_marketing_standard_hours_updated_by FOREIGN KEY (updated_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: marketing_targets fk_marketing_targets_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_targets
    ADD CONSTRAINT fk_marketing_targets_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: marketing_targets fk_marketing_targets_updated_by; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_targets
    ADD CONSTRAINT fk_marketing_targets_updated_by FOREIGN KEY (updated_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: marketing_task_comments fk_marketing_task_comments_author_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_task_comments
    ADD CONSTRAINT fk_marketing_task_comments_author_id FOREIGN KEY (author_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: marketing_task_comments fk_marketing_task_comments_task_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_task_comments
    ADD CONSTRAINT fk_marketing_task_comments_task_id FOREIGN KEY (task_id) REFERENCES public.marketing_tasks(id) ON DELETE CASCADE;


--
-- Name: marketing_task_costs fk_marketing_task_costs_created_by; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_task_costs
    ADD CONSTRAINT fk_marketing_task_costs_created_by FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: marketing_task_costs fk_marketing_task_costs_task_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_task_costs
    ADD CONSTRAINT fk_marketing_task_costs_task_id FOREIGN KEY (task_id) REFERENCES public.marketing_tasks(id) ON DELETE CASCADE;


--
-- Name: marketing_task_events fk_marketing_task_events_actor_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_task_events
    ADD CONSTRAINT fk_marketing_task_events_actor_id FOREIGN KEY (actor_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: marketing_task_events fk_marketing_task_events_task_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_task_events
    ADD CONSTRAINT fk_marketing_task_events_task_id FOREIGN KEY (task_id) REFERENCES public.marketing_tasks(id) ON DELETE CASCADE;


--
-- Name: marketing_task_members fk_marketing_task_members_staff_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_task_members
    ADD CONSTRAINT fk_marketing_task_members_staff_id FOREIGN KEY (staff_id) REFERENCES public.marketing_staff(id) ON DELETE SET NULL;


--
-- Name: marketing_task_members fk_marketing_task_members_task_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_task_members
    ADD CONSTRAINT fk_marketing_task_members_task_id FOREIGN KEY (task_id) REFERENCES public.marketing_tasks(id) ON DELETE CASCADE;


--
-- Name: marketing_task_members fk_marketing_task_members_user_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_task_members
    ADD CONSTRAINT fk_marketing_task_members_user_id FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: marketing_task_sessions fk_marketing_task_sessions_task_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_task_sessions
    ADD CONSTRAINT fk_marketing_task_sessions_task_id FOREIGN KEY (task_id) REFERENCES public.marketing_tasks(id) ON DELETE CASCADE;


--
-- Name: marketing_task_sessions fk_marketing_task_sessions_user_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_task_sessions
    ADD CONSTRAINT fk_marketing_task_sessions_user_id FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: marketing_task_submissions fk_marketing_task_submissions_reviewed_by; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_task_submissions
    ADD CONSTRAINT fk_marketing_task_submissions_reviewed_by FOREIGN KEY (reviewed_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: marketing_task_submissions fk_marketing_task_submissions_submitted_by; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_task_submissions
    ADD CONSTRAINT fk_marketing_task_submissions_submitted_by FOREIGN KEY (submitted_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: marketing_task_submissions fk_marketing_task_submissions_task_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_task_submissions
    ADD CONSTRAINT fk_marketing_task_submissions_task_id FOREIGN KEY (task_id) REFERENCES public.marketing_tasks(id) ON DELETE CASCADE;


--
-- Name: marketing_task_types fk_marketing_task_types_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_task_types
    ADD CONSTRAINT fk_marketing_task_types_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: marketing_task_types fk_marketing_task_types_created_by; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_task_types
    ADD CONSTRAINT fk_marketing_task_types_created_by FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: marketing_tasks fk_marketing_tasks_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_tasks
    ADD CONSTRAINT fk_marketing_tasks_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: marketing_tasks fk_marketing_tasks_created_by; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_tasks
    ADD CONSTRAINT fk_marketing_tasks_created_by FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: marketing_tasks fk_marketing_tasks_deleted_by; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_tasks
    ADD CONSTRAINT fk_marketing_tasks_deleted_by FOREIGN KEY (deleted_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: marketing_tasks fk_marketing_tasks_posted_by; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_tasks
    ADD CONSTRAINT fk_marketing_tasks_posted_by FOREIGN KEY (posted_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: marketing_team_writers fk_marketing_team_writers_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_team_writers
    ADD CONSTRAINT fk_marketing_team_writers_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: marketing_team_writers fk_marketing_team_writers_updated_by; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_team_writers
    ADD CONSTRAINT fk_marketing_team_writers_updated_by FOREIGN KEY (updated_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: marketing_team_writers fk_marketing_team_writers_user_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marketing_team_writers
    ADD CONSTRAINT fk_marketing_team_writers_user_id FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: notifications fk_notifications_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.notifications
    ADD CONSTRAINT fk_notifications_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: notifications fk_notifications_user_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.notifications
    ADD CONSTRAINT fk_notifications_user_id FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: paint_colors fk_paint_colors_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.paint_colors
    ADD CONSTRAINT fk_paint_colors_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: platform_mod_companies fk_platform_mod_companies_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.platform_mod_companies
    ADD CONSTRAINT fk_platform_mod_companies_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: platform_mod_companies fk_platform_mod_companies_user_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.platform_mod_companies
    ADD CONSTRAINT fk_platform_mod_companies_user_id FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: product_combos fk_product_combos_companion_product_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.product_combos
    ADD CONSTRAINT fk_product_combos_companion_product_id FOREIGN KEY (companion_product_id) REFERENCES public.products(id) ON DELETE CASCADE;


--
-- Name: product_combos fk_product_combos_product_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.product_combos
    ADD CONSTRAINT fk_product_combos_product_id FOREIGN KEY (product_id) REFERENCES public.products(id) ON DELETE CASCADE;


--
-- Name: product_door_specs fk_product_door_specs_product_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.product_door_specs
    ADD CONSTRAINT fk_product_door_specs_product_id FOREIGN KEY (product_id) REFERENCES public.products(id) ON DELETE CASCADE;


--
-- Name: product_histories fk_product_histories_changed_by_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.product_histories
    ADD CONSTRAINT fk_product_histories_changed_by_id FOREIGN KEY (changed_by_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: product_histories fk_product_histories_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.product_histories
    ADD CONSTRAINT fk_product_histories_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: product_hvac_specs fk_product_hvac_specs_product_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.product_hvac_specs
    ADD CONSTRAINT fk_product_hvac_specs_product_id FOREIGN KEY (product_id) REFERENCES public.products(id) ON DELETE CASCADE;


--
-- Name: product_lighting_specs fk_product_lighting_specs_product_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.product_lighting_specs
    ADD CONSTRAINT fk_product_lighting_specs_product_id FOREIGN KEY (product_id) REFERENCES public.products(id) ON DELETE CASCADE;


--
-- Name: product_paint_specs fk_product_paint_specs_product_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.product_paint_specs
    ADD CONSTRAINT fk_product_paint_specs_product_id FOREIGN KEY (product_id) REFERENCES public.products(id) ON DELETE CASCADE;


--
-- Name: product_sanitary_specs fk_product_sanitary_specs_product_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.product_sanitary_specs
    ADD CONSTRAINT fk_product_sanitary_specs_product_id FOREIGN KEY (product_id) REFERENCES public.products(id) ON DELETE CASCADE;


--
-- Name: product_switch_socket_specs fk_product_switch_socket_specs_product_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.product_switch_socket_specs
    ADD CONSTRAINT fk_product_switch_socket_specs_product_id FOREIGN KEY (product_id) REFERENCES public.products(id) ON DELETE CASCADE;


--
-- Name: product_tile_specs fk_product_tile_specs_product_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.product_tile_specs
    ADD CONSTRAINT fk_product_tile_specs_product_id FOREIGN KEY (product_id) REFERENCES public.products(id) ON DELETE CASCADE;


--
-- Name: products fk_products_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.products
    ADD CONSTRAINT fk_products_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: project_data_entries fk_project_data_entries_project_code; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_data_entries
    ADD CONSTRAINT fk_project_data_entries_project_code FOREIGN KEY (project_code) REFERENCES public.projects(project_code) ON DELETE CASCADE;


--
-- Name: project_edit_requests fk_project_edit_requests_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_edit_requests
    ADD CONSTRAINT fk_project_edit_requests_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: project_edit_requests fk_project_edit_requests_project_code; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_edit_requests
    ADD CONSTRAINT fk_project_edit_requests_project_code FOREIGN KEY (project_code) REFERENCES public.projects(project_code) ON DELETE CASCADE;


--
-- Name: project_edit_requests fk_project_edit_requests_requester_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_edit_requests
    ADD CONSTRAINT fk_project_edit_requests_requester_id FOREIGN KEY (requester_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: project_enroll_requests fk_project_enroll_requests_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_enroll_requests
    ADD CONSTRAINT fk_project_enroll_requests_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: project_enroll_requests fk_project_enroll_requests_project_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_enroll_requests
    ADD CONSTRAINT fk_project_enroll_requests_project_company_id FOREIGN KEY (project_company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: project_enroll_requests fk_project_enroll_requests_requester_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_enroll_requests
    ADD CONSTRAINT fk_project_enroll_requests_requester_id FOREIGN KEY (requester_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: project_enroll_requests fk_project_enroll_requests_resolver_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_enroll_requests
    ADD CONSTRAINT fk_project_enroll_requests_resolver_id FOREIGN KEY (resolver_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: project_histories fk_project_histories_changed_by_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_histories
    ADD CONSTRAINT fk_project_histories_changed_by_id FOREIGN KEY (changed_by_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: project_histories fk_project_histories_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_histories
    ADD CONSTRAINT fk_project_histories_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: projects fk_projects_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.projects
    ADD CONSTRAINT fk_projects_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: proposal_discount_items fk_proposal_discount_items_proposal_code; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.proposal_discount_items
    ADD CONSTRAINT fk_proposal_discount_items_proposal_code FOREIGN KEY (proposal_code) REFERENCES public.purchase_proposals(proposal_code) ON DELETE CASCADE;


--
-- Name: proposal_payment_installments fk_proposal_payment_installments_proposal_code; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.proposal_payment_installments
    ADD CONSTRAINT fk_proposal_payment_installments_proposal_code FOREIGN KEY (proposal_code) REFERENCES public.purchase_proposals(proposal_code) ON DELETE CASCADE;


--
-- Name: purchase_order_items fk_purchase_order_items_order_code; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.purchase_order_items
    ADD CONSTRAINT fk_purchase_order_items_order_code FOREIGN KEY (order_code) REFERENCES public.purchase_orders(order_code) ON DELETE CASCADE;


--
-- Name: purchase_orders fk_purchase_orders_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.purchase_orders
    ADD CONSTRAINT fk_purchase_orders_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: purchase_orders fk_purchase_orders_requester_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.purchase_orders
    ADD CONSTRAINT fk_purchase_orders_requester_id FOREIGN KEY (requester_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: purchase_proposals fk_purchase_proposals_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.purchase_proposals
    ADD CONSTRAINT fk_purchase_proposals_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: purchase_proposals fk_purchase_proposals_requester_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.purchase_proposals
    ADD CONSTRAINT fk_purchase_proposals_requester_id FOREIGN KEY (requester_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: quotation_lines fk_quotation_lines_project_code; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.quotation_lines
    ADD CONSTRAINT fk_quotation_lines_project_code FOREIGN KEY (project_code) REFERENCES public.projects(project_code) ON DELETE CASCADE;


--
-- Name: request_approval_steps fk_request_approval_steps_request_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.request_approval_steps
    ADD CONSTRAINT fk_request_approval_steps_request_id FOREIGN KEY (request_id) REFERENCES public.request_submissions(id) ON DELETE CASCADE;


--
-- Name: request_events fk_request_events_request_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.request_events
    ADD CONSTRAINT fk_request_events_request_id FOREIGN KEY (request_id) REFERENCES public.request_submissions(id) ON DELETE CASCADE;


--
-- Name: request_idempotency fk_request_idempotency_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.request_idempotency
    ADD CONSTRAINT fk_request_idempotency_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: request_idempotency fk_request_idempotency_request_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.request_idempotency
    ADD CONSTRAINT fk_request_idempotency_request_id FOREIGN KEY (request_id) REFERENCES public.request_submissions(id) ON DELETE CASCADE;


--
-- Name: request_policies fk_request_policies_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.request_policies
    ADD CONSTRAINT fk_request_policies_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: request_submissions fk_request_submissions_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.request_submissions
    ADD CONSTRAINT fk_request_submissions_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: sales_bid_registrations fk_sales_bid_registrations_lead_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sales_bid_registrations
    ADD CONSTRAINT fk_sales_bid_registrations_lead_id FOREIGN KEY (lead_id) REFERENCES public.sales_leads(id) ON DELETE CASCADE;


--
-- Name: sales_lead_activities fk_sales_lead_activities_created_by; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sales_lead_activities
    ADD CONSTRAINT fk_sales_lead_activities_created_by FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: sales_lead_activities fk_sales_lead_activities_lead_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sales_lead_activities
    ADD CONSTRAINT fk_sales_lead_activities_lead_id FOREIGN KEY (lead_id) REFERENCES public.sales_leads(id) ON DELETE CASCADE;


--
-- Name: sales_lead_appointments fk_sales_lead_appointments_created_by; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sales_lead_appointments
    ADD CONSTRAINT fk_sales_lead_appointments_created_by FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: sales_lead_appointments fk_sales_lead_appointments_lead_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sales_lead_appointments
    ADD CONSTRAINT fk_sales_lead_appointments_lead_id FOREIGN KEY (lead_id) REFERENCES public.sales_leads(id) ON DELETE CASCADE;


--
-- Name: sales_lead_insights fk_sales_lead_insights_created_by; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sales_lead_insights
    ADD CONSTRAINT fk_sales_lead_insights_created_by FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: sales_lead_insights fk_sales_lead_insights_lead_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sales_lead_insights
    ADD CONSTRAINT fk_sales_lead_insights_lead_id FOREIGN KEY (lead_id) REFERENCES public.sales_leads(id) ON DELETE CASCADE;


--
-- Name: sales_lead_recordings fk_sales_lead_recordings_activity_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sales_lead_recordings
    ADD CONSTRAINT fk_sales_lead_recordings_activity_id FOREIGN KEY (activity_id) REFERENCES public.sales_lead_activities(id) ON DELETE SET NULL;


--
-- Name: sales_lead_recordings fk_sales_lead_recordings_created_by; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sales_lead_recordings
    ADD CONSTRAINT fk_sales_lead_recordings_created_by FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: sales_lead_recordings fk_sales_lead_recordings_lead_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sales_lead_recordings
    ADD CONSTRAINT fk_sales_lead_recordings_lead_id FOREIGN KEY (lead_id) REFERENCES public.sales_leads(id) ON DELETE CASCADE;


--
-- Name: sales_lead_scopes fk_sales_lead_scopes_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sales_lead_scopes
    ADD CONSTRAINT fk_sales_lead_scopes_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: sales_lead_scopes fk_sales_lead_scopes_user_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sales_lead_scopes
    ADD CONSTRAINT fk_sales_lead_scopes_user_id FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: sales_lead_scores fk_sales_lead_scores_lead_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sales_lead_scores
    ADD CONSTRAINT fk_sales_lead_scores_lead_id FOREIGN KEY (lead_id) REFERENCES public.sales_leads(id) ON DELETE CASCADE;


--
-- Name: sales_lead_tasks fk_sales_lead_tasks_created_by; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sales_lead_tasks
    ADD CONSTRAINT fk_sales_lead_tasks_created_by FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: sales_lead_tasks fk_sales_lead_tasks_lead_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sales_lead_tasks
    ADD CONSTRAINT fk_sales_lead_tasks_lead_id FOREIGN KEY (lead_id) REFERENCES public.sales_leads(id) ON DELETE CASCADE;


--
-- Name: sales_leads fk_sales_leads_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sales_leads
    ADD CONSTRAINT fk_sales_leads_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: sales_leads fk_sales_leads_created_by; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sales_leads
    ADD CONSTRAINT fk_sales_leads_created_by FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: sales_leads fk_sales_leads_project_code; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sales_leads
    ADD CONSTRAINT fk_sales_leads_project_code FOREIGN KEY (project_code) REFERENCES public.projects(project_code) ON DELETE SET NULL;


--
-- Name: sales_live_suggestions fk_sales_live_suggestions_created_by; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sales_live_suggestions
    ADD CONSTRAINT fk_sales_live_suggestions_created_by FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: sales_live_suggestions fk_sales_live_suggestions_lead_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sales_live_suggestions
    ADD CONSTRAINT fk_sales_live_suggestions_lead_id FOREIGN KEY (lead_id) REFERENCES public.sales_leads(id) ON DELETE CASCADE;


--
-- Name: user_dezon_suppliers fk_user_dezon_suppliers_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_dezon_suppliers
    ADD CONSTRAINT fk_user_dezon_suppliers_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: user_dezon_suppliers fk_user_dezon_suppliers_user_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_dezon_suppliers
    ADD CONSTRAINT fk_user_dezon_suppliers_user_id FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: user_product_scopes fk_user_product_scopes_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_product_scopes
    ADD CONSTRAINT fk_user_product_scopes_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: user_product_scopes fk_user_product_scopes_user_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_product_scopes
    ADD CONSTRAINT fk_user_product_scopes_user_id FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: user_sessions fk_user_sessions_user_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_sessions
    ADD CONSTRAINT fk_user_sessions_user_id FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: users fk_users_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT fk_users_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: users fk_users_custom_role_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT fk_users_custom_role_id FOREIGN KEY (custom_role_id) REFERENCES public.access_roles(id) ON DELETE RESTRICT;


--
-- Name: work_item_histories fk_work_item_histories_changed_by_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.work_item_histories
    ADD CONSTRAINT fk_work_item_histories_changed_by_id FOREIGN KEY (changed_by_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: work_item_histories fk_work_item_histories_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.work_item_histories
    ADD CONSTRAINT fk_work_item_histories_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: work_items fk_work_items_company_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.work_items
    ADD CONSTRAINT fk_work_items_company_id FOREIGN KEY (company_id) REFERENCES public.companies(id) ON DELETE CASCADE;


--
-- Name: request_advances request_advances_request_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.request_advances
    ADD CONSTRAINT request_advances_request_id_fkey FOREIGN KEY (request_id) REFERENCES public.request_submissions(id) ON DELETE CASCADE;


--
-- Name: request_asset_details request_asset_details_request_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.request_asset_details
    ADD CONSTRAINT request_asset_details_request_id_fkey FOREIGN KEY (request_id) REFERENCES public.request_submissions(id) ON DELETE CASCADE;


--
-- Name: request_attendance_corrections request_attendance_corrections_request_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.request_attendance_corrections
    ADD CONSTRAINT request_attendance_corrections_request_id_fkey FOREIGN KEY (request_id) REFERENCES public.request_submissions(id) ON DELETE CASCADE;


--
-- Name: request_payments request_payments_request_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.request_payments
    ADD CONSTRAINT request_payments_request_id_fkey FOREIGN KEY (request_id) REFERENCES public.request_submissions(id) ON DELETE CASCADE;


--
-- Name: request_purchase_details request_purchase_details_request_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.request_purchase_details
    ADD CONSTRAINT request_purchase_details_request_id_fkey FOREIGN KEY (request_id) REFERENCES public.request_submissions(id) ON DELETE CASCADE;


--
-- Name: request_reimbursements request_reimbursements_request_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.request_reimbursements
    ADD CONSTRAINT request_reimbursements_request_id_fkey FOREIGN KEY (request_id) REFERENCES public.request_submissions(id) ON DELETE CASCADE;


--
-- Name: request_resignations request_resignations_request_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.request_resignations
    ADD CONSTRAINT request_resignations_request_id_fkey FOREIGN KEY (request_id) REFERENCES public.request_submissions(id) ON DELETE CASCADE;


--
-- Name: request_trips request_trips_request_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.request_trips
    ADD CONSTRAINT request_trips_request_id_fkey FOREIGN KEY (request_id) REFERENCES public.request_submissions(id) ON DELETE CASCADE;


--
-- PostgreSQL database dump complete
--

\unrestrict kk1rSC3XAldKD5ThDNRamuNKxvcvfx1Laf2Okd46IH6WKuO3jRrbA86OYbmVFVq

